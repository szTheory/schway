package pathoracle_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/pathoracle"
)

func TestPhase40RawProductPayloadOnUnrelatedOperationRefuses(t *testing.T) {
	fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields}}},
	}}}
	err := pathoracle.ValidateLocalOwnerPaths(program)
	if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") {
		t.Fatalf("unrelated product payload escaped pathoracle raw gate: %v", err)
	}
}

func TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductID: strings.Repeat("x", core.MaxProductMetadataBytes+1)}}},
	}}}
	err := pathoracle.ValidateLocalOwnerPaths(program)
	if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") {
		t.Fatalf("unrelated product metadata escaped pathoracle raw gate: %v", err)
	}
}

func TestPhase40IllegalProductPayloadKindRefusesAtPathBoundary(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductField: "field"}}},
	}}}
	err := pathoracle.ValidateLocalOwnerPaths(program)
	if err == nil || !strings.Contains(err.Error(), "pathoracle.product_payload_kind") {
		t.Fatalf("illegal product payload kind escaped pathoracle boundary: %v", err)
	}
}

func TestPhase40ProductWorkUsesPathOracleVisits(t *testing.T) {
	program := phase40PathProgram(t, "let count = Count { value: input }\ncount", "Count")
	if err := pathoracle.ValidateLocalOwnerPaths(program); err != nil {
		t.Fatalf("baseline product program failed: %v", err)
	}
	observed := pathoracle.Phase40ProductWorkObservedForTest()
	if observed <= 0 || observed > core.ProductWorkLimit(core.MaxProductRawCells) {
		t.Fatalf("pathoracle did not report bounded owning-code work: %d", observed)
	}
	setExact := pathoracle.SetPhase40ProductWorkLimitForTest(observed)
	if err := pathoracle.ValidateLocalOwnerPaths(program); err != nil || pathoracle.Phase40ProductWorkObservedForTest() != observed {
		setExact()
		t.Fatalf("exact observed-work reservation failed: err=%v observed=%d want=%d", err, pathoracle.Phase40ProductWorkObservedForTest(), observed)
	}
	setExact()
	setShort := pathoracle.SetPhase40ProductWorkLimitForTest(observed - 1)
	err := pathoracle.ValidateLocalOwnerPaths(program)
	setShort()
	if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") || pathoracle.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Fatalf("one-visit-short pathoracle reservation did not stop at its reached guard: err=%v observed=%d want=%d", err, pathoracle.Phase40ProductWorkObservedForTest(), observed-1)
	}
}

func TestPhase40ProductCallResultReferenceCountsRawCellAtPathBoundary(t *testing.T) {
	exact := phase40PathProductCallResultRawProgram(0)
	cells, code := pathoracle.RawProductCellsForTest(exact)
	if code != "" || cells != core.MaxProductRawCells {
		t.Fatalf("exact path product-call raw boundary = (%d, %q), want (%d, empty)", cells, code, core.MaxProductRawCells)
	}
	t.Logf("raw call-result cell control: exact_cells=%d", cells)
	_ = pathoracle.ValidateLocalOwnerPaths(exact)
	if pathoracle.Phase40ProductWorkObservedForTest() == 0 {
		t.Fatal("exact raw count did not reach pathoracle product indexing")
	}
	t.Logf("exact owning index visits=%d", pathoracle.Phase40ProductWorkObservedForTest())

	over := phase40PathProductCallResultRawProgram(1)
	cells, code = pathoracle.RawProductCellsForTest(over)
	if cells != 0 || code != "raw product metadata or cells exceed the bound" {
		t.Fatalf("one-over path product-call raw boundary = (%d, %q), want raw refusal", cells, code)
	}
	err := pathoracle.ValidateLocalOwnerPaths(over)
	if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") || pathoracle.Phase40ProductWorkObservedForTest() != 0 {
		t.Fatalf("one-over path call-result cell crossed the pre-index gate: err=%v observed=%d", err, pathoracle.Phase40ProductWorkObservedForTest())
	}
	t.Logf("raw call-result one-over: pre_index_visits=%d refused=true", pathoracle.Phase40ProductWorkObservedForTest())
}

func TestPhase40MalformedProductTypeFactIDsStopBeforeIndex(t *testing.T) {
	for _, testCase := range phase40MalformedProductTypeFactCases() {
		t.Run(testCase.name, func(t *testing.T) {
			cells, code := pathoracle.RawProductCellsForTest(testCase.program)
			if cells != 0 || code == "" {
				t.Fatalf("malformed product TypeFact passed raw preflight: cells=%d code=%q", cells, code)
			}
			err := pathoracle.ValidateLocalOwnerPaths(testCase.program)
			if err == nil || pathoracle.Phase40ProductWorkObservedForTest() != 0 {
				t.Fatalf("malformed product TypeFact reached local indexing or escaped refusal: err=%v observed=%d", err, pathoracle.Phase40ProductWorkObservedForTest())
			}
			t.Logf("malformed product TypeFact rejected before local index: cells=%d observed=%d", cells, pathoracle.Phase40ProductWorkObservedForTest())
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

func phase40PathProductCallResultRawProgram(extraFieldCells int) core.Program {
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

func TestPhase40PathImportFanoutChargesEveryOwningPass(t *testing.T) {
	base := phase40PathImportedProgram(t)
	fanout := phase40PathProductImportFanout(base, 24)
	if err := pathoracle.ValidateLocalOwnerPaths(base); err != nil {
		t.Fatalf("base imported path program failed: %v", err)
	}
	baseObserved := pathoracle.Phase40ProductWorkObservedForTest()
	if err := pathoracle.ValidateLocalOwnerPaths(fanout); err != nil {
		t.Fatalf("import-fanout path program failed: %v", err)
	}
	observed := pathoracle.Phase40ProductWorkObservedForTest()
	if got, want := observed-baseObserved, 24*7; got != want {
		t.Errorf("path import fanout observed %d visits, want %d", got, want)
	}
	setExact := pathoracle.SetPhase40ProductWorkLimitForTest(observed)
	err := pathoracle.ValidateLocalOwnerPaths(fanout)
	setExact()
	if err != nil || pathoracle.Phase40ProductWorkObservedForTest() != observed {
		t.Errorf("exact import-fanout path reservation failed: err=%v observed=%d want=%d", err, pathoracle.Phase40ProductWorkObservedForTest(), observed)
	}
	setShort := pathoracle.SetPhase40ProductWorkLimitForTest(observed - 1)
	err = pathoracle.ValidateLocalOwnerPaths(fanout)
	setShort()
	if err == nil || !strings.Contains(err.Error(), "pathoracle.product_limit") || pathoracle.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Errorf("one-short import-fanout path reservation missed its reached guard: err=%v observed=%d want=%d", err, pathoracle.Phase40ProductWorkObservedForTest(), observed-1)
	}
	t.Logf("import fanout path validator: observed_delta=%d expected_delta=168 exact=%d one_short_observed=%d refused=%t", observed-baseObserved, observed, pathoracle.Phase40ProductWorkObservedForTest(), err != nil)
}

func phase40PathProductImportFanout(program core.Program, count int) core.Program {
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
