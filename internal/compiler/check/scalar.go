package check

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/szTheory/schway/internal/compiler/ability"
	"github.com/szTheory/schway/internal/compiler/ast"
	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/diagnostic"
	"github.com/szTheory/schway/internal/compiler/surface"
)

type scalarBuilder struct {
	function        ast.FuncDecl
	functionID      string
	calleeContracts map[string]calleeContract
	linear          core.LinearBody
	types           map[string]string
	places          map[string]core.Place
	names           map[string]string
	initialized     map[string]bool
	blocks          []core.Block
	edges           []core.Edge
	current         int
	work            int
	diagnostics     []diagnostic.Diagnostic
	remainderSpans  map[string]diagnostic.Span
}

// scalarAnalysisBudgetForTest overrides the deterministic production budget
// so tests can prove exhaustion without constructing adversarial source.
var scalarAnalysisBudgetForTest int

const ScalarAnalysisWorkLimit = 65536

func checkScalarFunction(functionID string, function ast.FuncDecl, calleeContracts map[string]calleeContract) (core.Function, []diagnostic.Diagnostic, int) {
	byteView := function.Parameter.Type.Constructor == "ByteView" && len(function.Parameter.Type.Arguments) == 0
	byteInput := function.Parameter.Type.Constructor == "Byte" && len(function.Parameter.Type.Arguments) == 0
	boolInput := function.Parameter.Type.Constructor == "Bool" && len(function.Parameter.Type.Arguments) == 0
	u64Input := function.Parameter.Type.Constructor == "U64" && len(function.Parameter.Type.Arguments) == 0
	if byteInput && function.ReturnType.Constructor != "U64" {
		return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.scalar_signature", function.Span, "unused Byte scalar input requires a U64 result")}, 1
	}
	resultType := function.ReturnType.Constructor
	validResult := resultType == "U64" || resultType == "Bool" || resultType == "Unit"
	validParameter := u64Input || boolInput || byteView || byteInput
	validPair := resultType != "Bool" || u64Input || boolInput
	validUnitBody := resultType != "Unit" || u64Input || byteView
	if !validParameter || !validResult || !validPair || !validUnitBody {
		return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.scalar_signature", function.Span, "scalar CFG functions require a U64/Bool pair, an existing U64/ByteView Unit body, or an unused Byte-to-U64 bridge")}, 1
	}
	if byteInput {
		if span, used := scalarByteParameterUse(function.Body.Linear, function.Parameter.Name); used {
			return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.scalar_byte_parameter_used", span, "Byte input is admitted only when the scalar body leaves it unused")}, 1
		}
	}
	b := &scalarBuilder{function: function, functionID: functionID, calleeContracts: calleeContracts, types: map[string]string{}, places: map[string]core.Place{}, names: map[string]string{}, initialized: map[string]bool{}, remainderSpans: map[string]diagnostic.Span{}}
	b.linear = core.LinearBody{ID: functionID + ":linear"}
	typeNames := []string{"U64", "Bool", "Unit"}
	parameterType := "U64"
	if byteView {
		// The ByteView fact is :type:0 only for ByteView-parameter functions;
		// every U64-parameter function keeps its existing type-fact order.
		typeNames = []string{"ByteView", "U64", "Bool", "Unit"}
		parameterType = "ByteView"
	} else if byteInput {
		// The unused Byte entry bridge has its own leading type fact. Existing
		// U64 and ByteView fact order and IDs remain unchanged.
		typeNames = []string{"Byte", "U64", "Bool", "Unit"}
		parameterType = "Byte"
	} else if boolInput {
		parameterType = "Bool"
	}
	for _, name := range typeNames {
		shape := core.TypeRef{Constructor: name}
		derived, err := ability.Derive(shape)
		if err != nil {
			return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.unknown", function.Span, err.Error())}, 1
		}
		id := fmt.Sprintf("%s:type:%d", functionID, len(b.linear.Types))
		b.linear.Types = append(b.linear.Types, core.TypeFact{ID: id, Shape: shape, Abilities: derived.Granted, NegativeWitnesses: derived.NegativeWitnesses})
		b.types[name] = id
	}
	parameter := b.addPlace(function.Parameter.Name, parameterType, false)
	b.names[function.Parameter.Name] = parameter.ID
	b.initialized[parameter.ID] = true
	b.newBlock("entry")
	b.lower(function.Body.Linear.Statements)
	// A branch-free body would otherwise leave OpReturn in the entry block,
	// which the unchanged corevalidate release-order rule refuses. Split the
	// return into its own block joined by the same next edge shape that if and
	// while already emit. It fires only when no if/while ran, so accepted
	// programs are byte-identical (D-27.2-05).
	if len(b.diagnostics) == 0 && b.current == 0 && !b.terminated(0) {
		entryID := b.blocks[0].ID
		returnID := b.newBlock("return")
		b.edge(entryID, returnID, "next")
	}
	if len(b.diagnostics) == 0 && function.ReturnType.Constructor == "Unit" {
		if function.Body.Linear.Result != "" {
			b.diagnostics = append(b.diagnostics, diagnostic.Error("type.unit_result", function.Body.Linear.Span, "Unit functions do not return a value"))
		} else {
			b.addOperation(core.LinearOperation{Kind: core.OpReturn, TypeID: b.types["Unit"]})
		}
	} else if len(b.diagnostics) == 0 {
		resultID, ok := b.names[function.Body.Linear.Result]
		if !ok {
			if refusal := unsupportedBoolTail(function.Body.Linear.Result, function.Body.Linear.ResultSpan, false, function.ReturnType.Constructor); refusal != nil {
				b.diagnostics = append(b.diagnostics, *refusal)
			} else {
				b.diagnostics = append(b.diagnostics, diagnostic.Error("name.unknown_place", function.Body.Linear.Span, "scalar result is not an initialized local"))
			}
		} else if !b.initialized[resultID] {
			b.refuse("name.uninitialized_place", function.Body.Linear.Span, "scalar result is not definitely initialized")
		} else {
			if resultType != "U64" && resultType != "Bool" || b.places[resultID].TypeID != b.types[resultType] {
				b.refuse("type.scalar_result", function.Body.Linear.Span, "scalar function result must match its declared U64 or Bool type")
				return core.Function{}, b.diagnostics, b.work
			}
			b.addOperation(core.LinearOperation{Kind: core.OpReturn, SourceID: resultID, TypeID: b.types[resultType]})
		}
	}
	if len(b.diagnostics) != 0 {
		return core.Function{}, b.diagnostics, b.work
	}
	b.linear.Blocks, b.linear.Edges = b.blocks, b.edges
	checked := core.Function{ID: functionID, Name: function.Name, EntryPointID: functionID + ":point:entry", ReturnPointID: functionID + ":point:return", Parameter: core.Parameter{ID: parameter.ID, Name: function.Parameter.Name, Type: parameterType}, ReturnType: function.ReturnType.Constructor, Linear: &b.linear, Span: function.Span}
	analysisWork, refusal, category := checkScalarFixedPointDetailed(checked)
	b.work += analysisWork
	if refusal != "" {
		if refusal == "check.scalar_remainder_zero" {
			return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.scalar_remainder_zero", b.remainderSpans[category], "U64 remainder divisor is statically zero")}, b.work
		}
		if refusal == "check.cfg_back_edge" {
			return core.Function{}, []diagnostic.Diagnostic{scalarBackEdgeDiagnostic(functionID, category, function.Span)}, b.work
		}
		return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error(refusal, function.Span, "scalar CFG analysis did not converge or found an uninitialized read")}, b.work
	}
	return checked, nil, b.work
}

// checkScalarProductTailFunction admits one nominal product value constructed
// from initialized U64 locals after a scalar CFG. The product stays outside
// the loop-carried state and is returned from the terminal post-control-flow
// block.
func checkScalarProductTailFunction(functionID string, function ast.FuncDecl, products map[string]core.ProductType) (core.Function, []diagnostic.Diagnostic, int) {
	body := function.Body.Linear
	product, ok := products[function.ReturnType.Constructor]
	if !ok || body == nil || len(body.Bindings) != 1 || body.Bindings[0].RHS.Kind != "construct_product" || body.Result != body.Bindings[0].Name || product.Name != body.Bindings[0].RHS.ProductName {
		return core.Function{}, []diagnostic.Diagnostic{unsupportedProductForm(function.Span)}, 1
	}
	byteView := function.Parameter.Type.Constructor == "ByteView" && len(function.Parameter.Type.Arguments) == 0
	if !byteView {
		return core.Function{}, []diagnostic.Diagnostic{unsupportedProductForm(function.Parameter.Span)}, 1
	}
	b := &scalarBuilder{function: function, functionID: functionID, types: map[string]string{}, places: map[string]core.Place{}, names: map[string]string{}, initialized: map[string]bool{}, remainderSpans: map[string]diagnostic.Span{}}
	b.linear = core.LinearBody{ID: functionID + ":linear"}
	for _, name := range []string{"ByteView", "U64", "Bool", "Unit"} {
		shape := core.TypeRef{Constructor: name}
		derived, err := ability.Derive(shape)
		if err != nil {
			return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.unknown", function.Span, err.Error())}, b.work + 1
		}
		id := fmt.Sprintf("%s:type:%d", functionID, len(b.linear.Types))
		b.linear.Types = append(b.linear.Types, core.TypeFact{ID: id, Shape: shape, Abilities: derived.Granted, NegativeWitnesses: derived.NegativeWitnesses})
		b.types[name] = id
	}
	productShape := core.TypeRef{Constructor: product.ID}
	productAbilities, err := ability.DeriveSealed(productShape, map[string]bool{product.ID: true})
	if err != nil {
		return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("check.product_identity", function.Span, err.Error())}, b.work + 1
	}
	productTypeID := fmt.Sprintf("%s:type:%d", functionID, len(b.linear.Types))
	b.linear.Types = append(b.linear.Types, core.TypeFact{ID: productTypeID, Shape: productShape, Abilities: productAbilities.Granted, NegativeWitnesses: productAbilities.NegativeWitnesses})
	b.types[product.ID] = productTypeID
	parameter := b.addPlace(function.Parameter.Name, "ByteView", false)
	b.names[function.Parameter.Name] = parameter.ID
	b.initialized[parameter.ID] = true
	b.newBlock("entry")
	b.lower(body.Statements)
	if len(b.diagnostics) != 0 {
		return core.Function{}, b.diagnostics, b.work
	}
	if _, duplicate := b.names[body.Bindings[0].Name]; duplicate {
		return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("name.duplicate_binding", body.Bindings[0].Span, "product tail binding duplicates an existing local")}, b.work + 1
	}
	if body.Bindings[0].Mutable {
		return core.Function{}, []diagnostic.Diagnostic{unsupportedProductForm(body.Bindings[0].Span)}, b.work + 1
	}
	declared := make(map[string]bool, len(product.Fields))
	for _, field := range product.Fields {
		declared[field.Name] = true
	}
	seen := make(map[string]bool, len(product.Fields))
	byName := make(map[string]string, len(product.Fields))
	var problems []diagnostic.Diagnostic
	for _, field := range body.Bindings[0].RHS.ProductFields {
		if seen[field.Name] {
			problems = append(problems, diagnostic.Error("check.product_duplicate_field", field.NameSpan, "constructor field is duplicated"))
			continue
		}
		seen[field.Name] = true
		if !declared[field.Name] {
			problems = append(problems, diagnostic.Error("check.product_unknown_field", field.NameSpan, unknownProductFieldMessage(product, field.Name)))
			continue
		}
		placeID, exists := b.names[field.Value]
		if !exists {
			problems = append(problems, diagnostic.Error("name.unknown", field.ValueSpan, "constructor value must name an already-bound local"))
			continue
		}
		if !b.initialized[placeID] {
			problems = append(problems, diagnostic.Error("ownership.use_after_move", field.ValueSpan, "constructor value is not definitely initialized"))
			continue
		}
		if b.places[placeID].TypeID != b.types["U64"] {
			problems = append(problems, diagnostic.Error("check.product_field_type", field.ValueSpan, "constructor field value must have type U64"))
			continue
		}
		byName[field.Name] = placeID
	}
	fields := make([]core.ProductFieldValue, 0, len(product.Fields))
	for _, field := range product.Fields {
		placeID, exists := byName[field.Name]
		if !exists {
			problems = append(problems, diagnostic.Error("check.product_missing_fields", body.Bindings[0].RHS.ProductNameSpan, "constructor is missing declared field: "+field.Name))
			continue
		}
		fields = append(fields, core.ProductFieldValue{Name: field.Name, PlaceID: placeID})
	}
	if len(problems) != 0 {
		sort.SliceStable(problems, func(i, j int) bool { return problems[i].Primary.Start < problems[j].Primary.Start })
		return core.Function{}, problems, b.work + len(problems)
	}
	target := b.addPlace(body.Bindings[0].Name, product.ID, false)
	b.names[body.Bindings[0].Name] = target.ID
	b.addOperation(core.LinearOperation{Kind: core.OpConstructProduct, TargetID: target.ID, TypeID: productTypeID, ProductID: product.ID, ProductFields: fields})
	b.initialized[target.ID] = true
	b.addOperation(core.LinearOperation{Kind: core.OpReturn, SourceID: target.ID, TypeID: productTypeID})
	b.linear.Blocks, b.linear.Edges = b.blocks, b.edges
	checked := core.Function{ID: functionID, Name: function.Name, EntryPointID: functionID + ":point:entry", ReturnPointID: functionID + ":point:return", Parameter: core.Parameter{ID: parameter.ID, Name: function.Parameter.Name, Type: "ByteView"}, ReturnType: product.ID, Linear: &b.linear, Span: function.Span}
	analysisWork, refusal, category := checkScalarFixedPointDetailed(checked)
	b.work += analysisWork
	if refusal != "" {
		if refusal == "check.scalar_remainder_zero" {
			return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error("type.scalar_remainder_zero", b.remainderSpans[category], "U64 remainder divisor is statically zero")}, b.work
		}
		if refusal == "check.cfg_back_edge" {
			return core.Function{}, []diagnostic.Diagnostic{scalarBackEdgeDiagnostic(functionID, category, function.Span)}, b.work
		}
		return core.Function{}, []diagnostic.Diagnostic{diagnostic.Error(refusal, function.Span, "scalar CFG analysis did not converge or found an uninitialized read")}, b.work
	}
	return checked, nil, b.work
}

// scalarByteParameterUse scans the complete source body before lowering. The
// current scalar producer intentionally has only a small expression surface,
// so this source law must also cover legacy bindings, terminal matches, and
// nested unreachable statements that lowering may not visit.
func scalarByteParameterUse(body *ast.LinearBody, parameter string) (diagnostic.Span, bool) {
	if body == nil {
		return diagnostic.Span{}, false
	}
	var uses []diagnostic.Span
	add := func(name string, span diagnostic.Span) {
		if name == parameter {
			uses = append(uses, span)
		}
	}
	var scanExpression func(*ast.Expr)
	scanExpression = func(expression *ast.Expr) {
		if expression == nil {
			return
		}
		if expression.Kind == "name" || expression.Kind == "byte_len" || expression.Kind == "byte_at" {
			add(expression.Name, expression.Span)
		}
		scanExpression(expression.Left)
		scanExpression(expression.Right)
	}
	var scanBody func(*ast.LinearBody)
	var scanStatements func([]ast.Statement)
	scanStatements = func(statements []ast.Statement) {
		for _, statement := range statements {
			if statement.Kind == "assign" {
				add(statement.Name, statement.Span)
			}
			// OpDefect currently carries the scalar formal as its source even
			// though defect syntax has no explicit operand.
			if statement.Kind == "defect" {
				add(parameter, statement.Span)
			}
			scanExpression(statement.Expr)
			scanStatements(statement.Then)
			scanStatements(statement.Else)
		}
	}
	scanBody = func(current *ast.LinearBody) {
		if current == nil {
			return
		}
		for _, binding := range current.Bindings {
			add(binding.RHS.Source, binding.RHS.Span)
			add(binding.RHS.Callee, binding.RHS.Span)
			for _, argument := range binding.RHS.Arguments {
				add(argument, binding.RHS.Span)
			}
		}
		scanStatements(current.Statements)
		add(current.Result, current.ResultSpan)
		if current.TerminalMatch != nil {
			add(current.TerminalMatch.Scrutinee, current.TerminalMatch.Span)
			for _, arm := range current.TerminalMatch.Arms {
				scanBody(arm.Body)
			}
		}
	}
	scanBody(body)
	if len(uses) == 0 {
		return diagnostic.Span{}, false
	}
	first := uses[0]
	for _, span := range uses[1:] {
		if span.Start < first.Start {
			first = span
		}
	}
	return first, true
}

func unsupportedBoolTail(resultName string, resultSpan diagnostic.Span, bound bool, resultType string) *diagnostic.Diagnostic {
	if bound || resultType == "" || resultSpan.End <= resultSpan.Start || (resultName != "true" && resultName != "false") {
		return nil
	}
	refusal, ok := surface.LookupRefusal("surface.unsupported_bool_literal_tail")
	if !ok {
		panic("checker requested an unknown surface refusal: surface.unsupported_bool_literal_tail")
	}
	problem := diagnostic.Error(refusal.Code, resultSpan, refusal.Hint)
	return &problem
}

func scalarBackEdgeDiagnostic(functionID, category string, span diagnostic.Span) diagnostic.Diagnostic {
	return diagnostic.Error(
		"check.cfg_back_edge", span,
		fmt.Sprintf("function %q's cyclic control-flow carries unsupported authority or event semantics", functionID),
		diagnostic.Cause{Kind: category, Detail: "cyclic scalar analysis refused this carried authority or event"},
	)
}

type checkerScalarFact struct {
	initialized bool
	known       bool
	boolType    bool
	u64         uint64
	boolean     bool
}

func checkScalarFixedPoint(function core.Function) (int, string) {
	work, code, _ := checkScalarFixedPointDetailed(function)
	return work, code
}

func checkScalarFixedPointDetailed(function core.Function) (int, string, string) {
	blocks := append([]core.Block(nil), function.Linear.Blocks...)
	sort.Slice(blocks, func(i, j int) bool { return blocks[i].ID < blocks[j].ID })
	ops := make(map[string]core.LinearOperation, len(function.Linear.Operations))
	for _, operation := range function.Linear.Operations {
		ops[operation.ID] = operation
	}
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = place
	}
	out := map[string]map[string]checkerScalarFact{}
	reachable := map[string]bool{}
	work := 0
	budget := scalarAnalysisBudgetForTest
	if budget <= 0 {
		budget = ScalarAnalysisWorkLimit
	}
	for sweep := 0; ; sweep++ {
		changed := false
		for _, block := range blocks {
			incoming := map[string]checkerScalarFact{}
			hasIncoming := false
			if block.PointID == function.EntryPointID {
				incoming[function.Parameter.ID] = checkerScalarFact{initialized: true, boolType: types[places[function.Parameter.ID].TypeID] == "Bool"}
				hasIncoming = true
			}
			for _, edge := range function.Linear.Edges {
				if edge.ToBlockID != block.ID || !reachable[edge.FromBlockID] {
					continue
				}
				if !hasIncoming {
					incoming = cloneCheckerScalarState(out[edge.FromBlockID])
					hasIncoming = true
					continue
				}
				for placeID := range places {
					a, b := incoming[placeID], out[edge.FromBlockID][placeID]
					merged := checkerScalarFact{initialized: a.initialized && b.initialized, boolType: a.boolType && b.boolType}
					if merged.initialized && a.known && b.known && a.boolType == b.boolType && a.u64 == b.u64 && a.boolean == b.boolean {
						merged.known, merged.u64, merged.boolean = true, a.u64, a.boolean
					}
					incoming[placeID] = merged
				}
			}
			if !hasIncoming {
				continue
			}
			state := cloneCheckerScalarState(incoming)
			for _, id := range block.OperationIDs {
				work++
				if work > budget {
					return work, "check.scalar_analysis_limit", ""
				}
				op := ops[id]
				source := state[op.SourceID]
				switch op.Kind {
				case core.OpConst:
					value, err := strconv.ParseUint(op.ConstU64, 10, 64)
					if err != nil {
						return work, "check.scalar_constant_invalid", ""
					}
					state[op.TargetID] = checkerScalarFact{initialized: true, known: true, u64: value}
				case core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64:
					right := state[op.RightID]
					if !source.initialized || !right.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					if types[places[op.SourceID].TypeID] != "U64" || types[places[op.RightID].TypeID] != "U64" ||
						types[places[op.TargetID].TypeID] != "U64" || types[op.TypeID] != "U64" || op.ConstU64 != "" {
						return work, "check.scalar_bitwise_shape", ""
					}
					fact := checkerScalarFact{initialized: true}
					if source.known && right.known {
						fact.known = true
						switch op.Kind {
						case core.OpBitXorU64:
							fact.u64 = source.u64 ^ right.u64
						case core.OpBitAndU64:
							fact.u64 = source.u64 & right.u64
						case core.OpBitOrU64:
							fact.u64 = source.u64 | right.u64
						}
					}
					state[op.TargetID] = fact
				case core.OpShiftLeftU64, core.OpShiftRightU64:
					if !source.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					amount, err := strconv.ParseUint(op.ConstU64, 10, 64)
					if err != nil || strconv.FormatUint(amount, 10) != op.ConstU64 || amount > 63 || op.RightID != "" ||
						types[places[op.SourceID].TypeID] != "U64" || types[places[op.TargetID].TypeID] != "U64" || types[op.TypeID] != "U64" {
						return work, "check.scalar_shift_amount", ""
					}
					fact := checkerScalarFact{initialized: true}
					if source.known {
						fact.known = true
						if op.Kind == core.OpShiftLeftU64 {
							fact.u64 = source.u64 << uint(amount)
						} else {
							fact.u64 = source.u64 >> uint(amount)
						}
					}
					state[op.TargetID] = fact
				case core.OpAddChecked:
					right := state[op.RightID]
					if !source.initialized || !right.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					fact := checkerScalarFact{initialized: true}
					if source.known && right.known && ^uint64(0)-source.u64 >= right.u64 {
						fact.known, fact.u64 = true, source.u64+right.u64
					}
					state[op.TargetID] = fact
				case core.OpLessU64, core.OpEqualU64:
					right := state[op.RightID]
					if !source.initialized || !right.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					fact := checkerScalarFact{initialized: true, boolType: true}
					if source.known && right.known {
						fact.known = true
						if op.Kind == core.OpEqualU64 {
							fact.boolean = source.u64 == right.u64
						} else {
							fact.boolean = source.u64 < right.u64
						}
					}
					state[op.TargetID] = fact
				case core.OpRemainderU64:
					right := state[op.RightID]
					if !source.initialized || !right.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					if right.known && right.u64 == 0 {
						return work, "check.scalar_remainder_zero", op.ID
					}
					fact := checkerScalarFact{initialized: true}
					if source.known && right.known {
						fact.known, fact.u64 = true, source.u64%right.u64
					}
					state[op.TargetID] = fact
				case core.OpBytesLen:
					if !source.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					state[op.TargetID] = checkerScalarFact{initialized: true}
				case core.OpBytesAt:
					right := state[op.RightID]
					if !source.initialized || !right.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					state[op.TargetID] = checkerScalarFact{initialized: true}
				case core.OpConstructProduct:
					if places[op.TargetID].TypeID != op.TypeID || types[op.TypeID] != op.ProductID || len(op.ProductFields) == 0 {
						return work, "check.product_construct_invalid", ""
					}
					for _, field := range op.ProductFields {
						value := state[field.PlaceID]
						if !value.initialized || types[places[field.PlaceID].TypeID] != "U64" {
							return work, "check.scalar_uninitialized", ""
						}
					}
					state[op.TargetID] = checkerScalarFact{initialized: true}
				case core.OpCall:
					argumentType := types[places[op.SourceID].TypeID]
					resultType := types[places[op.TargetID].TypeID]
					if !source.initialized || op.CalleeID == "" || (argumentType != "U64" && argumentType != "Bool") ||
						(resultType != "U64" && resultType != "Bool") || op.TypeID != places[op.TargetID].TypeID {
						return work, "check.scalar_call_shape", ""
					}
					state[op.TargetID] = checkerScalarFact{initialized: true, boolType: resultType == "Bool"}
				case core.OpScalarStore:
					if !source.initialized {
						return work, "check.scalar_uninitialized", ""
					}
					state[op.StoreTargetID] = checkerScalarFact{initialized: true, known: source.known, boolType: types[places[op.StoreTargetID].TypeID] == "Bool", u64: source.u64, boolean: source.boolean}
				case core.OpCopy:
					if !source.initialized || (types[places[op.SourceID].TypeID] != "U64" && types[places[op.SourceID].TypeID] != "Bool") || (types[places[op.TargetID].TypeID] != "U64" && types[places[op.TargetID].TypeID] != "Bool") || places[op.SourceID].TypeID != places[op.TargetID].TypeID {
						return work, "check.cfg_back_edge", scalarAuthorityCategory(op, types, places)
					}
					state[op.TargetID] = source
				case core.OpWriteU64:
					if !source.initialized {
						return work, "check.scalar_uninitialized", ""
					}
				case core.OpWriteNewline:
					// An output event has a static operation identity but carries
					// no scalar state across a control-flow edge.
				case core.OpWriteText:
					// A compile-time byte literal has no runtime scalar value.
				case core.OpReturn:
					if function.ReturnType == "Unit" {
						if op.SourceID != "" || types[op.TypeID] != "Unit" {
							return work, "check.scalar_return_mode", ""
						}
					} else if !source.initialized {
						return work, "check.scalar_uninitialized", ""
					} else if types[places[op.SourceID].TypeID] != function.ReturnType || types[op.TypeID] != function.ReturnType {
						return work, "check.scalar_return_shape", ""
					}
				case core.OpBranch, core.OpDefect:
					if !source.initialized {
						return work, "check.scalar_uninitialized", ""
					}
				default:
					return work, "check.cfg_back_edge", scalarAuthorityCategory(op, types, places)
				}
			}
			if !reachable[block.ID] || !equalCheckerScalarState(out[block.ID], state) {
				out[block.ID] = state
				reachable[block.ID] = true
				changed = true
			}
		}
		if !changed {
			return work, "", ""
		}
		if sweep >= budget {
			return work, "check.scalar_analysis_limit", ""
		}
	}
}

func scalarAuthorityCategory(op core.LinearOperation, types map[string]string, places map[string]core.Place) string {
	switch op.Kind {
	case core.OpMove:
		return "owner"
	case core.OpBorrowShared, core.OpBorrowExclusive:
		return "loan"
	case core.OpForeignCall, core.OpRelease:
		return "resource"
	case core.OpCopy:
		constructor := types[places[op.SourceID].TypeID]
		switch constructor {
		case "Resource", "File", "Handle":
			return "resource"
		case "Owner", "Box", "Buffer":
			return "owner"
		case "Loan", "Borrowed", "View", "ByteView":
			return "loan_derived_provenance"
		}
	default:
		return "unsupported_event_kind"
	}
	return "unsupported_event_kind"
}

func cloneCheckerScalarState(state map[string]checkerScalarFact) map[string]checkerScalarFact {
	clone := make(map[string]checkerScalarFact, len(state))
	for id, fact := range state {
		clone[id] = fact
	}
	return clone
}

func equalCheckerScalarState(left, right map[string]checkerScalarFact) bool {
	if len(left) != len(right) {
		return false
	}
	for id, fact := range left {
		if right[id] != fact {
			return false
		}
	}
	return true
}

func (b *scalarBuilder) addPlace(name, typeName string, mutable bool) core.Place {
	id := fmt.Sprintf("%s:place:%d", b.functionID, len(b.linear.Places))
	place := core.Place{ID: id, Name: name, TypeID: b.types[typeName], Mutable: mutable}
	b.linear.Places = append(b.linear.Places, place)
	b.places[id] = place
	return place
}

func (b *scalarBuilder) newBlock(name string) string {
	id := fmt.Sprintf("%s:block:%s:%d", b.functionID, name, len(b.blocks))
	if name == "entry" {
		id = b.functionID + ":block:entry"
	}
	point := b.functionID + ":point:entry"
	if len(b.blocks) != 0 {
		point = b.functionID + ":point:block:" + fmt.Sprint(len(b.blocks))
	}
	b.blocks = append(b.blocks, core.Block{ID: id, PointID: point, OperationIDs: []string{}, Successors: []string{}})
	b.current = len(b.blocks) - 1
	return id
}

func (b *scalarBuilder) edge(from, to, pattern string) string {
	id := fmt.Sprintf("%s:edge:%d", b.functionID, len(b.edges))
	b.edges = append(b.edges, core.Edge{ID: id, FromBlockID: from, ToBlockID: to, Pattern: pattern})
	for i := range b.blocks {
		if b.blocks[i].ID == from {
			b.blocks[i].Successors = append(b.blocks[i].Successors, to)
			break
		}
	}
	return id
}

func (b *scalarBuilder) addOperation(op core.LinearOperation) string {
	op.ID = fmt.Sprintf("%s:op:%d", b.functionID, len(b.linear.Operations))
	op.PointID = fmt.Sprintf("%s:point:linear:%d", b.functionID, len(b.linear.Operations))
	if op.TypeID == "" {
		op.TypeID = b.types["U64"]
	}
	b.linear.Operations = append(b.linear.Operations, op)
	b.blocks[b.current].OperationIDs = append(b.blocks[b.current].OperationIDs, op.ID)
	b.work++
	return op.ID
}

func (b *scalarBuilder) lower(statements []ast.Statement) {
	for _, statement := range statements {
		b.work++
		switch statement.Kind {
		case "write_text":
			if statement.Expr == nil {
				b.refuse("type.scalar_write_literal", statement.Span, "write_text requires one quoted text literal")
				continue
			}
			if statement.Expr.Kind != "text" {
				b.refuse("type.scalar_write_literal", statement.Expr.Span, "write_text requires one quoted text literal")
				continue
			}
			decoded, err := strconv.Unquote(statement.Expr.Value)
			if err != nil || len(statement.Expr.Value) < 2 || statement.Expr.Value[0] != '"' || statement.Expr.Value[len(statement.Expr.Value)-1] != '"' {
				b.refuse("type.scalar_write_literal", statement.Expr.Span, "write_text requires a valid quoted text literal")
				continue
			}
			payload := []byte(decoded)
			b.addOperation(core.LinearOperation{Kind: core.OpWriteText, TypeID: b.types["Unit"], TextSource: statement.Expr.Value, TextBytes: payload, TextLength: uint64(len(payload))})
		case "write_u64":
			diagnosticsBefore := len(b.diagnostics)
			value, typeName := b.expression(statement.Expr)
			if len(b.diagnostics) != diagnosticsBefore {
				continue
			}
			if typeName != "U64" {
				b.refuse("type.scalar_write_operand", statement.Span, "write_u64 requires one U64 operand")
				continue
			}
			b.addOperation(core.LinearOperation{Kind: core.OpWriteU64, SourceID: value, TypeID: b.types["U64"]})
		case "write_newline":
			if statement.Expr != nil {
				b.refuse("type.scalar_write_arity", statement.Span, "write_newline takes no operands")
				continue
			}
			b.addOperation(core.LinearOperation{Kind: core.OpWriteNewline, TypeID: b.types["Unit"]})
		case "let":
			if _, exists := b.names[statement.Name]; exists {
				b.refuse("name.duplicate_binding", statement.Span, "scalar binding is already declared")
				continue
			}
			if statement.Expr != nil && statement.Expr.Kind == "number" {
				place := b.addPlace(statement.Name, "U64", false)
				b.names[statement.Name] = place.ID
				value, err := strconv.ParseUint(statement.Expr.Value, 0, 64)
				if err != nil {
					value, err = strconv.ParseUint(statement.Expr.Value, 10, 64)
				}
				if err != nil {
					b.refuse("type.invalid_u64", statement.Expr.Span, "invalid U64 literal")
					continue
				}
				b.addOperation(core.LinearOperation{Kind: core.OpConst, TargetID: place.ID, ConstU64: strconv.FormatUint(value, 10), TypeID: b.types["U64"]})
				b.initialized[place.ID] = true
			} else {
				diagnosticsBefore := len(b.diagnostics)
				value, typeName := b.expression(statement.Expr)
				if len(b.diagnostics) != diagnosticsBefore {
					continue
				}
				if typeName != "U64" && typeName != "Bool" {
					b.refuse("type.scalar_binding", statement.Span, "let accepts only U64 or Bool scalars")
					continue
				}
				place := b.addPlace(statement.Name, typeName, false)
				b.names[statement.Name] = place.ID
				b.addOperation(core.LinearOperation{Kind: core.OpCopy, SourceID: value, TargetID: place.ID, TypeID: b.types[typeName]})
				b.initialized[place.ID] = true
			}
		case "var":
			if _, exists := b.names[statement.Name]; exists {
				b.refuse("name.duplicate_binding", statement.Span, "scalar binding is already declared")
				continue
			}
			if statement.Expr != nil && statement.Expr.Kind == "number" {
				place := b.addPlace(statement.Name, "U64", true)
				b.names[statement.Name] = place.ID
				value, err := strconv.ParseUint(statement.Expr.Value, 0, 64)
				if err != nil {
					value, err = strconv.ParseUint(statement.Expr.Value, 10, 64)
				}
				if err != nil {
					b.refuse("type.invalid_u64", statement.Expr.Span, "invalid U64 literal")
					continue
				}
				b.addOperation(core.LinearOperation{Kind: core.OpConst, TargetID: place.ID, ConstU64: strconv.FormatUint(value, 10), TypeID: b.types["U64"]})
				b.initialized[place.ID] = true
			} else {
				diagnosticsBefore := len(b.diagnostics)
				value, typeName := b.expression(statement.Expr)
				if len(b.diagnostics) != diagnosticsBefore {
					continue
				}
				if typeName != "U64" && typeName != "Bool" {
					b.refuse("type.scalar_binding", statement.Span, "var accepts only U64 or Bool scalars")
					continue
				}
				place := b.addPlace(statement.Name, typeName, true)
				b.names[statement.Name] = place.ID
				b.addOperation(core.LinearOperation{Kind: core.OpScalarStore, SourceID: value, StoreTargetID: place.ID, TypeID: b.types[typeName]})
				b.initialized[place.ID] = true
			}
		case "assign":
			target, exists := b.names[statement.Name]
			if !exists || !b.places[target].Mutable {
				b.refuse("ownership.scalar_assignment", statement.Span, "assignment requires a mutable local scalar")
				continue
			}
			diagnosticsBefore := len(b.diagnostics)
			value, typeName := b.expression(statement.Expr)
			if len(b.diagnostics) != diagnosticsBefore {
				continue
			}
			if typeName != "U64" && typeName != "Bool" || b.places[target].TypeID != b.types[typeName] {
				b.refuse("type.scalar_assignment", statement.Span, "scalar assignment types must match")
				continue
			}
			b.addOperation(core.LinearOperation{Kind: core.OpScalarStore, SourceID: value, StoreTargetID: target, TypeID: b.places[target].TypeID})
			b.initialized[target] = true
		case "if":
			diagnosticsBefore := len(b.diagnostics)
			condition, conditionType := b.expression(statement.Expr)
			if len(b.diagnostics) != diagnosticsBefore {
				continue
			}
			if conditionType != "Bool" {
				b.refuse("type.condition_not_bool", statement.Span, "if condition must be Bool")
				continue
			}
			parentIndex := b.current
			from := b.blocks[parentIndex].ID
			before := cloneInitialized(b.initialized)
			thenID := b.newBlock("if-then")
			elseIndex := len(b.blocks)
			elseID := fmt.Sprintf("%s:block:if-else:%d", b.functionID, elseIndex)
			joinID := fmt.Sprintf("%s:block:if-join:%d", b.functionID, elseIndex+1)
			trueEdge := b.edge(from, thenID, "true")
			falseEdge := b.edge(from, elseID, "false")
			b.current = parentIndex
			b.addOperation(core.LinearOperation{Kind: core.OpBranch, SourceID: condition, TrueEdgeID: trueEdge, FalseEdgeID: falseEdge, TypeID: b.types["Bool"]})
			b.current = parentIndex + 1
			b.initialized = cloneInitialized(before)
			b.lower(statement.Then)
			thenInitialized := cloneInitialized(b.initialized)
			thenEnd := len(b.blocks) - 1
			b.newNamedBlock(elseID)
			b.initialized = cloneInitialized(before)
			b.lower(statement.Else)
			elseInitialized := cloneInitialized(b.initialized)
			elseEnds := len(b.blocks) - 1
			b.blocks = append(b.blocks, core.Block{ID: joinID, PointID: b.functionID + ":point:block:" + fmt.Sprint(len(b.blocks)), OperationIDs: []string{}, Successors: []string{}})
			if !b.terminated(thenEnd) {
				b.edge(b.blocks[thenEnd].ID, joinID, "next")
			}
			if !b.terminated(elseEnds) {
				b.edge(b.blocks[elseEnds].ID, joinID, "next")
			}
			b.current = len(b.blocks) - 1
			b.initialized = make(map[string]bool)
			for id := range thenInitialized {
				if elseInitialized[id] {
					b.initialized[id] = true
				}
			}
		case "while":
			before := cloneInitialized(b.initialized)
			preheader := b.blocks[b.current].ID
			condID := b.newBlock("while-condition")
			b.edge(preheader, condID, "next")
			b.current = len(b.blocks) - 1
			diagnosticsBefore := len(b.diagnostics)
			condition, conditionType := b.expression(statement.Expr)
			if len(b.diagnostics) != diagnosticsBefore {
				continue
			}
			if conditionType != "Bool" {
				b.refuse("type.condition_not_bool", statement.Span, "while condition must be Bool")
				continue
			}
			condID = b.blocks[b.current].ID
			bodyID := fmt.Sprintf("%s:block:while-body:%d", b.functionID, len(b.blocks))
			exitID := fmt.Sprintf("%s:block:while-exit:%d", b.functionID, len(b.blocks)+1)
			trueEdge := b.edge(condID, bodyID, "true")
			falseEdge := b.edge(condID, exitID, "false")
			b.addOperation(core.LinearOperation{Kind: core.OpBranch, SourceID: condition, TrueEdgeID: trueEdge, FalseEdgeID: falseEdge, TypeID: b.types["Bool"]})
			b.newBlock("while-body")
			b.initialized = cloneInitialized(before)
			b.lower(statement.Then)
			bodyEnd := len(b.blocks) - 1
			b.blocks = append(b.blocks, core.Block{ID: exitID, PointID: b.functionID + ":point:block:" + fmt.Sprint(len(b.blocks)), OperationIDs: []string{}, Successors: []string{}})
			if !b.terminated(bodyEnd) {
				b.edge(b.blocks[bodyEnd].ID, condID, "back")
			}
			b.current = len(b.blocks) - 1
			b.initialized = before
		case "defect":
			dummy := b.names[b.function.Parameter.Name]
			b.addOperation(core.LinearOperation{Kind: core.OpDefect, SourceID: dummy, Reason: statement.Value, TypeID: b.types["U64"]})
		default:
			b.refuse("check.scalar_statement", statement.Span, "unsupported scalar statement")
		}
	}
}

func (b *scalarBuilder) newNamedBlock(id string) {
	b.blocks = append(b.blocks, core.Block{ID: id, PointID: b.functionID + ":point:block:" + fmt.Sprint(len(b.blocks)), OperationIDs: []string{}, Successors: []string{}})
	b.current = len(b.blocks) - 1
}

func (b *scalarBuilder) terminated(index int) bool {
	if len(b.blocks[index].OperationIDs) == 0 {
		return false
	}
	lastID := b.blocks[index].OperationIDs[len(b.blocks[index].OperationIDs)-1]
	for _, op := range b.linear.Operations {
		if op.ID == lastID {
			return op.Kind == core.OpDefect || op.Kind == core.OpReturn
		}
	}
	return false
}

func (b *scalarBuilder) expression(expr *ast.Expr) (string, string) {
	if expr == nil {
		return "", ""
	}
	b.work++
	switch expr.Kind {
	case "name":
		id, ok := b.names[expr.Name]
		if !ok {
			b.refuse("name.unknown_place", expr.Span, "unknown scalar local")
			return "", ""
		}
		if !b.initialized[id] {
			b.refuse("name.uninitialized_place", expr.Span, "scalar local is not definitely initialized")
			return id, ""
		}
		place := b.places[id]
		for name, typeID := range b.types {
			if typeID == place.TypeID {
				return id, name
			}
		}
		return id, ""
	case "call":
		return b.lowerScalarCall(expr)
	case "number":
		value, err := strconv.ParseUint(expr.Value, 0, 64)
		if err != nil {
			value, err = strconv.ParseUint(expr.Value, 10, 64)
		}
		if err != nil {
			b.refuse("type.invalid_u64", expr.Span, "invalid U64 literal")
			return "", ""
		}
		place := b.addPlace("literal", "U64", false)
		b.addOperation(core.LinearOperation{Kind: core.OpConst, TargetID: place.ID, ConstU64: strconv.FormatUint(value, 10), TypeID: b.types["U64"]})
		b.initialized[place.ID] = true
		return place.ID, "U64"
	case "shift_left", "shift_right":
		diagnosticsBefore := len(b.diagnostics)
		left, leftType := b.expression(expr.Left)
		if len(b.diagnostics) != diagnosticsBefore {
			return "", ""
		}
		if leftType != "U64" {
			b.refuse("type.scalar_operand", expr.Left.Span, "U64 operator requires a U64 operand")
			return "", ""
		}
		if expr.Right == nil || expr.Right.Kind != "number" {
			span := expr.Span
			if expr.Right != nil {
				span = expr.Right.Span
			}
			b.refuseShiftAmount(span)
			return "", ""
		}
		amount, err := strconv.ParseUint(expr.Right.Value, 0, 64)
		if err != nil {
			amount, err = strconv.ParseUint(expr.Right.Value, 10, 64)
		}
		if err != nil {
			b.refuse("type.invalid_u64", expr.Right.Span, "invalid U64 literal")
			return "", ""
		}
		if amount > 63 {
			b.refuseShiftAmount(expr.Right.Span)
			return "", ""
		}
		kind := core.OpShiftLeftU64
		if expr.Kind == "shift_right" {
			kind = core.OpShiftRightU64
		}
		place := b.addPlace("scalar", "U64", false)
		b.addOperation(core.LinearOperation{Kind: kind, SourceID: left, TargetID: place.ID, ConstU64: strconv.FormatUint(amount, 10), TypeID: b.types["U64"]})
		b.initialized[place.ID] = true
		return place.ID, "U64"
	case "add", "less", "equal", "remainder", "bit_xor", "bit_and", "bit_or":
		diagnosticsBefore := len(b.diagnostics)
		left, leftType := b.expression(expr.Left)
		if len(b.diagnostics) != diagnosticsBefore {
			return "", ""
		}
		right, rightType := b.expression(expr.Right)
		if len(b.diagnostics) != diagnosticsBefore {
			return "", ""
		}
		if leftType != "U64" || rightType != "U64" {
			b.refuse("type.scalar_operand", expr.Span, "U64 operator requires U64 operands")
			return "", ""
		}
		resultType, kind := "U64", core.OpAddChecked
		switch expr.Kind {
		case "less":
			resultType, kind = "Bool", core.OpLessU64
		case "equal":
			resultType, kind = "Bool", core.OpEqualU64
		case "remainder":
			kind = core.OpRemainderU64
			if expr.Right.Kind == "number" {
				literal, err := strconv.ParseUint(expr.Right.Value, 0, 64)
				if err != nil {
					literal, err = strconv.ParseUint(expr.Right.Value, 10, 64)
				}
				if err == nil && literal == 0 {
					b.refuse("type.scalar_remainder_zero", expr.Right.Span, "U64 remainder divisor is statically zero")
					return "", ""
				}
			}
		case "bit_xor":
			kind = core.OpBitXorU64
		case "bit_and":
			kind = core.OpBitAndU64
		case "bit_or":
			kind = core.OpBitOrU64
		}
		place := b.addPlace("scalar", ""+resultType, false)
		operationID := b.addOperation(core.LinearOperation{Kind: kind, SourceID: left, RightID: right, TargetID: place.ID, TypeID: b.types[resultType]})
		if expr.Kind == "remainder" {
			b.remainderSpans[operationID] = expr.Right.Span
		}
		b.initialized[place.ID] = true
		return place.ID, resultType
	case "byte_len", "byte_at":
		view, ok := b.names[expr.Name]
		if !ok {
			b.refuse("name.unknown_place", expr.Span, "unknown scalar local")
			return "", ""
		}
		if b.types["ByteView"] == "" || b.places[view].TypeID != b.types["ByteView"] {
			b.refuse("type.scalar_operand", expr.Span, "byte read requires the ByteView parameter")
			return "", ""
		}
		if expr.Kind == "byte_len" {
			place := b.addPlace("scalar", "U64", false)
			b.addOperation(core.LinearOperation{Kind: core.OpBytesLen, SourceID: view, TargetID: place.ID, TypeID: b.types["U64"]})
			b.initialized[place.ID] = true
			return place.ID, "U64"
		}
		diagnosticsBefore := len(b.diagnostics)
		index, indexType := b.expression(expr.Right)
		if len(b.diagnostics) != diagnosticsBefore {
			return "", ""
		}
		if indexType != "U64" {
			b.refuse("type.scalar_operand", expr.Span, "byte index must be U64")
			return "", ""
		}
		place := b.addPlace("scalar", "U64", false)
		b.addOperation(core.LinearOperation{Kind: core.OpBytesAt, SourceID: view, RightID: index, TargetID: place.ID, TypeID: b.types["U64"]})
		b.initialized[place.ID] = true
		return place.ID, "U64"
	default:
		b.refuse("syntax.scalar_expression", expr.Span, "unsupported scalar expression")
		return "", ""
	}
}

func (b *scalarBuilder) lowerScalarCall(expr *ast.Expr) (string, string) {
	contract, ok := b.calleeContracts[expr.Name]
	if !ok || contract.ID == "" {
		b.refuse(core.CallCalleeUnresolved, expr.Span, "call target does not resolve to a declared scalar function")
		return "", ""
	}
	if (contract.ParameterType != "U64" && contract.ParameterType != "Bool") ||
		(contract.ReturnType != "U64" && contract.ReturnType != "Bool") {
		b.refuse("type.scalar_signature", expr.Span, "scalar value calls require a one-argument U64/Bool function returning U64 or Bool")
		return "", ""
	}
	if expr.Left == nil || expr.Right != nil {
		b.refuse("syntax.scalar_call_arity", expr.Span, "scalar value calls require exactly one argument")
		return "", ""
	}
	diagnosticsBefore := len(b.diagnostics)
	argument, argumentType := b.expression(expr.Left)
	if len(b.diagnostics) != diagnosticsBefore {
		return "", ""
	}
	if argumentType != contract.ParameterType {
		causes := []diagnostic.Cause{
			{Kind: "callee", Detail: contract.ID},
			{Kind: "actual_argument_type", Detail: argumentType},
			{Kind: "declared_parameter_type", Detail: contract.ParameterType},
		}
		b.diagnostics = append(b.diagnostics, diagnostic.Error(checkCallArgumentTypeMismatch, expr.Span, "call argument type does not match the callee's declared parameter type", causes...))
		return "", ""
	}
	place := b.addPlace("call", contract.ReturnType, false)
	b.addOperation(core.LinearOperation{Kind: core.OpCall, SourceID: argument, TargetID: place.ID, TypeID: place.TypeID, CalleeID: contract.ID})
	b.initialized[place.ID] = true
	return place.ID, contract.ReturnType
}

func cloneInitialized(input map[string]bool) map[string]bool {
	clone := make(map[string]bool, len(input))
	for id, initialized := range input {
		clone[id] = initialized
	}
	return clone
}

func (b *scalarBuilder) refuse(code string, span diagnostic.Span, message string) {
	b.diagnostics = append(b.diagnostics, diagnostic.Error(code, span, message))
}

func (b *scalarBuilder) refuseShiftAmount(span diagnostic.Span) {
	refusal, ok := surface.LookupRefusal("surface.unsupported_shift_amount")
	if !ok {
		panic("checker requested an unknown surface refusal: surface.unsupported_shift_amount")
	}
	b.diagnostics = append(b.diagnostics, diagnostic.Error(refusal.Code, span, refusal.Hint))
}
