package originvalidate_test

import (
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
