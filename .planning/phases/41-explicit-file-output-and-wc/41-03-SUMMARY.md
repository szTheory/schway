---
phase: 41-explicit-file-output-and-wc
plan: "03"
subsystem: compiler/testing
tags: [wc, file-output, signal, cleanup, receipts, module-identity]

# Dependency graph
requires:
  - phase: 41-01
    provides: runnable wc tracer and exact public byte profile
  - phase: 41-02
    provides: checked Unit-output route and consumer-local admission controls
provides:
  - Independent wc byte answers and reached semantic mutants on both public engines
  - Actual C/Go output-failure, physical discharge, and signal-boundary controls
  - Shared scan source identity proof and bounded source-bound local receipts
affects: [41-04, Phase 42, compiler, evidence]

# Actuals measured from the realized diff and persisted plan ledger
actuals:
  tokens: 42444
  tasks: 3
  commits: 5
plan_head_before: d2a354aa04ab2588b6094202b05f8d1d1a5e22b1
plan_head_after: 43a34011f6308488b9440cafd7b89868bb2d404c

# Tech tracking
tech-stack:
  added: []
  patterns:
    - Fixed root and descendant inventories bind each bounded verification command
    - Native module receipts and actual interpreter/native runs prove shared-source reach
    - Synthetic receipt negatives call the same validator as the fixed runner

key-files:
  created:
    - internal/compiler/session/session_phase41_identity_test.go
    - scripts/phase41-receipt-validator.js
    - .planning/phases/41-explicit-file-output-and-wc/evidence/41-local-controls.json
  modified:
    - cmd/schway/main_phase41_wc_test.go
    - internal/compiler/interp/interp_phase41_output_test.go
    - internal/compiler/interp/export_test.go
    - internal/compiler/cgen/cgen_phase41_output_test.go
    - internal/compiler/native/native_phase41_unit_test.go
    - scripts/verify-phase41.sh
    - testdata/phase41/required-subjects.json

key-decisions:
  - "D-07 amendment approved 2026-10-20: direct ignored native execution observes EPIPE/status 3; Go 1.24 resets inherited ignored SIGPIPE at public CLI startup, so both public signal cases return 141 without adding a production signal policy."
  - "Final-source macOS/Linux confirmation remains owned by Phase 42; local receipts do not claim hosted or universal host evidence."

patterns-established:
  - "Every required test root and child is listed independently of passing logs and checked for missing, extra, duplicate, skipped, malformed, or empty completion evidence."
  - "Output acceptance, native stdio failure, Go transport failure, physical owner release, raw child signal, and wrapper status remain distinct observations."

requirements-completed: [APP-18, APP-19, APP-20]

# Coverage metadata (#1602)
coverage:
  - id: D1
    description: "Independent literal wc answers cover byte delimiters and boundaries, and three reached mutants contradict those answers on both engines."
    requirement: APP-19
    verification:
      - kind: integration
        ref: "bash scripts/verify-phase41.sh 41-03-01"
        status: pass
    human_judgment: false
  - id: D2
    description: "Unit output has no implicit serialization, and interpreter, emitted-C, Go transport, and public outcome failures have exact reached controls."
    requirement: APP-18
    verification:
      - kind: integration
        ref: "bash scripts/verify-phase41.sh 41-03-02"
        status: pass
    human_judgment: false
  - id: D3
    description: "Acquired owners discharge before output in the admitted cases; direct native signals and Go CLI normalization are observed separately."
    requirement: APP-20
    verification:
      - kind: integration
        ref: "bash scripts/verify-phase41.sh 41-03-02"
        status: pass
    human_judgment: false
  - id: D4
    description: "Both utilities resolve one physical scanner module and both outputs and build identities change after one temporary shared-source mutation."
    requirement: APP-19
    verification:
      - kind: integration
        ref: "bash scripts/verify-phase41.sh 41-03-03"
        status: pass
    human_judgment: false

# Metrics
duration: 41min
completed: 2026-10-20
status: complete
---

# Phase 41 Plan 03: Independent WC and Output Failure Evidence Summary

**Independent byte oracles, actual C/Go output failures, physical discharge, and a shared scanner mutation now have source-bound local evidence.**

## Performance

- **Duration:** 41 minutes, from the first retained Task 1 verifier event through the Task 3 commit
- **Started:** 2026-10-20T16:02:44-04:00
- **Completed:** 2026-10-20T16:43:42-04:00
- **Tasks:** 3
- **Files modified:** 15 in the measured plan diff

The persisted plan ledger measures five commits through `plan_head_after`, including the two checkpoint/document commits that recorded and adopted the user-approved D-07 amendment. The task table below lists the three atomic task commits.

## Accomplishments

- Executed 58 exact Task 1 subjects for independently specified wc answers and three semantically reached mutations across interpreter and native engines.
- Executed 53 exact Task 2 subjects: six interpreter sink controls, seven compiled-C fwrite/fflush controls, 27 native cleanup and process controls, and 13 CLI writer controls.
- Executed 28 exact Task 3 subjects proving both consumers load the same `lib/scan.schway` path and digest, and that one cloned scanner edit changes both consumer identities and both interpreter/native outputs.
- Recorded six passing bounded runs (139 completed subjects), their exact source hashes and raw-log digests, five earlier failed attempts as historical failures, and the local-only limitations in [41-local-controls.json](./evidence/41-local-controls.json).

## Task Commits

Each task was committed atomically:

1. **Task 1: Independent wc byte answers and reached mutants** — `cf26eb75` (`test`)
2. **Task 2: C/Go failures, physical discharge, and actual broken pipes** — `ae4f6a39` (`test`)
3. **Task 3: Shared-source identity and receipt controls** — `43a34011` (`test`)

**Plan metadata:** `799d9d07` (`docs: complete independent wc and output failure evidence plan`).

## Files Created/Modified

- [main_phase41_wc_test.go](../../../cmd/schway/main_phase41_wc_test.go) adds independent literal byte expectations and reached mutation controls.
- [interp_phase41_output_test.go](../../../internal/compiler/interp/interp_phase41_output_test.go), [cgen_phase41_output_test.go](../../../internal/compiler/cgen/cgen_phase41_output_test.go), and [native_phase41_unit_test.go](../../../internal/compiler/native/native_phase41_unit_test.go) distinguish sink, emitted-C stdio, CLI transport, physical release, and process-signal outcomes. `interp/export_test.go` provides the test-only sink access seam.
- [session_phase41_identity_test.go](../../../internal/compiler/session/session_phase41_identity_test.go) checks the tracked source census, module receipt paths/digests, both consumers' behavior after one scanner mutation, and synthetic receipt controls.
- [phase41-receipt-validator.js](../../../scripts/phase41-receipt-validator.js), [verify-phase41.sh](../../../scripts/verify-phase41.sh), and [required-subjects.json](../../../testdata/phase41/required-subjects.json) bind exact roots, children, source hashes, completion events, and raw-log digests.
- [41-local-controls.json](./evidence/41-local-controls.json) stores the passing run inventories and historical failure references with explicit local-only limits.

## Decisions Made

The user approved the dated D-07 amendment before this continuation. Direct ignored native execution is expected to reach EPIPE/status 3 and the transport diagnostic. The tested Go 1.24 CLI resets inherited ignored SIGPIPE, so both default-public and ignored-public cases produce status 141 without a new application diagnostic; each path has a positive launcher-disposition witness. No production signal preservation was added. Phase 42 owns confirmation on both hosts.

## Deviations from Plan

The Task 3 synthetic receipt controls needed to execute the same checks used by the fixed runner. The runner's receipt validation was extracted into `scripts/phase41-receipt-validator.js` and invoked by both the runner and the synthetic tests. This keeps the planned receipt contract testable without changing production language behavior or adding dependencies.

**Total deviations:** 1 implementation detail. **Impact:** no change to user-visible scope, language semantics, or host evidence claims.

## Issues Encountered

The pre-amendment `ignored-public` checkpoint assertion failed under Go 1.24 because the public CLI resets the inherited ignored signal disposition. That failed log remains identified as historical in the local receipt. After the user's explicit approval, the exact launcher-boundary expectation passed with the required positive witness. No artificial TDD red was claimed for behavior that was already implemented.

## User Setup Required

None.

## Next Phase Readiness

Plan 03's bounded runtime and source-identity evidence is complete. Plan 04 remains responsible for installed-surface and diagnostic guidance controls plus the clean-checkout utility guide. Phase 42 still owns the final source-bound macOS/Linux evidence set; this plan makes no dual-host or full-suite claim.

---
*Phase: 41-explicit-file-output-and-wc*
*Completed: 2026-10-20*

## Self-Check: PASSED

The summary and local evidence artifact exist, all three task commits are ancestors of the current plan head, and the persisted plan ledger measures five commits through `43a34011`.
