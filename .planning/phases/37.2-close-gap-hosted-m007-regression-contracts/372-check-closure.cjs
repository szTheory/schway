#!/usr/bin/env node
'use strict';

// Finite Phase 37.2 closure consumer. The ledger is data only; this file has
// no test, shell, install, network, or ledger-directed command execution.
const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const { spawnSync } = require('node:child_process');

const SCHEMA = 'phase372.closure-ledger/2';
const HOSTED_INPUT_SHA256 = '7529a497cc6cd7be1efbc448a414df3823278884cc8bdf039e0bfb3300b368d1';
const MAX_LEDGER = 64 * 1024 * 1024;
const MAX_STREAM = 1024 * 1024;
const MAX_LINE = 64 * 1024;
const MAX_EVENTS = 20000;
const MAX_CAPTURES = 64;
const GIT_MAX = 8 * 1024 * 1024;
const CODE_PATHS = ['cmd', 'internal', 'examples', 'native', 'scripts', 'testdata', 'go.mod', '.github/workflows/ci.yml'];

const PHASE = '.planning/phases/37.2-close-gap-hosted-m007-regression-contracts/';
const ROOT_NAMES = [
  'TestAcyclicChainsStillValidateUnderCycleGuard', 'TestAppVerifySourceRefusalExitsInvalid',
  'TestBlameMovesNoPrimarySpanToday', 'TestCheckCommandPeerConsultMutationKilled',
  'TestConsumeCallArgumentConsumesNonCopyableFromOwnShape', 'TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities',
  'TestCoreValidationWorkSeries', 'TestGeneratedBranchBodiesRoundTrip', 'TestGeneratedLinearRoundTrips',
  'TestInterproceduralDiagnosticOrderingStability', 'TestNoSuppressionOutlivesItsWitness',
  'TestPhase272R1bScalarFirstLetThenCallCharacterization', 'TestPhase28EntryExitClassManifest',
  'TestPhase28EntryExitClassManifestIsNotInert', 'TestPhase30CheckFileThroughLoader',
  'TestPhase30ErrorsNeverLeakAbsolutePaths', 'TestPhase30GateUnitConsumerInventory',
  'TestPhase30ImportPathSyntaxRefused', 'TestPhase30PreChangeGolden', 'TestPhase30PreChangeGoldenIsNotInert',
  'TestPhase30SameBareNameTwoModules', 'TestPhase31ControlInventory', 'TestPhase31MovedLibraryIdentity',
  'TestPhase38FinalCandidateControls', 'TestPhase38FreezeCommitConfigControls',
  'TestPhase38ProducerInventoryControls', 'TestSourceNeverSpawnsUnboundedProcesses'
];

const SOURCE_FILES = [
  'cmd/schway/main_exitcode_test.go',
  'internal/compiler/check/check_blame_test.go', 'internal/compiler/check/check_ordering_stability_test.go',
  'internal/compiler/syntax/syntax_phase30_internal_test.go', 'internal/compiler/syntax/syntax_test.go',
  'internal/compiler/corevalidate/corevalidate.go',
  'internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go',
  'internal/compiler/corevalidate/corevalidate_test.go',
  'internal/compiler/session/session_peer_gate_test.go', 'internal/compiler/session/session_phase272_scalar_test.go',
  'internal/compiler/session/session_phase30_gate_test.go', 'internal/compiler/session/session_phase30_modules_test.go',
  'cmd/schway/main_phase37_guide_test.go', 'internal/compiler/cgen/cgen_phase36_test.go',
  'internal/compiler/check/check_phase35_baseline_test.go', 'internal/compiler/check/check_phase36_scalar_calls_test.go',
  'internal/compiler/interp/interp_phase37_test.go', 'internal/compiler/session/session_phase34_prechange_test.go',
  'internal/compiler/session/session_phase35_peer_mutation_test.go', 'internal/compiler/session/session_phase35_prechange_test.go',
  'internal/compiler/session/session_phase36_calls_test.go', 'internal/compiler/session/session_phase36_peer_mutation_test.go',
  'internal/compiler/session/session_phase36_prechange_test.go', 'internal/compiler/session/session_phase371_compatibility_test.go',
  'internal/compiler/session/session_phase38_receipts_test.go', 'internal/compiler/syntax/parser_phase35_baseline_test.go',
  'internal/compiler/native/native_phase31_controls_test.go', 'internal/compiler/session/session_phase28_manifest_test.go',
  'internal/compiler/session/session_phase30_prechange_test.go', 'internal/compiler/session/session_phase31_move_test.go',
  'internal/compiler/session/session_phase35_admission_mutation_test.go',
  'internal/compiler/session/session_phase36_byteview_test.go',
  'internal/compiler/native/native_phase37_filebytes_test.go', 'internal/compiler/testsupport/crc32_oracle.go',
  'internal/compiler/session/session_test.go'
];
const SESSION_BUILD_INPUTS = [
  'internal/compiler/session/session_phase35_admission_mutation_test.go',
  'internal/compiler/session/session_phase36_byteview_test.go'
];
const SUPPORT_INPUTS = ['internal/compiler/native/native_test.go', 'internal/compiler/session/witness_registry_test.go'];
const CONDITIONAL_SOURCE_FILES = [
  'internal/compiler/session/session.go', 'internal/compiler/session/session_phase7_export_test.go'
];
const IMMUTABLE_INPUTS = [
  'testdata/phase371/compatibility-amendments.json', 'testdata/phase371/pre-emitter-census.json',
  'testdata/phase28/entry-exit-class-manifest.json', 'testdata/phase30/prechange-corpus.json',
  '.planning/phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-08-SUMMARY.md',
  '.planning/milestones/M006-REQUIREMENTS.md', 'examples/checksum/adler32.schway'
];
const PLAN_INPUTS = ['01', '02', '03', '04', '05'].map(n => `${PHASE}37.2-${n}-PLAN.md`);
const FIXED_INPUTS = [...new Set([
  `${PHASE}37.2-HOSTED-FAILURE-INPUT.json`, ...PLAN_INPUTS, ...SOURCE_FILES, ...SUPPORT_INPUTS,
  ...CONDITIONAL_SOURCE_FILES, ...IMMUTABLE_INPUTS,
  `${PHASE}372-check-closure.cjs`, `${PHASE}372-check-closure.test.cjs`
])].sort();
const FIXED_ROOTS = [...ROOT_NAMES].sort();

const testNames = value => value.trim().split('\n').filter(Boolean);
const CAPTURE_SPECS = {
  '01-cli': { package: './cmd/schway', selector: '^TestAppVerifySourceRefusalExitsInvalid$', inputs: ['cmd/schway/main_exitcode_test.go'], names: testNames(`
TestAppVerifySourceRefusalExitsInvalid
TestAppVerifySourceRefusalExitsInvalid/corevalidate
TestAppVerifySourceRefusalExitsInvalid/entry_ambiguous
TestAppVerifySourceRefusalExitsInvalid/capacity_stays_3`) },
  '01-check': { package: './internal/compiler/check', selector: '^(TestBlameMovesNoPrimarySpanToday|TestInterproceduralDiagnosticOrderingStability)$', inputs: ['internal/compiler/check/check_blame_test.go', 'internal/compiler/check/check_ordering_stability_test.go'], names: testNames(`
TestBlameMovesNoPrimarySpanToday
TestInterproceduralDiagnosticOrderingStability
TestInterproceduralDiagnosticOrderingStability/successor_discriminates`) },
  '01-syntax': { package: './internal/compiler/syntax', selector: '^(TestGeneratedLinearRoundTrips|TestGeneratedBranchBodiesRoundTrip|TestPhase30ImportPathSyntaxRefused|TestPhase372SemanticProjectionDiscriminatesOrder)$', inputs: ['internal/compiler/syntax/syntax_phase30_internal_test.go', 'internal/compiler/syntax/syntax_test.go'], names: testNames(`
TestPhase30ImportPathSyntaxRefused
TestPhase30ImportPathSyntaxRefused/dotdot
TestPhase30ImportPathSyntaxRefused/absolute
TestPhase30ImportPathSyntaxRefused/slash
TestPhase30ImportPathSyntaxRefused/quoted
TestPhase30ImportPathSyntaxRefused/a_form_admits_only_its_own_shape
TestGeneratedLinearRoundTrips
TestGeneratedBranchBodiesRoundTrip
TestPhase372SemanticProjectionDiscriminatesOrder
TestPhase372SemanticProjectionDiscriminatesOrder/binding_order
TestPhase372SemanticProjectionDiscriminatesOrder/arm_order
TestPhase372SemanticProjectionDiscriminatesOrder/terminal_arm_order`) },
  '02-core': { package: './internal/compiler/corevalidate', selector: '^(TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities|TestConsumeCallArgumentConsumesNonCopyableFromOwnShape|TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType|TestCoreValidationWorkSeries|TestAcyclicChainsStillValidateUnderCycleGuard|TestCyclicOkEdgeChainRefusedNotHung|TestPhase36RawCallShapeAndFreshness|TestPhase36RawCallRefusalRemovalControls)$', inputs: ['internal/compiler/corevalidate/corevalidate.go', 'internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go', 'internal/compiler/corevalidate/corevalidate_test.go'], names: testNames(`
TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities
TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities/U64-to-Bool-result
TestConsumeCallArgumentConsumesNonCopyableFromOwnShape
TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType
TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType/targetless-cross-type-call
TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType/unknown-source
TestPhase36RawCallShapeAndFreshness
TestPhase36RawCallRefusalRemovalControls
TestPhase36RawCallRefusalRemovalControls/U64-to-U64_argument_type
TestPhase36RawCallRefusalRemovalControls/U64-to-U64_result_type
TestPhase36RawCallRefusalRemovalControls/U64-to-Bool_argument_type
TestPhase36RawCallRefusalRemovalControls/U64-to-Bool_result_type
TestPhase36RawCallRefusalRemovalControls/Bool-to-U64_argument_type
TestPhase36RawCallRefusalRemovalControls/Bool-to-U64_result_type
TestPhase36RawCallRefusalRemovalControls/Bool-to-Bool_argument_type
TestPhase36RawCallRefusalRemovalControls/Bool-to-Bool_result_type
TestPhase36RawCallRefusalRemovalControls/missing_callee
TestPhase36RawCallRefusalRemovalControls/unknown_callee
TestPhase36RawCallRefusalRemovalControls/missing_source
TestPhase36RawCallRefusalRemovalControls/missing_target
TestPhase36RawCallRefusalRemovalControls/extra_right_field
TestPhase36RawCallRefusalRemovalControls/extra_mutable-store_field
TestPhase36RawCallRefusalRemovalControls/extra_foreign_contract
TestPhase36RawCallRefusalRemovalControls/extra_fallible_edge
TestPhase36RawCallRefusalRemovalControls/Unit_result
TestPhase36RawCallRefusalRemovalControls/ByteView_result
TestPhase36RawCallRefusalRemovalControls/resource_result
TestPhase36RawCallRefusalRemovalControls/target_freshness/prior_constant
TestPhase36RawCallRefusalRemovalControls/target_freshness/prior_copy
TestPhase36RawCallRefusalRemovalControls/target_freshness/prior_mutable_store
TestCoreValidationWorkSeries
TestCyclicOkEdgeChainRefusedNotHung
TestAcyclicChainsStillValidateUnderCycleGuard`) },
  '02-r1b': { package: './internal/compiler/session', selector: '^TestPhase272R1bScalarFirstLetThenCallCharacterization$', inputs: ['internal/compiler/session/session_phase272_scalar_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase272R1bScalarFirstLetThenCallCharacterization
TestPhase272R1bScalarFirstLetThenCallCharacterization/scalar-first-then-call
TestPhase272R1bScalarFirstLetThenCallCharacterization/u64-argument-bool-result
TestPhase272R1bScalarFirstLetThenCallCharacterization/nearest-two-argument-refusal`) },
  '02-peer': { package: './internal/compiler/session', selector: '^TestCheckCommandPeerConsultMutationKilled$/^(core-skipped-mutated-program-is-unsafe-pass|core-enabled-mutated-program-is-core-operation-order-refusal|restored-source-clean-pass)$', inputs: ['internal/compiler/session/session_peer_gate_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestCheckCommandPeerConsultMutationKilled
TestCheckCommandPeerConsultMutationKilled/core-skipped-mutated-program-is-unsafe-pass
TestCheckCommandPeerConsultMutationKilled/core-enabled-mutated-program-is-core-operation-order-refusal
TestCheckCommandPeerConsultMutationKilled/restored-source-clean-pass`) },
  '02-modules': { package: './internal/compiler/session', selector: '^(TestPhase30GateUnitConsumerInventory|TestPhase30ErrorsNeverLeakAbsolutePaths|TestPhase34ImportedDiagnosticPresentation|TestPhase34PresentationUsesCapturedSource)$', inputs: ['internal/compiler/session/session_phase30_gate_test.go', 'internal/compiler/session/session_phase30_modules_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase30GateUnitConsumerInventory
TestPhase30GateUnitConsumerInventory/negative-control
TestPhase30ErrorsNeverLeakAbsolutePaths
TestPhase30ErrorsNeverLeakAbsolutePaths/not-found
TestPhase30ErrorsNeverLeakAbsolutePaths/path-mismatch
TestPhase30ErrorsNeverLeakAbsolutePaths/import-cycle
TestPhase30ErrorsNeverLeakAbsolutePaths/symlink
TestPhase30ErrorsNeverLeakAbsolutePaths/control-format-error-text
TestPhase34ImportedDiagnosticPresentation
TestPhase34PresentationUsesCapturedSource
TestPhase34PresentationUsesCapturedSource/path_mismatch_and_nested_effective_units
TestPhase34PresentationUsesCapturedSource/origin_peer_and_synthetic_nested_spans`) },
  '02-loader': { package: './internal/compiler/session', selector: '^TestPhase30CheckFileThroughLoader$/^(no-import-bytes-identical|semantic-field-change-is-detected)$', inputs: ['internal/compiler/session/session_phase30_modules_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase30CheckFileThroughLoader
TestPhase30CheckFileThroughLoader/no-import-bytes-identical
TestPhase30CheckFileThroughLoader/semantic-field-change-is-detected`) },
  '02-census': { package: './internal/compiler/session', selector: '^TestPhase30SameBareNameTwoModules$/^census-pathoracle$', inputs: ['internal/compiler/session/session_phase30_modules_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase30SameBareNameTwoModules
TestPhase30SameBareNameTwoModules/census-pathoracle`) },
  '03-guide': { package: './cmd/schway', selector: '^TestPhase37GuideParserNegativeControls$/^untracked-helper-is-excluded$', inputs: ['cmd/schway/main_phase37_guide_test.go'], names: testNames(`
TestPhase37GuideParserNegativeControls
TestPhase37GuideParserNegativeControls/untracked-helper-is-excluded`) },
  '03-checker': { package: './internal/compiler/check', selector: '^TestPhase35NumericPolicyBaseline$', inputs: ['internal/compiler/check/check_phase35_baseline_test.go'], names: testNames(`
TestPhase35NumericPolicyBaseline`) },
  '03-parser': { package: './internal/compiler/syntax', selector: '^TestPhase35NestedIndexBaseline$', inputs: ['internal/compiler/syntax/parser_phase35_baseline_test.go'], names: testNames(`
TestPhase35NestedIndexBaseline`) },
  '03-session': { package: './internal/compiler/session', selector: '^(TestPhase371CompatibilityAmendmentControls|TestPhase38WorkflowFailureControls)$', inputs: ['internal/compiler/session/session_phase371_compatibility_test.go', 'internal/compiler/session/session_phase38_receipts_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase371CompatibilityAmendmentControls
TestPhase371CompatibilityAmendmentControls/missing
TestPhase371CompatibilityAmendmentControls/duplicate
TestPhase371CompatibilityAmendmentControls/extra
TestPhase371CompatibilityAmendmentControls/wrong-path
TestPhase371CompatibilityAmendmentControls/wrong-route
TestPhase371CompatibilityAmendmentControls/stale-source
TestPhase371CompatibilityAmendmentControls/stale-core
TestPhase371CompatibilityAmendmentControls/stale-old-c
TestPhase371CompatibilityAmendmentControls/wrong-expected-digest
TestPhase371CompatibilityAmendmentControls/wrong-anchor
TestPhase371CompatibilityAmendmentControls/wrong-offset
TestPhase371CompatibilityAmendmentControls/wrong-anchor-count
TestPhase371CompatibilityAmendmentControls/wrong-delta
TestPhase371CompatibilityAmendmentControls/unrelated-post-bytes
TestPhase371CompatibilityAmendmentControls/repeated-anchor
TestPhase38WorkflowFailureControls`) },
  '03-guard': { package: './internal/compiler/native', selector: '^(TestSourceNeverSpawnsUnboundedProcesses|TestSpawnGuardCatchesKnownEvasions)$', inputs: ['internal/compiler/native/native_test.go'], names: testNames(`
TestSourceNeverSpawnsUnboundedProcesses
TestSpawnGuardCatchesKnownEvasions
TestSpawnGuardCatchesKnownEvasions/context-free_constructor_with_plain_buffers
TestSpawnGuardCatchesKnownEvasions/merged-output_helper
TestSpawnGuardCatchesKnownEvasions/pipe_read_with_no_limit
TestSpawnGuardCatchesKnownEvasions/aliased_constructor
TestSpawnGuardCatchesKnownEvasions/bare_exec.Command_is_still_caught
TestSpawnGuardCatchesKnownEvasions/an_honestly_bounded_spawn_does_not_fire`) },
  '03-intent': { package: './internal/compiler/check', selector: '^TestPhase36CallSourceIntentControls$', inputs: ['internal/compiler/check/check_phase36_scalar_calls_test.go'], names: testNames(`
TestPhase36CallSourceIntentControls
TestPhase36CallSourceIntentControls/argument
TestPhase36CallSourceIntentControls/result`) },
  '04-native': { package: './internal/compiler/native', selector: '^TestPhase31ControlInventory$', inputs: ['internal/compiler/native/native_phase31_controls_test.go'], names: testNames(`
TestPhase31ControlInventory
TestPhase31ControlInventory/armed`) },
  '04-session': { package: './internal/compiler/session', selector: '^TestPhase31MovedLibraryIdentity$', inputs: ['internal/compiler/session/session_phase31_move_test.go', 'examples/checksum/adler32.schway', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase31MovedLibraryIdentity
TestPhase31MovedLibraryIdentity/non-inert
TestPhase31MovedLibraryIdentity/source-successor-negative-controls
TestPhase31MovedLibraryIdentity/source-successor-negative-controls/wrong-shift-15
TestPhase31MovedLibraryIdentity/source-successor-negative-controls/wrong-shift-17
TestPhase31MovedLibraryIdentity/source-successor-negative-controls/unrelated-byte
TestPhase31MovedLibraryIdentity/source-successor-negative-controls/ambiguous-old-anchor
TestPhase31MovedLibraryIdentity/source-successor-negative-controls/missing-old-anchor`) },
  '04-phase28': { package: './internal/compiler/session', selector: '^(TestPhase28EntryExitClassManifest|TestPhase28EntryExitClassManifestIsNotInert)$', inputs: ['internal/compiler/session/session_phase28_manifest_test.go', 'testdata/phase28/entry-exit-class-manifest.json', '.planning/milestones/M006-REQUIREMENTS.md', `${PHASE}37.2-04-PLAN.md`, ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase28EntryExitClassManifest
TestPhase28EntryExitClassManifestIsNotInert
TestPhase28EntryExitClassManifestIsNotInert/mutated-class
TestPhase28EntryExitClassManifestIsNotInert/retired-observed-again
TestPhase28EntryExitClassManifestIsNotInert/unretired-missing
TestPhase28EntryExitClassManifestIsNotInert/new-entry-amendment-removal
TestPhase28EntryExitClassManifestIsNotInert/class-successor-amendment-removal
TestPhase28EntryExitClassManifestIsNotInert/new-entry-class-corruption
TestPhase28EntryExitClassManifestIsNotInert/new-entry-shape-corruption
TestPhase28EntryExitClassManifestIsNotInert/class-successor-class-corruption
TestPhase28EntryExitClassManifestIsNotInert/class-successor-shape-corruption`) },
  '04-phase30': { package: './internal/compiler/session', selector: '^(TestPhase30PreChangeGolden|TestPhase30PreChangeGoldenIsNotInert|TestPhase371CompatibilityAmendmentControls)$', inputs: ['internal/compiler/session/session_phase30_prechange_test.go', 'internal/compiler/session/session_phase371_compatibility_test.go', 'testdata/phase30/prechange-corpus.json', 'testdata/phase371/compatibility-amendments.json', 'testdata/phase371/pre-emitter-census.json', `${PHASE}37.2-04-PLAN.md`, '.planning/phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-08-SUMMARY.md', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase371CompatibilityAmendmentControls
TestPhase371CompatibilityAmendmentControls/missing
TestPhase371CompatibilityAmendmentControls/duplicate
TestPhase371CompatibilityAmendmentControls/extra
TestPhase371CompatibilityAmendmentControls/wrong-path
TestPhase371CompatibilityAmendmentControls/wrong-route
TestPhase371CompatibilityAmendmentControls/stale-source
TestPhase371CompatibilityAmendmentControls/stale-core
TestPhase371CompatibilityAmendmentControls/stale-old-c
TestPhase371CompatibilityAmendmentControls/wrong-expected-digest
TestPhase371CompatibilityAmendmentControls/wrong-anchor
TestPhase371CompatibilityAmendmentControls/wrong-offset
TestPhase371CompatibilityAmendmentControls/wrong-anchor-count
TestPhase371CompatibilityAmendmentControls/wrong-delta
TestPhase371CompatibilityAmendmentControls/unrelated-post-bytes
TestPhase371CompatibilityAmendmentControls/repeated-anchor
TestPhase30PreChangeGolden
TestPhase30PreChangeGoldenIsNotInert
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-path
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-field
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-source
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-old-value
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-new-value
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/removed-successor
TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/duplicate-successor
TestPhase30PreChangeGoldenIsNotInert/unrelated-field-remains-pinned
TestPhase30PreChangeGoldenIsNotInert/format-change-stale
TestPhase30PreChangeGoldenIsNotInert/retired-observed-again`) },
  '05-producer': { package: './internal/compiler/session', selector: '^TestPhase38ProducerInventoryControls$/^(go-unavailable|go-available)$', inputs: ['internal/compiler/session/session_phase38_receipts_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase38ProducerInventoryControls
TestPhase38ProducerInventoryControls/go-unavailable
TestPhase38ProducerInventoryControls/go-available`) },
  '05-final': { package: './internal/compiler/session', selector: '^TestPhase38FinalCandidateControls$/^(workspace-config-commit-and-restore|planning-descendant-reports-actual-candidate)$', inputs: ['internal/compiler/session/session_phase38_receipts_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase38FinalCandidateControls
TestPhase38FinalCandidateControls/planning-descendant-reports-actual-candidate
TestPhase38FinalCandidateControls/workspace-config-commit-and-restore`) },
  '05-freeze': { package: './internal/compiler/session', selector: '^TestPhase38FreezeCommitConfigControls$', inputs: ['internal/compiler/session/session_phase38_receipts_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase38FreezeCommitConfigControls
TestPhase38FreezeCommitConfigControls/unchanged-history
TestPhase38FreezeCommitConfigControls/planning-only-merge
TestPhase38FreezeCommitConfigControls/ordinary-freeze-commit
TestPhase38FreezeCommitConfigControls/merge-freeze-commit`) },
  '05-worktree': { package: './internal/compiler/session', selector: '^TestPhase38FreezeWorktreeControls$/^(workspace-config-baselines-and-controls|clean-source-and-planning-descendant)$', inputs: ['internal/compiler/session/session_phase38_receipts_test.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestPhase38FreezeWorktreeControls
TestPhase38FreezeWorktreeControls/clean-source-and-planning-descendant
TestPhase38FreezeWorktreeControls/workspace-config-baselines-and-controls`) },
  '05-suppression': { package: './internal/compiler/session', selector: '^(TestNoSuppressionOutlivesItsWitness|TestSuppressionWitnessGuardIsNotInert|TestSuppressionWitnessOnlyInStringLiteralIsFound|TestDebtRegisterWitnessGrammarIsClosed)$', inputs: ['internal/compiler/session/session_test.go', 'internal/compiler/session/witness_registry_test.go', 'internal/compiler/native/native_phase37_filebytes_test.go', 'internal/compiler/testsupport/crc32_oracle.go', ...SESSION_BUILD_INPUTS], names: testNames(`
TestNoSuppressionOutlivesItsWitness
TestSuppressionWitnessGuardIsNotInert
TestSuppressionWitnessGuardIsNotInert/reason-free_skip_in_a_copied_package
TestSuppressionWitnessGuardIsNotInert/flipped_callsite_count_in_a_copied_register
TestSuppressionWitnessGuardIsNotInert/neutralized_probe_produces_an_unexpected_pass
TestSuppressionWitnessGuardIsNotInert/build_constraint_outside_the_allowlist
TestSuppressionWitnessOnlyInStringLiteralIsFound
TestDebtRegisterWitnessGrammarIsClosed
TestDebtRegisterWitnessGrammarIsClosed/probe_token_naming_an_existing_test_passes
TestDebtRegisterWitnessGrammarIsClosed/probe_token_naming_a_nonexistent_test_fails
TestDebtRegisterWitnessGrammarIsClosed/callsite_token_with_correct_symbol_and_count_passes
TestDebtRegisterWitnessGrammarIsClosed/callsite_token_with_wrong_count_fails
TestDebtRegisterWitnessGrammarIsClosed/callsite_token_naming_a_nonexistent_symbol_fails_as_missing,_not_as_a_count_of_zero
TestDebtRegisterWitnessGrammarIsClosed/escape_token_resolving_in_the_closed_registry_with_a_resolving_probe_passes
TestDebtRegisterWitnessGrammarIsClosed/escape_token_absent_from_the_closed_registry_fails
TestDebtRegisterWitnessGrammarIsClosed/env_token_in_the_closed_set_is_declared,_never_closes,_and_is_explicitly_not_debt
TestDebtRegisterWitnessGrammarIsClosed/env_token_outside_the_closed_set_fails
TestDebtRegisterWitnessGrammarIsClosed/authorized_device_token_passes_for_the_actual_ModeDevice_capability_check
TestDebtRegisterWitnessGrammarIsClosed/invented_device_token_fails
TestDebtRegisterWitnessGrammarIsClosed/free_text_fails_even_though_non-empty
TestDebtRegisterWitnessGrammarIsClosed/a_bare_phase_identifier_is_never_a_witness
TestDebtRegisterWitnessGrammarIsClosed/several_comma-separated_witnesses_pass_only_when_all_hold
TestDebtRegisterWitnessGrammarIsClosed/a_row_graded_below_the_satisfying_bar_with_an_empty_witness_cell_fails_unless_withdrawn
TestDebtRegisterWitnessGrammarIsClosed/a_row_graded_at_or_above_the_satisfying_bar_may_declare_Witness_n/a
TestDebtRegisterWitnessGrammarIsClosed/DEFINED_is_the_no-claim_floor_and_needs_no_witness_even_when_not_withdrawn`) }
};

// Each row binds a historical failed root to an exact source owner, selector,
// scope class, and any named refusal/control events required for this lane.
const ROOT_SPECS = {
  TestAcyclicChainsStillValidateUnderCycleGuard: ['02.1', 'internal/compiler/corevalidate/corevalidate_test.go', '02-core', 'full', ['TestCyclicOkEdgeChainRefusedNotHung']],
  TestAppVerifySourceRefusalExitsInvalid: ['01.1', 'cmd/schway/main_exitcode_test.go', '01-cli', 'full', ['TestAppVerifySourceRefusalExitsInvalid/corevalidate', 'TestAppVerifySourceRefusalExitsInvalid/entry_ambiguous']],
  TestBlameMovesNoPrimarySpanToday: ['01.1', 'internal/compiler/check/check_blame_test.go', '01-check', 'full', ['TestInterproceduralDiagnosticOrderingStability/successor_discriminates']],
  TestCheckCommandPeerConsultMutationKilled: ['02.2', 'internal/compiler/session/session_peer_gate_test.go', '02-peer', 'full', ['TestCheckCommandPeerConsultMutationKilled/core-skipped-mutated-program-is-unsafe-pass', 'TestCheckCommandPeerConsultMutationKilled/core-enabled-mutated-program-is-core-operation-order-refusal', 'TestCheckCommandPeerConsultMutationKilled/restored-source-clean-pass']],
  TestConsumeCallArgumentConsumesNonCopyableFromOwnShape: ['02.1', 'internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go', '02-core', 'full', ['TestConsumeCallArgumentRefusesWhenSourceTypeDivergesFromOperationType/targetless-cross-type-call']],
  TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities: ['02.1', 'internal/compiler/corevalidate/corevalidate_call_argument_consume_internal_test.go', '02-core', 'full', ['TestConsumeCallArgumentDerivesFromOwnShapeNotRecordedAbilities/U64-to-Bool-result']],
  TestCoreValidationWorkSeries: ['02.1', 'internal/compiler/corevalidate/corevalidate_test.go', '02-core', 'full', ['TestCyclicOkEdgeChainRefusedNotHung']],
  TestGeneratedBranchBodiesRoundTrip: ['01.2', 'internal/compiler/syntax/syntax_test.go', '01-syntax', 'full', ['TestPhase372SemanticProjectionDiscriminatesOrder/arm_order']],
  TestGeneratedLinearRoundTrips: ['01.2', 'internal/compiler/syntax/syntax_test.go', '01-syntax', 'full', ['TestPhase372SemanticProjectionDiscriminatesOrder/binding_order']],
  TestInterproceduralDiagnosticOrderingStability: ['01.1', 'internal/compiler/check/check_ordering_stability_test.go', '01-check', 'full', ['TestInterproceduralDiagnosticOrderingStability/successor_discriminates']],
  TestNoSuppressionOutlivesItsWitness: ['05.2', 'internal/compiler/session/witness_registry_test.go', '05-suppression', 'full', ['TestSuppressionWitnessGuardIsNotInert/reason-free_skip_in_a_copied_package', 'TestSuppressionWitnessOnlyInStringLiteralIsFound']],
  TestPhase272R1bScalarFirstLetThenCallCharacterization: ['02.1', 'internal/compiler/session/session_phase272_scalar_test.go', '02-r1b', 'full', ['TestPhase272R1bScalarFirstLetThenCallCharacterization/nearest-two-argument-refusal']],
  TestPhase28EntryExitClassManifest: ['04.2', 'internal/compiler/session/session_phase28_manifest_test.go', '04-phase28', 'full', ['TestPhase28EntryExitClassManifestIsNotInert/mutated-class']],
  TestPhase28EntryExitClassManifestIsNotInert: ['04.2', 'internal/compiler/session/session_phase28_manifest_test.go', '04-phase28', 'full', ['TestPhase28EntryExitClassManifestIsNotInert/mutated-class', 'TestPhase28EntryExitClassManifestIsNotInert/class-successor-shape-corruption']],
  TestPhase30CheckFileThroughLoader: ['02.3', 'internal/compiler/session/session_phase30_modules_test.go', '02-loader', 'partial-loader', ['TestPhase30CheckFileThroughLoader/no-import-bytes-identical', 'TestPhase30CheckFileThroughLoader/semantic-field-change-is-detected']],
  TestPhase30ErrorsNeverLeakAbsolutePaths: ['02.3', 'internal/compiler/session/session_phase30_modules_test.go', '02-modules', 'full', ['TestPhase30ErrorsNeverLeakAbsolutePaths/control-format-error-text']],
  TestPhase30GateUnitConsumerInventory: ['02.3', 'internal/compiler/session/session_phase30_gate_test.go', '02-modules', 'full', ['TestPhase30GateUnitConsumerInventory/negative-control']],
  TestPhase30ImportPathSyntaxRefused: ['01.2', 'internal/compiler/syntax/syntax_phase30_internal_test.go', '01-syntax', 'full', ['TestPhase30ImportPathSyntaxRefused/a_form_admits_only_its_own_shape']],
  TestPhase30PreChangeGolden: ['04.3', 'internal/compiler/session/session_phase30_prechange_test.go', '04-phase30', 'full', ['TestPhase30PreChangeGoldenIsNotInert/format-change-stale']],
  TestPhase30PreChangeGoldenIsNotInert: ['04.3', 'internal/compiler/session/session_phase30_prechange_test.go', '04-phase30', 'full', ['TestPhase30PreChangeGoldenIsNotInert/diagnostic-successor-bindings/wrong-source', 'TestPhase30PreChangeGoldenIsNotInert/retired-observed-again']],
  TestPhase30SameBareNameTwoModules: ['02.3', 'internal/compiler/session/session_phase30_modules_test.go', '02-census', 'partial-census', ['TestPhase30SameBareNameTwoModules/census-pathoracle']],
  TestPhase31ControlInventory: ['04.1', 'internal/compiler/native/native_phase31_controls_test.go', '04-native', 'full', ['TestPhase31ControlInventory/armed']],
  TestPhase31MovedLibraryIdentity: ['04.1', 'internal/compiler/session/session_phase31_move_test.go', '04-session', 'full', ['TestPhase31MovedLibraryIdentity/source-successor-negative-controls/wrong-shift-15', 'TestPhase31MovedLibraryIdentity/source-successor-negative-controls/unrelated-byte']],
  TestPhase38FinalCandidateControls: ['05.1', 'internal/compiler/session/session_phase38_receipts_test.go', '05-final', 'partial-final', ['TestPhase38FinalCandidateControls/workspace-config-commit-and-restore', 'TestPhase38FinalCandidateControls/planning-descendant-reports-actual-candidate']],
  TestPhase38FreezeCommitConfigControls: ['05.1', 'internal/compiler/session/session_phase38_receipts_test.go', '05-freeze', 'full', ['TestPhase38FreezeCommitConfigControls/ordinary-freeze-commit', 'TestPhase38FreezeCommitConfigControls/merge-freeze-commit']],
  TestPhase38ProducerInventoryControls: ['05.1', 'internal/compiler/session/session_phase38_receipts_test.go', '05-producer', 'partial-producer', ['TestPhase38ProducerInventoryControls/go-unavailable', 'TestPhase38ProducerInventoryControls/go-available']],
  TestSourceNeverSpawnsUnboundedProcesses: ['03.3', 'internal/compiler/native/native_test.go', '03-guard', 'full', ['TestSpawnGuardCatchesKnownEvasions/context-free_constructor_with_plain_buffers', 'TestSpawnGuardCatchesKnownEvasions/an_honestly_bounded_spawn_does_not_fire']]
};

const PARTIAL_RESIDUALS = {
  'partial-loader': 'TestPhase30CheckFileThroughLoader/interpreter-route, debug-map, run-interpreter-command, run-native, build-and-app-run, app-verify, type-error-in-lib, entry-error-has-no-unit, parse-error-in-lib',
  'partial-census': 'TestPhase30SameBareNameTwoModules/census-corevalidate, census-originvalidate, census-callgraph, interpreter-result, c-and-debug-map, evidence, explain, plus native parent routes',
  'partial-producer': 'TestPhase38ProducerInventoryControls/actual-go-json-package-lifecycle-through-binding, actual-route-audit-json-capture, inventory-protocol-controls, actual-producer-json-capture',
  'partial-final': 'TestPhase38FinalCandidateControls/missing-ingest-base, malformed-ingest-base, wrong-hosted-head, dirty-source, uncommitted-readme, staged-readme, untracked-readme, committed-readme, committed-readme-change-then-revert, merge-only-readme-create-and-remove, ingest-base-not-ancestor-of-candidate, ingest-base-before-freeze'
};

const RECORD_SPECS = [
  { path: `${PHASE}37.2-REVIEW.md`, kind: 'review', status: 'passed' },
  { path: `${PHASE}37.2-SECURITY.md`, kind: 'security', status: 'secured' },
  { path: '.planning/M007-MILESTONE-AUDIT.md', kind: 'audit', status: 'ready_for_phase38' }
];
const EXPECTED_THREATS = [
  { id: 'T-372-01', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-02', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-03', severity: 'medium', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-04', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-05', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-06', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-07', severity: 'medium', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-08', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-09', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-10', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-11', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-12', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-13', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-14', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-15', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-16', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-17', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-18', severity: 'high', disposition: 'mitigate', status: 'CLOSED' },
  { id: 'T-372-SC', severity: 'high', disposition: 'accept', status: 'CLOSED' }
];

class Refusal extends Error {
  constructor(code, detail) { super(detail); this.code = code; }
}
const refuse = (code, detail) => { throw new Refusal(code, detail); };
const sha256 = bytes => crypto.createHash('sha256').update(bytes).digest('hex');
const plainObject = value => value !== null && typeof value === 'object' && !Array.isArray(value);
const hasExactKeys = (value, keys) => plainObject(value) && JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...keys].sort());
const readBounded = (file, limit, code) => {
  let fd;
  try {
    fd = fs.openSync(file, 'r');
    const stat = fs.fstatSync(fd);
    if (!stat.isFile() || stat.size > limit) refuse(code, `${file} exceeds its byte bound or is not a regular file`);
    const chunks = [];
    let total = 0;
    while (true) {
      const buffer = Buffer.alloc(Math.min(65536, limit + 1 - total));
      const n = fs.readSync(fd, buffer, 0, buffer.length, null);
      if (n === 0) break;
      total += n;
      if (total > limit) refuse(code, `${file} exceeds its byte bound`);
      chunks.push(buffer.subarray(0, n));
    }
    return Buffer.concat(chunks, total);
  } catch (e) {
    if (e instanceof Refusal) throw e;
    refuse(code, `cannot read ${file}: ${e.message}`);
  } finally {
    if (fd !== undefined) fs.closeSync(fd);
  }
};
const git = (repoRoot, args) => {
  const result = spawnSync('git', args, { cwd: repoRoot, encoding: null, timeout: 5000, maxBuffer: GIT_MAX, shell: false, windowsHide: true });
  if (result.error || result.signal || result.status === null) refuse('source_binding_mismatch', `fixed git command failed: ${result.error || result.signal || 'no status'}`);
  if (result.stdout.length > GIT_MAX || result.stderr.length > GIT_MAX) refuse('source_binding_mismatch', 'fixed git output exceeded 8 MiB stream bound');
  return result;
};
const gitText = (repoRoot, args, code = 'source_binding_mismatch') => {
  const result = git(repoRoot, args);
  if (result.status !== 0) refuse(code, `git ${args.slice(1).join(' ')} exited ${result.status}: ${result.stderr.toString('utf8').slice(0, 500)}`);
  return result.stdout.toString('utf8');
};
const digestAt = (repoRoot, rev) => {
  const listing = gitText(repoRoot, ['-c', 'core.quotePath=false', 'ls-tree', '-r', rev, '--', ...CODE_PATHS]);
  const filtered = listing.split('\n').filter(line => line && !line.endsWith('.md'));
  if (!filtered.length) refuse('source_binding_mismatch', `empty codedigest listing for ${rev}`);
  return sha256(Buffer.from(filtered.join('\n') + '\n'));
};
const assertNoCodeHistory = (repoRoot, source, head, cache) => {
  if (cache.has(source)) {
    if (cache.get(source)) refuse('source_binding_mismatch', `code path changed between source commit and HEAD for ${source}`);
    return;
  }
  const history = git(repoRoot, ['-c', 'core.quotePath=false', 'log', '--format=', '--name-only', '--no-renames', '-m', '-z', `${source}..${head}`, '--', ...CODE_PATHS]);
  if (history.status !== 0) refuse('source_binding_mismatch', 'fixed all-parent source history query failed');
  const finalDiff = git(repoRoot, ['-c', 'core.quotePath=false', 'diff', '--name-only', '--no-renames', '-z', source, head, '--', ...CODE_PATHS]);
  if (finalDiff.status !== 0) refuse('source_binding_mismatch', 'fixed source-to-HEAD diff query failed');
  const changedPaths = [...history.stdout.toString('utf8').split('\0'), ...finalDiff.stdout.toString('utf8').split('\0')]
    .filter(name => name && !name.endsWith('.md'));
  const hasCodeChanges = changedPaths.length > 0;
  cache.set(source, hasCodeChanges);
  if (hasCodeChanges) refuse('source_binding_mismatch', `code path changed between source commit and HEAD for ${source}`);
};
const safeRepoPath = value => typeof value === 'string' && value.length > 0 && !value.startsWith('/') && !value.includes('\\') && value.split('/').every(part => part && part !== '.' && part !== '..');
const fileBytes = (repoRoot, relative, limit = MAX_LEDGER, code = 'input_bytes_mismatch') => {
  if (!safeRepoPath(relative)) refuse(code, `unsafe repository-relative path ${String(relative)}`);
  const root = path.resolve(repoRoot);
  const candidate = path.resolve(root, relative);
  if (candidate !== root && !candidate.startsWith(root + path.sep)) refuse(code, `path escapes repository: ${relative}`);
  return readBounded(candidate, limit, code);
};
const expectedInputHash = (repoRoot, names, expectedMap) => {
  const rows = [...names].sort().map(name => {
    const wanted = expectedMap.get(name);
    const actual = sha256(fileBytes(repoRoot, name));
    if (actual !== wanted) refuse('input_bytes_mismatch', `input bytes differ at ${name}`);
    return [name, actual];
  });
  return sha256(Buffer.from(JSON.stringify(rows)));
};
const verifyGoJSON = (capture, spec) => {
  let stdout, stderr;
  try {
    if (typeof capture.stdout_base64 !== 'string' || typeof capture.stderr_base64 !== 'string' || capture.stdout_base64.length > Math.ceil(MAX_STREAM * 4 / 3) + 8 || capture.stderr_base64.length > Math.ceil(MAX_STREAM * 4 / 3) + 8) refuse('capture_limit_exceeded', 'encoded stream exceeds limit');
    stdout = Buffer.from(capture.stdout_base64, 'base64');
    stderr = Buffer.from(capture.stderr_base64, 'base64');
  } catch (e) { if (e instanceof Refusal) throw e; refuse('raw_bytes_mismatch', 'invalid base64 stream'); }
  if (stdout.length > MAX_STREAM || stderr.length > MAX_STREAM) refuse('capture_limit_exceeded', 'decoded stream exceeds 1 MiB');
  if (stdout.toString('base64') !== capture.stdout_base64 || stderr.toString('base64') !== capture.stderr_base64) refuse('raw_bytes_mismatch', 'GoJSON stream encoding is not canonical base64');
  if (sha256(stdout) !== capture.stdout_sha256 || sha256(stderr) !== capture.stderr_sha256) refuse('raw_bytes_mismatch', 'raw GoJSON bytes do not match their recorded hashes');
  if (capture.exit_code !== 0 || (stderr.length && !spec.allowStderr)) refuse('event_lifecycle_mismatch', 'accepted Go capture must exit 0 with its declared stderr policy');
  const expected = new Set(spec.names);
  const runs = new Set(), passes = new Set();
  let packageStart = 0, packagePass = 0, packageTerminal = false;
  const packageName = `github.com/szTheory/schway/${spec.package.replace(/^\.\//, '')}`;
  const lines = stdout.toString('utf8').split('\n');
  let eventCount = 0;
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    if (!line) {
      if (i === lines.length - 1 && stdout.toString('utf8').endsWith('\n')) continue;
      refuse('event_lifecycle_mismatch', `empty or truncated Go event line ${i + 1}`);
    }
    if (Buffer.byteLength(line) > MAX_LINE) refuse('capture_limit_exceeded', `GoJSON line ${i + 1} exceeds 64 KiB`);
    let event;
    try { event = JSON.parse(line); } catch { refuse('event_lifecycle_mismatch', `malformed or non-JSON Go event line ${i + 1}`); }
    eventCount++;
    if (eventCount > MAX_EVENTS) refuse('capture_limit_exceeded', 'capture exceeds 20,000 Go events');
    if (!plainObject(event) || event.Package !== packageName || typeof event.Action !== 'string') refuse('event_lifecycle_mismatch', `wrong package or malformed event on line ${i + 1}`);
    const action = event.Action;
    if (!['start', 'run', 'output', 'pass', 'fail', 'skip', 'pause', 'cont', 'bench'].includes(action)) refuse('event_lifecycle_mismatch', `unknown Go action ${String(action)}`);
    if (action === 'start') {
      if (event.Test !== undefined || packageStart !== 0 || packageTerminal) refuse('event_lifecycle_mismatch', 'duplicate or misplaced package start');
      packageStart++;
      continue;
    }
    if (!packageStart || packageTerminal) refuse('event_lifecycle_mismatch', 'event outside package lifecycle');
    if (action === 'output') {
      if (event.Test !== undefined && (!expected.has(event.Test) || !runs.has(event.Test) || passes.has(event.Test))) refuse('event_lifecycle_mismatch', `output outside running test ${String(event.Test)}`);
      continue;
    }
    if (action === 'fail' || action === 'skip' || action === 'pause' || action === 'cont' || action === 'bench') refuse('event_lifecycle_mismatch', `unsupported failing or non-test action ${action}`);
    if (action === 'pass' && event.Test === undefined) {
      if (packagePass) refuse('event_lifecycle_mismatch', 'duplicate package pass');
      for (const name of expected) if (!runs.has(name) || !passes.has(name)) refuse('control_event_mismatch', `package pass is missing a required run/pass event: ${name}`);
      packagePass++;
      packageTerminal = true;
      continue;
    }
    if (typeof event.Test !== 'string' || !expected.has(event.Test)) refuse('event_lifecycle_mismatch', `unexpected test event ${String(event.Test)}`);
    if (action === 'run') {
      if (runs.has(event.Test) || passes.has(event.Test)) refuse('event_lifecycle_mismatch', `duplicate run event ${event.Test}`);
      runs.add(event.Test);
    } else if (action === 'pass') {
      if (!runs.has(event.Test) || passes.has(event.Test)) refuse('event_lifecycle_mismatch', `pass without one prior run ${event.Test}`);
      passes.add(event.Test);
    }
  }
  if (packageStart !== 1 || packagePass !== 1 || !packageTerminal || runs.size !== expected.size || passes.size !== expected.size) refuse('event_lifecycle_mismatch', 'Go package/test lifecycle is incomplete');
  for (const name of expected) if (!runs.has(name) || !passes.has(name)) refuse('control_event_mismatch', `required named test event is absent: ${name}`);
  return { stdout, stderr };
};
const parseAcceptance = (report, record, ledger, repoRoot, inputsByPath) => {
  const text = report.toString('utf8');
  const matches = [...text.matchAll(/```phase372-acceptance\s*\n([\s\S]*?)\n```/g)];
  if (matches.length !== 1) refuse('acceptance_record_mismatch', `${record.path} must contain exactly one phase372-acceptance block`);
  let data;
  try { data = JSON.parse(matches[0][1]); } catch { refuse('acceptance_record_mismatch', `${record.path} has malformed acceptance JSON`); }
  if (!plainObject(data) || data.schema !== 'phase372.acceptance/1' || data.kind !== record.kind || data.status !== record.status || data.source_sha !== ledger.source_sha || data.codedigest !== ledger.codedigest) refuse('acceptance_record_mismatch', `${record.path} acceptance source/status binding mismatch`);
  if (!Array.isArray(data.expected_pending_requirements) || !Array.isArray(data.open_findings)) refuse('acceptance_record_mismatch', `${record.path} lacks findings/pending arrays`);
  if (record.kind === 'review') {
    if (!/gsd-code-review/i.test(String(data.producer)) || data.open_findings.length !== 0 || data.expected_pending_requirements.length !== 0) refuse('acceptance_record_mismatch', 'review report must be a clean independent code-review result');
    verifyReportScope(data, inputsByPath);
    if (!/^Verdict:\s*PASS\s*$/im.test(text) || !/^Open findings:\s*0\s*$/im.test(text) || /\b(BLOCK|OPEN FINDING|unresolved high)\b/i.test(text)) refuse('acceptance_record_mismatch', 'review narrative must show PASS and zero open findings without a contradiction');
  } else if (record.kind === 'security') {
    if (!/gsd-secure-phase|security-review/i.test(String(data.producer)) || data.open_findings.length !== 0 || data.expected_pending_requirements.length !== 0 || data.asvs_level !== 1 || data.block_on !== 'high') refuse('acceptance_record_mismatch', 'security report lacks ASVS1/high clean disposition');
    verifyReportScope(data, inputsByPath);
    const threats = Array.isArray(data.threats) ? data.threats : [];
    const threatRows = threats.map(row => {
      if (!hasExactKeys(row, ['id', 'severity', 'disposition', 'status'])) return null;
      return { id: row.id, severity: row.severity, disposition: row.disposition, status: row.status };
    }).sort((a, b) => (a?.id || '').localeCompare(b?.id || ''));
    const expectedRows = [...EXPECTED_THREATS].sort((a, b) => a.id.localeCompare(b.id));
    if (JSON.stringify(threatRows) !== JSON.stringify(expectedRows)) refuse('acceptance_record_mismatch', 'security report threat rows must match exact authored id/severity/disposition/CLOSED fields');
    const frontmatter = text.match(/^---[ \t]*\r?\n([\s\S]*?)\r?\n---[ \t]*(?:\r?\n|$)/);
    if (!frontmatter) refuse('acceptance_record_mismatch', 'security frontmatter is missing');
    // This finite report contract uses unique, plain scalar keys. Refuse YAML
    // aliases, nesting and duplicate/quoted keys instead of interpreting them.
    const fields = new Map();
    for (const line of frontmatter[1].split(/\r?\n/)) {
      if (!line.trim() || line.trimStart().startsWith('#')) continue;
      const entry = line.match(/^([a-z_]+):[ \t]*(.*)$/);
      if (!entry || fields.has(entry[1])) refuse('acceptance_record_mismatch', 'security frontmatter keys must be unique plain scalars');
      fields.set(entry[1], entry[2].trim());
    }
    if (!['secured', '"secured"', "'secured'"].includes(fields.get('status')) || fields.get('threats_total') !== '19' || fields.get('threats_closed') !== '19' || fields.get('threats_open') !== '0') refuse('acceptance_record_mismatch', 'security frontmatter must report secured with exactly 19 closed and zero open threats');
    const tableRows = text.split(/\r?\n/).filter(line => /^\s*\|\s*T-372-/.test(line)).map(line => {
      const cells = line.split('|').map(cell => cell.trim());
      if (cells.length !== 7 || cells[0] !== '' || cells[6] !== '') return null;
      return { id: cells[1], severity: cells[3], disposition: cells[4], status: cells[5] };
    }).filter(Boolean).sort((a, b) => a.id.localeCompare(b.id));
    if (JSON.stringify(tableRows) !== JSON.stringify(expectedRows.map(({ id, severity, disposition, status }) => ({ id, severity, disposition, status })))) refuse('acceptance_record_mismatch', 'security threat register table contradicts the exact authored threat rows');
    const acceptedRisk = text.match(/^## Accepted risks log\s*\r?\n([\s\S]*?)(?=^## |\s*```|$)/im);
    if (!acceptedRisk || !/T-372-SC\s+[—-]\s+Accepted/i.test(acceptedRisk[1])) refuse('acceptance_record_mismatch', 'security report lacks the authored T-372-SC accepted-risk rationale');
    const verdicts = [...text.matchAll(/^Verdict:\s*(.*?)\s*$/gim)].map(match => match[1]);
    const unresolved = [...text.matchAll(/^Unresolved high\/critical findings:\s*(\d+)\s*$/gim)].map(match => Number(match[1]));
    if (verdicts.at(-1) !== 'SECURED' || unresolved.at(-1) !== 0) refuse('acceptance_record_mismatch', 'security narrative must end with SECURED and zero unresolved high/critical findings');
  } else {
    if (!/gsd-audit-milestone/i.test(String(data.producer)) || data.status !== 'ready_for_phase38' || JSON.stringify(data.expected_pending_requirements) !== JSON.stringify(['EVD-17']) || data.open_findings.length !== 0) refuse('acceptance_record_mismatch', 'audit must leave only EVD-17 pending and no implementation blocker');
    if (!/^Verdict:\s*READY_FOR_PHASE38\s*$/im.test(text) || !/gaps_found\s*[:= ]\s*18\s*(?:\/|of)\s*19/i.test(text) || !/^Only pending requirement:\s*EVD-17\s*$/im.test(text)) refuse('acceptance_record_mismatch', 'audit narrative must show ready-for-Phase38, 18/19 gaps, and only EVD-17 pending');
  }
};
const verifyReportScope = (data, inputsByPath) => {
  if (!Array.isArray(data.scope_inputs)) refuse('acceptance_record_mismatch', 'review/security report missing scope_inputs');
  const wanted = [`${PHASE}372-check-closure.cjs`, `${PHASE}372-check-closure.test.cjs`].sort();
  const rows = data.scope_inputs.map(x => x && [x.path, x.sha256]).filter(Boolean).sort((a, b) => a[0].localeCompare(b[0]));
  if (JSON.stringify(rows.map(x => x[0])) !== JSON.stringify(wanted) || rows.some(([p, h]) => h !== inputsByPath.get(p))) refuse('acceptance_record_mismatch', 'review/security scope does not bind committed gate/test bytes');
};

function validateClosure({ repoRoot, ledgerPath }) {
  try {
    if (typeof repoRoot !== 'string' || typeof ledgerPath !== 'string') refuse('source_binding_mismatch', 'repoRoot and ledgerPath are required');
    const ledgerFile = path.resolve(repoRoot, ledgerPath);
    const relLedger = path.relative(path.resolve(repoRoot), ledgerFile);
    if (relLedger.startsWith('..') || path.isAbsolute(relLedger)) refuse('input_bytes_mismatch', 'ledger path must be inside repository');
    const rawLedger = readBounded(ledgerFile, MAX_LEDGER, 'capture_limit_exceeded');
    let ledger;
    try { ledger = JSON.parse(rawLedger.toString('utf8')); } catch { refuse('event_lifecycle_mismatch', 'ledger is not valid JSON'); }
    if (!hasExactKeys(ledger, ['schema', 'hosted_input_sha256', 'source_sha', 'codedigest', 'evidence_inputs', 'captures', 'roots', 'records']) || ledger.schema !== SCHEMA || ledger.hosted_input_sha256 !== HOSTED_INPUT_SHA256) refuse('source_binding_mismatch', 'schema or pinned hosted-input digest mismatch');
    if (!Array.isArray(ledger.evidence_inputs) || !Array.isArray(ledger.captures) || !Array.isArray(ledger.roots) || !Array.isArray(ledger.records)) refuse('input_bytes_mismatch', 'ledger lists are required');
    if (ledger.captures.length > MAX_CAPTURES) refuse('capture_limit_exceeded', 'ledger contains more than 64 captures');
    const evidence = new Map();
    for (const row of ledger.evidence_inputs) {
      if (!hasExactKeys(row, ['path', 'sha256']) || !safeRepoPath(row.path) || !/^[0-9a-f]{64}$/.test(row.sha256) || evidence.has(row.path)) refuse('input_bytes_mismatch', 'malformed or duplicate evidence input');
      evidence.set(row.path, row.sha256);
    }
    if (JSON.stringify([...evidence.keys()].sort()) !== JSON.stringify(FIXED_INPUTS)) refuse('input_bytes_mismatch', 'evidence_inputs must equal the closed source-owned input list');
    if (evidence.get(`${PHASE}37.2-HOSTED-FAILURE-INPUT.json`) !== HOSTED_INPUT_SHA256) refuse('input_bytes_mismatch', 'pinned hosted failure input SHA differs');
    for (const [name, expected] of evidence) if (sha256(fileBytes(repoRoot, name)) !== expected) refuse('input_bytes_mismatch', `actual input SHA changed: ${name}`);
    const head = gitText(repoRoot, ['rev-parse', 'HEAD']).trim();
    if (!/^[0-9a-f]{40}$/.test(ledger.source_sha) || !/^[0-9a-f]{40}$/.test(head)) refuse('source_binding_mismatch', 'source/head SHA must be full lowercase commits');
    const verified = git(repoRoot, ['cat-file', '-e', `${ledger.source_sha}^{commit}`]);
    if (verified.status !== 0) refuse('source_binding_mismatch', 'source commit does not exist');
    const ancestry = git(repoRoot, ['merge-base', '--is-ancestor', ledger.source_sha, head]);
    if (ancestry.status !== 0) refuse('source_binding_mismatch', 'source commit is not an ancestor of HEAD');
    const sourceDigest = digestAt(repoRoot, ledger.source_sha);
    const headDigest = digestAt(repoRoot, head);
    if (sourceDigest !== ledger.codedigest || headDigest !== ledger.codedigest) refuse('capture_digest_mismatch', 'source/head codedigest does not match ledger');
    const historyCache = new Map();
    assertNoCodeHistory(repoRoot, ledger.source_sha, head, historyCache);
    const status = gitText(repoRoot, ['status', '--porcelain', '--untracked-files=all', '--', ...CODE_PATHS]);
    const dirtyCodePaths = status.split('\n').filter(Boolean).filter(line => !line.slice(3).replace(/^.* -> /, '').endsWith('.md'));
    if (dirtyCodePaths.length) refuse('source_binding_mismatch', 'non-Markdown code paths are dirty, staged, or untracked');
    const statusPaths = [...new Set([...FIXED_INPUTS])].sort();
    const evidenceStatus = gitText(repoRoot, ['status', '--porcelain', '--untracked-files=all', '--', ...statusPaths]);
    if (evidenceStatus.trim()) refuse('source_binding_mismatch', 'source-owned evidence inputs are dirty or untracked');
    for (const name of [`${PHASE}372-check-closure.cjs`, `${PHASE}372-check-closure.test.cjs`]) {
      const blob = git(repoRoot, ['show', `${ledger.source_sha}:${name}`]);
      if (blob.status !== 0 || sha256(blob.stdout) !== evidence.get(name) || sha256(fileBytes(repoRoot, name)) !== evidence.get(name)) refuse('source_binding_mismatch', `gate source tree blob differs for ${name}`);
    }
    const inputsByPath = new Map(evidence);
    const captureById = new Map();
    const usedSpecs = new Set();
    for (const capture of ledger.captures) {
      if (!hasExactKeys(capture, ['id', 'spec_id', 'source_sha', 'codedigest', 'input_sha256', 'argv', 'exit_code', 'elapsed_ms', 'stdout_base64', 'stderr_base64', 'stdout_sha256', 'stderr_sha256']) || typeof capture.id !== 'string' || captureById.has(capture.id) || !CAPTURE_SPECS[capture.spec_id] || usedSpecs.has(capture.spec_id)) refuse('argv_spec_mismatch', 'capture id/spec is unknown, duplicated or has unexpected fields');
      captureById.set(capture.id, capture);
      usedSpecs.add(capture.spec_id);
      const spec = CAPTURE_SPECS[capture.spec_id];
      const exactArgv = ['go', 'test', '-json', spec.package, '-run', spec.selector, '-count=1', '-timeout=120s'];
      if (JSON.stringify(capture.argv) !== JSON.stringify(exactArgv)) refuse('argv_spec_mismatch', `capture argv differs from fixed selector ${capture.spec_id}`);
      if (!Number.isSafeInteger(capture.elapsed_ms) || capture.elapsed_ms < 0 || capture.exit_code !== 0) refuse('event_lifecycle_mismatch', `capture identity/exit invalid for ${capture.id}`);
      if (!/^[0-9a-f]{40}$/.test(capture.source_sha) || !/^[0-9a-f]{64}$/.test(capture.codedigest) || capture.codedigest !== ledger.codedigest) refuse('capture_digest_mismatch', `capture source/digest invalid for ${capture.id}`);
      const exists = git(repoRoot, ['cat-file', '-e', `${capture.source_sha}^{commit}`]);
      const isAncestor = git(repoRoot, ['merge-base', '--is-ancestor', capture.source_sha, head]);
      if (exists.status !== 0 || isAncestor.status !== 0 || digestAt(repoRoot, capture.source_sha) !== ledger.codedigest) refuse('source_binding_mismatch', `capture source is stale or non-ancestor: ${capture.id}`);
      assertNoCodeHistory(repoRoot, capture.source_sha, head, historyCache);
      const names = spec.inputs;
      const expectedHash = expectedInputHash(repoRoot, names, evidence);
      if (capture.input_sha256 !== expectedHash) refuse('input_bytes_mismatch', `capture input binding differs for ${capture.id}`);
      verifyGoJSON(capture, spec);
    }
    const expectedCaptureSpecs = Object.keys(CAPTURE_SPECS);
    for (const specId of expectedCaptureSpecs) if (![...captureById.values()].some(c => c.spec_id === specId)) refuse('event_lifecycle_mismatch', `required capture spec missing: ${specId}`);
    const rootMap = new Map();
    for (const row of ledger.roots) {
      if (!hasExactKeys(row, ['root', 'spec_id', 'capture_ids', 'status', 'scope', 'residual_host_obligation', 'control_refs', 'source_cause', 'old_contract', 'current_contract', 'owner_file', 'plan_task']) || typeof row.root !== 'string' || rootMap.has(row.root)) refuse('scope_status_mismatch', 'malformed or duplicate root row');
      rootMap.set(row.root, row);
    }
    if (JSON.stringify([...rootMap.keys()].sort()) !== JSON.stringify(FIXED_ROOTS)) refuse('scope_status_mismatch', 'roots must equal the 27 pinned failed roots');
    for (const [root, [task, owner, captureSpec, scope, controls]] of Object.entries(ROOT_SPECS)) {
      const row = rootMap.get(root);
      const capture = [...captureById.values()].find(c => c.spec_id === captureSpec);
      if (!capture || !Array.isArray(row.capture_ids) || !row.capture_ids.includes(capture.id) || row.owner_file !== owner || row.plan_task !== task || row.spec_id !== captureSpec) refuse('scope_status_mismatch', `root binding differs for ${root}`);
      const expectedStatus = scope === 'full' ? 'local_pass' : 'bounded_partial_host_pending';
      const expectedResidual = scope === 'full' ? '' : `${PARTIAL_RESIDUALS[scope]}; owner38`;
      if (row.scope !== scope || row.status !== expectedStatus || row.residual_host_obligation !== expectedResidual) refuse('scope_status_mismatch', `scope/status/residual differs for ${root}`);
      if (!Array.isArray(row.control_refs)) refuse('control_event_mismatch', `root control_refs missing for ${root}`);
      const refs = new Set();
      for (const ref of row.control_refs) {
        const c = captureById.get(ref.capture_id);
        if (!hasExactKeys(ref, ['capture_id', 'test_name']) || !c || !controls.includes(ref.test_name) || !CAPTURE_SPECS[c.spec_id].names.includes(ref.test_name) || ref.test_name === root || refs.has(`${ref.capture_id}:${ref.test_name}`)) refuse('control_event_mismatch', `unexpected control reference for ${root}`);
        refs.add(`${ref.capture_id}:${ref.test_name}`);
      }
      for (const name of controls) {
        const ref = row.control_refs.find(x => x.test_name === name && captureById.has(x.capture_id));
        if (!ref) refuse('control_event_mismatch', `root ${root} lacks named control ${name}`);
      }
      if (typeof row.source_cause !== 'string' || !row.source_cause || typeof row.old_contract !== 'string' || !row.old_contract || typeof row.current_contract !== 'string' || !row.current_contract) refuse('scope_status_mismatch', `root narrative fields are incomplete for ${root}`);
    }
    if (ledger.records.length !== RECORD_SPECS.length) refuse('acceptance_record_mismatch', 'exactly three independent records are required');
    const seenRecords = new Set();
    for (const expected of RECORD_SPECS) {
      const record = ledger.records.find(r => r && r.path === expected.path);
      if (!hasExactKeys(record, ['path', 'sha256', 'kind']) || !record || record.kind !== expected.kind || seenRecords.has(record.path) || !/^[0-9a-f]{64}$/.test(record.sha256)) refuse('acceptance_record_mismatch', `record row mismatch for ${expected.path}`);
      seenRecords.add(record.path);
      const bytes = fileBytes(repoRoot, record.path, MAX_LEDGER, 'acceptance_record_mismatch');
      if (sha256(bytes) !== record.sha256) refuse('acceptance_record_mismatch', `record bytes changed for ${record.path}`);
      parseAcceptance(bytes, expected, ledger, repoRoot, inputsByPath);
    }
    return { valid: true, problems: [] };
  } catch (error) {
    const code = error instanceof Refusal ? error.code : 'event_lifecycle_mismatch';
    return { valid: false, problems: [{ code, detail: error.message }] };
  }
}

if (require.main === module) {
  const argv = process.argv.slice(2);
  const ledgerFlag = argv[0] === '--ledger' && argv.length === 2 ? argv[1] : null;
  const result = ledgerFlag ? validateClosure({ repoRoot: process.cwd(), ledgerPath: ledgerFlag }) : { valid: false, problems: [{ code: 'argv_spec_mismatch', detail: 'usage: --ledger <repository-relative-path>' }] };
  process.stdout.write(JSON.stringify(result) + '\n');
  process.exitCode = result.valid ? 0 : 1;
}

module.exports = { validateClosure };
