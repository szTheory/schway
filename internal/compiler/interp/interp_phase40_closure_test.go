package interp_test

import (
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
