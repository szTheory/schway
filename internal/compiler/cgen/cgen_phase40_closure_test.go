package cgen_test

import (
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
