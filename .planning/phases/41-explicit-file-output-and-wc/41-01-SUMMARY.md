---
phase: 41-explicit-file-output-and-wc
plan: "01"
subsystem: compiler
tags: [schway, explicit-output, ownership, wc, validation, evidence]

requires: []
provides:
  - "A runnable shared-scan wc consumer admitted through the finite main(PathToken) -> Unit route."
  - "Explicit Unit output with bounded chunk writes, release-before-output, and transport-over-cap failure precedence."
  - "Independent helper-effect/provenance validation and exact current-source census admission for wc.schway."
affects: [phase41-02, phase41-03, compiler-output, source-census]

commits: 5
plan_head_before: a53777e6526644cd54462fb5c59f861a5f7d1d1a
plan_head_after: 46218d41e80953b5b040592394c4b8c2265a1a22

tech-stack:
  added: []
  patterns:
    - "A closed Unit file-application route is admitted independently by every checker and runtime consumer."
    - "Fixed verification groups record exact package/root inventories and source-hashed receipts."

key-files:
  created:
    - examples/longest_line/wc.schway
    - scripts/verify-phase41.sh
    - testdata/phase41/required-subjects.json
    - testdata/phase41/new-fixture-ledger.json
    - internal/compiler/session/session_phase41_fixture_ledger_test.go
    - cmd/schway/main_phase41_wc_test.go
    - internal/compiler/interp/interp_phase41_output_test.go
    - internal/compiler/cgen/cgen_phase41_output_test.go
  modified:
    - internal/compiler/syntax/parser.go
    - internal/compiler/check/check.go
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/originvalidate/originvalidate.go
    - internal/compiler/pathoracle/pathoracle.go
    - internal/compiler/interp/interp.go
    - internal/compiler/cgen/cgen.go
    - internal/compiler/cgen/cgen_program.go
    - internal/compiler/session/session.go
    - cmd/schway/main.go
    - internal/compiler/session/session_phase34_prechange_test.go
    - internal/compiler/session/session_phase36_prechange_test.go
    - internal/compiler/session/session_phase40_product_test.go

key-decisions:
  - "Keep explicit Unit output as a separately checked finite route; preserve the legacy implicit U64 serializer and Phase27 outcomes."
  - "Derive helper closure, release ordering, and output safety independently in each consumer rather than sharing an admission boolean."
  - "Admit only wc.schway as the new current source and leave historical ledgers and receipts byte-identical."

patterns-established:
  - "Application output accepts whole explicit chunks up to the bound; a failing transport while flushing accepted output takes precedence over cap diagnosis."
  - "Current fixture admission is additive and cannot rewrite historical inventory evidence."

requirements-completed: [APP-18, APP-19, APP-20]
coverage:
  - id: D1
    description: "The sibling wc program imports lib.scan and prints explicit LINES WORDS BYTES bytes on interpreter and native."
    requirement: APP-18
    verification:
      - kind: e2e
        ref: "bash scripts/verify-phase41.sh 41-01-01"
        status: pass
    human_judgment: false
  - id: D2
    description: "The bounded Unit route enforces independent helper-effect/provenance checks and releases the acquired owner before output."
    requirement: APP-19
    verification:
      - kind: unit
        ref: "bash scripts/verify-phase41.sh 41-01-01"
        status: pass
    human_judgment: false
  - id: D3
    description: "Unit output, cap, transport precedence, file failures, and historical U64 output retain their specified public outcomes."
    requirement: APP-20
    verification:
      - kind: unit
        ref: "bash scripts/verify-phase41.sh 41-01-02"
        status: pass
    human_judgment: false
  - id: D4
    description: "The new wc source is independently admitted by current census checks without changing historical evidence."
    verification:
      - kind: unit
        ref: "bash scripts/verify-phase41.sh 41-01-03"
        status: pass
    human_judgment: false

duration: 40m
completed: 2026-10-20
status: complete
---

# Phase 41 Plan 01: Explicit file output and wc Summary

**The existing shared file scan now powers a tracked `wc` program through a bounded, explicitly writing Unit route while the legacy U64 path and historical source evidence remain intact.**

## Performance

- **Duration:** 40 min
- **Started:** 2026-10-20T18:14:07Z (plan-start proxy: plan commit)
- **Completed:** 2026-10-20T18:54:04Z
- **Tasks:** 3
- **Files modified:** 24 unique paths, including task RED evidence

## Accomplishments

- Added `examples/longest_line/wc.schway`, which imports the existing `lib.scan`, writes only explicit `LINES WORDS BYTES` output plus LF, and works with both interpreter and native execution. Empty input yields `0 0 0\n`; the existing `longest_line` U64 route still yields its prior decimal bytes.
- Implemented the finite Unit file route with independent bounded helper-effect/provenance checks, generated owner release before output, whole-chunk cap admission, and transport failure precedence over cap errors. The CLI preserves the exact path-free FileError outcomes and differentiates raw child SIGPIPE from evidence-wrapper failure.
- Added exact current-source admission for `wc.schway` to the Phase34/36 census checks and four-source Phase40 identity closure; historical ledgers, receipts, and frozen hashes were preserved byte-for-byte.
- Added fixed task inventories and a source-hashed Phase41 verification runner. The three commands passed 9, 74, and 35 exact selected subjects respectively (118 total). Each successful receipt recorded source hashes for its verification inputs.

## Task Commits

Each task was committed atomically; TDD RED commits are included in the task sequence:

1. **Task 1 RED: public wc tracer** — `6a254e96` (`test`)
2. **Task 1 GREEN: checked Unit route and tracer** — `f2f2d272` (`feat`)
3. **Task 2: output caps, transport precedence, and legacy controls** — `97d41b8c` (`feat`)
4. **Task 3 RED: expose implicit ledger admission** — `ed979c13` (`test`)
5. **Task 3 GREEN: admit wc in current census** — `46218d41` (`feat`)

The measured plan commit range is `a53777e6526644cd54462fb5c59f861a5f7d1d1a..46218d41e80953b5b040592394c4b8c2265a1a22` (5 commits). The separate SDK metadata commit follows this summary and the required state updates.

## Verification Evidence

| Command | Result | Receipt |
| --- | --- | --- |
| `bash scripts/verify-phase41.sh 41-01-01` | 9 exact subjects passed | `/tmp/schway-phase41-41-01-01.JTp8AV/receipt.json` |
| `bash scripts/verify-phase41.sh 41-01-02` | 74 exact subjects passed: interpreter 13, C generator 12, CLI 49 | `/tmp/schway-phase41-41-01-02.votRqE/receipt-1.json` through `receipt-3.json` |
| `bash scripts/verify-phase41.sh 41-01-03` | 35 exact subjects passed | `/tmp/schway-phase41-41-01-03.pIKewz/receipt.json` |

Source identities: `wc.schway` SHA256 `ff6210b05ceaaaef22ee68546327428c5b6c1a75a033576682151e2c85c86722`; Phase41 ledger SHA256 `bfab9aca55ace49101b2864ac60a6c527a9a406a0f9ce33237225d811636ae82`. The historical Phase40 scan source identity remained `sha256:b5efd71d8c5bd7aca4be70c1257cedd7afe192089c030cc5763fd5334040ea4b`. Historical Phase34/36/37/39/40 ledgers and Phase34/36 prechange snapshots matched their pre-task copies.

These checks establish the exact bounded Go package/root selections and required native tracer. Generated-C fault-injected write/flush behavior remains assigned to Phase41 Plan03; this plan's Go writer seams and C lowering assertions do not claim that later runtime proof.

## Files Created/Modified

- `examples/longest_line/wc.schway` — runnable shared-scan consumer with explicit Unit writes.
- `internal/compiler/{syntax,check,corevalidate,originvalidate,pathoracle,interp,cgen}` — finite syntax/admission, independent consumer checks, interpreter behavior, and C lowering.
- `cmd/schway/main.go` and `cmd/schway/main_phase41_wc_test.go` — one-call application writer handling and public outcome controls.
- `internal/compiler/interp/interp_phase41_output_test.go`, `internal/compiler/cgen/cgen_phase41_output_test.go` — explicit output, cap, and lowering tests.
- `testdata/phase41/{required-subjects.json,new-fixture-ledger.json}` and `scripts/verify-phase41.sh` — exact inventories, source admission record, and bounded receipt runner.
- `internal/compiler/session/session_phase41_fixture_ledger_test.go` plus the Phase34/36/40 session tests — independent current census joins and historical preservation checks.

## Decisions Made

- Unit output is a closed route alongside the existing U64 serializer; no general effect or entry family was introduced.
- The new route is admitted only after each independent checker proves bounded reachable helpers, output provenance, and release-before-write ordering.
- Output transport errors, including a final flush error, outrank a cap diagnostic if flushing the accepted prefix fails. Default SIGPIPE, inherited ignored SIGPIPE/EPIPE, and evidence-wrapper failure remain distinct outcomes.
- Source admission is a new additive ledger row; historical ledgers, receipts, and golden hashes remain immutable.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking issue] Enabled the existing checked PathToken-to-Unit application route**
- **Found during:** Task 1 (Run sibling wc end-to-end with safe Unit admission)
- **Issue:** The checked file-application build/manifest path did not yet accept the bounded PathToken-to-Unit route, preventing the planned public tracer from reaching runtime.
- **Fix:** Added the missing route resolution in `internal/compiler/session/session.go` while retaining the independent consumer checks.
- **Files modified:** `internal/compiler/session/session.go`
- **Verification:** Task 1 exact tracer group passed, including interpreter/native and the legacy U64 control.
- **Committed in:** `f2f2d272`

**2. [Rule 2 - Missing critical functionality] Allowed a legal zero-write Unit output suffix**
- **Found during:** Task 2 (Pin Unit serialization, cap, transport precedence and legacy bytes)
- **Issue:** The planned zero-write Unit route was rejected because parser/checker/interpreter/C consumer logic required a nonempty output suffix, despite the contract requiring empty stdout for zero writes.
- **Fix:** Allowed the empty suffix across the parser and independent peers while retaining owner, product, release-order, and route checks.
- **Files modified:** `internal/compiler/syntax/parser.go`, `internal/compiler/check/check.go`, `internal/compiler/corevalidate/corevalidate.go`, `internal/compiler/originvalidate/originvalidate.go`, `internal/compiler/pathoracle/pathoracle.go`, `internal/compiler/interp/interp.go`, `internal/compiler/cgen/cgen.go`, `internal/compiler/cgen/cgen_program.go`
- **Verification:** Task 2 exact interpreter/C-generator/CLI groups passed with zero-write and explicit-empty cases.
- **Committed in:** `97d41b8c`

**Total deviations:** 2 auto-fixed (Rule 2: 1, Rule 3: 1). Both were necessary to complete the approved finite route; no dependency or architectural expansion was added.

## Issues Encountered

The GSD `requirements.mark-complete` command set APP-18/19/20 traceability rows to `Complete`, but reported `write_set_complete: false` because the existing checklist syntax bolds each ID and title together (`**APP-18 — ...:**`), while its checkbox matcher expects the ID closed before the title (`**APP-18**`). The requirement checkboxes remain `[ ]`; correcting this shared format/parser mismatch is outside this plan. The implementation also retains the plan's explicit limitation that the designated checked abort-like pre-release defect does not gain a general unwinding guarantee.

## User Setup Required

None — no external service or package setup is required.

## Next Phase Readiness

The runnable wc route, explicit output contract, and current source admission are ready for the remaining Phase41 plans. Plan03 still owns generated-C fault-injected write/flush evidence and must verify the planned process/signal distinctions before that contract is considered fully evidenced.

---
*Phase: 41-explicit-file-output-and-wc*
*Completed: 2026-10-20*

## Self-Check: PASSED

- Summary, runner, and wc source files exist.
- All five task commits are ancestors of the current plan HEAD.
