package corevalidate_test

import (
	"strings"
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
	"github.com/szTheory/schway/internal/compiler/corevalidate"
)

func TestPhase40RawProductPayloadOnUnrelatedOperationRefusesBeforeClone(t *testing.T) {
	fields := make([]core.ProductFieldValue, core.MaxProductRawCells+1)
	program := core.Program{
		Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m",
		Functions: []core.Function{{ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{
			ID: "op", Kind: core.OpCopy, ProductID: "s1:m:record:R", ProductField: "field", ProductFields: fields,
		}}}}},
	}
	result := corevalidate.Validate(program)
	if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_limit" {
		t.Fatalf("unrelated product payload was not refused by the raw gate: %+v", result.Problems)
	}
	if corevalidate.Phase40ProductCloneReachedForTest() {
		t.Fatal("unrelated oversized product payload reached cloneProgram")
	}
}

func TestPhase40RawProductMetadataOnUnrelatedOperationIsCounted(t *testing.T) {
	program := core.Program{
		Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m",
		Functions: []core.Function{{ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{
			ID: "op", Kind: core.OpCopy, ProductID: strings.Repeat("x", core.MaxProductMetadataBytes+1),
		}}}}},
	}
	result := corevalidate.Validate(program)
	if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_limit" || corevalidate.Phase40ProductCloneReachedForTest() {
		t.Fatalf("unrelated oversized product metadata escaped the pre-clone gate: problems=%+v clone=%v", result.Problems, corevalidate.Phase40ProductCloneReachedForTest())
	}
}

func TestPhase40IllegalProductPayloadKindRefusesBeforeClone(t *testing.T) {
	program := core.Program{
		Schema: core.Schema1, Module: "m", ModuleID: "s1:m:module:m",
		Functions: []core.Function{{ID: "s1:m:function:f", Name: "f", Linear: &core.LinearBody{Operations: []core.LinearOperation{{
			ID: "op", Kind: core.OpCopy, ProductField: "field",
		}}}}},
	}
	result := corevalidate.Validate(program)
	if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_payload_kind_invalid" || corevalidate.Phase40ProductCloneReachedForTest() {
		t.Fatalf("illegal product payload kind was not refused before clone: problems=%+v clone=%v", result.Problems, corevalidate.Phase40ProductCloneReachedForTest())
	}
}

func TestPhase40ProductCallResultReferenceCountsRawCellBeforeClone(t *testing.T) {
	exact := phase40ProductCallResultRawProgram(0)
	cells, code := corevalidate.RawProductCellsForTest(exact)
	if code != "" || cells != core.MaxProductRawCells {
		t.Fatalf("exact product-call result raw boundary = (%d, %q), want (%d, empty)", cells, code, core.MaxProductRawCells)
	}
	t.Logf("raw call-result cell control: exact_cells=%d plus_one_cells=refused_before_clone", cells)
	result := corevalidate.Validate(exact)
	if !corevalidate.Phase40ProductCloneReachedForTest() {
		t.Fatalf("exact product-call result count stopped before clone: %+v", result.Problems)
	}
	t.Log("exact product-call result count reached clone=true")

	over := phase40ProductCallResultRawProgram(1)
	cells, code = corevalidate.RawProductCellsForTest(over)
	if cells != 0 || code != "core.product_limit" {
		t.Fatalf("one-over product-call result raw boundary = (%d, %q), want (0, core.product_limit)", cells, code)
	}
	result = corevalidate.Validate(over)
	if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_limit" || corevalidate.Phase40ProductCloneReachedForTest() {
		t.Fatalf("one-over product-call result reached clone or escaped the raw limit: %+v", result.Problems)
	}
	t.Logf("raw call-result one-over: clone_reached=%t code=%s", corevalidate.Phase40ProductCloneReachedForTest(), result.Problems[0].Code)
}

func TestPhase40MalformedProductTypeFactIDsStopBeforeClone(t *testing.T) {
	for _, testCase := range phase40MalformedProductTypeFactCases() {
		t.Run(testCase.name, func(t *testing.T) {
			cells, code := corevalidate.RawProductCellsForTest(testCase.program)
			if cells != 0 || code != "core.product_limit" {
				t.Fatalf("malformed product TypeFact passed raw preflight: cells=%d code=%q", cells, code)
			}
			result := corevalidate.Validate(testCase.program)
			if result.Valid || corevalidate.Phase40ProductCloneReachedForTest() || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_limit" {
				t.Fatalf("malformed product TypeFact reached clone or escaped refusal: valid=%t clone=%t problems=%+v", result.Valid, corevalidate.Phase40ProductCloneReachedForTest(), result.Problems)
			}
			t.Logf("malformed product TypeFact rejected before clone: cells=%d clone_reached=%t", cells, corevalidate.Phase40ProductCloneReachedForTest())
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

func phase40ProductCallResultRawProgram(extraFieldCells int) core.Program {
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

func TestPhase40ProductWorkLimitStopsValidate(t *testing.T) {
	program := phase40CoreProduct(t)
	if result := corevalidate.Validate(program); !result.Valid {
		t.Fatalf("baseline product program invalid: %+v", result.Problems)
	}
	restore := corevalidate.SetPhase40ProductWorkLimitForTest(1)
	defer restore()
	result := corevalidate.Validate(program)
	if result.Valid || len(result.Problems) == 0 || result.Problems[0].Code != "core.product_limit" {
		t.Fatalf("core validator did not enforce its lowered owning-work reservation: valid=%v problems=%+v", result.Valid, result.Problems)
	}
}

func TestPhase40ProductWorkIsChargedByValidationAndIndexing(t *testing.T) {
	program := phase40CoreProduct(t)
	baseline := corevalidate.Validate(program)
	if !baseline.Valid {
		t.Fatalf("baseline product program invalid: %+v", baseline.Problems)
	}
	observed := corevalidate.Phase40ProductWorkObservedForTest(baseline)
	if observed <= 0 || observed > core.ProductWorkLimit(core.MaxProductRawCells) {
		t.Fatalf("real product work observed=%d outside the documented bound", observed)
	}
	restoreExact := corevalidate.SetPhase40ProductWorkLimitForTest(observed)
	exact := corevalidate.Validate(program)
	restoreExact()
	if !exact.Valid || corevalidate.Phase40ProductWorkObservedForTest(exact) != observed {
		t.Fatalf("exact observed-work reservation refused: valid=%v observed=%d problems=%+v", exact.Valid, corevalidate.Phase40ProductWorkObservedForTest(exact), exact.Problems)
	}
	restoreShort := corevalidate.SetPhase40ProductWorkLimitForTest(observed - 1)
	over := corevalidate.Validate(program)
	restoreShort()
	if over.Valid || len(over.Problems) == 0 || over.Problems[0].Code != "core.product_limit" || corevalidate.Phase40ProductWorkObservedForTest(over) != observed-1 {
		t.Fatalf("one-visit-short real reservation did not stop at the reached gate: valid=%v observed=%d problems=%+v", over.Valid, corevalidate.Phase40ProductWorkObservedForTest(over), over.Problems)
	}
}
