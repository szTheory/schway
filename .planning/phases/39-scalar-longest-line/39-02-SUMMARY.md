---
phase: 39-scalar-longest-line
plan: "02"
subsystem: testing
tags: [FileBytes, native-observer, fixture-ledger, longest-line]

requires:
  - phase: 39-01
    provides: [runnable longest_line source closure, independent APP-15 answers and reached mutations]
provides:
  - Exact public cap, unreadable-file, missing-file, directory, path-privacy, and success tuples on both engines.
  - Native physical allocation, read, free, and descriptor-close receipts for the longest_line application.
  - Independent Phase34 and Phase36 admission of exactly two hash-pinned Phase39 source paths.
affects: [phase-39-closeout, phase-40, phase-41, APP-16]

actuals:
  tokens: 15627
  tasks: 3
  commits: 4
commits: 4
plan_head_before: be7aeb507b35ea7d7a164948b788badeabb1e60e
plan_head_after: 2b4b29af7d262c1b3e5e5c141b554be0fb433d2c

tech-stack:
  added: []
  patterns:
    - Public file outcomes use independently fixed decimal strings and exact exit/stdout/stderr tuples.
    - Native owner and descriptor cleanup are checked from observer receipts independently of program events.
    - Historical inventory consumers validate additive ledgers independently against closed tracked-source sets.

key-files:
  created:
    - cmd/schway/main_phase39_longest_line_test.go
    - internal/compiler/native/native_phase39_longest_line_test.go
    - internal/compiler/session/session_phase39_fixture_ledger_test.go
    - testdata/phase39/new-fixture-ledger.json
    - .planning/phases/39-scalar-longest-line/39-02-03-red-evidence.json
  modified:
    - internal/compiler/session/session_phase34_prechange_test.go
    - internal/compiler/session/session_phase36_prechange_test.go

key-decisions:
  - "Keep byte counting in ordinary Schway source and use the existing bounded FileBytes adapter."
  - "Keep Phase34 and Phase36 ledger checks independent while admitting the same two exact Phase39 paths and source hashes."

patterns-established:
  - "Each public engine is compared to literal APP-15 and APP-16 answers before engine agreement is considered."
  - "Native physical receipts assert allocation, free, double-free, open, close, bytes-read, read-call, and request-size counts."

requirements-completed: [APP-16]
coverage:
  - id: D1
    description: Both public engines preserve literal boundary answers and exact path-free file error tuples.
    requirement: APP-16
    verification:
      - kind: integration
        ref: cmd/schway/main_phase39_longest_line_test.go#TestPhase39FileRunOutcomes
        status: pass
    human_judgment: false
  - id: D2
    description: The longest_line native application has observed owner release, descriptor close, acquisition faults, and reached cleanup/read mutants.
    requirement: APP-16
    verification:
      - kind: integration
        ref: internal/compiler/native/native_phase39_longest_line_test.go#TestPhase39LongestLinePhysicalCleanup
        status: pass
    human_judgment: false
  - id: D3
    description: The two Phase39 source additions are admitted by both closed historical inventory consumers with hash, path, and tracked-set controls.
    requirement: APP-16
    verification:
      - kind: unit
        ref: internal/compiler/session/session_phase34_prechange_test.go#TestPhase39FixtureLedgerAdmissions
        status: pass
      - kind: unit
        ref: internal/compiler/session/session_phase34_prechange_test.go#TestPhase39FixtureLedgerControls
        status: pass
      - kind: unit
        ref: internal/compiler/session/session_phase39_fixture_ledger_test.go#TestPhase39FixtureLedgerAdmissions
        status: pass
      - kind: unit
        ref: internal/compiler/session/session_phase39_fixture_ledger_test.go#TestPhase39FixtureLedgerControls
        status: pass
    human_judgment: false

duration: 14min
completed: 2026-10-19
status: complete
---

# Phase 39 Plan 02: Scalar longest_line file boundaries Summary

**Both engines enforce exact longest_line file outcomes, while native receipts measure cleanup and two closed inventories admit the new sources.**

## Performance

- **Duration:** 14 min
- **Started:** 2026-10-19T20:22:15-04:00
- **Completed:** 2026-10-19T20:35:41-04:00
- **Tasks:** 3
- **Files modified:** 7

## Accomplishments

- Added fixed boundary cases for 0, 1, 65,535, and 65,536 non-LF bytes, maximum-size LF-only input, and a maximum-size input ending in LF. Both public engines returned the literal decimal answers.
- Pinned exact public tuples for cap-plus-one, missing input, and an actually unreadable mode-000 regular file. A directory refusal remains a separate policy case. Path parent markers and basenames were absent from both output streams; a shell-punctuation and non-ASCII path printed only its fixed answer.
- Measured the native application's actual reads, allocations, frees, and descriptor closes. Reached missing-free and short-read adapter mutants in private copies.
- Added a sorted Phase39 ledger for exactly the longest_line library and entry source. Phase34 and Phase36 independently validate its schema, paths, hashes, reasons, prior-ledger exclusions, tracked-set closure, and mutation controls.
- Kept APP-15's earlier evidence intact and reran its public tracer, answer matrix, mutation controls, helper answer/defect roots, and binding identity root.

## Task Commits

1. **Task 39-02-01:** `02f4e135` — test(39-02): pin public file boundary outcomes
2. **Task 39-02-02:** `e098eda2` — test(39-02): observe longest-line file cleanup
3. **Task 39-02-03 RED:** `2a5baf75` — test(39-02): add failing fixture ledger admission tests
4. **Task 39-02-03 GREEN:** `2b4b29af` — feat(39-02): admit longest-line sources to closed inventories

The measured plan range is four commits from `be7aeb507b35ea7d7a164948b788badeabb1e60e` through `2b4b29af7d262c1b3e5e5c141b554be0fb433d2c`. The realized tracked diff is 62,507 characters, or 15,626.75 estimate-scale tokens (recorded as 15,627).

## Files Created/Modified

- `cmd/schway/main_phase39_longest_line_test.go` — public cap, error tuple, opaque path, and path privacy matrix.
- `internal/compiler/native/native_phase39_longest_line_test.go` — private application/adapter/observer copies and physical cleanup controls.
- `internal/compiler/session/session_phase39_fixture_ledger_test.go` — Phase36 admission and independent controls.
- `internal/compiler/session/session_phase34_prechange_test.go` — Phase34 ledger consumer and controls.
- `internal/compiler/session/session_phase36_prechange_test.go` — Phase36 ledger consumer and existing caller updates.
- `testdata/phase39/new-fixture-ledger.json` — the two source hashes and consumer reasons.
- `.planning/phases/39-scalar-longest-line/39-02-03-red-evidence.json` — validated RED run and semantic assessment.

## Decisions Made

- Byte counting stays in the ordinary Schway helper, using the existing FileBytes owner and public run route. No compiler semantics, dependency, backend, host counting algorithm, or production adapter change was needed.
- The two historical inventory validators remain separate. Each pins the same allowlist and current source hashes, and each checks its own failure controls.
- The Phase34 validator is in the existing `session_test` package while the Phase36 validator is in `session`. The planned single-package test placement could not directly call both private test validators; the named roots are therefore present in each existing package context and the focused selector runs both.

## Verification

The final bounded acceptance runs passed with no skips:

- `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^TestPhase39FileRunOutcomes$' -count=1 -v -timeout=600s` — both engines ran 22 boundary, opaque-path, and refusal subjects. Log: `/tmp/schway39-outcomes.Q4L5q4`.
- `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/native -run '^TestPhase39LongestLinePhysicalCleanup$' -count=1 -v -timeout=600s` — all six named physical subjects ran. Log: `/tmp/schway39-physical.EUVc9B`.
- `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestPhase39FixtureLedger(Admissions|Controls)$' -count=1 -v -timeout=120s` — both package contexts passed admission and 14 controls apiece. Log: `/tmp/schway39-ledger.Wy1crC`.
- `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway ./internal/compiler/session -run '^TestPhase39LongestLine(PublicFileRunTracer|PublicFileMatrix|PublicMutationControls|AnswersAndDefects|BindingIdentity)$' -count=1 -v -timeout=600s` — Plan01's two-engine public tracer, 20 literal answer subjects, four reached public mutation subjects, helper roots, and binding identity passed. Log: `/tmp/schway39-answers.bZsUx8`.

The native receipt is written to `SCHWAY_PHASE31_RECEIPT` under the test's `t.TempDir()/receipt`, parsed before that temporary directory is removed, and compared against exact counters. For the successful `x LF last` input it recorded one allocation, one free, zero double frees, one open, one close, six bytes read, two read calls, and a maximum request of 65,537. The 65,536-byte input read 65,536 bytes in two calls; cap-plus-one read 65,537 bytes in one call and returned `FileError.FileTooLarge\n`. Read-EIO freed once and closed once with no bytes; malloc-null performed no successful allocation, free, or read and closed once. The missing-free mutant retained the typed refusal with zero frees; the short-read mutant returned the truncated literal `65536\n` after only 65,536 physical bytes.

APP-15 remains supported by the earlier Plan01 summary and the fresh combined run above. Historical M007 receipts and source snapshots were not rewritten and are not presented as new Phase39 evidence. Full/race suites and hosted cross-host receipts were not run under the authorized bounded scope; Phase42 owns final two-host binding.

## TDD Evidence

The RED report in `39-02-03-red-evidence.json` records both inventory consumers failing on the intended assertion that the two committed Phase39 source paths were not ledgered. `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK`; semantic inspection confirmed the failure was not discovery, build, setup, or fixture failure. The GREEN commit then admitted the two paths and the focused selector passed.

## Deviations from Plan

**1. [Rule 3 - Blocking plan/package mismatch] Kept each validator test in its existing Go package context**
- **Found during:** Task 39-02-03
- **Issue:** The plan specified one `package session` file for both validators, but the Phase34 validator is defined in `package session_test` and is unavailable from `package session`.
- **Fix:** Kept Phase36 roots in the new internal-package file and placed Phase34 roots in its existing external-package test file. Both use the required names, and the exact selector executes both.
- **Files modified:** `internal/compiler/session/session_phase34_prechange_test.go`, `internal/compiler/session/session_phase39_fixture_ledger_test.go`
- **Verification:** The final ledger selector reported passing `phase34/` and `phase36/` controls, with no skips.
- **Committed in:** `2b4b29af`

**Total deviations:** 1 plan adjustment.
**Impact on plan:** Both historical validators remain independent and directly exercised; no production files or exported APIs changed.

## Issues Encountered

The first native test compile found an unused cap path marker and was corrected before acceptance. The first RED evidence record omitted the Go package summary and was rejected as `INVALID_RED`; the record was corrected from the unchanged captured test report, then classified `RED_EVIDENCE_OK`. No authentication gate occurred.

## User Setup Required

None.

## Next Phase Readiness

APP-16 has bounded public and physical evidence, and its exact source additions are admitted by both existing inventory consumers. APP-15 remains cross-referenced to Plan01. The two documented concurrency assumptions remain unresolved: external mutation consistency and cleanup under cancellation or abrupt process exit. This plan makes no claim about them, and it does not supply Phase42's cross-host receipt.

---
*Phase: 39-scalar-longest-line*
*Completed: 2026-10-19*

## Self-Check: PASSED

- Summary and all seven planned source/fixture artifacts exist at the recorded paths.
- All four task commits are ancestors of the plan head; the measured plan commit count is four.
- The final bounded acceptance commands passed with no skips, and the protected M007 receipts and source snapshots are unchanged.
