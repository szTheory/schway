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
