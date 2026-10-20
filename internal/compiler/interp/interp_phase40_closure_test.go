package interp_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/interp"
)

func TestPhase40RawProductPayloadOnUnrelatedOperationRefuses(t *testing.T) {
	fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields}}},
	}}}
	_, err := interp.Run(program, "f", "0")
	if err == nil || !strings.Contains(err.Error(), "interp.product_limit") {
		t.Fatalf("unrelated product payload escaped interpreter raw gate: %v", err)
	}
}

func TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductField: strings.Repeat("x", core.MaxProductMetadataBytes+1)}}},
	}}}
	_, err := interp.Run(program, "f", "0")
	if err == nil || !strings.Contains(err.Error(), "interp.product_limit") {
		t.Fatalf("unrelated product metadata escaped interpreter raw gate: %v", err)
	}
}

func TestPhase40IllegalProductPayloadKindRefusesAtInterpreterBoundary(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductField: "field"}}},
	}}}
	_, err := interp.Run(program, "f", "0")
	if err == nil || !strings.Contains(err.Error(), "interp.product_payload_kind") {
		t.Fatalf("illegal product payload kind escaped interpreter boundary: %v", err)
	}
}

func TestPhase40InterpreterProductAdmissionIsLocalAndLoadBearing(t *testing.T) {
	program := phase40InterpProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
	program.ProductTypes[0].Fields[0].Type = "Bool"
	withGuard := interp.SetPhase40ProductGuardFaultsForTest(true, false)
	_, guardedErr := interp.Run(program, "main", "5")
	withGuard()
	if guardedErr == nil || !strings.Contains(guardedErr.Error(), "interp.product_declaration_invalid") {
		t.Fatalf("interpreter's own raw product admission did not reject a forged field under upstream bypass: %v", guardedErr)
	}
	withoutGuard := interp.SetPhase40ProductGuardFaultsForTest(true, true)
	_, mutantErr := interp.Run(program, "main", "5")
	withoutGuard()
	if mutantErr != nil {
		t.Fatalf("disabling only the owning product guard did not change the direct raw boundary outcome: %v", mutantErr)
	}
}

func TestPhase40InterpreterAdmissionChecksProductOperandTypeFacts(t *testing.T) {
	program := phase40InterpProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
	operation := program.Functions[0].Linear.Operations[0]
	targetTypeID := ""
	for _, place := range program.Functions[0].Linear.Places {
		if place.ID == operation.TargetID {
			targetTypeID = place.TypeID
		}
	}
	if targetTypeID == "" {
		t.Fatal("fixture product target has no type fact")
	}
	for index := range program.Functions[0].Linear.Types {
		if program.Functions[0].Linear.Types[index].ID == targetTypeID {
			program.Functions[0].Linear.Types[index].Shape.Constructor = "Bool"
		}
	}
	withGuard := interp.SetPhase40ProductGuardFaultsForTest(true, false)
	_, guardedErr := interp.Run(program, "main", "5")
	withGuard()
	if guardedErr == nil || !strings.Contains(guardedErr.Error(), "interp.product_operation_invalid") {
		t.Fatalf("interpreter did not reject a product target whose type fact names Bool under upstream bypass: %v", guardedErr)
	}
	withoutGuard := interp.SetPhase40ProductGuardFaultsForTest(true, true)
	_, mutantErr := interp.Run(program, "main", "5")
	withoutGuard()
	if mutantErr != nil {
		t.Fatalf("disabling only the owning product guard did not change the direct raw boundary outcome: %v", mutantErr)
	}
}

func TestPhase40InterpreterExecutionReservesOwningProductVisits(t *testing.T) {
	program := phase40InterpProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
	localAdmission := interp.ProductWorkAdmissionObservedForTest(program)
	if localAdmission <= 0 {
		t.Fatalf("local interpreter admission did not expose a real bounded visit count: %d", localAdmission)
	}
	if _, err := interp.Run(program, "main", "5"); err != nil {
		t.Fatalf("baseline product program failed execution: %v", err)
	}
	observed := interp.Phase40ProductWorkObservedForTest()
	if observed <= localAdmission || observed > core.ProductWorkLimit(core.MaxProductRawCells) {
		t.Fatalf("interpreter did not charge its own indexing/execution visits after admission: observed=%d local=%d", observed, localAdmission)
	}
	setExact := interp.SetPhase40ProductWorkLimitForTest(observed)
	if _, err := interp.Run(program, "main", "5"); err != nil || interp.Phase40ProductWorkObservedForTest() != observed {
		setExact()
		t.Fatalf("exact observed-work reservation failed: err=%v observed=%d want=%d", err, interp.Phase40ProductWorkObservedForTest(), observed)
	}
	setExact()
	setShort := interp.SetPhase40ProductWorkLimitForTest(observed - 1)
	_, err := interp.Run(program, "main", "5")
	setShort()
	if err == nil || !strings.Contains(err.Error(), "interp.product_limit") || interp.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Fatalf("one-visit-short interpreter reservation did not stop at its reached guard: err=%v observed=%d want=%d", err, interp.Phase40ProductWorkObservedForTest(), observed-1)
	}
}

func TestPhase40ProductCallResultReferenceCountsRawCellAtInterpreterBoundary(t *testing.T) {
	exact := phase40InterpProductCallResultRawProgram(0)
	cells, err := interp.RawProductCellsForTest(exact)
	if err != nil || cells != core.MaxProductRawCells {
		t.Fatalf("exact interpreter product-call raw boundary = (%d, %v), want (%d, nil)", cells, err, core.MaxProductRawCells)
	}
	withRawGate := interp.SetPhase40ProductGuardFaultsForTest(true, false)
	_, exactErr := interp.Run(exact, "f", "0")
	withRawGate()
	if exactErr == nil || strings.Contains(exactErr.Error(), "interp.product_limit") || interp.Phase40ProductWorkObservedForTest() == 0 {
		t.Fatalf("exact raw count did not reach interpreter's own product index: err=%v observed=%d", exactErr, interp.Phase40ProductWorkObservedForTest())
	}
	t.Logf("raw call-result cell control: exact_cells=%d owning_index_visits=%d", cells, interp.Phase40ProductWorkObservedForTest())

	over := phase40InterpProductCallResultRawProgram(1)
	cells, err = interp.RawProductCellsForTest(over)
	if err == nil || !strings.Contains(err.Error(), "interp.product_limit") || cells != 0 {
		t.Fatalf("one-over interpreter product-call raw boundary = (%d, %v), want raw refusal", cells, err)
	}
	_, overErr := interp.Run(over, "f", "0")
	if overErr == nil || !strings.Contains(overErr.Error(), "interp.product_limit") || interp.Phase40ProductWorkObservedForTest() != 0 {
		t.Fatalf("one-over interpreter call-result cell crossed the pre-index gate: err=%v observed=%d", overErr, interp.Phase40ProductWorkObservedForTest())
	}
	t.Logf("raw call-result one-over: pre_index_visits=%d refused=true", interp.Phase40ProductWorkObservedForTest())
}

func TestPhase40MalformedProductTypeFactIDsStopBeforeIndex(t *testing.T) {
	for _, testCase := range phase40MalformedProductTypeFactCases() {
		t.Run(testCase.name, func(t *testing.T) {
			cells, err := interp.RawProductCellsForTest(testCase.program)
			if cells != 0 || err == nil {
				t.Fatalf("malformed product TypeFact passed raw preflight: cells=%d err=%v", cells, err)
			}
			_, err = interp.Run(testCase.program, "main", "0")
			if err == nil || interp.Phase40ProductWorkObservedForTest() != 0 {
				t.Fatalf("malformed product TypeFact reached local indexing or escaped refusal: err=%v observed=%d", err, interp.Phase40ProductWorkObservedForTest())
			}
			t.Logf("malformed product TypeFact rejected before local index: cells=%d observed=%d", cells, interp.Phase40ProductWorkObservedForTest())
		})
	}
}

func phase40MalformedProductTypeFactCases() []struct {
	name    string
	program core.Program
} {
	const functionID = "s1:m:function:f"
	const productID = "s1:m:record:R"
	makeProgram := func(ids []string, callTypeID string) core.Program {
		types := make([]core.TypeFact, len(ids))
		for index, id := range ids {
			types[index] = core.TypeFact{ID: id, Shape: core.TypeRef{Constructor: productID}}
		}
		calls := make([]core.LinearOperation, 32)
		for index := range calls {
			calls[index] = core.LinearOperation{ID: "call", Kind: core.OpCall, TypeID: callTypeID, CalleeID: "s1:m:function:callee"}
		}
		return core.Program{
			Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m",
			ProductTypes: []core.ProductType{{ID: productID, Module: "m", Name: "R", Fields: []core.ProductField{{Name: "value", Type: "U64"}}}},
			Functions:    []core.Function{{ID: functionID, Name: "f", Linear: &core.LinearBody{Types: types, Operations: calls}}},
		}
	}
	return []struct {
		name    string
		program core.Program
	}{
		{name: "noncanonical", program: makeProgram([]string{"x"}, "x")},
		{name: "reordered", program: makeProgram([]string{functionID + ":type:1", functionID + ":type:0"}, functionID+":type:0")},
		{name: "duplicate", program: makeProgram([]string{functionID + ":type:0", functionID + ":type:0"}, functionID+":type:0")},
	}
}

func phase40InterpProductCallResultRawProgram(extraFieldCells int) core.Program {
	const functionID = "s1:m:function:f"
	const productID = "s1:m:record:R"
	const typeFactID = functionID + ":type:0"
	fields := make([]core.ProductFieldValue, core.MaxProductRawCells-5+extraFieldCells)
	return core.Program{
		Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m",
		ProductTypes: []core.ProductType{{ID: productID, Module: "m", Name: "R", Fields: []core.ProductField{{Name: "value", Type: "U64"}}}},
		Functions: []core.Function{{
			ID: functionID, Name: "f", Parameter: core.Parameter{ID: "arg", Name: "arg", Type: "U64"}, ReturnType: "U64",
			Linear: &core.LinearBody{
				Types: []core.TypeFact{{ID: typeFactID, Shape: core.TypeRef{Constructor: productID}}},
				Operations: []core.LinearOperation{
					{ID: "construct", Kind: core.OpConstructProduct, TypeID: typeFactID, TargetID: "made", ProductID: productID, ProductFields: fields},
					{ID: "call", Kind: core.OpCall, TypeID: typeFactID, CalleeID: "s1:m:function:callee"},
				},
			},
		}},
	}
}

func TestPhase40InterpreterImportFanoutChargesEveryOwningPass(t *testing.T) {
	base := phase40InterpImportedProgram(t)
	fanout := phase40InterpProductImportFanout(base, 24)
	localBase := interp.ProductWorkAdmissionObservedForTest(base)
	localFanout := interp.ProductWorkAdmissionObservedForTest(fanout)
	if got, want := localFanout-localBase, 24*7; got != want {
		t.Errorf("interpreter local admission import fanout observed %d visits, want %d", got, want)
	}
	t.Logf("import fanout local admission: imports=24 observed_delta=%d expected_delta=168", localFanout-localBase)
	if _, err := interp.Run(base, "main", "5"); err != nil {
		t.Fatalf("base imported interpreter program failed: %v", err)
	}
	if _, err := interp.Run(fanout, "main", "5"); err != nil {
		t.Fatalf("import-fanout interpreter program failed: %v", err)
	}
	observed := interp.Phase40ProductWorkObservedForTest()
	setExact := interp.SetPhase40ProductWorkLimitForTest(observed)
	_, exactErr := interp.Run(fanout, "main", "5")
	setExact()
	if exactErr != nil || interp.Phase40ProductWorkObservedForTest() != observed {
		t.Errorf("exact import-fanout interpreter reservation failed: err=%v observed=%d want=%d", exactErr, interp.Phase40ProductWorkObservedForTest(), observed)
	}
	setShort := interp.SetPhase40ProductWorkLimitForTest(observed - 1)
	_, shortErr := interp.Run(fanout, "main", "5")
	setShort()
	if shortErr == nil || !strings.Contains(shortErr.Error(), "interp.product_limit") || interp.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Errorf("one-short import-fanout interpreter reservation missed its reached guard: err=%v observed=%d want=%d", shortErr, interp.Phase40ProductWorkObservedForTest(), observed-1)
	}
	t.Logf("import fanout interpreter entry: observed=%d one_short_observed=%d refused=%t", observed, interp.Phase40ProductWorkObservedForTest(), shortErr != nil)
}

func phase40InterpProductImportFanout(program core.Program, count int) core.Program {
	for index := 0; index < count; index++ {
		name := fmt.Sprintf("Extra%02d", index)
		id := "s1:lib.counts:record:" + name
		program.ProductTypes = append(program.ProductTypes, core.ProductType{
			ID: id, Module: "lib.counts", Name: name, Exported: true,
			Fields: []core.ProductField{{Name: "value", Type: "U64"}},
		})
		program.TypeImports = append(program.TypeImports, core.ModuleTypeImport{From: "", Module: "lib.counts", Name: name, TypeID: id})
	}
	return program
}
