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
