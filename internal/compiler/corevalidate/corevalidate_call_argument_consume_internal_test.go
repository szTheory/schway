package corevalidate

import (
	"testing"

	"github.com/szTheory/schway/internal/compiler/core"
)

// TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities is 07-11
// Task 2 Test 4 (no shared implementation): consumeCallArgument's copy
// decision follows its OWN v.derive/deriveAbility re-derivation from
// types[operation.TypeID].Shape, never a producer-recorded
// TypeFact.Abilities list. This drives consumeCallArgument directly,
// same-package, rather than through corevalidate.Validate's full
// pipeline: a structurally-valid core.Program can never carry a
// TypeFact.Abilities list that disagrees with its own Shape (Validate's
// pre-existing core.ability_mismatch law, corevalidate.go, already
// enforces equality between the two), so a genuinely divergent input is
// unreachable end to end -- exactly checkCallTypeContract's own
// unreachable-from-a-valid-program precedent
// (corevalidate_call_type_internal_test.go). Byte's Shape structurally
// re-derives AbilityCopy regardless of what a hand-corrupted Abilities
// list says, proving the decision reads Shape, not the list.
func TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities(t *testing.T) {
	v := &validator{}
	sourceID := "s1:test:fn:caller:place:0"
	typeID := "s1:test:fn:caller:type:0"
	types := map[string]core.TypeFact{
		typeID: {
			ID:    typeID,
			Shape: core.TypeRef{Constructor: "Byte"},
			// Deliberately built WITHOUT core.AbilityCopy, as if a producer
			// had (wrongly) recorded Byte as non-copyable. Shape.Constructor
			// stays "Byte", so v.derive must still grant AbilityCopy.
			Abilities: []core.Ability{core.AbilityDrop, core.AbilityShare, core.AbilitySend, core.AbilityEscape},
		},
	}
	initialized := map[string]bool{sourceID: true}
	operation := core.LinearOperation{
		ID: "s1:test:fn:caller:op:0", Kind: core.OpCall, SourceID: sourceID,
		TargetID: "s1:test:fn:caller:place:1", TypeID: typeID,
	}

	if !v.consumeCallArgument(operation, typeID, types, initialized) {
		t.Fatalf("expected consumeCallArgument to succeed, got problems %+v", v.problems)
	}
	if !initialized[sourceID] {
		t.Fatal("expected a Byte argument to stay initialized (copied, not consumed) based on its OWN Shape-derived ability, ignoring the recorded Abilities list")
	}

	t.Run("U64-to-Bool-result", func(t *testing.T) {
		v := &validator{}
		sourceID := "s1:test:fn:cross:place:0"
		sourceTypeID := "s1:test:fn:cross:type:u64"
		resultTypeID := "s1:test:fn:cross:type:bool"
		types := map[string]core.TypeFact{
			sourceTypeID: {ID: sourceTypeID, Shape: core.TypeRef{Constructor: "U64"}, Abilities: []core.Ability{core.AbilityCopy}},
			resultTypeID: {ID: resultTypeID, Shape: core.TypeRef{Constructor: "Bool"}, Abilities: []core.Ability{core.AbilityCopy}},
		}
		initialized := map[string]bool{sourceID: true}
		operation := core.LinearOperation{
			ID: "s1:test:fn:cross:op:0", Kind: core.OpCall, SourceID: sourceID,
			TargetID: "s1:test:fn:cross:place:1", TypeID: resultTypeID,
		}
		if !v.consumeCallArgument(operation, sourceTypeID, types, initialized) {
			t.Fatalf("U64 argument to Bool result was refused: %+v", v.problems)
		}
		if !initialized[sourceID] {
			t.Fatal("expected the copyable U64 source to remain initialized for a Bool result")
		}
	})
}

// TestConsumeCallArgumentConsumesNonCopyableFromOwnShape is the
// non-copyable counterpart: a Buffer type fact whose Abilities list was
// (wrongly) recorded WITH core.AbilityCopy is still consumed, because
// Buffer's Shape structurally denies AbilityCopy regardless of the
// recorded list.
func TestConsumeCallArgumentConsumesNonCopyableFromOwnShape(t *testing.T) {
	v := &validator{}
	sourceID := "s1:test:fn:caller:place:0"
	typeID := "s1:test:fn:caller:type:0"
	types := map[string]core.TypeFact{
		typeID: {
			ID:        typeID,
			Shape:     core.TypeRef{Constructor: "Buffer"},
			Abilities: []core.Ability{core.AbilityCopy, core.AbilityShare},
		},
	}
	initialized := map[string]bool{sourceID: true}
	operation := core.LinearOperation{
		ID: "s1:test:fn:caller:op:0", Kind: core.OpCall, SourceID: sourceID,
		TargetID: "s1:test:fn:caller:place:1", TypeID: typeID,
	}

	if !v.consumeCallArgument(operation, typeID, types, initialized) {
		t.Fatalf("expected consumeCallArgument to succeed, got problems %+v", v.problems)
	}
	if initialized[sourceID] {
		t.Fatal("expected a Buffer argument to be consumed based on its OWN Shape-derived ability, ignoring a wrongly-recorded Abilities list")
	}
}

// TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType keeps
// the historical root name while pinning the current fail-closed boundary:
// a targetless OpCall is refused even when its source/result types differ.
// Unknown source facts are refused separately below. Positive cross-type
// calls are covered by the sibling U64-to-Bool subtest above.
func TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType(t *testing.T) {
	t.Run("targetless-cross-type-call", func(t *testing.T) {
		v := &validator{}
		sourceID := "s1:test:fn:caller:place:0"
		sourceTypeID := "s1:test:fn:caller:type:source"
		resultTypeID := "s1:test:fn:caller:type:result"
		types := map[string]core.TypeFact{
			sourceTypeID: {ID: sourceTypeID, Shape: core.TypeRef{Constructor: "U64"}, Abilities: []core.Ability{core.AbilityCopy}},
			resultTypeID: {ID: resultTypeID, Shape: core.TypeRef{Constructor: "Bool"}, Abilities: []core.Ability{core.AbilityCopy}},
		}
		initialized := map[string]bool{sourceID: true}
		operation := core.LinearOperation{
			ID: "s1:test:fn:caller:op:0", Kind: core.OpCall, SourceID: sourceID,
			TypeID: resultTypeID,
		}
		if v.consumeCallArgument(operation, sourceTypeID, types, initialized) {
			t.Fatal("expected targetless OpCall to be refused")
		}
		if len(v.problems) == 0 || v.problems[0].Code != "core.type_mismatch" {
			t.Fatalf("targetless OpCall problems=%+v, want core.type_mismatch", v.problems)
		}
		if !initialized[sourceID] {
			t.Fatal("expected refused targetless call to leave initialization untouched")
		}
	})
	t.Run("unknown-source", func(t *testing.T) {
		v := &validator{}
		sourceID := "s1:test:fn:caller:place:0"
		resultTypeID := "s1:test:fn:caller:type:result"
		types := map[string]core.TypeFact{
			resultTypeID: {ID: resultTypeID, Shape: core.TypeRef{Constructor: "Bool"}, Abilities: []core.Ability{core.AbilityCopy}},
		}
		initialized := map[string]bool{sourceID: true}
		operation := core.LinearOperation{
			ID: "s1:test:fn:caller:op:0", Kind: core.OpCall, SourceID: sourceID,
			TargetID: "s1:test:fn:caller:place:1", TypeID: resultTypeID,
		}
		if v.consumeCallArgument(operation, "s1:test:fn:caller:type:missing", types, initialized) {
			t.Fatal("expected call with an unknown source type to be refused")
		}
		if !initialized[sourceID] {
			t.Fatal("expected refused unknown-source call to leave initialization untouched")
		}
	})
}
