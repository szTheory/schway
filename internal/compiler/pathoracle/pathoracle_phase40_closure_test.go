package pathoracle_test

import (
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
