package originvalidate_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/originvalidate"
)

func TestPhase40RawProductPayloadOnUnrelatedOperationRefuses(t *testing.T) {
	fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{
			ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields,
		}}},
	}}}
	problems := originvalidate.ValidatePublished(program)
	if len(problems) == 0 || problems[0].Code != "origin.product_limit" {
		t.Fatalf("unrelated product payload was not refused by origin raw gate: %+v", problems)
	}
}

func TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductField: strings.Repeat("x", core.MaxProductMetadataBytes+1)}}},
	}}}
	problems := originvalidate.ValidatePublished(program)
	if len(problems) == 0 || problems[0].Code != "origin.product_limit" {
		t.Fatalf("unrelated product metadata was not refused by origin raw gate: %+v", problems)
	}
}

func TestPhase40IllegalProductPayloadKindRefusesAtOriginBoundary(t *testing.T) {
	program := core.Program{Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m", Functions: []core.Function{{
		ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{ID: "op", Kind: core.OpCopy, ProductField: "field"}}},
	}}}
	problems := originvalidate.ValidatePublished(program)
	if len(problems) == 0 || problems[0].Code != "origin.product_payload_kind" {
		t.Fatalf("illegal product payload kind escaped origin boundary: %+v", problems)
	}
}

func TestPhase40ProductWorkUsesOriginValidatorVisits(t *testing.T) {
	program := phase40OriginProduct(t)
	if problems := originvalidate.ValidatePublished(program); len(problems) != 0 {
		t.Fatalf("baseline product program failed: %+v", problems)
	}
	observed := originvalidate.Phase40ProductWorkObservedForTest()
	if observed <= 0 || observed > core.ProductWorkLimit(core.MaxProductRawCells) {
		t.Fatalf("origin validator did not report bounded owning-code work: %d", observed)
	}
	setExact := originvalidate.SetPhase40ProductWorkLimitForTest(observed)
	if problems := originvalidate.ValidatePublished(program); len(problems) != 0 || originvalidate.Phase40ProductWorkObservedForTest() != observed {
		setExact()
		t.Fatalf("exact observed-work reservation failed: problems=%+v observed=%d want=%d", problems, originvalidate.Phase40ProductWorkObservedForTest(), observed)
	}
	setExact()
	setShort := originvalidate.SetPhase40ProductWorkLimitForTest(observed - 1)
	problems := originvalidate.ValidatePublished(program)
	setShort()
	if len(problems) == 0 || problems[0].Code != "origin.product_limit" || originvalidate.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Fatalf("one-visit-short origin reservation did not stop at its reached guard: problems=%+v observed=%d want=%d", problems, originvalidate.Phase40ProductWorkObservedForTest(), observed-1)
	}
}

func TestPhase40ProductCallResultReferenceCountsRawCellAtOriginBoundary(t *testing.T) {
	exact := phase40OriginProductCallResultRawProgram(0)
	cells, code := originvalidate.RawProductCellsForTest(exact)
	if code != "" || cells != core.MaxProductRawCells {
		t.Fatalf("exact origin product-call raw boundary = (%d, %q), want (%d, empty)", cells, code, core.MaxProductRawCells)
	}
	t.Logf("raw call-result cell control: exact_cells=%d", cells)
	_ = originvalidate.ValidatePublished(exact)
	if originvalidate.Phase40ProductWorkObservedForTest() == 0 {
		t.Fatal("exact raw count did not reach origin product indexing")
	}
	t.Logf("exact owning index visits=%d", originvalidate.Phase40ProductWorkObservedForTest())

	over := phase40OriginProductCallResultRawProgram(1)
	cells, code = originvalidate.RawProductCellsForTest(over)
	if cells != 0 || code != "raw product metadata or cells exceed the bound" {
		t.Fatalf("one-over origin product-call raw boundary = (%d, %q), want raw refusal", cells, code)
	}
	problems := originvalidate.ValidatePublished(over)
	if len(problems) == 0 || problems[0].Code != "origin.product_limit" || originvalidate.Phase40ProductWorkObservedForTest() != 0 {
		t.Fatalf("one-over origin call-result cell crossed the pre-index gate: problems=%+v observed=%d", problems, originvalidate.Phase40ProductWorkObservedForTest())
	}
	t.Logf("raw call-result one-over: pre_index_visits=%d refused=true", originvalidate.Phase40ProductWorkObservedForTest())
}

func TestPhase40MalformedProductTypeFactIDsStopBeforeIndex(t *testing.T) {
	for _, testCase := range phase40MalformedProductTypeFactCases() {
		t.Run(testCase.name, func(t *testing.T) {
			cells, code := originvalidate.RawProductCellsForTest(testCase.program)
			if cells != 0 || code == "" {
				t.Fatalf("malformed product TypeFact passed raw preflight: cells=%d code=%q", cells, code)
			}
			problems := originvalidate.ValidatePublished(testCase.program)
			if len(problems) == 0 || originvalidate.Phase40ProductWorkObservedForTest() != 0 {
				t.Fatalf("malformed product TypeFact reached local indexing or escaped refusal: problems=%+v observed=%d", problems, originvalidate.Phase40ProductWorkObservedForTest())
			}
			t.Logf("malformed product TypeFact rejected before local index: cells=%d observed=%d", cells, originvalidate.Phase40ProductWorkObservedForTest())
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

func phase40OriginProductCallResultRawProgram(extraFieldCells int) core.Program {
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

func TestPhase40OriginImportFanoutChargesEveryOwningPass(t *testing.T) {
	base := phase40ImportedOriginProduct(t)
	fanout := phase40OriginProductImportFanout(base, 24)
	if problems := originvalidate.ValidatePublished(base); len(problems) != 0 {
		t.Fatalf("base imported origin program failed: %+v", problems)
	}
	baseObserved := originvalidate.Phase40ProductWorkObservedForTest()
	if problems := originvalidate.ValidatePublished(fanout); len(problems) != 0 {
		t.Fatalf("import-fanout origin program failed: %+v", problems)
	}
	observed := originvalidate.Phase40ProductWorkObservedForTest()
	if got, want := observed-baseObserved, 24*7; got != want {
		t.Errorf("origin import fanout observed %d visits, want %d", got, want)
	}
	setExact := originvalidate.SetPhase40ProductWorkLimitForTest(observed)
	problems := originvalidate.ValidatePublished(fanout)
	setExact()
	if len(problems) != 0 || originvalidate.Phase40ProductWorkObservedForTest() != observed {
		t.Errorf("exact import-fanout origin reservation failed: problems=%+v observed=%d want=%d", problems, originvalidate.Phase40ProductWorkObservedForTest(), observed)
	}
	setShort := originvalidate.SetPhase40ProductWorkLimitForTest(observed - 1)
	problems = originvalidate.ValidatePublished(fanout)
	setShort()
	if len(problems) == 0 || problems[0].Code != "origin.product_limit" || originvalidate.Phase40ProductWorkObservedForTest() != observed-1 {
		t.Errorf("one-short import-fanout origin reservation missed its reached guard: problems=%+v observed=%d want=%d", problems, originvalidate.Phase40ProductWorkObservedForTest(), observed-1)
	}
	t.Logf("import fanout origin validator: observed_delta=%d expected_delta=168 exact=%d one_short_observed=%d refused=%t", observed-baseObserved, observed, originvalidate.Phase40ProductWorkObservedForTest(), len(problems) != 0)
}

func phase40OriginProductImportFanout(program core.Program, count int) core.Program {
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
