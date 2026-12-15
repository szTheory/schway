# Phase 43 session profile

Measured on one local host (Apple M5 Pro, 18 cores, arm64, macOS), not the hosted runners, with `SCHWAY_REQUIRE_NATIVE=1`, `-count=1`, unfiltered. Plan 43-01 shard tests (TestPhase43Shard*) were already present in the package; plan 43-06 Task 1 measures both halves again.

total_seconds: 426.16
shard_half_1_seconds: 177.64
shard_half_2_seconds: 248.64
shuffle_result: pass for order independence. `-shuffle=on` seed 1797345515619369000 ran 692 top-level tests and only the two known failures below, the same set as the unshuffled run.
rehearsal_half_1_seconds: 200.77
rehearsal_half_2_seconds: 216.65
rehearsal_ratio: 1.079 (slower half 7.9 percent above the faster; within the 20 percent bound, so the pin stands unchanged)
rehearsal_note: plan 43-06 Task 1, macOS arm64 local, SCHWAY_REQUIRE_NATIVE=1, both halves via scripts/shard-go-tests.sh (2 shards, SHARD_PINS default), figures are the sum of top-level session pass Elapsed (349 tests each, the pin included in half 1). The listing held 697 names but 695 distinct: one name is defined in both package session and session_test.
shard_count: 2
shard_count_reason: CONTEXT requires session to be sharded and the bound of 5 concurrent macOS jobs allows at most 2 (two modes times the shard count plus the aggregate). One shard would leave about 426 seconds of session tests on one leg; two halve it. The unpinned halves are 40 percent apart (177.64 versus 248.64), so a pin is recorded.
pins: TestPhase36EngineCallMutationControls (40.42 s, currently in half 2) pinned to shard 1, the lighter shard. Projected split about 218 and 208 seconds, 5 percent apart. Pinning removes it from the sorted position list, so plan 43-05 must apply the pin before the modulo assignment and plan 43-06 Task 1 re-measures.

host: Apple M5 Pro arm64 darwin, go test run on commit 9038905a (plan 43-02 Task 1 committed)

## Run results

- Full unfiltered run: 697 listed top-level tests, 692 reached a final event, package elapsed 426.74 s. Failures: TestPhase20ValidationLifecycle (expected while 43-VALIDATION.md is draft) and TestSummaryCoverageGroundedness (43-01-SUMMARY.md has no coverage block; see 43-02-SUMMARY deferred issues). Skips: TestExportValidationCorpusPairs and TestPhase29GateCostReading, both opt-in probes that cite a covering test.
- Shuffled run: same two failures, nothing else, package elapsed 285.0 s (cache and load effects, not a speed claim).
- Half 1 as its own -run selection (349 tests, positions 1,3,5... of the byte-sorted list): exit 0, no failure, package elapsed 195.2 s.
- Half 2 as its own -run selection (348 tests): only the same two known failures, package elapsed 233.4 s.
- No test failed only in a half or shuffled run, so no test depends on the other half or on order.
- Projected macOS race leg: not measured here; with sessions halved the larger half is about 218 s of test time, well inside any 20 minute target before race overhead. CI-05 reports a miss if the hosted figure differs.

## 20 slowest tests (seconds)

- TestPhase36EngineCallMutationControls 40.42
- TestPhase35AdmissionRefusalMutationControls 39.74
- TestPhase5CorpusThreeEngineAgreement 32.73
- TestPhase35PeerTransferMutationControls 21.91
- TestPhase42BindingControls 21.14
- TestReceiptGateDifferential 20.77
- TestPhase36ByteViewArgumentOrderMutationControls 14.66
- TestPhase38ProducerInventoryControls 12.72
- TestPhase36NativeByteViewCallerArgumentBoundary 12.42
- TestPhase38ManifestConsumerBindings 8.99
- TestReceiptGate 8.64
- TestPhase38FinalCandidateControls 7.91
- TestPhase35BitwiseOptimizationMatrix 7.81
- TestPhase27HostReceiptGate 7.16
- TestPhase31SingleCopyAndDualFlip 5.87
- TestDebtRegisterOwnershipGuardIsNotInert 5.32
- TestStaticTestIndexMatchesGoTestList 4.63
- TestFreezeGate 4.53
- TestPhase38FreezeWorktreeControls 4.40
- TestPhase40ScanMetricMutationControls 4.20

## Control and case proof (before any replay step is removed)

linux_case_table: pass commit=c2a1941b arch=aarch64 user=tester image=ubuntu:24.04 (Docker on Apple silicon, --network none, clone mounted read-only; all 39 manifest-order and 39 reversed rows pass, no skip; TestPhase32ReceiptLivingClaims and its real-checkout subtest pass; this is arm64 evidence, not amd64)
roots_proof: pass roots=87 commit=c2a1941b macOS unfiltered `go test -json -count=1 ./...` with SCHWAY_REQUIRE_NATIVE=1: every listed package and test pair has a final pass and no skipped subtest; the only failures in the run were TestPhase20ValidationLifecycle (draft 43-VALIDATION.md) and TestSummaryCoverageGroundedness (43-01-SUMMARY.md lacks a coverage block), neither a root. The check refuses a list with one nonexistent name added (exit 1). TestPhase32ReceiptLivingClaims is covered by the Linux container run above. The other 86 pairs rest on macOS here plus hosted run 49445076540 at edb5109e for Linux; the git diff guard against edb5109e lists no changed file under cmd, internal, native, testdata, examples, scripts, go.mod or .github beyond this phase's four new files.
