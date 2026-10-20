package cgen_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/cgen"
	"github.com/szTheory/schway/internal/compiler/core"
)

func TestPhase40RawProductPayloadOnUnrelatedOperationRefuses(t *testing.T) {
	fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields}}},
	}}}
	_, err := cgen.Emit(program)
	if err == nil || !strings.Contains(err.Error(), "cgen.product_limit") {
		t.Fatalf("unrelated product payload escaped cgen raw gate: %v", err)
	}
}

func TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: strings.Repeat("x", core.MaxProductMetadataBytes+1)}}},
	}}}
	_, err := cgen.Emit(program)
	if err == nil || !strings.Contains(err.Error(), "cgen.product_limit") {
		t.Fatalf("unrelated product metadata escaped cgen raw gate: %v", err)
	}
}

func TestPhase40IllegalProductPayloadKindRefusesAtCgenBoundary(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductField: "field"}}},
	}}}
	_, err := cgen.Emit(program)
	if err == nil || !strings.Contains(err.Error(), "cgen.product_payload_kind") {
		t.Fatalf("illegal product payload kind escaped cgen boundary: %v", err)
	}
}

func TestPhase40CgenProductAdmissionIsLocalAndLoadBearing(t *testing.T) {
	program := phase40CProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
	program.ProductTypes[0].Fields[0].Type = "Bool"
	for _, entry := range []struct {
		name string
		emit func(core.Program) (string, error)
	}{
		{name: "Emit", emit: cgen.Emit},
		{name: "EmitNative", emit: cgen.EmitNative},
		{name: "EmitApplication", emit: cgen.EmitApplication},
	} {
		t.Run(entry.name, func(t *testing.T) {
			withGuard := cgen.SetPhase40ProductGuardFaultsForTest(true, false)
			_, guardedErr := entry.emit(program)
			withGuard()
			if guardedErr == nil || !strings.Contains(guardedErr.Error(), "cgen.product_declaration_invalid") {
				t.Fatalf("%s own raw product admission did not reject a forged field under upstream bypass: %v", entry.name, guardedErr)
			}
			withoutGuard := cgen.SetPhase40ProductGuardFaultsForTest(true, true)
			_, mutantErr := entry.emit(program)
			withoutGuard()
			if mutantErr != nil {
				t.Fatalf("%s direct raw boundary did not change when only its own product guard was disabled: %v", entry.name, mutantErr)
			}
		})
	}
}

func TestPhase40CgenAdmissionChecksProductOperandTypeFacts(t *testing.T) {
	program := phase40CProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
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
	withGuard := cgen.SetPhase40ProductGuardFaultsForTest(true, false)
	_, guardedErr := cgen.Emit(program)
	withGuard()
	if guardedErr == nil || !strings.Contains(guardedErr.Error(), "cgen.product_operation_invalid") {
		t.Fatalf("C emitter did not reject a product target whose type fact names Bool under upstream bypass: %v", guardedErr)
	}
	withoutGuard := cgen.SetPhase40ProductGuardFaultsForTest(true, true)
	_, mutantErr := cgen.Emit(program)
	withoutGuard()
	if mutantErr != nil {
		t.Fatalf("disabling only the owning product guard did not change the direct raw boundary outcome: %v", mutantErr)
	}
}

func TestPhase40CgenEmissionReservesOwningProductVisits(t *testing.T) {
	program := phase40CProgram(t, "let count = Count { value: input }\nlet answer = count.value\nanswer")
	localAdmission := cgen.ProductWorkAdmissionObservedForTest(program)
	if localAdmission <= 0 {
		t.Fatalf("local cgen admission did not expose a real bounded visit count: %d", localAdmission)
	}
	if _, err := cgen.Emit(program); err != nil {
		t.Fatalf("baseline product program failed emission: %v", err)
	}
	observed := cgen.Phase40ProductWorkObservedForTest()
	if observed <= localAdmission || observed > core.ProductWorkLimit(core.MaxProductRawCells) {
		t.Fatalf("C emitter did not charge its own indexing/emission visits after admission: observed=%d local=%d", observed, localAdmission)
	}
	setExact := cgen.SetPhase40ProductWorkLimitForTest(observed)
	if _, err := cgen.Emit(program); err != nil || cgen.Phase40ProductWorkObservedForTest() != observed {
		setExact()
		t.Fatalf("exact observed-work reservation failed: err=%v observed=%d want=%d", err, cgen.Phase40ProductWorkObservedForTest(), observed)
	}
	setExact()
	setShort := cgen.SetPhase40ProductWorkLimitForTest(observed - 1)
	_, err := cgen.Emit(program)
	setShort()
	if err == nil || !strings.Contains(err.Error(), "cgen.product_limit") || cgen.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Fatalf("one-visit-short emitter reservation did not stop at its reached guard: err=%v observed=%d want=%d", err, cgen.Phase40ProductWorkObservedForTest(), observed-1)
	}
}

func TestPhase40ProductCallResultReferenceCountsRawCellAtCgenBoundary(t *testing.T) {
	exact := phase40CgenProductCallResultRawProgram(0)
	cells, err := cgen.RawProductCellsForTest(exact)
	if err != nil || cells != core.MaxProductRawCells {
		t.Fatalf("exact cgen product-call raw boundary = (%d, %v), want (%d, nil)", cells, err, core.MaxProductRawCells)
	}
	withRawGate := cgen.SetPhase40ProductGuardFaultsForTest(true, false)
	_, exactErr := cgen.Emit(exact)
	withRawGate()
	if exactErr == nil || strings.Contains(exactErr.Error(), "cgen.product_limit") || cgen.Phase40ProductWorkObservedForTest() == 0 {
		t.Fatalf("exact raw count did not reach cgen's own product index: err=%v observed=%d", exactErr, cgen.Phase40ProductWorkObservedForTest())
	}
	t.Logf("raw call-result cell control: exact_cells=%d owning_index_visits=%d", cells, cgen.Phase40ProductWorkObservedForTest())

	over := phase40CgenProductCallResultRawProgram(1)
	cells, err = cgen.RawProductCellsForTest(over)
	if err == nil || !strings.Contains(err.Error(), "cgen.product_limit") || cells != 0 {
		t.Fatalf("one-over cgen product-call raw boundary = (%d, %v), want raw refusal", cells, err)
	}
	_, overErr := cgen.Emit(over)
	if overErr == nil || !strings.Contains(overErr.Error(), "cgen.product_limit") || cgen.Phase40ProductWorkObservedForTest() != 0 {
		t.Fatalf("one-over cgen call-result cell crossed the pre-index gate: err=%v observed=%d", overErr, cgen.Phase40ProductWorkObservedForTest())
	}
	t.Logf("raw call-result one-over: pre_index_visits=%d refused=true", cgen.Phase40ProductWorkObservedForTest())
}

func TestPhase40MalformedProductTypeFactIDsStopBeforeIndex(t *testing.T) {
	for _, testCase := range phase40MalformedProductTypeFactCases() {
		t.Run(testCase.name, func(t *testing.T) {
			cells, err := cgen.RawProductCellsForTest(testCase.program)
			if cells != 0 || err == nil {
				t.Fatalf("malformed product TypeFact passed raw preflight: cells=%d err=%v", cells, err)
			}
			_, err = cgen.Emit(testCase.program)
			if err == nil || cgen.Phase40ProductWorkObservedForTest() != 0 {
				t.Fatalf("malformed product TypeFact reached local indexing or escaped refusal: err=%v observed=%d", err, cgen.Phase40ProductWorkObservedForTest())
			}
			t.Logf("malformed product TypeFact rejected before local index: cells=%d observed=%d", cells, cgen.Phase40ProductWorkObservedForTest())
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

func phase40CgenProductCallResultRawProgram(extraFieldCells int) core.Program {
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

func TestPhase40CgenImportFanoutChargesEveryOwningPass(t *testing.T) {
	base := phase40CImportedProgram(t)
	fanout := phase40CProductImportFanout(base, 24)
	localBase := cgen.ProductWorkAdmissionObservedForTest(base)
	localFanout := cgen.ProductWorkAdmissionObservedForTest(fanout)
	if got, want := localFanout-localBase, 24*7; got != want {
		t.Errorf("local admission import fanout observed %d visits, want %d (raw cells, product index, both import visits)", got, want)
	}
	t.Logf("import fanout local admission: imports=24 observed_delta=%d expected_delta=168", localFanout-localBase)
	if _, err := cgen.Emit(base); err != nil {
		t.Fatalf("base imported cgen program failed: %v", err)
	}
	baseObserved := cgen.Phase40ProductWorkObservedForTest()
	if _, err := cgen.Emit(fanout); err != nil {
		t.Fatalf("import-fanout cgen program failed: %v", err)
	}
	observed := cgen.Phase40ProductWorkObservedForTest()
	if got, want := observed-baseObserved, 24*12; got != want {
		t.Errorf("cgen import fanout observed %d whole-entry visits, want %d", got, want)
	}
	setExact := cgen.SetPhase40ProductWorkLimitForTest(observed)
	_, exactErr := cgen.Emit(fanout)
	setExact()
	if exactErr != nil || cgen.Phase40ProductWorkObservedForTest() != observed {
		t.Errorf("exact import-fanout cgen reservation failed: err=%v observed=%d want=%d", exactErr, cgen.Phase40ProductWorkObservedForTest(), observed)
	}
	setShort := cgen.SetPhase40ProductWorkLimitForTest(observed - 1)
	_, shortErr := cgen.Emit(fanout)
	setShort()
	shortObserved := cgen.Phase40ProductWorkObservedForTest()
	if shortErr == nil || !strings.Contains(shortErr.Error(), "cgen.product_limit") || shortObserved >= observed {
		t.Errorf("one-short import-fanout cgen reservation missed its reached guard: err=%v observed=%d baseline=%d", shortErr, shortObserved, observed)
	}
	t.Logf("import fanout whole cgen entry: observed_delta=%d expected_delta=288 exact=%d one_short_observed=%d refused=%t", observed-baseObserved, observed, shortObserved, shortErr != nil)
}

func TestPhase40CgenManyUnusedProductsDoNotNeedAnUnchargedSizingPass(t *testing.T) {
	program := phase40CProgram(t, "input")
	for index := 0; index < 40; index++ {
		name := fmt.Sprintf("Unused%02d", index)
		program.ProductTypes = append(program.ProductTypes, core.ProductType{
			ID: "s1:phase40.cgen:record:" + name, Module: "phase40.cgen", Name: name,
			Fields: []core.ProductField{{Name: "value", Type: "U64"}},
		})
	}
	if _, err := cgen.Emit(program); err != nil {
		t.Fatalf("many-unused-product cgen program failed: %v", err)
	}
	observed := cgen.Phase40ProductWorkObservedForTest()
	sizingVisits := cgen.Phase40SerializationSizingVisitsForTest()
	rawCells, rawErr := cgen.RawProductCellsForTest(program)
	if rawErr != nil {
		t.Fatalf("many-unused-product raw fixture failed preflight: %v", rawErr)
	}
	workLimit := core.ProductWorkLimit(rawCells)
	if observed <= 0 || observed > workLimit {
		t.Fatalf("many-unused-product work escaped its 4*C+16 reservation: raw_cells=%d observed=%d limit=%d", rawCells, observed, workLimit)
	}
	setExact := cgen.SetPhase40ProductWorkLimitForTest(observed)
	_, exactErr := cgen.Emit(program)
	setExact()
	if exactErr != nil || cgen.Phase40ProductWorkObservedForTest() != observed {
		t.Errorf("exact many-unused-product reservation failed: err=%v observed=%d want=%d", exactErr, cgen.Phase40ProductWorkObservedForTest(), observed)
	}
	setShort := cgen.SetPhase40ProductWorkLimitForTest(observed - 1)
	_, shortErr := cgen.Emit(program)
	setShort()
	shortObserved := cgen.Phase40ProductWorkObservedForTest()
	if shortErr == nil || !strings.Contains(shortErr.Error(), "cgen.product_limit") || shortObserved >= observed {
		t.Errorf("one-short many-unused-product reservation missed its reached guard: err=%v observed=%d baseline=%d", shortErr, shortObserved, observed)
	}
	if sizingVisits != 0 {
		t.Errorf("cgen performed %d uncharged serialization sizing visits for unused products", sizingVisits)
	}
	t.Logf("unused product serialization: products=%d raw_cells=%d observed_work=%d limit=%d sizing_header_visits=%d", len(program.ProductTypes), rawCells, observed, workLimit, sizingVisits)
}

func phase40CProductImportFanout(program core.Program, count int) core.Program {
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
