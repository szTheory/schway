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
