#!/usr/bin/env node
'use strict';

// Synthetic fixtures prove validator consistency only. They never substitute
// for real bounded Go JSON captures or independent review/security/audit work.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const crypto = require('node:crypto');
const { spawnSync } = require('node:child_process');
const { validateClosure } = require('./372-check-closure.cjs');

// This manifest is fixed test data, intentionally duplicated from source-owned
// declarations so a gate edit cannot teach its own fixture new expectations.
const FIXTURE_MANIFEST = {
  "fixed": [
    ".planning/milestones/M006-REQUIREMENTS.md",
    ".planning/phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-08-SUMMARY.md",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-01-PLAN.md",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-02-PLAN.md",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-03-PLAN.md",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-04-PLAN.md",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-05-PLAN.md",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-HOSTED-FAILURE-INPUT.json",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/372-check-closure.cjs",
    ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/372-check-closure.test.cjs",
    "cmd/schway/main_exitcode_test.go",
    "cmd/schway/main_phase37_guide_test.go",
    "examples/checksum/adler32.schway",
    "internal/compiler/cgen/cgen_phase36_test.go",
    "internal/compiler/check/check_blame_test.go",
    "internal/compiler/check/check_ordering_stability_test.go",
    "internal/compiler/check/check_phase35_baseline_test.go",
    "internal/compiler/check/check_phase36_scalar_calls_test.go",
    "internal/compiler/corevalidate/corevalidate.go",
    "internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go",
    "internal/compiler/corevalidate/corevalidate_test.go",
    "internal/compiler/interp/interp_phase37_test.go",
    "internal/compiler/native/native_phase31_controls_test.go",
    "internal/compiler/native/native_phase37_filebytes_test.go",
    "internal/compiler/native/native_test.go",
    "internal/compiler/session/session.go",
    "internal/compiler/session/session_peer_gate_test.go",
    "internal/compiler/session/session_phase272_scalar_test.go",
    "internal/compiler/session/session_phase28_manifest_test.go",
    "internal/compiler/session/session_phase30_gate_test.go",
    "internal/compiler/session/session_phase30_modules_test.go",
    "internal/compiler/session/session_phase30_prechange_test.go",
    "internal/compiler/session/session_phase31_move_test.go",
    "internal/compiler/session/session_phase34_prechange_test.go",
    "internal/compiler/session/session_phase35_peer_mutation_test.go",
    "internal/compiler/session/session_phase35_prechange_test.go",
    "internal/compiler/session/session_phase35_admission_mutation_test.go",
    "internal/compiler/session/session_phase36_calls_test.go",
    "internal/compiler/session/session_phase36_peer_mutation_test.go",
    "internal/compiler/session/session_phase36_prechange_test.go",
    "internal/compiler/session/session_phase36_byteview_test.go",
    "internal/compiler/session/session_phase371_compatibility_test.go",
    "internal/compiler/session/session_phase38_receipts_test.go",
    "internal/compiler/session/session_phase7_export_test.go",
    "internal/compiler/session/session_test.go",
    "internal/compiler/session/witness_registry_test.go",
    "internal/compiler/syntax/parser_phase35_baseline_test.go",
    "internal/compiler/syntax/syntax_phase30_internal_test.go",
    "internal/compiler/syntax/syntax_test.go",
    "internal/compiler/testsupport/crc32_oracle.go",
    "testdata/phase28/entry-exit-class-manifest.json",
    "testdata/phase30/prechange-corpus.json",
    "testdata/phase371/compatibility-amendments.json",
    "testdata/phase371/pre-emitter-census.json"
  ],
  "codePaths": [
    "cmd",
    "internal",
    "examples",
    "native",
    "scripts",
    "testdata",
    "go.mod",
    ".github/workflows/ci.yml"
  ],
  "hostedHash": "7529a497cc6cd7be1efbc448a414df3823278884cc8bdf039e0bfb3300b368d1",
  "captures": {
    "01-cli": {
      "package": "./cmd/schway",
      "selector": "^TestAppVerifySourceRefusalExitsInvalid$",
      "inputs": [
        "cmd/schway/main_exitcode_test.go"
      ],
      "names": [
        "TestAppVerifySourceRefusalExitsInvalid",
        "TestAppVerifySourceRefusalExitsInvalid/corevalidate",
        "TestAppVerifySourceRefusalExitsInvalid/entry_ambiguous",
        "TestAppVerifySourceRefusalExitsInvalid/capacity_stays_3"
      ]
    },
    "01-check": {
      "package": "./internal/compiler/check",
      "selector": "^(TestBlameMovesNoPrimarySpanToday|TestInterproceduralDiagnosticOrderingStability)$",
      "inputs": [
        "internal/compiler/check/check_blame_test.go",
        "internal/compiler/check/check_ordering_stability_test.go"
      ],
      "names": [
        "TestBlameMovesNoPrimarySpanToday",
        "TestInterproceduralDiagnosticOrderingStability",
        "TestInterproceduralDiagnosticOrderingStability/successor_discriminates"
      ]
    },
    "01-syntax": {
      "package": "./internal/compiler/syntax",
      "selector": "^(TestGeneratedLinearRoundTrips|TestGeneratedBranchBodiesRoundTrip|TestPhase30ImportPathSyntaxRefused|TestPhase372SemanticProjectionDiscriminatesOrder)$",
      "inputs": [
        "internal/compiler/syntax/syntax_phase30_internal_test.go",
        "internal/compiler/syntax/syntax_test.go"
      ],
      "names": [
        "TestPhase30ImportPathSyntaxRefused",
        "TestPhase30ImportPathSyntaxRefused/dotdot",
        "TestPhase30ImportPathSyntaxRefused/absolute",
        "TestPhase30ImportPathSyntaxRefused/slash",
        "TestPhase30ImportPathSyntaxRefused/quoted",
        "TestPhase30ImportPathSyntaxRefused/a_form_admits_only_its_own_shape",
        "TestGeneratedLinearRoundTrips",
        "TestGeneratedBranchBodiesRoundTrip",
        "TestPhase372SemanticProjectionDiscriminatesOrder",
        "TestPhase372SemanticProjectionDiscriminatesOrder/binding_order",
        "TestPhase372SemanticProjectionDiscriminatesOrder/arm_order",
        "TestPhase372SemanticProjectionDiscriminatesOrder/terminal_arm_order"
      ]
    },
    "02-core": {
      "package": "./internal/compiler/corevalidate",
      "selector": "^(TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities|TestConsumeCallArgumentConsumesNonCopyableFromOwnShape|TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType|TestCoreValidationWorkSeries|TestAcyclicChainsStillValidateUnderCycleGuard|TestCyclicOkEdgeChainRefusedNotHung|TestPhase36RawCallShapeAndFreshness|TestPhase36RawCallRefusalRemovalControls)$",
      "inputs": [
        "internal/compiler/corevalidate/corevalidate.go",
        "internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go",
        "internal/compiler/corevalidate/corevalidate_test.go"
      ],
      "names": [
        "TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities",
        "TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities/U64-to-Bool-result",
        "TestConsumeCallArgumentConsumesNonCopyableFromOwnShape",
        "TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType",
        "TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType/targetless-cross-type-call",
        "TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType/unknown-source",
        "TestPhase36RawCallShapeAndFreshness",
        "TestPhase36RawCallRefusalRemovalControls",
        "TestPhase36RawCallRefusalRemovalControls/U64-to-U64_argument_type",
        "TestPhase36RawCallRefusalRemovalControls/U64-to-U64_result_type",
        "TestPhase36RawCallRefusalRemovalControls/U64-to-Bool_argument_type",
        "TestPhase36RawCallRefusalRemovalControls/U64-to-Bool_result_type",
        "TestPhase36RawCallRefusalRemovalControls/Bool-to-U64_argument_type",
        "TestPhase36RawCallRefusalRemovalControls/Bool-to-U64_result_type",
        "TestPhase36RawCallRefusalRemovalControls/Bool-to-Bool_argument_type",
        "TestPhase36RawCallRefusalRemovalControls/Bool-to-Bool_result_type",
        "TestPhase36RawCallRefusalRemovalControls/missing_callee",
        "TestPhase36RawCallRefusalRemovalControls/unknown_callee",
        "TestPhase36RawCallRefusalRemovalControls/missing_source",
        "TestPhase36RawCallRefusalRemovalControls/missing_target",
        "TestPhase36RawCallRefusalRemovalControls/extra_right_field",
        "TestPhase36RawCallRefusalRemovalControls/extra_mutable-store_field",
        "TestPhase36RawCallRefusalRemovalControls/extra_foreign_contract",
        "TestPhase36RawCallRefusalRemovalControls/extra_fallible_edge",
        "TestPhase36RawCallRefusalRemovalControls/Unit_result",
        "TestPhase36RawCallRefusalRemovalControls/ByteView_result",
        "TestPhase36RawCallRefusalRemovalControls/resource_result",
        "TestPhase36RawCallRefusalRemovalControls/target_freshness/prior_constant",
        "TestPhase36RawCallRefusalRemovalControls/target_freshness/prior_copy",
        "TestPhase36RawCallRefusalRemovalControls/target_freshness/prior_mutable_store",
        "TestCoreValidationWorkSeries",
        "TestCyclicOkEdgeChainRefusedNotHung",
        "TestAcyclicChainsStillValidateUnderCycleGuard"
      ]
    },
    "02-r1b": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase272R1bScalarFirstLetThenCallCharacterization$",
      "inputs": [
        "internal/compiler/session/session_phase272_scalar_test.go"
      ],
      "names": [
        "TestPhase272R1bScalarFirstLetThenCallCharacterization",
        "TestPhase272R1bScalarFirstLetThenCallCharacterization/scalar-first-then-call",
        "TestPhase272R1bScalarFirstLetThenCallCharacterization/u64-argument-bool-result",
        "TestPhase272R1bScalarFirstLetThenCallCharacterization/nearest-two-argument-refusal"
      ]
    },
    "02-peer": {
      "package": "./internal/compiler/session",
      "selector": "^TestCheckCommandPeerConsultMutationKilled$/^(core-skipped-mutated-program-is-unsafe-pass|core-enabled-mutated-program-is-core-operation-order-refusal|restored-source-clean-pass)$",
      "inputs": [
        "internal/compiler/session/session_peer_gate_test.go"
      ],
      "names": [
        "TestCheckCommandPeerConsultMutationKilled",
        "TestCheckCommandPeerConsultMutationKilled/core-skipped-mutated-program-is-unsafe-pass",
        "TestCheckCommandPeerConsultMutationKilled/core-enabled-mutated-program-is-core-operation-order-refusal",
        "TestCheckCommandPeerConsultMutationKilled/restored-source-clean-pass"
      ]
    },
    "02-modules": {
      "package": "./internal/compiler/session",
      "selector": "^(TestPhase30GateUnitConsumerInventory|TestPhase30ErrorsNeverLeakAbsolutePaths|TestPhase34ImportedDiagnosticPresentation|TestPhase34PresentationUsesCapturedSource)$",
      "inputs": [
        "internal/compiler/session/session_phase30_gate_test.go",
        "internal/compiler/session/session_phase30_modules_test.go"
      ],
      "names": [
        "TestPhase30GateUnitConsumerInventory",
        "TestPhase30GateUnitConsumerInventory/negative-control",
        "TestPhase30ErrorsNeverLeakAbsolutePaths",
        "TestPhase30ErrorsNeverLeakAbsolutePaths/not-found",
        "TestPhase30ErrorsNeverLeakAbsolutePaths/path-mismatch",
        "TestPhase30ErrorsNeverLeakAbsolutePaths/import-cycle",
        "TestPhase30ErrorsNeverLeakAbsolutePaths/symlink",
        "TestPhase30ErrorsNeverLeakAbsolutePaths/control-format-error-text",
        "TestPhase34ImportedDiagnosticPresentation",
        "TestPhase34PresentationUsesCapturedSource",
        "TestPhase34PresentationUsesCapturedSource/path_mismatch_and_nested_effective_units",
        "TestPhase34PresentationUsesCapturedSource/origin_peer_and_synthetic_nested_spans"
      ]
    },
    "02-loader": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase30CheckFileThroughLoader$/^(no-import-bytes-identical|semantic-field-change-is-detected)$",
      "inputs": [
        "internal/compiler/session/session_phase30_modules_test.go"
      ],
      "names": [
        "TestPhase30CheckFileThroughLoader",
        "TestPhase30CheckFileThroughLoader/no-import-bytes-identical",
        "TestPhase30CheckFileThroughLoader/semantic-field-change-is-detected"
      ]
    },
    "02-census": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase30SameBareNameTwoModules$/^census-pathoracle$",
      "inputs": [
        "internal/compiler/session/session_phase30_modules_test.go"
      ],
      "names": [
        "TestPhase30SameBareNameTwoModules",
        "TestPhase30SameBareNameTwoModules/census-pathoracle"
      ]
    },
    "03-guide": {
      "package": "./cmd/schway",
      "selector": "^TestPhase37GuideParserNegativeControls$/^untracked-helper-is-excluded$",
      "inputs": [
        "cmd/schway/main_phase37_guide_test.go"
      ],
      "names": [
        "TestPhase37GuideParserNegativeControls",
        "TestPhase37GuideParserNegativeControls/untracked-helper-is-excluded"
      ]
    },
    "03-checker": {
      "package": "./internal/compiler/check",
      "selector": "^TestPhase35NumericPolicyBaseline$",
      "inputs": [
        "internal/compiler/check/check_phase35_baseline_test.go"
      ],
      "names": [
        "TestPhase35NumericPolicyBaseline"
      ]
    },
    "03-parser": {
      "package": "./internal/compiler/syntax",
      "selector": "^TestPhase35NestedIndexBaseline$",
      "inputs": [
        "internal/compiler/syntax/parser_phase35_baseline_test.go"
      ],
      "names": [
        "TestPhase35NestedIndexBaseline"
      ]
    },
    "03-session": {
      "package": "./internal/compiler/session",
      "selector": "^(TestPhase371CompatibilityAmendmentControls|TestPhase38WorkflowFailureControls)$",
      "inputs": [
        "internal/compiler/session/session_phase371_compatibility_test.go",
        "internal/compiler/session/session_phase38_receipts_test.go"
      ],
      "names": [
        "TestPhase371CompatibilityAmendmentControls",
        "TestPhase371CompatibilityAmendmentControls/missing",
        "TestPhase371CompatibilityAmendmentControls/duplicate",
        "TestPhase371CompatibilityAmendmentControls/extra",
        "TestPhase371CompatibilityAmendmentControls/wrong-path",
        "TestPhase371CompatibilityAmendmentControls/wrong-route",
        "TestPhase371CompatibilityAmendmentControls/stale-source",
        "TestPhase371CompatibilityAmendmentControls/stale-core",
        "TestPhase371CompatibilityAmendmentControls/stale-old-c",
        "TestPhase371CompatibilityAmendmentControls/wrong-expected-digest",
        "TestPhase371CompatibilityAmendmentControls/wrong-anchor",
        "TestPhase371CompatibilityAmendmentControls/wrong-offset",
        "TestPhase371CompatibilityAmendmentControls/wrong-anchor-count",
        "TestPhase371CompatibilityAmendmentControls/wrong-delta",
        "TestPhase371CompatibilityAmendmentControls/unrelated-post-bytes",
        "TestPhase371CompatibilityAmendmentControls/repeated-anchor",
        "TestPhase38WorkflowFailureControls"
      ]
    },
    "03-guard": {
      "package": "./internal/compiler/native",
      "selector": "^(TestSourceNeverSpawnsUnboundedProcesses|TestSpawnGuardCatchesKnownEvasions)$",
      "inputs": [
        "internal/compiler/native/native_test.go"
      ],
      "names": [
        "TestSourceNeverSpawnsUnboundedProcesses",
        "TestSpawnGuardCatchesKnownEvasions",
        "TestSpawnGuardCatchesKnownEvasions/context-free_constructor_with_plain_buffers",
        "TestSpawnGuardCatchesKnownEvasions/merged-output_helper",
        "TestSpawnGuardCatchesKnownEvasions/pipe_read_with_no_limit",
        "TestSpawnGuardCatchesKnownEvasions/aliased_constructor",
        "TestSpawnGuardCatchesKnownEvasions/bare_exec.Command_is_still_caught",
        "TestSpawnGuardCatchesKnownEvasions/an_honestly_bounded_spawn_does_not_fire"
      ]
    },
    "03-intent": {
      "package": "./internal/compiler/check",
      "selector": "^TestPhase36CallSourceIntentControls$",
      "inputs": [
        "internal/compiler/check/check_phase36_scalar_calls_test.go"
      ],
      "names": [
        "TestPhase36CallSourceIntentControls",
        "TestPhase36CallSourceIntentControls/argument",
        "TestPhase36CallSourceIntentControls/result"
      ]
    },
    "04-native": {
      "package": "./internal/compiler/native",
      "selector": "^TestPhase31ControlInventory$",
      "inputs": [
        "internal/compiler/native/native_phase31_controls_test.go"
      ],
      "names": [
        "TestPhase31ControlInventory",
        "TestPhase31ControlInventory/armed"
      ]
    },
    "04-session": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase31MovedLibraryIdentity$",
      "inputs": [
        "internal/compiler/session/session_phase31_move_test.go",
        "examples/checksum/adler32.schway"
      ],
      "names": [
        "TestPhase31MovedLibraryIdentity",
        "TestPhase31MovedLibraryIdentity/non-inert",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/wrong-shift-15",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/wrong-shift-17",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/unrelated-byte",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/ambiguous-old-anchor",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/missing-old-anchor"
      ]
    },
    "04-phase28": {
      "package": "./internal/compiler/session",
      "selector": "^(TestPhase28EntryExitClassManifest|TestPhase28EntryExitClassManifestIsNotInert)$",
      "inputs": [
        "internal/compiler/session/session_phase28_manifest_test.go",
        "testdata/phase28/entry-exit-class-manifest.json",
        ".planning/milestones/M006-REQUIREMENTS.md",
        ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-04-PLAN.md"
      ],
      "names": [
        "TestPhase28EntryExitClassManifest",
        "TestPhase28EntryExitClassManifestIsNotInert",
        "TestPhase28EntryExitClassManifestIsNotInert/mutated-class",
        "TestPhase28EntryExitClassManifestIsNotInert/retired-observed-again",
        "TestPhase28EntryExitClassManifestIsNotInert/unretired-missing",
        "TestPhase28EntryExitClassManifestIsNotInert/new-entry-amendment-removal",
        "TestPhase28EntryExitClassManifestIsNotInert/class-successor-amendment-removal",
        "TestPhase28EntryExitClassManifestIsNotInert/new-entry-class-corruption",
        "TestPhase28EntryExitClassManifestIsNotInert/new-entry-shape-corruption",
        "TestPhase28EntryExitClassManifestIsNotInert/class-successor-class-corruption",
        "TestPhase28EntryExitClassManifestIsNotInert/class-successor-shape-corruption"
      ]
    },
    "04-phase30": {
      "package": "./internal/compiler/session",
      "selector": "^(TestPhase30PreChangeGolden|TestPhase30PreChangeGoldenIsNotInert|TestPhase371CompatibilityAmendmentControls)$",
      "inputs": [
        "internal/compiler/session/session_phase30_prechange_test.go",
        "internal/compiler/session/session_phase371_compatibility_test.go",
        "testdata/phase30/prechange-corpus.json",
        "testdata/phase371/compatibility-amendments.json",
        "testdata/phase371/pre-emitter-census.json",
        ".planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-04-PLAN.md",
        ".planning/phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-08-SUMMARY.md"
      ],
      "names": [
        "TestPhase371CompatibilityAmendmentControls",
        "TestPhase371CompatibilityAmendmentControls/missing",
        "TestPhase371CompatibilityAmendmentControls/duplicate",
        "TestPhase371CompatibilityAmendmentControls/extra",
        "TestPhase371CompatibilityAmendmentControls/wrong-path",
        "TestPhase371CompatibilityAmendmentControls/wrong-route",
        "TestPhase371CompatibilityAmendmentControls/stale-source",
        "TestPhase371CompatibilityAmendmentControls/stale-core",
        "TestPhase371CompatibilityAmendmentControls/stale-old-c",
        "TestPhase371CompatibilityAmendmentControls/wrong-expected-digest",
        "TestPhase371CompatibilityAmendmentControls/wrong-anchor",
        "TestPhase371CompatibilityAmendmentControls/wrong-offset",
        "TestPhase371CompatibilityAmendmentControls/wrong-anchor-count",
        "TestPhase371CompatibilityAmendmentControls/wrong-delta",
        "TestPhase371CompatibilityAmendmentControls/unrelated-post-bytes",
        "TestPhase371CompatibilityAmendmentControls/repeated-anchor",
        "TestPhase30PreChangeGolden",
        "TestPhase30PreChangeGoldenIsNotInert",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-path",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-field",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-source",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-old-value",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-new-value",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/removed-successor",
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/duplicate-successor",
        "TestPhase30PreChangeGoldenIsNotInert/unrelated-field-remains-pinned",
        "TestPhase30PreChangeGoldenIsNotInert/format-change-stale",
        "TestPhase30PreChangeGoldenIsNotInert/retired-observed-again"
      ]
    },
    "05-producer": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase38ProducerInventoryControls$/^(go-unavailable|go-available)$",
      "inputs": [
        "internal/compiler/session/session_phase38_receipts_test.go"
      ],
      "names": [
        "TestPhase38ProducerInventoryControls",
        "TestPhase38ProducerInventoryControls/go-unavailable",
        "TestPhase38ProducerInventoryControls/go-available"
      ]
    },
    "05-final": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase38FinalCandidateControls$/^(workspace-config-commit-and-restore|planning-descendant-reports-actual-candidate)$",
      "inputs": [
        "internal/compiler/session/session_phase38_receipts_test.go"
      ],
      "names": [
        "TestPhase38FinalCandidateControls",
        "TestPhase38FinalCandidateControls/planning-descendant-reports-actual-candidate",
        "TestPhase38FinalCandidateControls/workspace-config-commit-and-restore"
      ]
    },
    "05-freeze": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase38FreezeCommitConfigControls$",
      "inputs": [
        "internal/compiler/session/session_phase38_receipts_test.go"
      ],
      "names": [
        "TestPhase38FreezeCommitConfigControls",
        "TestPhase38FreezeCommitConfigControls/unchanged-history",
        "TestPhase38FreezeCommitConfigControls/planning-only-merge",
        "TestPhase38FreezeCommitConfigControls/ordinary-freeze-commit",
        "TestPhase38FreezeCommitConfigControls/merge-freeze-commit"
      ]
    },
    "05-worktree": {
      "package": "./internal/compiler/session",
      "selector": "^TestPhase38FreezeWorktreeControls$/^(workspace-config-baselines-and-controls|clean-source-and-planning-descendant)$",
      "inputs": [
        "internal/compiler/session/session_phase38_receipts_test.go"
      ],
      "names": [
        "TestPhase38FreezeWorktreeControls",
        "TestPhase38FreezeWorktreeControls/clean-source-and-planning-descendant",
        "TestPhase38FreezeWorktreeControls/workspace-config-baselines-and-controls"
      ]
    },
    "05-suppression": {
      "package": "./internal/compiler/session",
      "selector": "^(TestNoSuppressionOutlivesItsWitness|TestSuppressionWitnessGuardIsNotInert|TestSuppressionWitnessOnlyInStringLiteralIsFound|TestDebtRegisterWitnessGrammarIsClosed)$",
      "inputs": [
        "internal/compiler/session/session_test.go",
        "internal/compiler/session/witness_registry_test.go",
        "internal/compiler/native/native_phase37_filebytes_test.go",
        "internal/compiler/testsupport/crc32_oracle.go"
      ],
      "names": [
        "TestNoSuppressionOutlivesItsWitness",
        "TestSuppressionWitnessGuardIsNotInert",
        "TestSuppressionWitnessGuardIsNotInert/reason-free_skip_in_a_copied_package",
        "TestSuppressionWitnessGuardIsNotInert/flipped_callsite_count_in_a_copied_register",
        "TestSuppressionWitnessGuardIsNotInert/neutralized_probe_produces_an_unexpected_pass",
        "TestSuppressionWitnessGuardIsNotInert/build_constraint_outside_the_allowlist",
        "TestSuppressionWitnessOnlyInStringLiteralIsFound",
        "TestDebtRegisterWitnessGrammarIsClosed",
        "TestDebtRegisterWitnessGrammarIsClosed/probe_token_naming_an_existing_test_passes",
        "TestDebtRegisterWitnessGrammarIsClosed/probe_token_naming_a_nonexistent_test_fails",
        "TestDebtRegisterWitnessGrammarIsClosed/callsite_token_with_correct_symbol_and_count_passes",
        "TestDebtRegisterWitnessGrammarIsClosed/callsite_token_with_wrong_count_fails",
        "TestDebtRegisterWitnessGrammarIsClosed/callsite_token_naming_a_nonexistent_symbol_fails_as_missing,_not_as_a_count_of_zero",
        "TestDebtRegisterWitnessGrammarIsClosed/escape_token_resolving_in_the_closed_registry_with_a_resolving_probe_passes",
        "TestDebtRegisterWitnessGrammarIsClosed/escape_token_absent_from_the_closed_registry_fails",
        "TestDebtRegisterWitnessGrammarIsClosed/env_token_in_the_closed_set_is_declared,_never_closes,_and_is_explicitly_not_debt",
        "TestDebtRegisterWitnessGrammarIsClosed/env_token_outside_the_closed_set_fails",
        "TestDebtRegisterWitnessGrammarIsClosed/authorized_device_token_passes_for_the_actual_ModeDevice_capability_check",
        "TestDebtRegisterWitnessGrammarIsClosed/invented_device_token_fails",
        "TestDebtRegisterWitnessGrammarIsClosed/free_text_fails_even_though_non-empty",
        "TestDebtRegisterWitnessGrammarIsClosed/a_bare_phase_identifier_is_never_a_witness",
        "TestDebtRegisterWitnessGrammarIsClosed/several_comma-separated_witnesses_pass_only_when_all_hold",
        "TestDebtRegisterWitnessGrammarIsClosed/a_row_graded_below_the_satisfying_bar_with_an_empty_witness_cell_fails_unless_withdrawn",
        "TestDebtRegisterWitnessGrammarIsClosed/a_row_graded_at_or_above_the_satisfying_bar_may_declare_Witness_n/a",
        "TestDebtRegisterWitnessGrammarIsClosed/DEFINED_is_the_no-claim_floor_and_needs_no_witness_even_when_not_withdrawn"
      ]
    }
  },
  "roots": {
    "TestAcyclicChainsStillValidateUnderCycleGuard": [
      "02.1",
      "internal/compiler/corevalidate/corevalidate_test.go",
      "02-core",
      "full",
      [
        "TestCyclicOkEdgeChainRefusedNotHung"
      ]
    ],
    "TestAppVerifySourceRefusalExitsInvalid": [
      "01.1",
      "cmd/schway/main_exitcode_test.go",
      "01-cli",
      "full",
      [
        "TestAppVerifySourceRefusalExitsInvalid/corevalidate",
        "TestAppVerifySourceRefusalExitsInvalid/entry_ambiguous"
      ]
    ],
    "TestBlameMovesNoPrimarySpanToday": [
      "01.1",
      "internal/compiler/check/check_blame_test.go",
      "01-check",
      "full",
      [
        "TestInterproceduralDiagnosticOrderingStability/successor_discriminates"
      ]
    ],
    "TestCheckCommandPeerConsultMutationKilled": [
      "02.2",
      "internal/compiler/session/session_peer_gate_test.go",
      "02-peer",
      "full",
      [
        "TestCheckCommandPeerConsultMutationKilled/core-skipped-mutated-program-is-unsafe-pass",
        "TestCheckCommandPeerConsultMutationKilled/core-enabled-mutated-program-is-core-operation-order-refusal",
        "TestCheckCommandPeerConsultMutationKilled/restored-source-clean-pass"
      ]
    ],
    "TestConsumeCallArgumentConsumesNonCopyableFromOwnShape": [
      "02.1",
      "internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go",
      "02-core",
      "full",
      [
        "TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType/targetless-cross-type-call"
      ]
    ],
    "TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities": [
      "02.1",
      "internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go",
      "02-core",
      "full",
      [
        "TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities/U64-to-Bool-result"
      ]
    ],
    "TestCoreValidationWorkSeries": [
      "02.1",
      "internal/compiler/corevalidate/corevalidate_test.go",
      "02-core",
      "full",
      [
        "TestCyclicOkEdgeChainRefusedNotHung"
      ]
    ],
    "TestGeneratedBranchBodiesRoundTrip": [
      "01.2",
      "internal/compiler/syntax/syntax_test.go",
      "01-syntax",
      "full",
      [
        "TestPhase372SemanticProjectionDiscriminatesOrder/arm_order"
      ]
    ],
    "TestGeneratedLinearRoundTrips": [
      "01.2",
      "internal/compiler/syntax/syntax_test.go",
      "01-syntax",
      "full",
      [
        "TestPhase372SemanticProjectionDiscriminatesOrder/binding_order"
      ]
    ],
    "TestInterproceduralDiagnosticOrderingStability": [
      "01.1",
      "internal/compiler/check/check_ordering_stability_test.go",
      "01-check",
      "full",
      [
        "TestInterproceduralDiagnosticOrderingStability/successor_discriminates"
      ]
    ],
    "TestNoSuppressionOutlivesItsWitness": [
      "05.2",
      "internal/compiler/session/witness_registry_test.go",
      "05-suppression",
      "full",
      [
        "TestSuppressionWitnessGuardIsNotInert/reason-free_skip_in_a_copied_package",
        "TestSuppressionWitnessOnlyInStringLiteralIsFound"
      ]
    ],
    "TestPhase272R1bScalarFirstLetThenCallCharacterization": [
      "02.1",
      "internal/compiler/session/session_phase272_scalar_test.go",
      "02-r1b",
      "full",
      [
        "TestPhase272R1bScalarFirstLetThenCallCharacterization/nearest-two-argument-refusal"
      ]
    ],
    "TestPhase28EntryExitClassManifest": [
      "04.2",
      "internal/compiler/session/session_phase28_manifest_test.go",
      "04-phase28",
      "full",
      [
        "TestPhase28EntryExitClassManifestIsNotInert/mutated-class"
      ]
    ],
    "TestPhase28EntryExitClassManifestIsNotInert": [
      "04.2",
      "internal/compiler/session/session_phase28_manifest_test.go",
      "04-phase28",
      "full",
      [
        "TestPhase28EntryExitClassManifestIsNotInert/mutated-class",
        "TestPhase28EntryExitClassManifestIsNotInert/class-successor-shape-corruption"
      ]
    ],
    "TestPhase30CheckFileThroughLoader": [
      "02.3",
      "internal/compiler/session/session_phase30_modules_test.go",
      "02-loader",
      "partial-loader",
      [
        "TestPhase30CheckFileThroughLoader/no-import-bytes-identical",
        "TestPhase30CheckFileThroughLoader/semantic-field-change-is-detected"
      ]
    ],
    "TestPhase30ErrorsNeverLeakAbsolutePaths": [
      "02.3",
      "internal/compiler/session/session_phase30_modules_test.go",
      "02-modules",
      "full",
      [
        "TestPhase30ErrorsNeverLeakAbsolutePaths/control-format-error-text"
      ]
    ],
    "TestPhase30GateUnitConsumerInventory": [
      "02.3",
      "internal/compiler/session/session_phase30_gate_test.go",
      "02-modules",
      "full",
      [
        "TestPhase30GateUnitConsumerInventory/negative-control"
      ]
    ],
    "TestPhase30ImportPathSyntaxRefused": [
      "01.2",
      "internal/compiler/syntax/syntax_phase30_internal_test.go",
      "01-syntax",
      "full",
      [
        "TestPhase30ImportPathSyntaxRefused/a_form_admits_only_its_own_shape"
      ]
    ],
    "TestPhase30PreChangeGolden": [
      "04.3",
      "internal/compiler/session/session_phase30_prechange_test.go",
      "04-phase30",
      "full",
      [
        "TestPhase30PreChangeGoldenIsNotInert/format-change-stale"
      ]
    ],
    "TestPhase30PreChangeGoldenIsNotInert": [
      "04.3",
      "internal/compiler/session/session_phase30_prechange_test.go",
      "04-phase30",
      "full",
      [
        "TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-source",
        "TestPhase30PreChangeGoldenIsNotInert/retired-observed-again"
      ]
    ],
    "TestPhase30SameBareNameTwoModules": [
      "02.3",
      "internal/compiler/session/session_phase30_modules_test.go",
      "02-census",
      "partial-census",
      [
        "TestPhase30SameBareNameTwoModules/census-pathoracle"
      ]
    ],
    "TestPhase31ControlInventory": [
      "04.1",
      "internal/compiler/native/native_phase31_controls_test.go",
      "04-native",
      "full",
      [
        "TestPhase31ControlInventory/armed"
      ]
    ],
    "TestPhase31MovedLibraryIdentity": [
      "04.1",
      "internal/compiler/session/session_phase31_move_test.go",
      "04-session",
      "full",
      [
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/wrong-shift-15",
        "TestPhase31MovedLibraryIdentity/source-successor-negative-controls/unrelated-byte"
      ]
    ],
    "TestPhase38FinalCandidateControls": [
      "05.1",
      "internal/compiler/session/session_phase38_receipts_test.go",
      "05-final",
      "partial-final",
      [
        "TestPhase38FinalCandidateControls/workspace-config-commit-and-restore",
        "TestPhase38FinalCandidateControls/planning-descendant-reports-actual-candidate"
      ]
    ],
    "TestPhase38FreezeCommitConfigControls": [
      "05.1",
      "internal/compiler/session/session_phase38_receipts_test.go",
      "05-freeze",
      "full",
      [
        "TestPhase38FreezeCommitConfigControls/ordinary-freeze-commit",
        "TestPhase38FreezeCommitConfigControls/merge-freeze-commit"
      ]
    ],
    "TestPhase38ProducerInventoryControls": [
      "05.1",
      "internal/compiler/session/session_phase38_receipts_test.go",
      "05-producer",
      "partial-producer",
      [
        "TestPhase38ProducerInventoryControls/go-unavailable",
        "TestPhase38ProducerInventoryControls/go-available"
      ]
    ],
    "TestSourceNeverSpawnsUnboundedProcesses": [
      "03.3",
      "internal/compiler/native/native_test.go",
      "03-guard",
      "full",
      [
        "TestSpawnGuardCatchesKnownEvasions/context-free_constructor_with_plain_buffers",
        "TestSpawnGuardCatchesKnownEvasions/an_honestly_bounded_spawn_does_not_fire"
      ]
    ]
  },
  "partialResiduals": {
    "partial-loader": "TestPhase30CheckFileThroughLoader/interpreter-route, debug-map, run-interpreter-command, run-native, build-and-app-run, app-verify, type-error-in-lib, entry-error-has-no-unit, parse-error-in-lib",
    "partial-census": "TestPhase30SameBareNameTwoModules/census-corevalidate, census-originvalidate, census-callgraph, interpreter-result, c-and-debug-map, evidence, explain, plus native parent routes",
    "partial-producer": "TestPhase38ProducerInventoryControls/actual-go-json-package-lifecycle-through-binding, actual-route-audit-json-capture, inventory-protocol-controls, actual-producer-json-capture",
    "partial-final": "TestPhase38FinalCandidateControls/missing-ingest-base, malformed-ingest-base, wrong-hosted-head, dirty-source, uncommitted-readme, staged-readme, untracked-readme, committed-readme, committed-readme-change-then-revert, merge-only-readme-create-and-remove, ingest-base-not-ancestor-of-candidate, ingest-base-before-freeze"
  },
  "threats": [
    { "id": "T-372-01", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-02", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-03", "severity": "medium", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-04", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-05", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-06", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-07", "severity": "medium", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-08", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-09", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-10", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-11", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-12", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-13", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-14", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-15", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-16", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-17", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-18", "severity": "high", "disposition": "mitigate", "status": "CLOSED" },
    { "id": "T-372-SC", "severity": "high", "disposition": "accept", "status": "CLOSED" }
  ]
};

const FIXTURE_SESSION_BUILD_INPUTS = [
  "internal/compiler/session/session_phase35_admission_mutation_test.go",
  "internal/compiler/session/session_phase36_byteview_test.go"
];
for (const spec of Object.values(FIXTURE_MANIFEST.captures)) {
  if (spec.package === "./internal/compiler/session") spec.inputs.push(...FIXTURE_SESSION_BUILD_INPUTS);
}

const REPO_ROOT = path.resolve(__dirname, '../../..');
const PHASE_DIR = '.planning/phases/37.2-close-gap-hosted-m007-regression-contracts/';
const LEDGER_PATH = 'fixture-ledger.json';
const MAX_LEDGER = 64 * 1024 * 1024;
const MAX_STREAM = 1024 * 1024;
const sha256 = bytes => crypto.createHash('sha256').update(bytes).digest('hex');
const bytesAt = (root, relative) => fs.readFileSync(path.join(root, relative));
const writeAt = (root, relative, bytes) => {
  const file = path.join(root, relative);
  fs.mkdirSync(path.dirname(file), { recursive: true });
  fs.writeFileSync(file, bytes);
};

function git(root, args, allowFailure = false) {
  const result = spawnSync('git', args, {
    cwd: root, encoding: null, timeout: 10000, maxBuffer: 8 * 1024 * 1024, shell: false
  });
  if (result.error || result.signal || result.status === null) {
    throw new Error('fixture git command failed: ' + String(result.error || result.signal || 'no status'));
  }
  if (result.status !== 0 && !allowFailure) {
    throw new Error('fixture git command exited ' + result.status + ': ' + result.stderr.toString('utf8'));
  }
  return result.stdout;
}

function gitText(root, args) {
  return git(root, args).toString('utf8').trim();
}

function fixtureCodeDigest(root, rev) {
  const listing = git(root, ['-c', 'core.quotePath=false', 'ls-tree', '-r', rev, '--', ...FIXTURE_MANIFEST.codePaths]).toString('utf8');
  const rows = listing.split('\n').filter(line => line && !line.endsWith('.md'));
  return sha256(Buffer.from(rows.join('\n') + '\n'));
}

function fixtureInputHash(root, names) {
  const rows = names.slice().sort().map(relative => [relative, sha256(bytesAt(root, relative))]);
  return sha256(Buffer.from(JSON.stringify(rows)));
}

function writeAcceptanceReports(root, sourceSha, codedigest) {
  const gatePath = PHASE_DIR + '372-check-closure.cjs';
  const testPath = PHASE_DIR + '372-check-closure.test.cjs';
  const scopeInputs = [gatePath, testPath].sort().map(relative => ({
    path: relative, sha256: sha256(bytesAt(root, relative))
  }));
  const review = {
    schema: 'phase372.acceptance/1', kind: 'review', status: 'passed',
    source_sha: sourceSha, codedigest, producer: 'gsd-code-review independent fixture',
    open_findings: [], expected_pending_requirements: [], scope_inputs: scopeInputs
  };
  const security = {
    schema: 'phase372.acceptance/1', kind: 'security', status: 'secured',
    source_sha: sourceSha, codedigest, producer: 'gsd-secure-phase independent fixture',
    open_findings: [], expected_pending_requirements: [], asvs_level: 1, block_on: 'high',
    scope_inputs: scopeInputs,
    threats: FIXTURE_MANIFEST.threats.map(row => ({ ...row }))
  };
  const audit = {
    schema: 'phase372.acceptance/1', kind: 'audit', status: 'ready_for_phase38',
    source_sha: sourceSha, codedigest, producer: 'gsd-audit-milestone fixture',
    open_findings: [], expected_pending_requirements: ['EVD-17']
  };
  const reports = [
    [PHASE_DIR + '37.2-REVIEW.md', 'review', review,
      '# Review fixture\n\nVerdict: PASS\nOpen findings: 0\n\n'],
    [PHASE_DIR + '37.2-SECURITY.md', 'security', security,
      '---\nstatus: secured\nasvs_level: 1\nblock_on: high\nthreats_total: 19\nthreats_closed: 19\nthreats_open: 0\n---\n\n' +
      '# Security fixture\n\n' +
      '| Threat | Component | Severity | Disposition | Status |\n|---|---|---|---|---|\n' +
      FIXTURE_MANIFEST.threats.map(row => `| ${row.id} | Fixture | ${row.severity} | ${row.disposition} | ${row.status} |`).join('\n') +
      '\n\n## Accepted risks log\n\nT-372-SC — Accepted: no dependency or package installation is planned or present; the repair uses standard libraries and existing test support.\n\n' +
      '## Security Audit\n\nVerdict: SECURED\nUnresolved high/critical findings: 0\n\n'],
    ['.planning/M007-MILESTONE-AUDIT.md', 'audit', audit,
      '# Audit fixture\n\nVerdict: READY_FOR_PHASE38\ngaps_found: 18/19\nOnly pending requirement: EVD-17\n\n']
  ];
  for (const [relative, kind, data, narrative] of reports) {
    const block = '### Consistency-only acceptance data\n\n```phase372-acceptance\n' +
      JSON.stringify(data, null, 2) + '\n```\n';
    writeAt(root, relative, Buffer.from(narrative + block));
  }
  return reports.map(([relative, kind]) => ({ path: relative, kind, sha256: sha256(bytesAt(root, relative)) }));
}

function makeCapture(root, specId, spec, sourceSha, codedigest) {
  const packageName = 'github.com/szTheory/schway/' + spec.package.replace(/^\.\//, '');
  const events = [{ Action: 'start', Package: packageName }];
  for (const name of spec.names) {
    events.push({ Action: 'run', Package: packageName, Test: name });
    events.push({ Action: 'pass', Package: packageName, Test: name });
  }
  events.push({ Action: 'pass', Package: packageName });
  const stdout = Buffer.from(events.map(event => JSON.stringify(event)).join('\n') + '\n');
  const stderr = Buffer.alloc(0);
  return {
    id: specId, spec_id: specId, source_sha: sourceSha, codedigest,
    input_sha256: fixtureInputHash(root, spec.inputs),
    argv: ['go', 'test', '-json', spec.package, '-run', spec.selector, '-count=1', '-timeout=120s'],
    exit_code: 0, elapsed_ms: 1,
    stdout_base64: stdout.toString('base64'), stderr_base64: stderr.toString('base64'),
    stdout_sha256: sha256(stdout), stderr_sha256: sha256(stderr)
  };
}

function makeRoots(captures) {
  const bySpec = new Map(captures.map(capture => [capture.spec_id, capture]));
  return Object.entries(FIXTURE_MANIFEST.roots).map(([root, [task, owner, specId, scope, controls]]) => {
    const capture = bySpec.get(specId);
    assert.ok(capture, 'fixture manifest references a missing capture spec: ' + specId);
    const partial = FIXTURE_MANIFEST.partialResiduals[scope];
    return {
      root, spec_id: specId, capture_ids: [capture.id],
      status: scope === 'full' ? 'local_pass' : 'bounded_partial_host_pending',
      scope, residual_host_obligation: scope === 'full' ? '' : partial + '; owner38',
      control_refs: controls.map(test_name => ({ capture_id: capture.id, test_name })),
      source_cause: 'Hosted failure observed for ' + root + '.',
      old_contract: 'The source owner lacked the current named refusal or invariant.',
      current_contract: 'The fixed source owner passes its exact bounded selector and named controls.',
      owner_file: owner, plan_task: task
    };
  }).sort((a, b) => a.root.localeCompare(b.root));
}

function saveLedger(fixture, ledger) {
  fs.writeFileSync(path.join(fixture.repoRoot, LEDGER_PATH), JSON.stringify(ledger));
}

function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

function createFixture(t) {
  const repoRoot = fs.mkdtempSync(path.join(os.tmpdir(), 'phase372-closure-fixture-'));
  t.after(() => fs.rmSync(repoRoot, { recursive: true, force: true }));
  const inputPaths = [...FIXTURE_MANIFEST.fixed, 'go.mod'];
  for (const relative of inputPaths) {
    const source = path.join(REPO_ROOT, relative);
    const target = path.join(repoRoot, relative);
    fs.mkdirSync(path.dirname(target), { recursive: true });
    fs.copyFileSync(source, target);
    fs.chmodSync(target, fs.statSync(source).mode & 0o777);
  }
  git(repoRoot, ['init', '--quiet']);
  git(repoRoot, ['config', 'user.name', 'Phase 37.2 fixture']);
  git(repoRoot, ['config', 'user.email', 'phase372-fixture@example.invalid']);
  git(repoRoot, ['add', '--all']);
  git(repoRoot, ['commit', '--quiet', '-m', 'bounded source fixture']);
  const sourceSha = gitText(repoRoot, ['rev-parse', 'HEAD']);
  const codedigest = fixtureCodeDigest(repoRoot, sourceSha);
  const records = writeAcceptanceReports(repoRoot, sourceSha, codedigest);
  git(repoRoot, ['add', '--all']);
  git(repoRoot, ['commit', '--quiet', '-m', 'consistency-only report fixture']);
  const captures = Object.entries(FIXTURE_MANIFEST.captures).map(([id, spec]) =>
    makeCapture(repoRoot, id, spec, sourceSha, codedigest));
  const evidenceInputs = FIXTURE_MANIFEST.fixed.map(relative => ({
    path: relative, sha256: sha256(bytesAt(repoRoot, relative))
  }));
  const ledger = {
    schema: 'phase372.closure-ledger/2',
    hosted_input_sha256: FIXTURE_MANIFEST.hostedHash,
    source_sha: sourceSha,
    codedigest,
    evidence_inputs: evidenceInputs,
    captures,
    roots: makeRoots(captures),
    records
  };
  const fixture = { repoRoot, sourceSha, codedigest, ledger, records };
  saveLedger(fixture, ledger);
  return fixture;
}

function assertRefusal(fixture, ledger, code) {
  saveLedger(fixture, ledger);
  const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
  assert.equal(result.valid, false, JSON.stringify(result));
  assert.equal(result.problems[0].code, code, JSON.stringify(result));
  return result;
}

test('planning-only report descendant keeps source binding valid (synthetic consistency only)', t => {
  const fixture = createFixture(t);
  const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
  assert.deepEqual(result, { valid: true, problems: [] });
});

test('isolated tampering receives its exact refusal class', async t => {
  const fixture = createFixture(t);
  const baseline = clone(fixture.ledger);
  const capture = (ledger, id) => ledger.captures.find(item => item.spec_id === id);
  const root = (ledger, name) => ledger.roots.find(item => item.root === name);
  const withFreshLedger = mutate => {
    const ledger = clone(baseline);
    mutate(ledger);
    return ledger;
  };
  const rehashStream = (entry, events) => {
    const bytes = Buffer.from(events.map(event => JSON.stringify(event)).join('\n') + '\n');
    entry.stdout_base64 = bytes.toString('base64');
    entry.stdout_sha256 = sha256(bytes);
  };
  const streamEvents = entry => Buffer.from(entry.stdout_base64, 'base64').toString('utf8')
    .trimEnd().split('\n').map(line => JSON.parse(line));
  const reportMutation = (ledger, relative, change) => {
    const file = path.join(fixture.repoRoot, relative);
    const original = fs.readFileSync(file);
    const text = original.toString('utf8');
    const match = text.match(/```phase372-acceptance\n([\s\S]*?)\n```/);
    assert.ok(match, 'fixture report has no acceptance block');
    const data = JSON.parse(match[1]);
    change(data);
    const updated = Buffer.from(text.replace(match[0],
      '```phase372-acceptance\n' + JSON.stringify(data, null, 2) + '\n```'));
    fs.writeFileSync(file, updated);
    ledger.records.find(record => record.path === relative).sha256 = sha256(updated);
    return () => fs.writeFileSync(file, original);
  };
  const reportTextMutation = (ledger, relative, change) => {
    const file = path.join(fixture.repoRoot, relative);
    const original = fs.readFileSync(file);
    const updated = Buffer.from(change(original.toString('utf8')));
    fs.writeFileSync(file, updated);
    ledger.records.find(record => record.path === relative).sha256 = sha256(updated);
    return () => fs.writeFileSync(file, original);
  };
  const runCase = async (name, expectedCode, mutate) => {
    await t.test(name, () => {
      const ledger = withFreshLedger(mutate);
      assertRefusal(fixture, ledger, expectedCode);
    });
  };

  await runCase('raw stdout bytes changed without a matching hash', 'raw_bytes_mismatch', ledger => {
    ledger.captures[0].stdout_base64 = Buffer.from('tampered\n').toString('base64');
  });
  await runCase('capture digest is stale even when raw stream hashes remain intact', 'capture_digest_mismatch', ledger => {
    ledger.captures[0].codedigest = '0'.repeat(64);
  });
  await runCase('nonexistent capture source is refused', 'source_binding_mismatch', ledger => {
    ledger.captures[0].source_sha = 'f'.repeat(40);
  });
  await runCase('missing named child is refused', 'control_event_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry).filter(event => event.Test !== 'TestAppVerifySourceRefusalExitsInvalid/corevalidate');
    rehashStream(entry, events);
  });
  await runCase('wrong Go package is refused', 'event_lifecycle_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry);
    events[0].Package = 'example.invalid/wrong-package';
    rehashStream(entry, events);
  });
  await runCase('duplicate test lifecycle event is refused', 'event_lifecycle_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry);
    events.splice(2, 0, clone(events[1]));
    rehashStream(entry, events);
  });
  await runCase('failed event is refused', 'event_lifecycle_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry);
    events.splice(events.length - 1, 0, { Action: 'fail', Package: events[0].Package, Test: events[1].Test });
    rehashStream(entry, events);
  });
  await runCase('skipped event is refused', 'event_lifecycle_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry);
    events.splice(events.length - 1, 0, { Action: 'skip', Package: events[0].Package, Test: events[1].Test });
    rehashStream(entry, events);
  });
  await runCase('unknown Go action is refused', 'event_lifecycle_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry);
    events.splice(1, 1, { Action: 'mystery', Package: events[0].Package, Test: events[1].Test });
    rehashStream(entry, events);
  });
  await runCase('truncated JSON event is refused', 'event_lifecycle_mismatch', ledger => {
    const entry = capture(ledger, '01-cli');
    const events = streamEvents(entry);
    events.splice(events.length - 1, 0, { Action: 'truncated' });
    const bytes = Buffer.from(events.map(event => JSON.stringify(event)).join('\n') + '\n{"Action":');
    entry.stdout_base64 = bytes.toString('base64');
    entry.stdout_sha256 = sha256(bytes);
  });
  await runCase('missing semantic control reference is refused', 'control_event_mismatch', ledger => {
    root(ledger, 'TestCheckCommandPeerConsultMutationKilled').control_refs.pop();
  });
  await runCase('wrong semantic control reference is refused', 'control_event_mismatch', ledger => {
    root(ledger, 'TestCheckCommandPeerConsultMutationKilled').control_refs[0].test_name = 'TestCheckCommandPeerConsultMutationKilled';
  });
  await runCase('partial parent cannot be promoted to local pass', 'scope_status_mismatch', ledger => {
    const row = root(ledger, 'TestPhase30CheckFileThroughLoader');
    row.scope = 'full'; row.status = 'local_pass'; row.residual_host_obligation = '';
  });
  await runCase('partial parent requires its exact residual', 'scope_status_mismatch', ledger => {
    root(ledger, 'TestPhase30SameBareNameTwoModules').residual_host_obligation = 'remaining routes; owner38';
  });
  await runCase('acceptance report source mismatch is refused', 'acceptance_record_mismatch', ledger => {
    const restore = reportMutation(ledger, fixture.records[0].path, data => { data.source_sha = 'f'.repeat(40); });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('acceptance report status mismatch is refused', 'acceptance_record_mismatch', ledger => {
    const restore = reportMutation(ledger, fixture.records[0].path, data => { data.status = 'failed'; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('acceptance report open finding mismatch is refused', 'acceptance_record_mismatch', ledger => {
    const restore = reportMutation(ledger, fixture.records[0].path, data => { data.open_findings = ['invented blocker']; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security OPEN threat status is refused even with a clean top-level record', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportMutation(ledger, relative, data => { data.threats[7].status = 'OPEN'; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security missing threat status is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportMutation(ledger, relative, data => { delete data.threats[7].status; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security unknown threat status is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportMutation(ledger, relative, data => { data.threats[7].status = 'RESOLVED'; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security authored severity mismatch is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportMutation(ledger, relative, data => { data.threats[2].severity = 'high'; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security authored disposition mismatch is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportMutation(ledger, relative, data => { data.threats[18].disposition = 'mitigate'; });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security missing threat row is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportMutation(ledger, relative, data => { data.threats.splice(7, 1); });
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security table status contradiction is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportTextMutation(ledger, relative, text => text.replace('| T-372-08 | Fixture | high | mitigate | CLOSED |', '| T-372-08 | Fixture | high | mitigate | OPEN |'));
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('security frontmatter count contradiction is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportTextMutation(ledger, relative, text => text.replace('threats_open: 0', 'threats_open: 1'));
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  for (const [name, original, duplicate] of [
    ['open count', 'threats_open: 0', 'threats_open: 5'],
    ['equal open count', 'threats_open: 0', 'threats_open: 0'],
    ['status', 'status: secured', 'status: open_threats'],
    ['total', 'threats_total: 19', 'threats_total: 20'],
    ['closed', 'threats_closed: 19', 'threats_closed: 18'],
    ['quoted key', 'threats_open: 0', '"threats_open": 5']
  ]) {
    await runCase(`security duplicate ${name} frontmatter is refused`, 'acceptance_record_mismatch', ledger => {
      const relative = fixture.records.find(record => record.kind === 'security').path;
      const restore = reportTextMutation(ledger, relative, text => text.replace(original, `${original}\n${duplicate}`));
      try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
    });
  }
  await runCase('security accepted-risk log is required', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records.find(record => record.kind === 'security').path;
    const restore = reportTextMutation(ledger, relative, text => text.replace(/T-372-SC — Accepted[^\n]*/, 'T-372-SC — Reviewed risk'));
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { restore(); }
  });
  await runCase('acceptance narrative mismatch is refused', 'acceptance_record_mismatch', ledger => {
    const relative = fixture.records[0].path;
    const file = path.join(fixture.repoRoot, relative);
    const original = fs.readFileSync(file);
    const updated = Buffer.from(original.toString('utf8').replace('Verdict: PASS', 'Verdict: BLOCK'));
    fs.writeFileSync(file, updated);
    ledger.records.find(record => record.path === relative).sha256 = sha256(updated);
    try { assertRefusal(fixture, ledger, 'acceptance_record_mismatch'); } finally { fs.writeFileSync(file, original); }
  });
  await runCase('oversized decoded stream is refused before JSON parsing', 'capture_limit_exceeded', ledger => {
    ledger.captures[0].stdout_base64 = Buffer.alloc(MAX_STREAM + 1).toString('base64');
  });
  await t.test('oversized ledger is refused before JSON parsing', () => {
    fs.truncateSync(path.join(fixture.repoRoot, LEDGER_PATH), MAX_LEDGER + 1);
    const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
    assert.equal(result.problems[0].code, 'capture_limit_exceeded');
  });
  await runCase('malicious argv remains data and is refused', 'argv_spec_mismatch', ledger => {
    const marker = path.join(fixture.repoRoot, 'must-not-exist');
    ledger.captures[0].argv = ['node', '-e', "require('fs').writeFileSync(" + JSON.stringify(marker) + ", 'owned')"];
    assert.equal(fs.existsSync(marker), false);
  });
});

test('actual fixed-input byte edits are refused', t => {
  const fixture = createFixture(t);
  const relative = FIXTURE_MANIFEST.fixed[0];
  const file = path.join(fixture.repoRoot, relative);
  const original = fs.readFileSync(file);
  fs.writeFileSync(file, Buffer.concat([original, Buffer.from('changed')]));
  const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
  assert.equal(result.problems[0].code, 'input_bytes_mismatch', JSON.stringify(result));
});

test('both added CLIResult callers are required fixed evidence and capture inputs', async t => {
  const fixture = createFixture(t);
  assert.equal(FIXTURE_MANIFEST.fixed.length, 54);
  for (const relative of FIXTURE_SESSION_BUILD_INPUTS) {
    await t.test(`${relative}: missing evidence row is refused`, () => {
      const ledger = clone(fixture.ledger);
      ledger.evidence_inputs = ledger.evidence_inputs.filter(row => row.path !== relative);
      assertRefusal(fixture, ledger, 'input_bytes_mismatch');
    });
    await t.test(`${relative}: changed actual bytes retain original hash and are refused`, () => {
      // The preceding missing-row case wrote its own invalid ledger. Restore
      // both ledger and bytes, and require a clean positive before and after.
      saveLedger(fixture, clone(fixture.ledger));
      assert.deepEqual(validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH }), { valid: true, problems: [] });
      const file = path.join(fixture.repoRoot, relative);
      const original = fs.readFileSync(file);
      try {
        fs.writeFileSync(file, Buffer.concat([original, Buffer.from('\nactual-byte-tamper') ]));
        const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
        assert.equal(result.problems[0].code, 'input_bytes_mismatch', JSON.stringify(result));
        assert.equal(result.problems[0].detail, `actual input SHA changed: ${relative}`);
      } finally {
        fs.writeFileSync(file, original);
        saveLedger(fixture, clone(fixture.ledger));
      }
      assert.deepEqual(validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH }), { valid: true, problems: [] });
    });
  }
  for (const [id, spec] of Object.entries(FIXTURE_MANIFEST.captures)) {
    if (spec.package !== './internal/compiler/session') continue;
    for (const relative of FIXTURE_SESSION_BUILD_INPUTS) {
      assert.ok(spec.inputs.includes(relative), `${id} capture input set omits ${relative}`);
    }
  }
});

test('capture-source code change/revert is refused while planning-only descendants remain valid', t => {
  const fixture = createFixture(t);
  const relative = 'internal/compiler/check/check_blame_test.go';
  const file = path.join(fixture.repoRoot, relative);
  const original = fs.readFileSync(file);
  fs.writeFileSync(file, Buffer.concat([original, Buffer.from('\n// temporary source-history mutation\n')]));
  git(fixture.repoRoot, ['add', relative]);
  git(fixture.repoRoot, ['commit', '--quiet', '-m', 'temporary code change']);
  fs.writeFileSync(file, original);
  git(fixture.repoRoot, ['add', relative]);
  git(fixture.repoRoot, ['commit', '--quiet', '-m', 'revert code change']);
  const revertedSource = gitText(fixture.repoRoot, ['rev-parse', 'HEAD']);
  assert.equal(fixtureCodeDigest(fixture.repoRoot, revertedSource), fixture.codedigest);

  fixture.ledger.source_sha = revertedSource;
  fixture.sourceSha = revertedSource;
  fixture.records = writeAcceptanceReports(fixture.repoRoot, revertedSource, fixture.codedigest);
  git(fixture.repoRoot, ['add', ...fixture.records.map(record => record.path)]);
  git(fixture.repoRoot, ['commit', '--quiet', '-m', 'planning-only report descendant']);
  fixture.ledger.records = fixture.records;
  saveLedger(fixture, fixture.ledger);

  const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
  assert.equal(result.valid, false, JSON.stringify(result));
  assert.equal(result.problems[0].code, 'source_binding_mismatch', JSON.stringify(result));
});

test('actual acceptance-report byte edits are refused', t => {
  const fixture = createFixture(t);
  const relative = fixture.records[0].path;
  const file = path.join(fixture.repoRoot, relative);
  const original = fs.readFileSync(file);
  fs.writeFileSync(file, Buffer.concat([original, Buffer.from('\nchanged')]));
  const result = validateClosure({ repoRoot: fixture.repoRoot, ledgerPath: LEDGER_PATH });
  assert.equal(result.problems[0].code, 'acceptance_record_mismatch', JSON.stringify(result));
});
