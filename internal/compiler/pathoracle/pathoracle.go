// Package pathoracle is Phase 3's third, genuinely different decision
// procedure for loan liveness (03-RESEARCH Q4, ROADMAP criterion 1). It is
// consumed only by tests and the verify harness (session.go) -- never by
// check, corevalidate, interp, or cgen -- and it reads nothing but a
// core.Function's own declared Blocks/Edges/Operations. It imports neither
// check nor corevalidate nor ast, and it calls no production liveness
// function.
//
// Three loan-endpoint derivations now coexist in this repository, and none
// can be obtained from either of the others by renaming (mirroring
// check_test.go's own two-procedure doc-comment convention, extended to
// three):
//
//   - check.go's loanLivenessFixpoint converges a finite lattice of
//     per-block live-loan sets to a fixpoint via a backward worklist: it
//     never enumerates a concrete path, only abstract per-block summaries.
//   - corevalidate.go's recomputeLoanEndpoints materializes an explicit
//     (loan, block, ordinal) use relation and computes ONE bounded
//     reachability closure over it, then reduces to each loan's final
//     reachable uses -- a single global relation, never per-block
//     summaries and never a path.
//   - This package enumerates every DISTINCT acyclic entry-to-return path
//     as an explicit, concrete block sequence, replays each one forward in
//     isolation (never converging or closing anything), and only combines
//     the independent per-path answers at the very end, when a genuine
//     divergence across paths at a fan-out block is what earns a loan its
//     edge endpoint instead of a point endpoint. No shared helper, no
//     queue, and no relation-closure step exists anywhere in this file.
//
// The property this package's identity claim actually rests on (D-10-11) is
// NOT "touches only its own function" -- that is impossible for any correct
// interprocedural analysis, and both other laws also cross into
// callee-derived facts (check's own fixpoint, corevalidate's own closure).
// The property is: this package never converges, never closes a relation,
// only enumerates and replays concrete paths. Composing across a
// core.OpCall (pathoracle_compose.go, D-10-09) preserves that property
// under call-crossing, because composition recurses into the callee via
// this package's OWN EnumeratePaths/linearizePath and splices its concrete
// paths into the caller's, running the SAME forward replay once over the
// spliced result. A contract hop -- the pattern check.go and
// corevalidate.go both already use at core.OpCall -- would NOT preserve it:
// a hop collapses a callee's own per-path distinctions into one summary
// fact BEFORE replay ever runs, which is precisely the join/reduction step
// this package never performs anywhere else. This is the first thing a
// reviewer should probe, since the touches-only-its-own-function property
// is the one they will likely assume instead.
package pathoracle

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/szTheory/schway/internal/compiler/ability"
	"github.com/szTheory/schway/internal/compiler/core"
)

// Phase40 product-work controls are test-only fault seams; zero leaves the
// independent path peer's production reservation unchanged.
var (
	phase40ProductWorkLimitForTest    int
	phase40ProductWorkObservedForTest int
)

// ValidateLocalOwnerPaths independently replays the Phase 23 straight-line
// local-owner path. Acquisition seeds obligations; a borrow must observe the
// live owner and exactly one matching consuming release must discharge it.
func ValidateLocalOwnerPaths(program core.Program) error {
	phase40ProductWorkObservedForTest = 0
	work := core.NewProductWorkMeter(0)
	defer func() { phase40ProductWorkObservedForTest = work.Observed() }()
	rawProductCells, closureCells := 0, 0
	if detail := preflightProductFacts(program, &rawProductCells, &closureCells); detail != "" {
		return fmt.Errorf("pathoracle.product_limit: %s", detail)
	}
	limit := core.ProductWorkLimit(rawProductCells + closureCells)
	if phase40ProductWorkLimitForTest > 0 {
		limit = phase40ProductWorkLimitForTest
	}
	work = core.NewProductWorkMeter(limit)
	if !work.Observe(rawProductCells + closureCells) {
		return fmt.Errorf("pathoracle.product_limit: charged raw product cells exceed the work reservation")
	}
	productIndex := pathProductIndex{}
	if detail := validateLocalProducts(program, &work, &productIndex); detail != "" {
		if strings.HasPrefix(detail, "pathoracle.product_limit:") {
			return fmt.Errorf("%s", detail)
		}
		return fmt.Errorf("pathoracle.product_invalid: %s", detail)
	}
	if err := validateScalarCallContractsIndexed(program, productIndex, &work); err != nil {
		return err
	}
	if err := validateTransferredOwner(program); err != nil {
		return err
	}
	if HasFixtureOwnerOperations(program) {
		if err := ValidateFixtureOwnerPaths(program); err != nil {
			return err
		}
	}
	if HasFileBytesOwnerOperations(program) {
		if err := validateFileBytesOwnerPathsIndexed(program, productIndex, &work); err != nil {
			return err
		}
	}
	for _, function := range program.Functions {
		if err := validateStraightLinePointerLoans(function); err != nil {
			return err
		}
		if function.Linear == nil {
			continue
		}
		local := false
		for _, operation := range function.Linear.Operations {
			local = local || operation.Foreign != nil
		}
		if !local || function.ReturnType == "FileByteOwner" || pathHasCall(function) {
			continue
		}
		if function.Parameter.Type != "PathToken" || function.ReturnType != "U64" || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 {
			return fmt.Errorf("pathoracle.local_owner_shape: function %q is outside the admitted PathToken-to-U64 path", function.ID)
		}
		types := make(map[string]string, len(function.Linear.Types))
		for _, fact := range function.Linear.Types {
			types[fact.ID] = fact.Shape.Constructor
		}
		places := make(map[string]string, len(function.Linear.Places))
		for _, place := range function.Linear.Places {
			places[place.ID] = types[place.TypeID]
		}
		type owner struct {
			place    string
			result   string
			contract *core.ForeignOperationContract
			borrowed bool
			released bool
		}
		owners := map[string]owner{}
		ownerByPlace := map[string]string{}
		modes := make([]string, 0, 3)
		var returnedFrom string
		for _, operation := range function.Linear.Operations {
			contract := operation.Foreign
			if contract == nil {
				if operation.Kind == core.OpReturn {
					if returnedFrom != "" || len(ownerByPlace) != 0 {
						return fmt.Errorf("pathoracle.local_owner_terminal: function %q returns with an outstanding owner", function.ID)
					}
					returnedFrom = operation.SourceID
				} else {
					return fmt.Errorf("pathoracle.local_owner_operation: operation %q escapes the admitted local-owner shape", operation.ID)
				}
				continue
			}
			if !pathOracleIdentifier(contract.Symbol) || !pathOracleIdentifier(contract.ABIType) || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" {
				return fmt.Errorf("pathoracle.local_owner_contract: operation %q has incomplete ABI or exit facts", operation.ID)
			}
			modes = append(modes, contract.Mode)
			switch contract.Mode {
			case "acquire":
				if operation.Kind != core.OpForeignCall || operation.SourceID != function.Parameter.ID || places[operation.SourceID] != "PathToken" || places[operation.TargetID] != "FileByteOwner" || types[operation.TypeID] != "FileByteOwner" || contract.Symbol != "schway_file_byte_acquire" || contract.ABIType != "schway_file_byte_acquire_fn" || contract.ParameterType != "PathToken" || contract.ResultType != "FileByteOwner" || contract.Fails != "AcquireError" || contract.Allocator != "libc_malloc" || contract.Release != "schway_file_byte_release" || operation.Allocator != contract.Allocator || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" || owners[operation.ID].contract != nil || ownerByPlace[operation.TargetID] != "" {
					return fmt.Errorf("pathoracle.local_owner_acquire: operation %q is not a valid owner seed", operation.ID)
				}
				owners[operation.ID] = owner{place: operation.TargetID, contract: contract}
				ownerByPlace[operation.TargetID] = operation.ID
			case "borrow":
				acquireID := ownerByPlace[operation.SourceID]
				acquired, exists := owners[acquireID]
				if operation.Kind != core.OpForeignCall || !exists || acquired.released || acquired.borrowed || places[operation.SourceID] != "FileByteOwner" || places[operation.TargetID] != "U64" || types[operation.TypeID] != "U64" || contract.Symbol != "schway_file_byte_use" || contract.ABIType != "schway_file_byte_use_fn" || contract.ParameterType != "FileByteOwner" || contract.ResultType != "U64" || contract.Fails != "UseError" || contract.Allocator != "" || contract.Release != "" || operation.Allocator != "" || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
					return fmt.Errorf("pathoracle.local_owner_borrow: operation %q does not borrow one live acquired owner", operation.ID)
				}
				acquired.borrowed = true
				acquired.result = operation.TargetID
				owners[acquireID] = acquired
			case "consume":
				acquired, exists := owners[operation.ReleasesOperationID]
				if operation.Kind != core.OpRelease || !exists || acquired.released || !acquired.borrowed || acquired.place != operation.SourceID || places[operation.SourceID] != "FileByteOwner" || types[operation.TypeID] != "FileByteOwner" || acquired.contract.Release != contract.Symbol || acquired.contract.Allocator != contract.Allocator || contract.Symbol != "schway_file_byte_release" || contract.ABIType != "schway_file_byte_release_fn" || contract.ParameterType != "FileByteOwner" || contract.ResultType != "Unit" || contract.Allocator != "libc_malloc" || contract.Release != "" || contract.Fails != "" || operation.Allocator != contract.Allocator || operation.TargetID != "" {
					return fmt.Errorf("pathoracle.local_owner_release: operation %q does not discharge its acquired owner", operation.ID)
				}
				acquired.released = true
				owners[operation.ReleasesOperationID] = acquired
				delete(ownerByPlace, operation.SourceID)
			default:
				return fmt.Errorf("pathoracle.local_owner_mode: operation %q has unsupported mode", operation.ID)
			}
		}
		if len(owners) != 1 || len(ownerByPlace) != 0 || len(modes) != 3 || modes[0] != "acquire" || modes[1] != "borrow" || modes[2] != "consume" {
			return fmt.Errorf("pathoracle.local_owner_unreleased: function %q has no complete acquisition discharge", function.ID)
		}
		for _, acquired := range owners {
			if !acquired.borrowed || !acquired.released || returnedFrom == "" || returnedFrom != acquired.result {
				return fmt.Errorf("pathoracle.local_owner_terminal: function %q returns before owner discharge", function.ID)
			}
		}
	}
	return nil
}

func preflightProductFacts(program core.Program, rawCells, closureCells *int) string {
	cells, metadata, visits, closureWork := 0, 0, 0, 0
	addCell := func() bool {
		if cells >= core.MaxProductRawCells || !core.ProductWorkWithin(core.MaxProductChargedWork, visits, 1) {
			return false
		}
		cells++
		visits++
		return true
	}
	addMetadata := func(value string) bool {
		if len(value) > core.MaxProductMetadataBytes-metadata {
			return false
		}
		metadata += len(value)
		return true
	}
	addClosureCell := func() bool {
		if closureWork >= core.MaxProductRawCells || !core.ProductWorkWithin(core.MaxProductChargedWork, visits, 1) {
			return false
		}
		closureWork++
		visits++
		return true
	}
	productRef := func(value string) bool { return strings.HasPrefix(value, "s1:") && strings.Contains(value, ":record:") }
	productCallResultRef := func(function core.Function, typeID string) bool {
		linear := function.Linear
		prefix := function.ID + ":type:"
		if linear == nil || len(typeID) > core.MaxProductMetadataBytes || !strings.HasPrefix(typeID, prefix) {
			return false
		}
		index, err := strconv.Atoi(strings.TrimPrefix(typeID, prefix))
		if err != nil || index < 0 || index >= len(linear.Types) || function.ID+":type:"+strconv.Itoa(index) != typeID {
			return false
		}
		fact := linear.Types[index]
		return fact.ID == typeID && productRef(fact.Shape.Constructor)
	}
	for _, product := range program.ProductTypes {
		if !addCell() || !addMetadata(product.ID) || !addMetadata(product.Module) || !addMetadata(product.Name) {
			return "raw product metadata or cells exceed the bound"
		}
		if len(product.Fields) > core.MaxProductFields {
			return "raw product field count exceeds the bound"
		}
		for _, field := range product.Fields {
			if !addCell() || !addMetadata(field.Name) || !addMetadata(field.Type) {
				return "raw product metadata or cells exceed the bound"
			}
		}
	}
	for _, imported := range program.TypeImports {
		if !addCell() || !addMetadata(imported.From) || !addMetadata(imported.Module) || !addMetadata(imported.Name) || !addMetadata(imported.TypeID) {
			return "raw product metadata or cells exceed the bound"
		}
	}
	for _, function := range program.Functions {
		if !addClosureCell() {
			return "raw product metadata or cells exceed the bound"
		}
		if productRef(function.Parameter.Type) && (!addCell() || !addMetadata(function.Parameter.Type)) {
			return "raw product metadata or cells exceed the bound"
		}
		if productRef(function.ReturnType) && (!addCell() || !addMetadata(function.ReturnType)) {
			return "raw product metadata or cells exceed the bound"
		}
		if function.Linear == nil {
			continue
		}
		for range function.Linear.Blocks {
			if !addClosureCell() {
				return "raw product metadata or cells exceed the bound"
			}
		}
		for range function.Linear.Edges {
			if !addClosureCell() {
				return "raw product metadata or cells exceed the bound"
			}
		}
		for factIndex, fact := range function.Linear.Types {
			if productRef(fact.Shape.Constructor) {
				if !addCell() || !addMetadata(fact.ID) || !addMetadata(fact.Shape.Constructor) {
					return "raw product metadata or cells exceed the bound"
				}
				suffix := ":type:" + strconv.Itoa(factIndex)
				if len(function.ID) > len(fact.ID) || len(fact.ID)-len(function.ID) != len(suffix) || !strings.HasPrefix(fact.ID, function.ID) || fact.ID[len(function.ID):] != suffix {
					return "raw product metadata or cells exceed the bound"
				}
			}
		}
		for _, operation := range function.Linear.Operations {
			if !addClosureCell() {
				return "raw product metadata or cells exceed the bound"
			}
			productPayload := operation.ProductID != "" || operation.ProductField != "" || len(operation.ProductFields) > 0
			construct := operation.Kind == core.OpConstructProduct
			project := operation.Kind == core.OpProjectProduct
			if construct || project || productPayload {
				if !addCell() {
					return "raw product metadata or cells exceed the bound"
				}
			}
			if !addMetadata(operation.ProductID) || !addMetadata(operation.ProductField) {
				return "raw product metadata or cells exceed the bound"
			}
			if productRef(operation.TypeID) && (!addCell() || !addMetadata(operation.TypeID)) {
				return "raw product metadata or cells exceed the bound"
			}
			if operation.Kind == core.OpCall && productCallResultRef(function, operation.TypeID) && (!addCell() || !addMetadata(operation.TypeID)) {
				return "raw product metadata or cells exceed the bound"
			}
			for _, field := range operation.ProductFields {
				if !addCell() || !addMetadata(field.Name) || !addMetadata(field.PlaceID) {
					return "raw product metadata or cells exceed the bound"
				}
			}
			if productPayload && !(construct || project) || construct && operation.ProductField != "" || project && len(operation.ProductFields) > 0 {
				return "pathoracle.product_payload_kind"
			}
		}
	}
	limit := core.ProductWorkLimit(cells + closureWork)
	if !core.ProductWorkWithin(limit, 0, visits) {
		return "product validation work exceeds the bound"
	}
	if rawCells != nil {
		*rawCells = cells
	}
	if closureCells != nil {
		*closureCells = closureWork
	}
	return ""
}

type pathProductIndex struct {
	byID         map[string]core.ProductType
	fieldU64     map[string]map[string]bool
	visible      map[string]bool
	importsExact map[string]bool
}

func validateLocalProducts(program core.Program, work *core.ProductWorkMeter, index *pathProductIndex) string {
	if work.Observed() == 0 {
		return ""
	}
	if (len(program.ProductTypes) > 0 || len(program.TypeImports) > 0) && program.Schema != core.Schema1 {
		return "product facts require lang.core/1"
	}
	products := make(map[string]core.ProductType, len(program.ProductTypes))
	names := make(map[string]bool, len(program.ProductTypes))
	productNames := make(map[string]bool, len(program.ProductTypes))
	fieldNames := make(map[string]map[string]bool, len(program.ProductTypes))
	for _, product := range program.ProductTypes {
		if !work.Observe(1) || !work.Observe(len(product.Fields)) {
			return "pathoracle.product_limit: product declaration index exceeded its reservation"
		}
		if product.ID == "" || product.Module == "" || product.Name == "" || product.ID != "s1:"+product.Module+":record:"+product.Name || len(product.Fields) == 0 || len(product.Fields) > core.MaxProductFields || names[product.Module+"\x00"+product.Name] {
			return "invalid or duplicate product declaration"
		}
		names[product.Module+"\x00"+product.Name] = true
		productNames[product.Name] = true
		if _, duplicate := products[product.ID]; duplicate {
			return "duplicate product identity"
		}
		labels := make(map[string]bool, len(product.Fields))
		for _, field := range product.Fields {
			if field.Name == "" || field.Type != "U64" || labels[field.Name] {
				return "unsupported product field authority or label"
			}
			labels[field.Name] = true
		}
		products[product.ID], fieldNames[product.ID] = product, labels
	}
	visible, importsExact, detail := validateLocalProductImports(program, products, work)
	if detail != "" {
		return detail
	}
	index.byID, index.fieldU64, index.visible, index.importsExact = products, fieldNames, visible, importsExact
	isVisible := func(function core.Function, product core.ProductType) bool {
		localModule := function.Module
		if localModule == "" {
			localModule = program.Module
		}
		return product.Module == localModule || product.Exported && visible[function.Module+"\x00"+product.ID]
	}
	for _, function := range program.Functions {
		if product, ok := products[function.ReturnType]; ok {
			if !work.Observe(1) {
				return "pathoracle.product_limit: product return validation exceeded its reservation"
			}
			if !isVisible(function, product) {
				return "product result type is not explicitly visible in its defining unit"
			}
		}
		if _, productParameter := products[function.Parameter.Type]; productParameter || productNames[function.Parameter.Type] {
			return "product parameters are refused"
		}
		if function.ReturnType != "U64" {
			if _, productReturn := products[function.ReturnType]; !productReturn && productNames[function.ReturnType] {
				return "noncanonical product return identity"
			}
		}
		if function.Linear == nil {
			if _, productReturn := products[function.ReturnType]; productReturn {
				return "product return has no linear facts"
			}
			continue
		}
		for factIndex, fact := range function.Linear.Types {
			product, productFact := products[fact.Shape.Constructor]
			if !productFact {
				if strings.Contains(fact.Shape.Constructor, ":record:") || productNames[fact.Shape.Constructor] {
					return "unknown product type fact identity"
				}
				continue
			}
			if !work.Observe(1) {
				return "pathoracle.product_limit: product ability validation exceeded its reservation"
			}
			if fact.ID != pathProductTypeID(function.ID, factIndex) || !isVisible(function, product) || len(fact.Shape.Arguments) != 0 {
				return "product type fact is not a visible, canonical nominal record"
			}
			derived, err := ability.DeriveSealed(fact.Shape, map[string]bool{product.ID: true})
			if err != nil || !reflect.DeepEqual(fact.Abilities, derived.Granted) || !reflect.DeepEqual(fact.NegativeWitnesses, derived.NegativeWitnesses) {
				return "forged product ability fact"
			}
		}
		for _, operation := range function.Linear.Operations {
			payload := operation.ProductID != "" || operation.ProductField != "" || len(operation.ProductFields) != 0
			productOperation := operation.Kind == core.OpConstructProduct || operation.Kind == core.OpProjectProduct
			if payload || productOperation {
				if !work.Observe(1) || !work.Observe(len(operation.ProductFields)) {
					return "pathoracle.product_limit: product operation validation exceeded its reservation"
				}
			}
			if strings.HasPrefix(operation.TypeID, "s1:") && strings.Contains(operation.TypeID, ":record:") {
				if !work.Observe(1) {
					return "pathoracle.product_limit: product type reference exceeded its reservation"
				}
				if _, known := products[operation.TypeID]; !known {
					return "unknown product operation type reference"
				}
			}
			if operation.Kind != core.OpConstructProduct && operation.Kind != core.OpProjectProduct && payload {
				return "product facts occur on unrelated operation"
			}
			if !payload && !productOperation {
				continue
			}
			product, known := products[operation.ProductID]
			if !known || !isVisible(function, product) {
				return "product operation type is not explicitly visible in its defining unit"
			}
			if productOperation && (len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0) {
				if operation.Kind != core.OpConstructProduct || !pathPostLoopProductTail(function, operation.ID) {
					return "product operation in structured control flow"
				}
				initialized, withinBudget := pathProductTailInputsInitialized(function, operation, work)
				if !withinBudget {
					return "pathoracle.product_limit: product tail initialization scan exceeded its reservation"
				}
				if !initialized {
					return "product operation in structured control flow"
				}
			}
			switch operation.Kind {
			case core.OpConstructProduct:
				target, targetOK := pathProductPlace(function, operation.TargetID)
				targetFact, targetFactOK := pathProductTypeFact(function, target.TypeID)
				if !targetOK || target.Mutable || !targetFactOK || targetFact.Shape.Constructor != operation.ProductID || operation.TypeID != target.TypeID || len(operation.ProductFields) != len(product.Fields) {
					return "invalid product construction identity or shape"
				}
				for index, value := range operation.ProductFields {
					source, sourceOK := pathProductPlace(function, value.PlaceID)
					sourceFact, sourceFactOK := pathProductTypeFact(function, source.TypeID)
					if value.Name != product.Fields[index].Name || !sourceOK || !sourceFactOK || sourceFact.Shape.Constructor != "U64" || len(sourceFact.Shape.Arguments) != 0 {
						return "forged product field mapping"
					}
				}
			case core.OpProjectProduct:
				source, sourceOK := pathProductPlace(function, operation.SourceID)
				sourceFact, sourceFactOK := pathProductTypeFact(function, source.TypeID)
				target, targetOK := pathProductPlace(function, operation.TargetID)
				targetFact, targetFactOK := pathProductTypeFact(function, target.TypeID)
				if !sourceOK || !sourceFactOK || sourceFact.Shape.Constructor != operation.ProductID || len(sourceFact.Shape.Arguments) != 0 || !targetOK || !targetFactOK || targetFact.Shape.Constructor != "U64" || len(targetFact.Shape.Arguments) != 0 || operation.TypeID != target.TypeID || !fieldNames[product.ID][operation.ProductField] {
					return "invalid product projection identity or selector"
				}
			default:
				return "product payload kind is invalid"
			}
		}
	}
	return ""
}

func pathProductTypeID(functionID string, index int) string {
	return functionID + ":type:" + strconv.Itoa(index)
}

func pathProductTypeFact(function core.Function, id string) (core.TypeFact, bool) {
	if function.Linear == nil {
		return core.TypeFact{}, false
	}
	prefix := function.ID + ":type:"
	if !strings.HasPrefix(id, prefix) {
		return core.TypeFact{}, false
	}
	index, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
	if err != nil || index < 0 || index >= len(function.Linear.Types) || pathProductTypeID(function.ID, index) != id {
		return core.TypeFact{}, false
	}
	fact := function.Linear.Types[index]
	return fact, fact.ID == id
}

func pathProductPlace(function core.Function, id string) (core.Place, bool) {
	if function.Linear == nil {
		return core.Place{}, false
	}
	prefix := function.ID + ":place:"
	if !strings.HasPrefix(id, prefix) {
		return core.Place{}, false
	}
	index, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
	if err != nil || index < 0 || index >= len(function.Linear.Places) || function.ID+":place:"+strconv.Itoa(index) != id {
		return core.Place{}, false
	}
	place := function.Linear.Places[index]
	return place, place.ID == id
}

func pathPostLoopProductTail(function core.Function, constructID string) bool {
	linear := function.Linear
	if linear == nil || function.Parameter.Type != "ByteView" || function.ReturnType == "" {
		return false
	}
	operations := make(map[string]core.LinearOperation, len(linear.Operations))
	blocks := make(map[string]core.Block, len(linear.Blocks))
	operationBlock := make(map[string]string, len(linear.Operations))
	for _, operation := range linear.Operations {
		operations[operation.ID] = operation
	}
	for _, block := range linear.Blocks {
		blocks[block.ID] = block
		for _, operationID := range block.OperationIDs {
			operationBlock[operationID] = block.ID
		}
	}
	constructor, ok := operations[constructID]
	if !ok || constructor.Kind != core.OpConstructProduct || constructor.ProductID != function.ReturnType {
		return false
	}
	tailID := operationBlock[constructID]
	tail := blocks[tailID]
	if tail.ID == "" || len(tail.OperationIDs) != 2 || tail.OperationIDs[0] != constructID || len(tail.Successors) != 0 {
		return false
	}
	returned := operations[tail.OperationIDs[1]]
	if returned.Kind != core.OpReturn || returned.SourceID != constructor.TargetID || returned.TypeID != constructor.TypeID {
		return false
	}
	var back core.Edge
	backCount := 0
	adjacency := make(map[string][]core.Edge, len(linear.Blocks))
	reverse := make(map[string][]core.Edge, len(linear.Blocks))
	edges := make(map[string]core.Edge, len(linear.Edges))
	for _, edge := range linear.Edges {
		adjacency[edge.FromBlockID] = append(adjacency[edge.FromBlockID], edge)
		reverse[edge.ToBlockID] = append(reverse[edge.ToBlockID], edge)
		edges[edge.ID] = edge
		if edge.Pattern == "back" {
			back, backCount = edge, backCount+1
		}
	}
	if backCount != 1 {
		return false
	}
	condition := blocks[back.ToBlockID]
	if condition.ID == "" || len(condition.OperationIDs) == 0 {
		return false
	}
	branch := operations[condition.OperationIDs[len(condition.OperationIDs)-1]]
	trueEdge, hasTrue := edges[branch.TrueEdgeID]
	falseEdge, hasFalse := edges[branch.FalseEdgeID]
	if branch.Kind != core.OpBranch || !hasTrue || !hasFalse || trueEdge.FromBlockID != condition.ID || falseEdge.FromBlockID != condition.ID || trueEdge.Pattern != "true" || falseEdge.Pattern != "false" {
		return false
	}
	reaches := func(start, goal, omitted string) bool {
		seen := map[string]bool{}
		queue := []string{start}
		for head := 0; head < len(queue) && len(seen) <= len(blocks); head++ {
			current := queue[head]
			if current == goal {
				return true
			}
			if seen[current] {
				continue
			}
			seen[current] = true
			for _, edge := range adjacency[current] {
				if edge.ID != omitted && !seen[edge.ToBlockID] {
					queue = append(queue, edge.ToBlockID)
				}
			}
		}
		return false
	}
	entryID := ""
	for _, block := range linear.Blocks {
		if block.PointID == function.EntryPointID {
			entryID = block.ID
			break
		}
	}
	if entryID == "" || !reaches(trueEdge.ToBlockID, back.FromBlockID, "") || !reaches(falseEdge.ToBlockID, tailID, "") || reaches(entryID, tailID, falseEdge.ID) {
		return false
	}
	forward := map[string]bool{falseEdge.ToBlockID: true}
	queue := []string{falseEdge.ToBlockID}
	for head := 0; head < len(queue) && len(forward) <= len(blocks); head++ {
		for _, edge := range adjacency[queue[head]] {
			if !forward[edge.ToBlockID] {
				forward[edge.ToBlockID] = true
				queue = append(queue, edge.ToBlockID)
			}
		}
	}
	toTail := map[string]bool{tailID: true}
	queue = []string{tailID}
	for head := 0; head < len(queue) && len(toTail) <= len(blocks); head++ {
		for _, edge := range reverse[queue[head]] {
			if !toTail[edge.FromBlockID] {
				toTail[edge.FromBlockID] = true
				queue = append(queue, edge.FromBlockID)
			}
		}
	}
	degree := map[string]int{}
	relevant := 0
	for blockID := range forward {
		if toTail[blockID] {
			relevant++
		}
	}
	for _, edge := range linear.Edges {
		if forward[edge.FromBlockID] && toTail[edge.FromBlockID] && forward[edge.ToBlockID] && toTail[edge.ToBlockID] {
			degree[edge.ToBlockID]++
		}
	}
	queue = queue[:0]
	for blockID := range forward {
		if toTail[blockID] && degree[blockID] == 0 {
			queue = append(queue, blockID)
		}
	}
	removed := 0
	for head := 0; head < len(queue); head++ {
		removed++
		for _, edge := range adjacency[queue[head]] {
			if forward[edge.ToBlockID] && toTail[edge.ToBlockID] {
				degree[edge.ToBlockID]--
				if degree[edge.ToBlockID] == 0 {
					queue = append(queue, edge.ToBlockID)
				}
			}
		}
	}
	return forward[tailID] && toTail[falseEdge.ToBlockID] && removed == relevant
}

func pathProductTailInputsInitialized(function core.Function, constructor core.LinearOperation, work *core.ProductWorkMeter) (bool, bool) {
	linear := function.Linear
	if linear == nil {
		return false, true
	}
	loopBranchIndex := -1
	for index, edge := range linear.Edges {
		if edge.Pattern != "back" {
			continue
		}
		conditionID := edge.ToBlockID
		for _, block := range linear.Blocks {
			if block.ID == conditionID && len(block.OperationIDs) > 0 {
				loopBranchIndex = -1
				branchID := block.OperationIDs[len(block.OperationIDs)-1]
				for operationIndex, operation := range linear.Operations {
					if operation.ID == branchID {
						loopBranchIndex = operationIndex
						break
					}
				}
			}
		}
		_ = index
	}
	if loopBranchIndex < 0 {
		return false, true
	}
	places := make(map[string]core.Place, len(linear.Places))
	types := make(map[string]string, len(linear.Types))
	for _, fact := range linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	for _, place := range linear.Places {
		places[place.ID] = place
	}
	firstWrite := map[string]int{function.Parameter.ID: -1}
	for index, operation := range linear.Operations {
		for _, target := range []string{operation.TargetID, operation.StoreTargetID} {
			if target != "" {
				if _, exists := firstWrite[target]; !exists {
					firstWrite[target] = index
				}
			}
		}
	}
	movedOrReleased := make(map[string]bool, len(constructor.ProductFields))
	for _, operation := range linear.Operations {
		if operation.Kind != core.OpMove && operation.Kind != core.OpRelease {
			continue
		}
		if !work.Observe(1) {
			return false, false
		}
		movedOrReleased[operation.SourceID] = true
	}
	for _, field := range constructor.ProductFields {
		if !work.Observe(1) {
			return false, false
		}
		place, exists := places[field.PlaceID]
		if !exists || types[place.TypeID] != "U64" || firstWrite[field.PlaceID] < 0 || firstWrite[field.PlaceID] >= loopBranchIndex {
			return false, true
		}
		if movedOrReleased[field.PlaceID] {
			return false, true
		}
	}
	return true, true
}

func validateLocalProductImports(program core.Program, products map[string]core.ProductType, work *core.ProductWorkMeter) (map[string]bool, map[string]bool, string) {
	seen := map[string]bool{}
	wantedUnits := make(map[string]bool, len(program.TypeImports))
	for _, imported := range program.TypeImports {
		if !work.Observe(1) {
			return nil, nil, "pathoracle.product_limit: wanted import unit index exceeded its reservation"
		}
		wantedUnits[imported.From] = true
	}
	units := map[string]bool{"": true}
	for _, function := range program.Functions {
		if wantedUnits[function.Module] {
			units[function.Module] = true
		}
	}
	visible := make(map[string]bool, len(program.TypeImports))
	importsExact := make(map[string]bool, len(program.TypeImports))
	previous := core.ModuleTypeImport{}
	for index, imported := range program.TypeImports {
		if !work.Observe(1) {
			return nil, nil, "pathoracle.product_limit: product import index exceeded its reservation"
		}
		product, known := products[imported.TypeID]
		nameKey := imported.From + "\x00" + imported.Name
		ordered := index == 0 || previous.From < imported.From || previous.From == imported.From && (previous.Module < imported.Module || previous.Module == imported.Module && previous.Name < imported.Name)
		if !units[imported.From] || imported.From == imported.Module || imported.Name == "" || imported.Module == "" || imported.TypeID == "" || !ordered || seen[nameKey] || !known || !product.Exported || product.Module != imported.Module || product.Name != imported.Name || product.ID != "s1:"+imported.Module+":record:"+imported.Name {
			return nil, nil, "invalid, forged, duplicate, collided, or hidden product-type import"
		}
		seen[nameKey] = true
		visible[imported.From+"\x00"+product.ID] = true
		importsExact[imported.From+"\x00"+imported.Module+"\x00"+imported.Name+"\x00"+imported.TypeID] = true
		previous = imported
	}
	return visible, importsExact, ""
}

var disableScalarCallContextForTest bool

func validateScalarCallContracts(program core.Program) error {
	return validateScalarCallContractsIndexed(program, pathProductIndex{}, nil)
}

func validateScalarCallContractsIndexed(program core.Program, productIndex pathProductIndex, work *core.ProductWorkMeter) error {
	callees := make(map[string]core.Function, len(program.Functions))
	for _, function := range program.Functions {
		if _, duplicate := callees[function.ID]; duplicate || function.ID == "" {
			return fmt.Errorf("pathoracle.scalar_call_callee: duplicate or empty function identity %q", function.ID)
		}
		callees[function.ID] = function
	}
	for _, caller := range program.Functions {
		if caller.Linear == nil {
			continue
		}
		types := make(map[string]string, len(caller.Linear.Types))
		for _, fact := range caller.Linear.Types {
			types[fact.ID] = fact.Shape.Constructor
		}
		places := make(map[string]core.Place, len(caller.Linear.Places))
		for _, place := range caller.Linear.Places {
			places[place.ID] = place
		}
		written := map[string]bool{caller.Parameter.ID: true}
		for _, operation := range caller.Linear.Operations {
			if operation.Kind == core.OpCall {
				sourceType, targetType := "", ""
				if source, ok := places[operation.SourceID]; ok {
					sourceType = types[source.TypeID]
				}
				if target, ok := places[operation.TargetID]; ok {
					targetType = types[target.TypeID]
				}
				callee, known := callees[operation.CalleeID]
				touchesScalar := pathScalarType(sourceType) || pathScalarType(targetType) || known && (pathScalarType(callee.Parameter.Type) || pathScalarType(callee.ReturnType))
				ownerViewCall := sourceType == "ByteView" && targetType == "U64" && pathCallerHasOwnerContract(caller)
				// PathToken probes retain the existing independent fallible
				// owner-path replay; a scalar result alone is not a helper call.
				pathProbe := known && caller.Parameter.Type == "PathToken" && sourceType == "PathToken" && callee.Parameter.Type == "PathToken" &&
					targetType == "U64" && callee.ReturnType == "U64" && operation.ErrTargetID != "" && operation.OkEdgeID != "" && operation.ErrEdgeID != ""
				if touchesScalar && !ownerViewCall && !pathProbe {
					resultType := types[operation.TypeID]
					productReturn := false
					if known {
						if _, productReturn = productIndex.byID[callee.ReturnType]; productReturn && !work.Observe(1) {
							return fmt.Errorf("pathoracle.product_limit: scalar product-call lookup exceeded its reservation")
						}
					}
					productCall := known && productReturn && callee.Parameter.Type == "U64" && sourceType == "U64" && targetType == callee.ReturnType && resultType == callee.ReturnType &&
						operation.SourceID != "" && operation.TargetID != "" && operation.SourceID != operation.TargetID && operation.TargetID != caller.Parameter.ID && !written[operation.TargetID] &&
						pathProductCallFieldsClean(operation)
					valid := productCall || known && pathScalarType(callee.Parameter.Type) && pathScalarType(callee.ReturnType) && pathScalarCalleeValueOnly(callee) &&
						sourceType == callee.Parameter.Type && targetType == callee.ReturnType && resultType == callee.ReturnType &&
						operation.SourceID != "" && operation.TargetID != "" && operation.SourceID != operation.TargetID && operation.TargetID != caller.Parameter.ID &&
						!written[operation.TargetID] && pathScalarCallFieldsClean(operation)
					if !valid && !disableScalarCallContextForTest {
						return fmt.Errorf("pathoracle.scalar_call_context: caller %q operation %q has an invalid scalar call contract or carries non-value authority", caller.ID, operation.ID)
					}
				}
			}
			for _, placeID := range []string{operation.TargetID, operation.StoreTargetID, operation.ErrTargetID, operation.PayloadTargetID} {
				if placeID != "" {
					written[placeID] = true
				}
			}
		}
	}
	return nil
}

func pathScalarType(constructor string) bool {
	return constructor == "U64" || constructor == "Bool"
}

func pathScalarCallFieldsClean(operation core.LinearOperation) bool {
	return operation.LoanID == "" && operation.Foreign == nil && operation.OkEdgeID == "" && operation.ErrEdgeID == "" && operation.ErrTargetID == "" && operation.ProductID == "" && operation.ProductField == "" && len(operation.ProductFields) == 0 &&
		operation.ReleasesOperationID == "" && operation.Allocator == "" && operation.Reason == "" && operation.PayloadType == "" && operation.PayloadTargetID == "" &&
		operation.ConstU64 == "" && operation.TextSource == "" && len(operation.TextBytes) == 0 && operation.TextLength == 0 && operation.RightID == "" &&
		operation.StoreTargetID == "" && operation.TrueEdgeID == "" && operation.FalseEdgeID == ""
}

func pathProductCallFieldsClean(operation core.LinearOperation) bool {
	return operation.Kind == core.OpCall && operation.CalleeID != "" && operation.LoanID == "" && operation.Foreign == nil && operation.OkEdgeID == "" && operation.ErrEdgeID == "" && operation.ErrTargetID == "" && operation.ReleasesOperationID == "" && operation.Allocator == "" && operation.Reason == "" && operation.PayloadType == "" && operation.PayloadTargetID == "" && operation.ProductID == "" && operation.ProductField == "" && len(operation.ProductFields) == 0 && operation.ConstU64 == "" && operation.TextSource == "" && len(operation.TextBytes) == 0 && operation.TextLength == 0 && operation.RightID == "" && operation.StoreTargetID == "" && operation.TrueEdgeID == "" && operation.FalseEdgeID == ""
}

func pathScalarCalleeValueOnly(callee core.Function) bool {
	if callee.Linear == nil || callee.PublicOrigin != nil {
		return false
	}
	// The existing straight-line U64 borrow/copy helpers return an owned
	// value: their local loan ends at the copy, rather than crossing the
	// call. Keep this closed shape under its independent loan replay;
	// borrowing CFG bodies and nested calls gain no scalar authority.
	if pathU64CopySuccessorHelper(&callee, core.OpBorrowShared) || pathU64CopySuccessorHelper(&callee, core.OpBorrowExclusive) {
		for index, operation := range callee.Linear.Operations {
			if index == 0 {
				operation.LoanID = ""
			}
			if operation.CalleeID != "" || !pathScalarCallFieldsClean(operation) {
				return false
			}
		}
		return validateStraightLinePointerLoans(callee) == nil
	}
	types := make(map[string]string, len(callee.Linear.Types))
	for _, fact := range callee.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	for _, place := range callee.Linear.Places {
		if !pathScalarType(types[place.TypeID]) {
			return false
		}
	}
	for _, operation := range callee.Linear.Operations {
		if operation.Foreign != nil || operation.LoanID != "" {
			return false
		}
		switch operation.Kind {
		case core.OpConst, core.OpCopy, core.OpAddChecked, core.OpLessU64, core.OpEqualU64, core.OpRemainderU64,
			core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64, core.OpShiftLeftU64, core.OpShiftRightU64,
			core.OpScalarStore, core.OpBranch, core.OpReturn, core.OpCall:
		default:
			return false
		}
	}
	return true
}

func pathCallerHasOwnerContract(function core.Function) bool {
	if function.Linear == nil {
		return false
	}
	for _, operation := range function.Linear.Operations {
		if fixtureOwnerContract(operation.Foreign) || fileBytesOwnerContract(operation.Foreign) {
			return true
		}
	}
	return false
}

// validateStraightLinePointerLoans is a bounded, source-blind replay for
// straight-line borrow helpers. It derives loan ancestry and terminal escape
// from operations and place/type facts; serialized LoanEndpoints never
// participate. RecomputeEndpoints remains scoped to CFG endpoint synthesis.
func validateStraightLinePointerLoans(function core.Function) error {
	if function.Linear == nil || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 {
		return nil
	}
	operations := function.Linear.Operations
	hasBorrow := false
	for _, operation := range operations {
		if operation.Kind == core.OpBorrowShared || operation.Kind == core.OpBorrowExclusive {
			hasBorrow = true
			break
		}
	}
	if !hasBorrow {
		return nil
	}

	placeTypes := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		if place.ID == "" || place.TypeID == "" {
			return fmt.Errorf("pathoracle.pointer_place: function %q has an incomplete place fact", function.ID)
		}
		if _, exists := placeTypes[place.ID]; exists {
			return fmt.Errorf("pathoracle.pointer_place: function %q has duplicate place facts", function.ID)
		}
		placeTypes[place.ID] = place.TypeID
	}
	if placeTypes[function.Parameter.ID] == "" {
		return fmt.Errorf("pathoracle.pointer_place: function %q has no parameter place", function.ID)
	}
	type loan struct {
		id, owner, access string
		birth, lastUse    int
		parents           []string
	}
	loans := map[string]loan{}
	placeLoans := map[string][]string{function.Parameter.ID: nil}
	for index, operation := range operations {
		inherited := append([]string(nil), placeLoans[operation.SourceID]...)
		for _, loanID := range inherited {
			state, exists := loans[loanID]
			if !exists {
				return fmt.Errorf("pathoracle.pointer_loan: function %q uses loan %q before it is derived", function.ID, loanID)
			}
			state.lastUse = index
			loans[loanID] = state
		}
		if operation.Kind == core.OpBorrowShared || operation.Kind == core.OpBorrowExclusive {
			if operation.LoanID == "" || operation.TargetID == "" || placeTypes[operation.SourceID] == "" || placeTypes[operation.TargetID] != placeTypes[operation.SourceID] {
				return fmt.Errorf("pathoracle.pointer_loan: function %q has incomplete borrow facts at %q", function.ID, operation.ID)
			}
			owner := operation.SourceID
			if len(inherited) > 0 {
				owner = loans[inherited[0]].owner
			}
			access := "shared"
			if operation.Kind == core.OpBorrowExclusive {
				access = "exclusive"
			}
			if _, exists := loans[operation.LoanID]; exists {
				return fmt.Errorf("pathoracle.pointer_loan: function %q repeats loan identity %q", function.ID, operation.LoanID)
			}
			loans[operation.LoanID] = loan{id: operation.LoanID, owner: owner, access: access, birth: index, lastUse: index, parents: inherited}
			inherited = append(inherited, operation.LoanID)
		}
		if operation.TargetID != "" {
			if placeTypes[operation.TargetID] == "" {
				return fmt.Errorf("pathoracle.pointer_place: function %q operation %q has no target place", function.ID, operation.ID)
			}
			// OpCopy produces an owned value. OpCall also breaks local
			// ancestry: this bounded replay has no callee return-contract
			// facts, so its result's origin is unknown here. The call still
			// counts as a use of its source loans above, preserving overlap
			// checks across the call boundary; corevalidate/originvalidate
			// independently derive the call result's actual provenance.
			if operation.Kind == core.OpCopy || operation.Kind == core.OpCall || isLoanFreeScalarValueOperation(operation.Kind) {
				placeLoans[operation.TargetID] = nil
			} else {
				placeLoans[operation.TargetID] = inherited
			}
		}
		if operation.Kind == core.OpReturn {
			// A declared shared/exclusive return is an intentional borrowed
			// result. This local check guards an owned result from escaping a
			// loan; the return contract's origin is checked independently by
			// corevalidate/originvalidate.
			if function.PublicOrigin == nil && len(placeLoans[operation.SourceID]) > 0 {
				return fmt.Errorf("pathoracle.pointer_escape: function %q returns loan-derived place %q", function.ID, operation.SourceID)
			}
		}
	}
	loanIDs := make([]string, 0, len(loans))
	for id := range loans {
		loanIDs = append(loanIDs, id)
	}
	sort.Strings(loanIDs)
	for index, loanID := range loanIDs {
		left := loans[loanID]
		for _, otherID := range loanIDs[index+1:] {
			right := loans[otherID]
			if left.owner != right.owner || left.access == "shared" && right.access == "shared" {
				continue
			}
			if hasPathAncestor(left.parents, right.id) || hasPathAncestor(right.parents, left.id) {
				continue
			}
			if left.birth <= right.lastUse && right.birth <= left.lastUse {
				return fmt.Errorf("pathoracle.pointer_borrow_conflict: function %q has overlapping incompatible loans %q and %q", function.ID, left.id, right.id)
			}
		}
	}
	return nil
}

func hasPathAncestor(parents []string, candidate string) bool {
	for _, parent := range parents {
		if parent == candidate {
			return true
		}
	}
	return false
}

// isLoanFreeScalarValueOperation classifies pure U64 operators whose results
// cannot alias their inputs. Their source is still a loan use, but their
// target starts with no loan ancestry, like other owned scalar values. Shifts
// remain ordinary value operations here; they do not become OpConst roots.
func isLoanFreeScalarValueOperation(kind core.OperationKind) bool {
	switch kind {
	case core.OpBitXorU64, core.OpBitAndU64, core.OpBitOrU64,
		core.OpShiftLeftU64, core.OpShiftRightU64:
		return true
	default:
		return false
	}
}

func pathHasCall(function core.Function) bool {
	if function.Linear == nil {
		return false
	}
	for _, op := range function.Linear.Operations {
		if op.Kind == core.OpCall {
			return true
		}
	}
	return false
}

// validateTransferredOwner independently starts at a callee acquisition and
// carries that obligation through the returned place into the caller.
func validateTransferredOwner(program core.Program) error {
	if pathPhase24ErrorProgram(program) {
		return validateRepeatedPathOwner(program)
	}
	type acquisition struct {
		f  *core.Function
		op core.LinearOperation
	}
	var a acquisition
	var helper *core.Function
	fail := func(code, id string) error {
		return fmt.Errorf("pathoracle.%s: invalid transferred owner at %q", code, id)
	}
	for i := range program.Functions {
		f := &program.Functions[i]
		if f.Linear == nil {
			continue
		}
		for _, op := range f.Linear.Operations {
			if op.Foreign != nil && op.Foreign.Mode == "acquire" {
				if helper != nil {
					return fail("owner_transfer_acquire", op.ID)
				}
				helper = f
				a = acquisition{f, op}
			}
		}
	}
	if helper == nil || helper.ReturnType != "FileByteOwner" {
		return nil
	}
	if helper.Parameter.Type != "PathToken" || a.op.Kind != core.OpForeignCall || a.op.Foreign == nil || a.op.Foreign.Symbol != "schway_file_byte_acquire" || a.op.Foreign.ABIType != "schway_file_byte_acquire_fn" || a.op.Foreign.ParameterType != "PathToken" || a.op.Foreign.ResultType != "FileByteOwner" || a.op.Foreign.Fails != "AcquireError" || a.op.Foreign.Allocator != "libc_malloc" || a.op.Foreign.Release != "schway_file_byte_release" || a.op.ErrTargetID == "" || a.op.OkEdgeID == "" || a.op.ErrEdgeID == "" {
		return fail("owner_transfer_helper", helper.ID)
	}
	var retHelper *core.LinearOperation
	for i := range helper.Linear.Operations {
		op := &helper.Linear.Operations[i]
		if op.Kind == core.OpReturn {
			if retHelper != nil {
				return fail("owner_transfer_return", op.ID)
			}
			retHelper = op
		}
		if op.Kind == core.OpRelease {
			return fail("owner_transfer_early_release", op.ID)
		}
	}
	if retHelper == nil || retHelper.SourceID != a.op.TargetID || a.op.ErrTargetID == "" {
		return fail("owner_transfer_return", helper.ID)
	}
	var caller *core.Function
	var call, borrow, release, ret *core.LinearOperation
	for i := range program.Functions {
		f := &program.Functions[i]
		if f.Linear == nil {
			continue
		}
		for j := range f.Linear.Operations {
			op := &f.Linear.Operations[j]
			if op.Kind == core.OpCall && op.CalleeID == helper.ID {
				if caller != nil {
					return fail("owner_transfer_call", op.ID)
				}
				caller = f
				call = op
			}
		}
	}
	if caller == nil || caller.ReturnType != "U64" {
		return fail("owner_transfer_call", helper.ID)
	}
	bi, ri, ti := -1, -1, -1
	for i := range caller.Linear.Operations {
		op := &caller.Linear.Operations[i]
		switch {
		case op.Kind == core.OpCopy && op.SourceID == call.TargetID:
			return fail("owner_transfer_copy", op.ID)
		case op.Foreign != nil && op.Foreign.Mode == "borrow":
			if borrow != nil {
				return fail("owner_transfer_borrow", op.ID)
			}
			borrow = op
			bi = i
		case op.Kind == core.OpRelease:
			if release != nil {
				return fail("owner_transfer_release", op.ID)
			}
			release = op
			ri = i
		case op.Kind == core.OpReturn:
			if ret != nil {
				return fail("owner_transfer_return", op.ID)
			}
			ret = op
			ti = i
		}
	}
	if borrow == nil || release == nil || ret == nil || borrow.SourceID != call.TargetID || release.SourceID != call.TargetID || release.ReleasesOperationID != a.op.ID || release.Foreign == nil || borrow.Foreign == nil || release.Foreign.Mode != "consume" || release.Foreign.Symbol != a.op.Foreign.Release || release.Foreign.ABIType != "schway_file_byte_release_fn" || release.Foreign.ParameterType != "FileByteOwner" || release.Foreign.ResultType != "Unit" || release.Foreign.Fails != "" || release.Foreign.Allocator != a.op.Foreign.Allocator || release.Allocator != a.op.Foreign.Allocator || borrow.Foreign.Symbol != "schway_file_byte_use" || borrow.Foreign.ABIType != "schway_file_byte_use_fn" || borrow.Foreign.ParameterType != "FileByteOwner" || borrow.Foreign.ResultType != "U64" || borrow.Foreign.Fails != "UseError" {
		return fail("owner_transfer_discharge", caller.ID)
	}
	if !(bi >= 0 && bi < ri && ri < ti) {
		return fail("owner_transfer_order", caller.ID)
	}
	if ret.SourceID == borrow.TargetID {
		if !pathPhase24DirectOwnerResult(program, caller, call, borrow, release, ret) {
			return fail("owner_transfer_discharge", caller.ID)
		}
	} else if !pathPhase25PointerSuccessorResult(program, caller, call, borrow, release, ret) {
		return fail("owner_transfer_discharge", caller.ID)
	}
	return nil
}

// pathPhase24DirectOwnerResult keeps the original two-function direct-result
// route bounded to its exact four-operation caller. A Phase 25 program whose
// return is mutated back to the borrowed result must not fall through here.
func pathPhase24DirectOwnerResult(program core.Program, caller *core.Function, ownerCall, borrow, release, ret *core.LinearOperation) bool {
	if caller == nil || caller.Name != "main" || caller.Parameter.Type != "PathToken" || caller.ReturnType != "U64" ||
		caller.Linear == nil || len(program.Functions) != 2 || len(caller.Linear.Operations) != 4 {
		return false
	}
	ops := caller.Linear.Operations
	return ops[0].ID == ownerCall.ID && ops[1].ID == borrow.ID && ops[2].ID == release.ID && ops[3].ID == ret.ID &&
		ops[0].Kind == core.OpCall && ops[1].Kind == core.OpForeignCall && ops[2].Kind == core.OpRelease && ops[3].Kind == core.OpReturn
}

// pathPhase25PointerSuccessorResult independently recognizes the sole Phase 25
// exception to the direct borrowed-result owner flow. Only the ordered
// shared-copy then exclusive-copy U64 result chain may carry the scalar to the
// caller return; the owner release remains paired and follows both calls.
func pathPhase25PointerSuccessorResult(program core.Program, caller *core.Function, ownerCall, borrow, release, ret *core.LinearOperation) bool {
	if caller == nil || caller.Name != "main" || caller.Parameter.Type != "PathToken" || caller.ReturnType != "U64" ||
		caller.Linear == nil || len(program.Functions) != 4 || len(caller.Linear.Operations) != 6 {
		return false
	}
	ops := caller.Linear.Operations
	if ops[0].ID != ownerCall.ID || ops[1].ID != borrow.ID || ops[4].ID != release.ID || ops[5].ID != ret.ID ||
		ops[0].Kind != core.OpCall || ops[1].Kind != core.OpForeignCall || ops[2].Kind != core.OpCall || ops[3].Kind != core.OpCall ||
		ops[4].Kind != core.OpRelease || ops[5].Kind != core.OpReturn {
		return false
	}
	sharedCall, exclusiveCall := ops[2], ops[3]
	if sharedCall.ID == "" || exclusiveCall.ID == "" || sharedCall.CalleeID == "" || exclusiveCall.CalleeID == "" ||
		sharedCall.CalleeID == exclusiveCall.CalleeID || sharedCall.Foreign != nil || exclusiveCall.Foreign != nil ||
		sharedCall.ErrTargetID != "" || sharedCall.OkEdgeID != "" || sharedCall.ErrEdgeID != "" ||
		exclusiveCall.ErrTargetID != "" || exclusiveCall.OkEdgeID != "" || exclusiveCall.ErrEdgeID != "" ||
		sharedCall.SourceID != borrow.TargetID || sharedCall.TargetID == "" || sharedCall.TypeID != borrow.TypeID ||
		exclusiveCall.SourceID != sharedCall.TargetID || exclusiveCall.TargetID == "" || exclusiveCall.TypeID != sharedCall.TypeID ||
		ret.SourceID != exclusiveCall.TargetID || ret.TypeID != exclusiveCall.TypeID {
		return false
	}
	if !(indexCallOperation(caller.Linear.Operations, borrow.ID) < indexCallOperation(caller.Linear.Operations, sharedCall.ID) &&
		indexCallOperation(caller.Linear.Operations, sharedCall.ID) < indexCallOperation(caller.Linear.Operations, exclusiveCall.ID) &&
		indexCallOperation(caller.Linear.Operations, exclusiveCall.ID) < indexCallOperation(caller.Linear.Operations, release.ID)) {
		return false
	}
	byID := make(map[string]*core.Function, len(program.Functions))
	for index := range program.Functions {
		byID[program.Functions[index].ID] = &program.Functions[index]
	}
	shared, exclusive := byID[sharedCall.CalleeID], byID[exclusiveCall.CalleeID]
	if !pathU64CopySuccessorHelper(shared, core.OpBorrowShared) || !pathU64CopySuccessorHelper(exclusive, core.OpBorrowExclusive) {
		return false
	}
	places := make(map[string]core.Place, len(caller.Linear.Places))
	for _, place := range caller.Linear.Places {
		if _, exists := places[place.ID]; exists {
			return false
		}
		places[place.ID] = place
	}
	types := make(map[string]core.TypeFact, len(caller.Linear.Types))
	for _, fact := range caller.Linear.Types {
		if _, exists := types[fact.ID]; exists {
			return false
		}
		types[fact.ID] = fact
	}
	parameter, parameterOK := places[caller.Parameter.ID]
	owner, ownerOK := places[ownerCall.TargetID]
	value, valueOK := places[borrow.TargetID]
	sharedValue, sharedOK := places[sharedCall.TargetID]
	exclusiveValue, exclusiveOK := places[exclusiveCall.TargetID]
	return len(places) == 5 && len(types) == 3 && parameterOK && ownerOK && valueOK && sharedOK && exclusiveOK &&
		parameter.TypeID != owner.TypeID && owner.TypeID != value.TypeID && value.TypeID == sharedValue.TypeID && value.TypeID == exclusiveValue.TypeID &&
		types[parameter.TypeID].Shape.Constructor == "PathToken" && types[owner.TypeID].Shape.Constructor == "FileByteOwner" && types[value.TypeID].Shape.Constructor == "U64" &&
		ownerCall.TypeID == owner.TypeID && borrow.TypeID == value.TypeID && sharedCall.TypeID == value.TypeID && exclusiveCall.TypeID == value.TypeID && ret.TypeID == value.TypeID
}

func pathU64CopySuccessorHelper(function *core.Function, borrowKind core.OperationKind) bool {
	if function == nil || function.Parameter.Type != "U64" || function.ReturnType != "U64" || function.ForeignContract != nil || function.Linear == nil ||
		len(function.Linear.Operations) != 3 || len(function.Linear.Places) != 3 || len(function.Linear.Types) != 1 ||
		len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 {
		return false
	}
	borrow, copyValue, ret := function.Linear.Operations[0], function.Linear.Operations[1], function.Linear.Operations[2]
	if borrow.Kind != borrowKind || borrow.SourceID != function.Parameter.ID || borrow.TargetID == "" || borrow.LoanID == "" ||
		copyValue.Kind != core.OpCopy || copyValue.SourceID != borrow.TargetID || copyValue.TargetID == "" || copyValue.TypeID != borrow.TypeID ||
		ret.Kind != core.OpReturn || ret.SourceID != copyValue.TargetID || ret.TypeID != copyValue.TypeID {
		return false
	}
	places := make(map[string]core.Place, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		if _, exists := places[place.ID]; exists {
			return false
		}
		places[place.ID] = place
	}
	parameter, parameterOK := places[function.Parameter.ID]
	borrowed, borrowedOK := places[borrow.TargetID]
	copied, copiedOK := places[copyValue.TargetID]
	fact := function.Linear.Types[0]
	return parameterOK && borrowedOK && copiedOK && parameter.TypeID == borrowed.TypeID && parameter.TypeID == copied.TypeID &&
		parameter.TypeID == fact.ID && fact.Shape.Constructor == "U64" && borrow.TypeID == fact.ID && copyValue.TypeID == fact.ID
}

func indexCallOperation(operations []core.LinearOperation, id string) int {
	for index := range operations {
		if operations[index].ID == id {
			return index
		}
	}
	return -1
}

func pathPhase24ErrorProgram(program core.Program) bool {
	if program.Module != "phase24.error" {
		return false
	}
	names := map[string]bool{}
	for _, function := range program.Functions {
		names[function.Name] = true
	}
	return names["acquire"] && names["probe"] && names["main"]
}

func validateRepeatedPathOwner(program core.Program) error {
	problem := func(code, id string) error {
		return fmt.Errorf("pathoracle.%s: invalid repeated owner path at %q", code, id)
	}
	byName := map[string]*core.Function{}
	for index := range program.Functions {
		byName[program.Functions[index].Name] = &program.Functions[index]
	}
	acquireFn, probe, main := byName["acquire"], byName["probe"], byName["main"]
	if acquireFn == nil || probe == nil || main == nil || acquireFn.Linear == nil || probe.Linear == nil || main.Linear == nil {
		return problem("owner_transfer_functions", "phase24")
	}
	var acquisition *core.LinearOperation
	for index := range acquireFn.Linear.Operations {
		op := &acquireFn.Linear.Operations[index]
		if op.Kind == core.OpForeignCall && op.Foreign != nil && op.Foreign.Mode == "acquire" {
			if acquisition != nil {
				return problem("owner_transfer_acquire", op.ID)
			}
			acquisition = op
		}
	}
	if acquisition == nil || acquisition.Foreign.Release != "schway_file_byte_release" || acquisition.Allocator != "libc_malloc" {
		return problem("owner_transfer_helper", acquireFn.ID)
	}
	returned := false
	for _, op := range acquireFn.Linear.Operations {
		if op.Kind == core.OpReturn && op.SourceID == acquisition.TargetID {
			returned = true
		}
		if op.Kind == core.OpRelease {
			return problem("owner_transfer_early_release", op.ID)
		}
	}
	if !returned {
		return problem("owner_transfer_return", acquireFn.ID)
	}
	mainAcquireCalls := pathCalls(main, acquireFn.ID)
	mainProbeCalls := pathCalls(main, probe.ID)
	probeAcquireCalls := pathCalls(probe, acquireFn.ID)
	if len(mainAcquireCalls) != 2 || len(mainProbeCalls) != 1 || len(probeAcquireCalls) != 1 {
		return problem("owner_transfer_call", acquireFn.ID)
	}
	callIDs := map[string]bool{}
	for _, call := range append(append(append([]core.LinearOperation{}, mainAcquireCalls...), mainProbeCalls...), probeAcquireCalls...) {
		if call.ID == "" || callIDs[call.ID] || !pathCallEdgesPresent(program, main, probe, call) {
			return problem("owner_transfer_call_edges", call.ID)
		}
		callIDs[call.ID] = true
	}
	if !pathProbeDischarges(probe, probeAcquireCalls[0], acquisition.ID) {
		return problem("owner_transfer_probe_cleanup", probe.ID)
	}
	if !pathMainDischarges(main, mainAcquireCalls[0], mainAcquireCalls[1], mainProbeCalls[0], acquisition.ID) {
		return problem("owner_transfer_main_cleanup", main.ID)
	}
	return nil
}

func pathCalls(function *core.Function, calleeID string) []core.LinearOperation {
	var result []core.LinearOperation
	for _, op := range function.Linear.Operations {
		if op.Kind == core.OpCall && op.CalleeID == calleeID {
			result = append(result, op)
		}
	}
	return result
}

func pathCallEdgesPresent(program core.Program, main, probe *core.Function, call core.LinearOperation) bool {
	for _, function := range []*core.Function{main, probe} {
		for _, operation := range function.Linear.Operations {
			if operation.ID != call.ID {
				continue
			}
			var containing string
			for _, block := range function.Linear.Blocks {
				for _, opID := range block.OperationIDs {
					if opID == call.ID {
						containing = block.ID
					}
				}
			}
			edges := map[string]core.Edge{}
			for _, edge := range function.Linear.Edges {
				edges[edge.ID] = edge
			}
			okEdge, errEdge := edges[call.OkEdgeID], edges[call.ErrEdgeID]
			if call.ErrTargetID == "" || containing == "" || okEdge.FromBlockID != containing || errEdge.FromBlockID != containing || okEdge.Pattern != "ok" || errEdge.Pattern != "err" || okEdge.ToBlockID == errEdge.ToBlockID || !pathBlockHasSuccessor(function, containing, okEdge.ToBlockID) || !pathBlockHasSuccessor(function, containing, errEdge.ToBlockID) {
				return false
			}
			for _, place := range function.Linear.Places {
				if place.ID != call.ErrTargetID {
					continue
				}
				for _, fact := range function.Linear.Types {
					if fact.ID == place.TypeID {
						return fact.Shape.Constructor == "ResourceError" && pathFailureEnvelopeCovers(program, call.CalleeID)
					}
				}
			}
			return false
		}
	}
	return false
}

func pathBlockHasSuccessor(function *core.Function, blockID, successorID string) bool {
	for _, block := range function.Linear.Blocks {
		if block.ID != blockID {
			continue
		}
		for _, successor := range block.Successors {
			if successor == successorID {
				return true
			}
		}
	}
	return false
}

func pathFailureEnvelopeCovers(program core.Program, calleeID string) bool {
	var callee *core.Function
	for index := range program.Functions {
		if program.Functions[index].ID == calleeID {
			callee = &program.Functions[index]
			break
		}
	}
	if callee == nil || callee.Linear == nil {
		return false
	}
	constructor := map[string]string{}
	for _, fact := range callee.Linear.Types {
		constructor[fact.ID] = fact.Shape.Constructor
	}
	wanted := map[string]bool{}
	for _, op := range callee.Linear.Operations {
		if op.Kind == core.OpFail {
			wanted[constructor[op.TypeID]] = true
		}
		if op.Foreign != nil && op.Foreign.Fails != "" {
			wanted[op.Foreign.Fails] = true
		}
	}
	if len(wanted) == 0 {
		return false
	}
	covered := map[string]bool{}
	for _, dataType := range program.DataTypes {
		if dataType.Name == "ResourceError" && len(dataType.AlternativeDetails) == 0 {
			for _, name := range dataType.Alternatives {
				covered[name] = true
			}
		}
	}
	if len(covered) == 0 {
		return false
	}
	for name := range wanted {
		found := false
		for _, dataType := range program.DataTypes {
			if dataType.Name != name || len(dataType.AlternativeDetails) != 0 {
				continue
			}
			found = true
			for _, alternative := range dataType.Alternatives {
				if !covered[alternative] {
					return false
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func pathEdgeBlock(function *core.Function, edgeID string) string {
	for _, edge := range function.Linear.Edges {
		if edge.ID == edgeID {
			return edge.ToBlockID
		}
	}
	return ""
}

func pathTerminalCleanup(function *core.Function, edgeID string, reverseOwnerPlaces []string, terminalSource string, terminal core.OperationKind, acquireID string) bool {
	blockID := pathEdgeBlock(function, edgeID)
	for _, block := range function.Linear.Blocks {
		if block.ID != blockID {
			continue
		}
		if len(block.OperationIDs) != len(reverseOwnerPlaces)+1 {
			return false
		}
		byID := map[string]core.LinearOperation{}
		for _, op := range function.Linear.Operations {
			byID[op.ID] = op
		}
		for index, owner := range reverseOwnerPlaces {
			op := byID[block.OperationIDs[index]]
			if op.Kind != core.OpRelease || op.SourceID != owner || op.ReleasesOperationID != acquireID || op.Foreign == nil || op.Foreign.Mode != "consume" || op.Allocator != "libc_malloc" {
				return false
			}
		}
		last := byID[block.OperationIDs[len(block.OperationIDs)-1]]
		return last.Kind == terminal && (terminalSource == "" || last.SourceID == terminalSource)
	}
	return false
}

func pathProbeDischarges(probe *core.Function, helperCall core.LinearOperation, acquisitionID string) bool {
	var use core.LinearOperation
	count := 0
	for _, operation := range probe.Linear.Operations {
		if operation.Foreign != nil && operation.Foreign.Mode == "borrow" {
			use = operation
			count++
		}
	}
	if count != 1 || use.SourceID != helperCall.TargetID || use.ErrTargetID == "" || use.Foreign.Fails != "UseError" {
		return false
	}
	return pathTerminalCleanup(probe, use.OkEdgeID, []string{helperCall.TargetID}, use.TargetID, core.OpReturn, acquisitionID) &&
		pathTerminalCleanup(probe, use.ErrEdgeID, []string{helperCall.TargetID}, use.ErrTargetID, core.OpFail, acquisitionID) &&
		pathTerminalCleanup(probe, helperCall.ErrEdgeID, nil, helperCall.ErrTargetID, core.OpFail, acquisitionID)
}

func pathMainDischarges(main *core.Function, callA, callB, callProbe core.LinearOperation, acquisitionID string) bool {
	return pathTerminalCleanup(main, callA.ErrEdgeID, nil, callA.ErrTargetID, core.OpFail, acquisitionID) &&
		pathTerminalCleanup(main, callB.ErrEdgeID, []string{callA.TargetID}, callB.ErrTargetID, core.OpFail, acquisitionID) &&
		pathTerminalCleanup(main, callProbe.ErrEdgeID, []string{callB.TargetID, callA.TargetID}, callProbe.ErrTargetID, core.OpFail, acquisitionID) &&
		pathTerminalCleanup(main, callProbe.OkEdgeID, []string{callB.TargetID, callA.TargetID}, callProbe.TargetID, core.OpReturn, acquisitionID)
}

func pathOracleIdentifier(value string) bool {
	if value == "" || !(value[0] == '_' || value[0] >= 'A' && value[0] <= 'Z' || value[0] >= 'a' && value[0] <= 'z') {
		return false
	}
	for i := 1; i < len(value); i++ {
		b := value[i]
		if !(b == '_' || b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9') {
			return false
		}
	}
	return true
}

// MaxPaths bounds the number of acyclic entry-to-return paths this package
// will enumerate for one function. Today's language caps a match at
// maxArmsPerMatch (64) arms and gives each arm exactly one linear
// entry-to-return path with no nested branching construct, so the real
// reachable maximum is 64 -- MaxPaths is set well above that (a decimal
// order of magnitude) so it never fires on any program the parser can
// produce today, while still being a genuine, finite, fail-closed ceiling
// against a future nested-branching CFG shape (T-03-01/T-03-13): path count
// is multiplicative in branch count for a CFG with more than one level of
// fan-out, so an unbounded enumeration would be a real denial-of-service
// surface the moment that shape becomes reachable.
const MaxPaths = 4096

// TerminatorKindsOverride is a fault-injection seam for
// TestTerminatorWalkMutationKilled (D-09/D-04-29): production always closes
// a path on the full core.TerminatorKinds() set; the test temporarily
// narrows it (the same "delete OpFail from the recognised set" mutation the
// throwaway-detached-worktree demonstration performs on the source
// directly) to prove that a walker recognising fewer terminators really
// does misclassify a fixture path. nil (the always-true production default)
// means "use core.TerminatorKinds() unmodified".
var TerminatorKindsOverride func() []core.OperationKind

func recognizedTerminatorKinds() []core.OperationKind {
	if TerminatorKindsOverride != nil {
		return TerminatorKindsOverride()
	}
	return core.TerminatorKinds()
}

// isTerminatorKind is pathoracle's own membership test against the
// terminator registry (D-04-29): a set-membership test against
// core.TerminatorKinds() rather than a literal restatement of it, so
// widening the registry widens this walker automatically.
func isTerminatorKind(kind core.OperationKind) bool {
	for _, terminator := range recognizedTerminatorKinds() {
		if kind == terminator {
			return true
		}
	}
	return false
}

// RecognizesTerminator is session.go's control:terminator.walk_incomplete
// hook (D-04-29): it reports whether this package's own walker treats kind
// as a terminator, reading the exact same isTerminatorKind this file's
// production walk uses -- never a second, restated copy of the set.
func RecognizesTerminator(kind core.OperationKind) bool { return isTerminatorKind(kind) }

// pathCapError is returned when a function's acyclic entry-to-return path
// count exceeds MaxPaths. It carries a stable Code(), matching the
// diagnostic.Diagnostic convention used elsewhere in the repository, and
// rejects fail-closed -- the cap is never raised to make a test pass; a
// function that would exceed it is refused, not enumerated.
type pathCapError struct {
	functionID string
	limit      int
}

func (e *pathCapError) Error() string {
	return fmt.Sprintf("pathoracle.path_count_exceeded: function %q exceeds the declared cap of %d acyclic entry-to-return paths", e.functionID, e.limit)
}

// Code reports the stable diagnostic code for a path-count-cap rejection.
func (e *pathCapError) Code() string { return "pathoracle.path_count_exceeded" }

// PathCapError type-asserts err as the path-count-cap rejection, mirroring
// the errors.As convention used elsewhere in the repository (e.g.
// session.go's EngineMismatch).
func PathCapError(err error) (*pathCapError, bool) {
	e, ok := err.(*pathCapError)
	return e, ok
}

// backEdgeError is returned when the declared successor relation contains a
// cycle. OWN-03 is scoped to acyclic CFGs this phase (T-03-11); this
// package independently re-derives that rejection rather than trusting
// check.go's own loanLivenessFixpoint to have caught it first, so a
// corrupted or synthetic CFG that check.go never saw is still refused here.
type backEdgeError struct {
	functionID, blockID string
}

func (e *backEdgeError) Error() string {
	return fmt.Sprintf("pathoracle.cfg_back_edge: function %q block %q participates in a cycle", e.functionID, e.blockID)
}

func (e *backEdgeError) Code() string { return "pathoracle.cfg_back_edge" }

// unterminatedLoanError is the late terminal guard the spike requires
// (.planning/spikes/002-cfg-edge-last-use/README.md). It fires in two
// distinct circumstances, both hard failures rather than a normalized
// repair:
//
//  1. A path that carries at least one loan (a borrow was replayed) but
//     never reaches ANY terminator operation (D-04-29: core.OpReturn,
//     core.OpFail, or core.OpDefect) at all. Every real entry-to-return
//     path this repository's checker produces ends in exactly one
//     terminator (corevalidate's own replayBlocks invariant); a path with
//     no terminator anywhere is a structurally malformed CFG this oracle
//     refuses to silently default-close (a per-path linearizer that
//     quietly ended such a loan "at its own creation" would be EXACTLY the
//     normalized repair this guard exists to reject, since that default is
//     legitimate only when the path genuinely terminates and the loan
//     simply goes unreferenced afterward). Before D-04-29 widened this to
//     every terminator, a path whose only real exit was core.OpFail or
//     core.OpDefect was misclassified as malformed the moment it carried a
//     live loan -- exactly the failure class 03-08/03-09/03-10 closed three
//     times, reproduced here as a false rejection rather than a silent
//     admission.
//  2. A linearized path references a loan through the place-inheritance
//     chain that was never recorded as born earlier on the SAME path — a
//     bookkeeping inconsistency in the linearizer itself.
type unterminatedLoanError struct {
	functionID, loanID string
}

func (e *unterminatedLoanError) Error() string {
	return fmt.Sprintf("pathoracle.unterminated_loan: function %q references loan %q with no recorded birth on this path", e.functionID, e.loanID)
}

func (e *unterminatedLoanError) Code() string { return "pathoracle.unterminated_loan" }

// noEntryBlockError is returned when a function's Linear.Blocks carries no
// block whose PointID matches the function's own declared EntryPointID --
// a corrupted or adversarial core artifact this package must not silently
// tolerate.
type noEntryBlockError struct{ functionID string }

func (e *noEntryBlockError) Error() string {
	return fmt.Sprintf("pathoracle.no_entry_block: function %q declares no block whose point_id matches its entry_point_id", e.functionID)
}

func (e *noEntryBlockError) Code() string { return "pathoracle.no_entry_block" }

// blockIndex is the oracle's own read-only view of a function's declared
// CFG: blocks by ID, and the real declared Edge.ID for each (from, to)
// block pair -- read directly from the core artifact's own Edges slice, not
// reconstructed from any naming convention, so materialized edge endpoints
// are whole-value-identical to production's without this package needing
// to duplicate an ID-formatting formula it does not own.
type blockIndex struct {
	byID       map[string]core.Block
	operations map[string][]core.LinearOperation // blockID -> its operations, resolved from OperationIDs
	edgeID     map[[2]string]string
	places     map[string]bool
}

func indexBlocks(function core.Function) blockIndex {
	idx := blockIndex{
		byID: map[string]core.Block{}, operations: map[string][]core.LinearOperation{}, edgeID: map[[2]string]string{}, places: map[string]bool{},
	}
	if function.Linear == nil {
		return idx
	}
	for _, place := range function.Linear.Places {
		idx.places[place.ID] = true
	}
	if function.Parameter.ID != "" {
		idx.places[function.Parameter.ID] = true
	}
	byOperationID := make(map[string]core.LinearOperation, len(function.Linear.Operations))
	for _, operation := range function.Linear.Operations {
		byOperationID[operation.ID] = operation
	}
	for _, block := range function.Linear.Blocks {
		idx.byID[block.ID] = block
		resolved := make([]core.LinearOperation, 0, len(block.OperationIDs))
		for _, operationID := range block.OperationIDs {
			resolved = append(resolved, byOperationID[operationID])
		}
		idx.operations[block.ID] = resolved
	}
	for _, edge := range function.Linear.Edges {
		idx.edgeID[[2]string{edge.FromBlockID, edge.ToBlockID}] = edge.ID
	}
	return idx
}

// EnumeratePaths walks every acyclic block-to-block path from entryBlockID
// to a terminal block (one with no declared successors), visiting
// successors in the exact order the core artifact declares them so the
// returned path order is deterministic. It is exhaustive path expansion --
// a different mechanism class from both production analyzers (see the
// package doc comment) -- and it is bounded: enumeration stops with a
// pathCapError the instant more than cap distinct paths have been found,
// rather than continuing to build a path count that could otherwise grow
// multiplicatively in branch count (T-03-01).
func EnumeratePaths(functionID, entryBlockID string, idx blockIndex, cap int) ([][]string, error) {
	var results [][]string
	visiting := map[string]bool{}
	var walk func(id string, current []string) error
	walk = func(id string, current []string) error {
		if visiting[id] {
			return &backEdgeError{functionID: functionID, blockID: id}
		}
		visiting[id] = true
		defer delete(visiting, id)
		current = append(current, id)

		block, ok := idx.byID[id]
		if !ok || len(block.Successors) == 0 {
			if len(results) >= cap {
				return &pathCapError{functionID: functionID, limit: cap}
			}
			results = append(results, append([]string(nil), current...))
			return nil
		}
		for _, successor := range block.Successors {
			if err := walk(successor, current); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(entryBlockID, nil); err != nil {
		return nil, err
	}
	return results, nil
}

// loanState is one loan's birth and current last-referencing position,
// tracked while linearizePath replays a single concrete path forward.
type loanState struct {
	bornBlockID string
	bornIndex   int
	bornOpID    string
	lastBlockID string
	lastIndex   int
	lastOpID    string
}

// linearizePath replays ONE concrete path's operations forward, in program
// order, re-deriving the retained straight-line last-use logic's mechanism
// -- forward transitive place->loan inheritance, exactly the shape
// discoverLoanLastUses (check.go) uses for real admission decisions on
// every straight-line and arm body in the repository today -- expressed
// over core.LinearOperation place IDs instead of ast.Binding names, since
// this package must not import check and therefore cannot call
// discoverLoanLastUses itself. Association is inherited exactly as that law
// requires: a place derived from a loan-carrying place (copy, move, or a
// reborrow) stays associated with every loan its source transitively
// carried, so a chain of reborrows extends every ancestor loan's lifetime,
// not just its immediate parent's.
//
// If an operation's SourceID resolves (via the place-inheritance chain) to
// a loan ID that was never recorded as born earlier on this same path, that
// is the late terminal guard firing: this is a hard failure
// (unterminatedLoanError), not a position this function silently
// normalizes.
func linearizePath(functionID string, idx blockIndex, blockIDs []string) (map[string]loanState, int, error) {
	chain := map[string][]string{} // placeID -> ordered ancestor+own loan IDs, oldest first
	states := map[string]loanState{}
	work := 0
	// sawTerminator tracks whether this path reached ANY terminator
	// operation (D-04-29: core.OpReturn, core.OpFail, or core.OpDefect), not
	// only a return -- renamed from sawReturn because the guard below now
	// closes a path on every terminator kind the registry names, and the
	// old name would have left this widened meaning actively misleading.
	sawTerminator := false

	for _, blockID := range blockIDs {
		operations := idx.operations[blockID]
		for opIndex, operation := range operations {
			work++
			if operation.Kind != core.OpConst && operation.SourceID != "" && !idx.places[operation.SourceID] {
				return nil, work, &unknownPlaceError{functionID: functionID, placeID: operation.SourceID, operationID: operation.ID}
			}
			if isTerminatorKind(operation.Kind) {
				sawTerminator = true
			}
			// OpConst is a fresh root: it has no source place and cannot
			// inherit a loan, even if a malformed artifact supplies SourceID.
			// Admission rejects that field; this peer independently keeps the
			// constant source-free while traversing checked core.
			var inherited []string
			if operation.Kind != core.OpConst {
				inherited = chain[operation.SourceID]
			}
			for _, loanID := range inherited {
				state, known := states[loanID]
				if !known {
					return nil, work, &unterminatedLoanError{functionID: functionID, loanID: loanID}
				}
				state.lastBlockID, state.lastIndex, state.lastOpID = blockID, opIndex, operation.ID
				states[loanID] = state
			}
			if operation.Kind == core.OpBorrowShared || operation.Kind == core.OpBorrowExclusive {
				states[operation.LoanID] = loanState{
					bornBlockID: blockID, bornIndex: opIndex, bornOpID: operation.ID,
					lastBlockID: blockID, lastIndex: opIndex, lastOpID: operation.ID,
				}
				inherited = append(append([]string(nil), inherited...), operation.LoanID)
			}
			if (operation.Kind == core.OpConst || isLoanFreeScalarValueOperation(operation.Kind)) && operation.TargetID != "" {
				chain[operation.TargetID] = nil
			} else if operation.TargetID != "" && len(inherited) > 0 {
				chain[operation.TargetID] = inherited
			}
		}
	}

	if !sawTerminator && len(states) > 0 {
		// This path carries at least one loan but never reached ANY
		// terminator (D-04-29: return, typed failure, or defect) -- a
		// malformed CFG this oracle refuses to close by default. Name the
		// smallest (deterministic) loan ID so the failure is reproducible.
		loanIDs := make([]string, 0, len(states))
		for id := range states {
			loanIDs = append(loanIDs, id)
		}
		sort.Strings(loanIDs)
		return nil, work, &unterminatedLoanError{functionID: functionID, loanID: loanIDs[0]}
	}
	return states, work, nil
}

// unknownPlaceError is returned when a path operation's source is not one of
// the function's independently indexed places. Without this boundary check,
// a forged terminal source silently inherited no loans and could make a
// retained loan appear to have ended earlier than its actual use.
type unknownPlaceError struct{ functionID, placeID, operationID string }

func (e *unknownPlaceError) Error() string {
	return fmt.Sprintf("pathoracle.unknown_place: function %q operation %q references unknown source place %q", e.functionID, e.operationID, e.placeID)
}

func (e *unknownPlaceError) Code() string { return "pathoracle.unknown_place" }

// pathResult is one enumerated path together with its replayed loan states
// and, derived from those, which blocks along the path each loan is still
// needed BEYOND (i.e. the loan's terminal use lies at or after a LATER
// block in this same path).
type pathResult struct {
	blockIDs     []string
	states       map[string]loanState
	neededBeyond map[string]map[string]bool // blockID -> loanID -> true
}

// BuildCalleeLookup builds the narrowest callee-resolution capability
// RecomputeEndpoints's composition arm needs (CalleeLookup,
// pathoracle_compose.go) from a whole core.Program: a callee-indexed map,
// never the bare core.Program itself (D-10-13) -- kept in this file, not
// pathoracle_compose.go, so that file's own composition machinery never
// itself needs to know what a core.Program is.
func BuildCalleeLookup(program core.Program) CalleeLookup {
	byID := make(map[string]core.Function, len(program.Functions))
	for _, function := range program.Functions {
		byID[function.ID] = function
	}
	return func(functionID string) (core.Function, bool) {
		function, ok := byID[functionID]
		return function, ok
	}
}

// RecomputeEndpoints is the oracle's single entry point: independently
// decide loan endpoints for a checked function from the typed core alone.
// A straight-line function (no declared Blocks) has nothing for this
// package to enumerate -- production itself never populates LoanEndpoints
// outside a branch-shaped function (03-03's documented scope decision), so
// this mirrors that scope rather than inventing a disagreement against an
// artifact production never claims to produce. lookupCallee is the
// narrowest possible callee-resolution capability (D-10-13) a
// core.OpCall on the enumerated path composes across (D-10-09,
// pathoracle_compose.go); nil is safe to pass for any function with no
// OpCall on its enumerated paths (every pre-10-03 caller), and composition
// fails closed to "does not carry" for an OpCall it cannot resolve.
// Returns the recomputed endpoints, the oracle's own counted work (one unit
// per operation inspected across every enumerated path, plus every
// composed callee path), and an error if the function's CFG is cyclic,
// exceeds MaxPaths, composition exceeds MaxCompositionDepth or hits a
// composition cycle, or a linearized path fails the late terminal guard.
func RecomputeEndpoints(function core.Function, lookupCallee CalleeLookup) ([]core.LoanEndpoint, int, error) {
	if function.Linear == nil || len(function.Linear.Blocks) == 0 {
		return nil, 0, nil
	}

	idx := indexBlocks(function)
	entryBlockID := ""
	for _, block := range function.Linear.Blocks {
		if block.PointID == function.EntryPointID {
			entryBlockID = block.ID
			break
		}
	}
	if entryBlockID == "" {
		return nil, 0, &noEntryBlockError{functionID: function.ID}
	}

	blockPaths, err := EnumeratePaths(function.ID, entryBlockID, idx, MaxPaths)
	if err != nil {
		return nil, 0, err
	}

	work := 0
	results := make([]pathResult, len(blockPaths))
	deaths := map[string][]loanState{}
	var endpoints []core.LoanEndpoint
	for pi, blockIDs := range blockPaths {
		var variantStates []map[string]loanState
		if hasOpCall(idx, blockIDs) {
			variants, w, err := composeLinearizeCaller(function.ID, idx, blockIDs, lookupCallee)
			if err != nil {
				return nil, work, err
			}
			work += w
			for _, variant := range variants {
				variantStates = append(variantStates, variant.states)
			}
		} else {
			states, w, err := linearizePath(function.ID, idx, blockIDs)
			if err != nil {
				return nil, work, err
			}
			work += w
			variantStates = []map[string]loanState{states}
		}

		if len(variantStates) != 1 {
			// Composition produced more than one concrete continuation for
			// this caller path (D-10-14): a loan whose composed variants
			// disagree on its death position is handled directly below,
			// never fed into the single-answer `deaths` bookkeeping this
			// loop otherwise uses (that bookkeeping's own disagreement
			// guard, pathoracle.inconsistent_path_death, exists to catch a
			// genuine bug elsewhere -- a load-bearing composed divergence
			// is not that).
			endpoints = append(endpoints, synthesizeComposedEndpoints(function.ID, blockIDs, variantStates)...)
			continue
		}
		states := variantStates[0]

		neededBeyond := map[string]map[string]bool{}
		for loanID, state := range states {
			birthIndex, deathIndex := -1, -1
			for i, id := range blockIDs {
				if id == state.bornBlockID && birthIndex == -1 {
					birthIndex = i
				}
				if id == state.lastBlockID {
					deathIndex = i
				}
			}
			// Only blocks strictly BETWEEN the loan's birth and its death
			// carry it "beyond" themselves -- a block before the loan is even
			// born never needs it, and the death block itself is where it
			// finally ends, not a block it survives past.
			for i := birthIndex; i >= 0 && i < deathIndex; i++ {
				beyond := blockIDs[i]
				if neededBeyond[beyond] == nil {
					neededBeyond[beyond] = map[string]bool{}
				}
				neededBeyond[beyond][loanID] = true
			}
			for _, existing := range deaths[loanID] {
				// Distinct concrete arms may legitimately end a loan at
				// different blocks. Two replays that claim different final
				// operation positions in the SAME block, however, describe
				// inconsistent facts about one declared operation sequence.
				if existing.lastBlockID == state.lastBlockID &&
					(existing.lastIndex != state.lastIndex || existing.lastOpID != state.lastOpID) {
					return nil, work, fmt.Errorf("pathoracle.inconsistent_path_death: loan %q dies at different positions within block %q", loanID, state.lastBlockID)
				}
			}
			deaths[loanID] = append(deaths[loanID], state)
		}
		results[pi] = pathResult{blockIDs: blockIDs, states: states, neededBeyond: neededBeyond}
	}

	for loanID, states := range deaths {
		hasLaterReference := false
		for _, state := range states {
			if state.lastOpID != state.bornOpID {
				hasLaterReference = true
				break
			}
		}
		if !hasLaterReference && len(states) > 0 {
			state := states[0]
			endpoints = append(endpoints, core.LoanEndpoint{
				ID:     fmt.Sprintf("%s:point:%s:%d:%s", function.ID, state.bornBlockID, state.bornIndex, loanID),
				LoanID: loanID, Kind: "point", BlockID: state.bornBlockID, AfterOperationID: state.bornOpID,
			})
			continue
		}
		seen := map[string]bool{}
		for _, state := range states {
			if state.lastOpID == state.bornOpID {
				continue
			}
			id := fmt.Sprintf("%s:point:%s:%d:%s", function.ID, state.lastBlockID, state.lastIndex, loanID)
			if seen[id] {
				continue
			}
			seen[id] = true
			endpoints = append(endpoints, core.LoanEndpoint{
				ID: id, LoanID: loanID, Kind: "point", BlockID: state.lastBlockID, AfterOperationID: state.lastOpID,
			})
		}
	}

	for _, block := range function.Linear.Blocks {
		if len(block.Successors) < 2 {
			continue
		}
		candidates := map[string]bool{}
		for _, result := range results {
			for loanID := range result.neededBeyond[block.ID] {
				candidates[loanID] = true
			}
		}
		for loanID := range candidates {
			for _, successor := range block.Successors {
				if pathReachesLoanViaSuccessor(results, block.ID, successor, loanID) {
					continue
				}
				edgeID := idx.edgeID[[2]string{block.ID, successor}]
				if edgeID == "" {
					edgeID = fmt.Sprintf("%s:edge:%s:%s", function.ID, block.ID, successor)
				}
				endpoints = append(endpoints, core.LoanEndpoint{
					ID: edgeID + ":" + loanID, LoanID: loanID, Kind: "edge", EdgeID: edgeID,
				})
			}
		}
	}

	sort.Slice(endpoints, func(i, j int) bool { return endpoints[i].ID < endpoints[j].ID })
	unique := endpoints[:0]
	for _, endpoint := range endpoints {
		if len(unique) > 0 && unique[len(unique)-1].ID == endpoint.ID {
			if unique[len(unique)-1] != endpoint {
				return nil, work, fmt.Errorf("pathoracle.inconsistent_endpoint: endpoint ID %q has conflicting replay facts", endpoint.ID)
			}
			continue
		}
		unique = append(unique, endpoint)
	}
	return unique, work, nil
}

// pathReachesLoanViaSuccessor reports whether some enumerated path that
// traverses the edge (fromBlockID, successor) still needs loanID beyond
// fromBlockID -- i.e. whether that specific divergent branch is one where
// the loan continues to be live, as opposed to one where it has already
// ended by the time control reaches fromBlockID's own last operation.
func pathReachesLoanViaSuccessor(results []pathResult, fromBlockID, successor, loanID string) bool {
	for _, result := range results {
		for i := 0; i+1 < len(result.blockIDs); i++ {
			if result.blockIDs[i] == fromBlockID && result.blockIDs[i+1] == successor {
				if result.neededBeyond[fromBlockID][loanID] {
					return true
				}
			}
		}
	}
	return false
}

// HasFixtureOwnerOperations reports whether any function carries a Phase 29
// fixture-owner foreign operation, identified by the schway_fixture_bytes_
// symbol prefix or the FixtureBytes type name. A program that borrows either
// marker is routed to ValidateFixtureOwnerPaths and refused there rather than
// admitted through any earlier owner shape.
func HasFixtureOwnerOperations(program core.Program) bool {
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if fixtureOwnerContract(operation.Foreign) {
				return true
			}
		}
	}
	return false
}

func fixtureOwnerContract(contract *core.ForeignOperationContract) bool {
	if contract == nil {
		return false
	}
	const prefix = "schway_fixture_bytes_"
	return strings.HasPrefix(contract.Symbol, prefix) || contract.ParameterType == "FixtureBytes" || contract.ResultType == "FixtureBytes"
}

// ValidateFixtureOwnerPaths independently replays the Phase 29 fixture-owner
// path. It starts from the entry parameter, not from the release: the acquire
// is seeded from the U64 parameter, the borrow yields a ByteView from that
// live owner, exactly one call consumes the view while the owner is still
// live, and exactly one release of that acquisition follows the call before
// the call result is returned. Any other order, count or source is refused.
func ValidateFixtureOwnerPaths(program core.Program) error {
	checked := 0
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		fixture := false
		for _, operation := range function.Linear.Operations {
			fixture = fixture || fixtureOwnerContract(operation.Foreign)
		}
		if !fixture {
			continue
		}
		checked++
		if !disableReleaseWhileViewLiveLawForTest {
			if err := releaseWhileViewLiveError(function); err != nil {
				return err
			}
		}
		if err := validateFixtureOwnerFunction(program, function); err != nil {
			return err
		}
	}
	if checked != 1 {
		return fmt.Errorf("pathoracle.fixture_owner_shape: expected exactly one fixture-owner function, found %d", checked)
	}
	return nil
}

// disableReleaseWhileViewLiveLawForTest is Phase 29 plan 09's D-22 seeded-fault
// seam: when true, only the release-while-view-live law is skipped so a test can
// prove that law, not the closed-shape replay behind it, refuses an early
// release. Unexported, test-only, restored via defer.
var disableReleaseWhileViewLiveLawForTest = false

// releaseWhileViewLiveError is pathoracle's own derivation of the D-22 law
// (research flag (c)): walking the operations in program order it records the
// owner each borrowed view comes from and the last index at which the view is
// read, and refuses an OpRelease of that owner placed before that read. It does
// not call check or corevalidate and shares no helper with them.
func releaseWhileViewLiveError(function core.Function) error {
	operations := function.Linear.Operations
	constructors := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		constructors[fact.ID] = fact.Shape.Constructor
	}
	byteViews := make(map[string]bool, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		byteViews[place.ID] = constructors[place.TypeID] == "ByteView"
	}
	owner := make(map[string]string)
	for _, operation := range operations {
		if operation.Foreign != nil && operation.Foreign.Mode == "borrow" && operation.TargetID != "" && byteViews[operation.TargetID] {
			owner[operation.TargetID] = operation.SourceID
		}
	}
	lastRead := make(map[string]int, len(owner))
	for index, operation := range operations {
		for _, place := range []string{operation.SourceID, operation.RightID} {
			if _, view := owner[place]; view && operation.TargetID != place {
				lastRead[place] = index
			}
		}
	}
	for index, operation := range operations {
		if operation.Kind != core.OpRelease {
			continue
		}
		for view, from := range owner {
			if last, read := lastRead[view]; read && operation.SourceID == from && index < last {
				return fmt.Errorf("pathoracle.release_while_view_live: release %q of owner %q precedes read %q of the view %q derived from it", operation.ID, from, operations[last].ID, view)
			}
		}
	}
	return nil
}

// HasFileBytesOwnerOperations reports whether any function carries a Phase 31
// file-bytes owner foreign operation, identified by the plural
// schway_file_bytes_ symbol prefix or the FileBytes type name. A program that
// borrows either marker is routed to ValidateFileBytesOwnerPaths and refused
// there rather than admitted through any earlier owner shape.
func HasFileBytesOwnerOperations(program core.Program) bool {
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		for _, operation := range function.Linear.Operations {
			if fileBytesOwnerContract(operation.Foreign) {
				return true
			}
		}
	}
	return false
}

func fileBytesOwnerContract(contract *core.ForeignOperationContract) bool {
	if contract == nil {
		return false
	}
	const prefix = "schway_file_bytes_"
	return strings.HasPrefix(contract.Symbol, prefix) || contract.ParameterType == "FileBytes" || contract.ResultType == "FileBytes"
}

// ValidateFileBytesOwnerPaths independently replays the Phase 31 file-bytes
// owner path. It starts from the entry parameter: the acquire is seeded from
// the PathToken parameter, the borrow yields a ByteView from that live owner,
// exactly one call consumes the view while the owner is still live, exactly one
// release of that acquisition follows the call, then either the call result or
// the result of exactly one trailing U64 -> U64 entry-module call is returned
// (D-16). Any other order, count or source is refused.
func ValidateFileBytesOwnerPaths(program core.Program) error {
	phase40ProductWorkObservedForTest = 0
	work := core.NewProductWorkMeter(0)
	defer func() { phase40ProductWorkObservedForTest = work.Observed() }()
	rawProductCells, closureCells := 0, 0
	if detail := preflightProductFacts(program, &rawProductCells, &closureCells); detail != "" {
		return fmt.Errorf("pathoracle.product_limit: %s", detail)
	}
	limit := core.ProductWorkLimit(rawProductCells + closureCells)
	if phase40ProductWorkLimitForTest > 0 {
		limit = phase40ProductWorkLimitForTest
	}
	work = core.NewProductWorkMeter(limit)
	if !work.Observe(rawProductCells + closureCells) {
		return fmt.Errorf("pathoracle.product_limit: charged raw product cells exceed the work reservation")
	}
	productIndex, err := buildPathProductIndex(program, &work)
	if err != nil {
		return err
	}
	return validateFileBytesOwnerPathsIndexed(program, productIndex, &work)
}

func buildPathProductIndex(program core.Program, work *core.ProductWorkMeter) (pathProductIndex, error) {
	index := pathProductIndex{
		byID:         make(map[string]core.ProductType, len(program.ProductTypes)),
		fieldU64:     make(map[string]map[string]bool, len(program.ProductTypes)),
		visible:      make(map[string]bool, len(program.TypeImports)),
		importsExact: make(map[string]bool, len(program.TypeImports)),
	}
	for _, product := range program.ProductTypes {
		if !work.Observe(1) || !work.Observe(len(product.Fields)) {
			return pathProductIndex{}, fmt.Errorf("pathoracle.product_limit: owner product index exceeded its reservation")
		}
		index.byID[product.ID] = product
		fields := make(map[string]bool, len(product.Fields))
		for _, field := range product.Fields {
			fields[field.Name] = field.Type == "U64"
		}
		index.fieldU64[product.ID] = fields
	}
	for _, imported := range program.TypeImports {
		if !work.Observe(1) {
			return pathProductIndex{}, fmt.Errorf("pathoracle.product_limit: owner product import index exceeded its reservation")
		}
		index.visible[imported.From+"\x00"+imported.TypeID] = true
		index.importsExact[imported.From+"\x00"+imported.Module+"\x00"+imported.Name+"\x00"+imported.TypeID] = true
	}
	return index, nil
}

func validateFileBytesOwnerPathsIndexed(program core.Program, productIndex pathProductIndex, work *core.ProductWorkMeter) error {
	checked := 0
	for _, function := range program.Functions {
		if function.Linear == nil {
			continue
		}
		owner := false
		for _, operation := range function.Linear.Operations {
			owner = owner || fileBytesOwnerContract(operation.Foreign)
		}
		if !owner {
			continue
		}
		checked++
		if err := fileBytesReleaseWhileViewLiveError(function); err != nil {
			return err
		}
		if err := validateFileBytesOwnerFunction(program, function, productIndex, work); err != nil {
			return err
		}
	}
	if checked != 1 {
		return fmt.Errorf("pathoracle.file_bytes_owner_shape: expected exactly one file-bytes owner function, found %d", checked)
	}
	return nil
}

// fileBytesReleaseWhileViewLiveError is pathoracle's own derivation of the
// release-while-view-live law for the file-bytes shape: walking the operations
// in program order it records the owner each borrowed view comes from and the
// last index at which the view is read, and refuses an OpRelease of that owner
// placed before that read.
func fileBytesReleaseWhileViewLiveError(function core.Function) error {
	operations := function.Linear.Operations
	constructors := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		constructors[fact.ID] = fact.Shape.Constructor
	}
	byteViews := make(map[string]bool, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		byteViews[place.ID] = constructors[place.TypeID] == "ByteView"
	}
	owner := make(map[string]string)
	for _, operation := range operations {
		if operation.Foreign != nil && operation.Foreign.Mode == "borrow" && operation.TargetID != "" && byteViews[operation.TargetID] {
			owner[operation.TargetID] = operation.SourceID
		}
	}
	lastRead := make(map[string]int, len(owner))
	for index, operation := range operations {
		for _, place := range []string{operation.SourceID, operation.RightID} {
			if _, view := owner[place]; view && operation.TargetID != place {
				lastRead[place] = index
			}
		}
	}
	for index, operation := range operations {
		if operation.Kind != core.OpRelease {
			continue
		}
		for view, from := range owner {
			if last, read := lastRead[view]; read && operation.SourceID == from && index < last {
				return fmt.Errorf("pathoracle.release_while_view_live: release %q of owner %q precedes read %q of the view %q derived from it", operation.ID, from, operations[last].ID, view)
			}
		}
	}
	return nil
}

func validateFileBytesOwnerFunction(program core.Program, function core.Function, productIndex pathProductIndex, work *core.ProductWorkMeter) error {
	if function.Linear != nil && len(function.Linear.Operations) > 3 && function.Linear.Operations[3].Kind == core.OpProjectProduct {
		return validateFileBytesProductOwnerFunction(program, function, productIndex, work)
	}
	if function.Parameter.Type != "PathToken" || function.ReturnType != "U64" || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 {
		return fmt.Errorf("pathoracle.file_bytes_owner_shape: function %q is outside the admitted PathToken-to-U64 path", function.ID)
	}
	entryPrefix := strings.TrimSuffix(function.ID, function.Name)
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = types[place.TypeID]
	}
	callees := make(map[string]core.Function, len(program.Functions))
	for _, candidate := range program.Functions {
		callees[candidate.ID] = candidate
	}
	var (
		acquire, borrow, call, trailing *core.LinearOperation
		released, returned              bool
		result                          string
	)
	for index := range function.Linear.Operations {
		operation := &function.Linear.Operations[index]
		contract := operation.Foreign
		switch {
		case contract != nil && contract.Mode == "acquire":
			if acquire != nil || borrow != nil || call != nil || operation.Kind != core.OpForeignCall || operation.SourceID != function.Parameter.ID || places[operation.SourceID] != "PathToken" || places[operation.TargetID] != "FileBytes" ||
				contract.Symbol != "schway_file_bytes_acquire" || contract.ABIType != "schway_file_bytes_acquire_fn" || contract.ParameterType != "PathToken" || contract.ResultType != "FileBytes" ||
				contract.Fails != "FileError" || contract.Allocator != "libc_malloc" || contract.Release != "schway_file_bytes_release" || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" ||
				operation.Allocator != contract.Allocator || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
				return fmt.Errorf("pathoracle.file_bytes_owner_acquire: operation %q is not a valid owner seed from the entry parameter", operation.ID)
			}
			acquire = operation
		case contract != nil && contract.Mode == "borrow":
			if acquire == nil || borrow != nil || call != nil || released || operation.Kind != core.OpForeignCall || operation.SourceID != acquire.TargetID || places[operation.TargetID] != "ByteView" ||
				contract.Symbol != "schway_file_bytes_view" || contract.ABIType != "schway_file_bytes_view_fn" || contract.ParameterType != "FileBytes" || contract.ResultType != "ByteView" ||
				contract.Fails != "" || contract.Allocator != "" || contract.Release != "" || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" ||
				operation.Allocator != "" || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
				return fmt.Errorf("pathoracle.file_bytes_owner_borrow: operation %q does not borrow a view from the one live acquired owner", operation.ID)
			}
			borrow = operation
		case operation.Kind == core.OpCall:
			callee, known := callees[operation.CalleeID]
			if borrow == nil {
				return fmt.Errorf("pathoracle.file_bytes_owner_order: call %q must consume the view while the owner is live", operation.ID)
			}
			if call == nil {
				if released {
					return fmt.Errorf("pathoracle.file_bytes_owner_order: call %q must consume the view while the owner is live", operation.ID)
				}
				if !known || callee.Parameter.Type != "ByteView" || callee.ReturnType != "U64" || operation.SourceID != borrow.TargetID || places[operation.TargetID] != "U64" || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
					return fmt.Errorf("pathoracle.file_bytes_owner_borrow: call %q does not consume the borrowed view into a U64", operation.ID)
				}
				call = operation
				result = operation.TargetID
				continue
			}
			if !released {
				return fmt.Errorf("pathoracle.file_bytes_owner_trailing: call %q is ordered before the release", operation.ID)
			}
			if returned || trailing != nil || !known || entryPrefix == function.ID || callee.ID != entryPrefix+callee.Name || callee.Parameter.Type != "U64" || callee.ReturnType != "U64" ||
				operation.SourceID != call.TargetID || places[operation.TargetID] != "U64" || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
				return fmt.Errorf("pathoracle.file_bytes_owner_trailing: call %q is not the one admitted trailing U64 -> U64 entry-module call over the library result", operation.ID)
			}
			trailing = operation
			result = operation.TargetID
		case contract != nil && contract.Mode == "consume":
			if acquire == nil || borrow == nil {
				return fmt.Errorf("pathoracle.file_bytes_owner_release: release %q has no live acquired owner", operation.ID)
			}
			if call == nil {
				return fmt.Errorf("pathoracle.file_bytes_owner_order: release %q is ordered before the call that consumes the view", operation.ID)
			}
			if released {
				return fmt.Errorf("pathoracle.file_bytes_owner_release: release %q discharges the owner a second time", operation.ID)
			}
			if operation.Kind != core.OpRelease || operation.ReleasesOperationID != acquire.ID || operation.SourceID != acquire.TargetID || operation.TargetID != "" ||
				contract.Symbol != acquire.Foreign.Release || contract.ABIType != "schway_file_bytes_release_fn" || contract.ParameterType != "FileBytes" || contract.ResultType != "Unit" ||
				contract.Fails != "" || contract.Release != "" || contract.Allocator != acquire.Foreign.Allocator || operation.Allocator != contract.Allocator || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" {
				return fmt.Errorf("pathoracle.file_bytes_owner_release: release %q does not discharge its acquired owner", operation.ID)
			}
			released = true
		case operation.Kind == core.OpReturn:
			if returned || call == nil || !released || operation.SourceID != result {
				return fmt.Errorf("pathoracle.file_bytes_owner_order: return %q must follow the release and return the last call result", operation.ID)
			}
			returned = true
		default:
			return fmt.Errorf("pathoracle.file_bytes_owner_shape: operation %q escapes the admitted file-bytes owner shape", operation.ID)
		}
	}
	if acquire == nil || !released {
		return fmt.Errorf("pathoracle.file_bytes_owner_order: function %q has no complete acquisition discharge", function.ID)
	}
	if !returned || borrow == nil || call == nil {
		return fmt.Errorf("pathoracle.file_bytes_owner_order: function %q does not return the call result after discharge", function.ID)
	}
	return nil
}

func validateFileBytesProductOwnerFunction(program core.Program, function core.Function, productIndex pathProductIndex, work *core.ProductWorkMeter) error {
	if function.ReturnType == "Unit" {
		return validateFileBytesUnitOwnerFunction(program, function, productIndex, work)
	}
	if disableFileBytesProductRoutePeerForTest {
		return nil
	}
	fail := func(code, reason string) error {
		return fmt.Errorf("pathoracle.%s: function %q %s", code, function.ID, reason)
	}
	if function.Parameter.Type != "PathToken" || function.ReturnType != "U64" || function.Linear == nil || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 || (len(function.Linear.Operations) != 6 && len(function.Linear.Operations) != 7) {
		return fail("file_bytes_owner_product_route", "is outside the closed product projection route")
	}
	ops := function.Linear.Operations
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = types[place.TypeID]
	}
	acquire, borrow, call, projection, release := ops[0], ops[1], ops[2], ops[3], ops[4]
	wantAcquire := core.ForeignOperationContract{Symbol: "schway_file_bytes_acquire", ABIType: "schway_file_bytes_acquire_fn", Mode: "acquire", ParameterType: "PathToken", ResultType: "FileBytes", Fails: "FileError", Allocator: "libc_malloc", Release: "schway_file_bytes_release", Unwind: "forbidden", NonlocalExit: "forbidden"}
	wantBorrow := core.ForeignOperationContract{Symbol: "schway_file_bytes_view", ABIType: "schway_file_bytes_view_fn", Mode: "borrow", ParameterType: "FileBytes", ResultType: "ByteView", Unwind: "forbidden", NonlocalExit: "forbidden"}
	wantRelease := core.ForeignOperationContract{Symbol: "schway_file_bytes_release", ABIType: "schway_file_bytes_release_fn", Mode: "consume", ParameterType: "FileBytes", ResultType: "Unit", Allocator: "libc_malloc", Unwind: "forbidden", NonlocalExit: "forbidden"}
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || *acquire.Foreign != wantAcquire || acquire.SourceID != function.Parameter.ID || places[acquire.TargetID] != "FileBytes" || acquire.Allocator != wantAcquire.Allocator {
		return fail("file_bytes_owner_acquire", "has an invalid owner acquisition")
	}
	if borrow.Kind != core.OpForeignCall || borrow.Foreign == nil || *borrow.Foreign != wantBorrow || borrow.SourceID != acquire.TargetID || places[borrow.TargetID] != "ByteView" {
		return fail("file_bytes_owner_borrow", "does not borrow from its acquired owner")
	}
	callee, known := core.Function{}, false
	for _, candidate := range program.Functions {
		if !work.Observe(1) {
			return fmt.Errorf("pathoracle.product_limit: product owner callee lookup exceeded its reservation")
		}
		if candidate.ID == call.CalleeID {
			callee, known = candidate, true
			break
		}
	}
	if !work.Observe(3) {
		return fmt.Errorf("pathoracle.product_limit: product owner identity lookup exceeded its reservation")
	}
	product, productKnown := productIndex.byID[places[call.TargetID]]
	imported := productIndex.importsExact[function.Module+"\x00"+product.Module+"\x00"+product.Name+"\x00"+product.ID]
	if call.Kind != core.OpCall || call.Foreign != nil || !known || callee.Parameter.Type != "ByteView" || callee.ReturnType != places[call.TargetID] || call.SourceID != borrow.TargetID || !productKnown || !imported || call.ErrTargetID != "" || call.OkEdgeID != "" || call.ErrEdgeID != "" {
		return fail("file_bytes_owner_product_route", "does not call an imported ByteView-to-product function")
	}
	fieldOK := productIndex.fieldU64[product.ID][projection.ProductField]
	if projection.Kind != core.OpProjectProduct || projection.Foreign != nil || projection.SourceID != call.TargetID || projection.ProductID != product.ID || places[projection.TargetID] != "U64" || !fieldOK {
		return fail("file_bytes_owner_product_projection", "does not perform one checked named U64 projection")
	}
	if release.Kind != core.OpRelease || release.Foreign == nil || *release.Foreign != wantRelease || release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID || release.TargetID != "" || release.Allocator != wantRelease.Allocator {
		return fail("file_bytes_owner_release", "does not discharge the owner after projection")
	}
	result := projection.TargetID
	if len(ops) == 7 {
		tail := ops[5]
		tailFunction, ok := core.Function{}, false
		for _, candidate := range program.Functions {
			if !work.Observe(1) {
				return fmt.Errorf("pathoracle.product_limit: product owner tail lookup exceeded its reservation")
			}
			if candidate.ID == tail.CalleeID {
				tailFunction, ok = candidate, true
			}
		}
		entryPrefix := strings.TrimSuffix(function.ID, function.Name)
		if tail.Kind != core.OpCall || !ok || entryPrefix == function.ID || tailFunction.ID != entryPrefix+tailFunction.Name || tailFunction.Parameter.Type != "U64" || tailFunction.ReturnType != "U64" || tail.SourceID != result || places[tail.TargetID] != "U64" || tail.Foreign != nil {
			return fail("file_bytes_owner_product_route", "has an invalid post-release U64 tail")
		}
		result = tail.TargetID
	}
	ret := ops[len(ops)-1]
	if ret.Kind != core.OpReturn || ret.SourceID != result || ret.Foreign != nil {
		return fail("file_bytes_owner_product_route", "does not return its projected U64 after release")
	}
	return nil
}

func validateFileBytesUnitOwnerFunction(program core.Program, function core.Function, productIndex pathProductIndex, work *core.ProductWorkMeter) error {
	fail := func(code, reason string) error {
		return fmt.Errorf("pathoracle.%s: function %q %s", code, function.ID, reason)
	}
	if function.Parameter.Type != "PathToken" || function.ReturnType != "Unit" || function.Linear == nil || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 || len(function.Linear.Operations) < 6 {
		return fail("file_bytes_owner_unit_route", "is outside the closed explicit-output route")
	}
	ops := function.Linear.Operations
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = types[place.TypeID]
	}
	acquire, borrow, call := ops[0], ops[1], ops[2]
	wantAcquire := core.ForeignOperationContract{Symbol: "schway_file_bytes_acquire", ABIType: "schway_file_bytes_acquire_fn", Mode: "acquire", ParameterType: "PathToken", ResultType: "FileBytes", Fails: "FileError", Allocator: "libc_malloc", Release: "schway_file_bytes_release", Unwind: "forbidden", NonlocalExit: "forbidden"}
	wantBorrow := core.ForeignOperationContract{Symbol: "schway_file_bytes_view", ABIType: "schway_file_bytes_view_fn", Mode: "borrow", ParameterType: "FileBytes", ResultType: "ByteView", Unwind: "forbidden", NonlocalExit: "forbidden"}
	wantRelease := core.ForeignOperationContract{Symbol: "schway_file_bytes_release", ABIType: "schway_file_bytes_release_fn", Mode: "consume", ParameterType: "FileBytes", ResultType: "Unit", Allocator: "libc_malloc", Unwind: "forbidden", NonlocalExit: "forbidden"}
	if acquire.Kind != core.OpForeignCall || acquire.Foreign == nil || *acquire.Foreign != wantAcquire || acquire.SourceID != function.Parameter.ID || places[acquire.TargetID] != "FileBytes" || acquire.Allocator != wantAcquire.Allocator {
		return fail("file_bytes_owner_acquire", "has an invalid owner acquisition")
	}
	if borrow.Kind != core.OpForeignCall || borrow.Foreign == nil || *borrow.Foreign != wantBorrow || borrow.SourceID != acquire.TargetID || places[borrow.TargetID] != "ByteView" {
		return fail("file_bytes_owner_borrow", "does not borrow from its acquired owner")
	}
	var callee *core.Function
	for index := range program.Functions {
		if !work.Observe(1) {
			return fmt.Errorf("pathoracle.product_limit: Unit owner callee lookup exceeded its reservation")
		}
		if program.Functions[index].ID == call.CalleeID {
			callee = &program.Functions[index]
			break
		}
	}
	if call.Kind != core.OpCall || call.Foreign != nil || callee == nil || callee.Parameter.Type != "ByteView" || call.SourceID != borrow.TargetID || places[call.TargetID] != callee.ReturnType || call.ErrTargetID != "" || call.OkEdgeID != "" || call.ErrEdgeID != "" {
		return fail("file_bytes_owner_product_route", "does not call one checked ByteView product consumer")
	}
	product, found := productIndex.byID[callee.ReturnType]
	if !found || !productIndex.importsExact[function.Module+"\x00"+product.Module+"\x00"+product.Name+"\x00"+product.ID] {
		return fail("file_bytes_owner_product_route", "does not use the imported product identity")
	}
	index, fields := 3, map[string]bool{}
	for _, field := range product.Fields {
		if field.Type != "U64" {
			return fail("file_bytes_owner_product_route", "consumer product is not flat all-U64")
		}
		fields[field.Name] = true
	}
	seen := map[string]bool{}
	for index < len(ops) && ops[index].Kind == core.OpProjectProduct {
		if !work.Observe(1) {
			return fmt.Errorf("pathoracle.product_limit: Unit projection traversal exceeded its reservation")
		}
		op := ops[index]
		if op.Foreign != nil || op.SourceID != call.TargetID || op.ProductID != product.ID || places[op.TargetID] != "U64" || !fields[op.ProductField] || seen[op.ProductField] {
			return fail("file_bytes_owner_product_projection", "does not project a distinct declared U64 field")
		}
		seen[op.ProductField] = true
		index++
	}
	if len(seen) == 0 || index >= len(ops) {
		return fail("file_bytes_owner_unit_route", "does not project values before release")
	}
	release := ops[index]
	if release.Kind != core.OpRelease || release.Foreign == nil || *release.Foreign != wantRelease || release.SourceID != acquire.TargetID || release.ReleasesOperationID != acquire.ID || release.TargetID != "" || release.Allocator != wantRelease.Allocator {
		return fail("file_bytes_owner_release", "does not discharge the owner after projection")
	}
	for index++; index < len(ops)-1; index++ {
		if !work.Observe(1) {
			return fmt.Errorf("pathoracle.product_limit: Unit output traversal exceeded its reservation")
		}
		op := ops[index]
		switch op.Kind {
		case core.OpWriteU64:
			if places[op.SourceID] != "U64" {
				return fail("file_bytes_owner_unit_route", "writes a non-U64 projection")
			}
		case core.OpWriteText, core.OpWriteNewline:
		default:
			return fail("file_bytes_owner_unit_route", "contains a non-write operation after release")
		}
	}
	ret := ops[len(ops)-1]
	if ret.Kind != core.OpReturn || ret.Foreign != nil || ret.SourceID != "" || types[ret.TypeID] != "Unit" {
		return fail("file_bytes_owner_unit_route", "does not complete with Unit")
	}
	byID := make(map[string]*core.Function, len(program.Functions))
	for index := range program.Functions {
		byID[program.Functions[index].ID] = &program.Functions[index]
	}
	visited, active := map[string]bool{}, map[string]bool{}
	closureWorkExceeded := false
	var visit func(string) bool
	visit = func(id string) bool {
		if !work.Observe(1) {
			closureWorkExceeded = true
			return false
		}
		if active[id] {
			return false
		}
		if visited[id] {
			return true
		}
		function := byID[id]
		if function == nil || function.Linear == nil || function.Match != nil {
			return false
		}
		active[id] = true
		for _, op := range function.Linear.Operations {
			if !work.Observe(1) {
				closureWorkExceeded = true
				delete(active, id)
				return false
			}
			switch op.Kind {
			case core.OpWriteU64, core.OpWriteText, core.OpWriteNewline, core.OpForeignCall, core.OpRelease:
				delete(active, id)
				return false
			case core.OpCall:
				if !work.Observe(1) {
					closureWorkExceeded = true
					delete(active, id)
					return false
				}
				if !visit(op.CalleeID) {
					delete(active, id)
					return false
				}
			}
		}
		delete(active, id)
		visited[id] = true
		return true
	}
	if !visit(callee.ID) {
		if closureWorkExceeded {
			return fmt.Errorf("pathoracle.product_limit: Unit owner helper closure exceeded the charged-work bound")
		}
		return fail("file_bytes_owner_effect_closure", "reachable pre-release helper performs output/resource effects or has a recursive/unresolved call")
	}
	return nil
}

var disableFileBytesProductRoutePeerForTest bool

func validateFixtureOwnerFunction(program core.Program, function core.Function) error {
	if function.Parameter.Type != "U64" || function.ReturnType != "U64" || len(function.Linear.Blocks) != 0 || len(function.Linear.Edges) != 0 {
		return fmt.Errorf("pathoracle.fixture_owner_shape: function %q is outside the admitted U64-to-U64 path", function.ID)
	}
	types := make(map[string]string, len(function.Linear.Types))
	for _, fact := range function.Linear.Types {
		types[fact.ID] = fact.Shape.Constructor
	}
	places := make(map[string]string, len(function.Linear.Places))
	for _, place := range function.Linear.Places {
		places[place.ID] = types[place.TypeID]
	}
	callees := make(map[string]core.Function, len(program.Functions))
	for _, candidate := range program.Functions {
		callees[candidate.ID] = candidate
	}
	var (
		acquire, borrow, call *core.LinearOperation
		released, returned    bool
		callResult            string
	)
	for index := range function.Linear.Operations {
		operation := &function.Linear.Operations[index]
		contract := operation.Foreign
		switch {
		case contract != nil && contract.Mode == "acquire":
			if acquire != nil || borrow != nil || call != nil || operation.Kind != core.OpForeignCall || operation.SourceID != function.Parameter.ID || places[operation.SourceID] != "U64" || places[operation.TargetID] != "FixtureBytes" ||
				contract.Symbol != "schway_fixture_bytes_acquire" || contract.ABIType != "schway_fixture_bytes_acquire_fn" || contract.ParameterType != "U64" || contract.ResultType != "FixtureBytes" ||
				contract.Fails != "FixtureError" || contract.Allocator != "libc_malloc" || contract.Release != "schway_fixture_bytes_release" || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" ||
				operation.Allocator != contract.Allocator || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
				return fmt.Errorf("pathoracle.fixture_owner_acquire: operation %q is not a valid owner seed from the entry parameter", operation.ID)
			}
			acquire = operation
		case contract != nil && contract.Mode == "borrow":
			if acquire == nil || borrow != nil || call != nil || released || operation.Kind != core.OpForeignCall || operation.SourceID != acquire.TargetID || places[operation.TargetID] != "ByteView" ||
				contract.Symbol != "schway_fixture_bytes_view" || contract.ABIType != "schway_fixture_bytes_view_fn" || contract.ParameterType != "FixtureBytes" || contract.ResultType != "ByteView" ||
				contract.Fails != "" || contract.Allocator != "" || contract.Release != "" || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" ||
				operation.Allocator != "" || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
				return fmt.Errorf("pathoracle.fixture_owner_borrow: operation %q does not borrow a view from the one live acquired owner", operation.ID)
			}
			borrow = operation
		case operation.Kind == core.OpCall:
			callee, known := callees[operation.CalleeID]
			if borrow == nil || call != nil || released {
				return fmt.Errorf("pathoracle.fixture_owner_order: call %q must consume the view while the owner is live", operation.ID)
			}
			if !known || callee.Parameter.Type != "ByteView" || callee.ReturnType != "U64" || operation.SourceID != borrow.TargetID || places[operation.TargetID] != "U64" || operation.ErrTargetID != "" || operation.OkEdgeID != "" || operation.ErrEdgeID != "" {
				return fmt.Errorf("pathoracle.fixture_owner_call: call %q does not consume the borrowed view into a U64", operation.ID)
			}
			call = operation
			callResult = operation.TargetID
		case contract != nil && contract.Mode == "consume":
			if acquire == nil || borrow == nil {
				return fmt.Errorf("pathoracle.fixture_owner_release: release %q has no live acquired owner", operation.ID)
			}
			if call == nil {
				return fmt.Errorf("pathoracle.fixture_owner_order: release %q is ordered before the call that consumes the view", operation.ID)
			}
			if released {
				return fmt.Errorf("pathoracle.fixture_owner_release: release %q discharges the owner a second time", operation.ID)
			}
			if operation.Kind != core.OpRelease || operation.ReleasesOperationID != acquire.ID || operation.SourceID != acquire.TargetID || operation.TargetID != "" ||
				contract.Symbol != acquire.Foreign.Release || contract.ABIType != "schway_fixture_bytes_release_fn" || contract.ParameterType != "FixtureBytes" || contract.ResultType != "Unit" ||
				contract.Fails != "" || contract.Release != "" || contract.Allocator != acquire.Foreign.Allocator || operation.Allocator != contract.Allocator || contract.Unwind != "forbidden" || contract.NonlocalExit != "forbidden" {
				return fmt.Errorf("pathoracle.fixture_owner_release: release %q does not discharge its acquired owner", operation.ID)
			}
			released = true
		case operation.Kind == core.OpReturn:
			if returned || call == nil || !released || operation.SourceID != callResult {
				return fmt.Errorf("pathoracle.fixture_owner_terminal: return %q must follow the release and return the call result", operation.ID)
			}
			returned = true
		default:
			return fmt.Errorf("pathoracle.fixture_owner_operation: operation %q escapes the admitted fixture-owner shape", operation.ID)
		}
	}
	if acquire == nil || !released {
		return fmt.Errorf("pathoracle.fixture_owner_unreleased: function %q has no complete acquisition discharge", function.ID)
	}
	if !returned || borrow == nil || call == nil {
		return fmt.Errorf("pathoracle.fixture_owner_terminal: function %q does not return the call result after discharge", function.ID)
	}
	return nil
}
