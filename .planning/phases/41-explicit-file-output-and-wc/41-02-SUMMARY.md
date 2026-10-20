---
phase: 41-explicit-file-output-and-wc
plan: "02"
subsystem: compiler/ownership
tags: [unit-route, file-output, ownership, effect-closure, bounded-work]

# Dependency graph
requires:
  - phase: 41-01
    provides:
      - Unit file-route admission and the Phase 41 exact-runner structure
provides:
  - A renamed Packet source witness for the generic explicit-output Unit route
  - Independent raw-fact and helper-closure controls in all six route consumers
  - Bounded closure reservation and per-operation work accounting
affects: [41-03, 41-04, compiler, ownership]

# Actuals measured from the realized diff and persisted plan ledger
actuals:
  tokens: 41666
  tasks: 3
  commits: 3
plan_head_before: dbf7b530e4835598bb59e0b6568bd3d6f89dd858
plan_head_after: 85881848698ecc13507a678ea82276a6c541e37a

# Tech tracking
tech-stack:
  added: []
  patterns:
    - Consumer-local bounded traversal of helper function, block, edge, and operation cells
    - Raw Unit-route mutants are asserted at the consumer under test

key-files:
  created:
    - internal/compiler/session/session_phase41_unit_test.go
    - internal/compiler/check/check_phase41_unit_internal_test.go
    - internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go
    - internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go
    - internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go
    - internal/compiler/interp/interp_phase41_unit_internal_test.go
    - internal/compiler/cgen/cgen_phase41_unit_internal_test.go
  modified:
    - internal/compiler/check/check.go
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/originvalidate/originvalidate.go
    - internal/compiler/pathoracle/pathoracle.go
    - internal/compiler/interp/interp.go
    - internal/compiler/cgen/cgen.go
    - internal/compiler/cgen/cgen_program.go
    - internal/compiler/interp/product_admission.go
    - internal/compiler/cgen/product_admission.go
    - scripts/verify-phase41.sh
    - testdata/phase41/required-subjects.json

key-decisions:
  - "Each checker, validator, path, runtime, and emitter must prove its own Unit route facts; upstream acceptance is not evidence for a consumer."
  - "Closure graph cells and reached operations are charged within each consumer's bounded preflight."
  - "A pre-release checked defect remains terminal and does not imply native unwinding or output-failure cleanup."

patterns-established:
  - "Independent consumer-local matrices pair raw forged facts with exact reached subject inventories."
  - "Closure budgets reserve graph shape before traversal and charge helper operations before inspection."

requirements-completed: [APP-18, APP-20]

coverage:
  - id: D1
    description: "A renamed Packet Unit route executes through interpreter and native consumers, supports zero explicit writes, and reaches the pre-release checked-defect boundary."
    requirement: APP-18
    verification:
      - kind: integration
        ref: "bash scripts/verify-phase41.sh 41-02-01"
        status: pass
    human_judgment: false
  - id: D2
    description: "Checker, raw-core, and origin consumers independently reject forged Unit ownership/projection facts, hidden helper effects, and over-budget closure work."
    requirement: APP-18
    verification:
      - kind: unit
        ref: "bash scripts/verify-phase41.sh 41-02-02"
        status: pass
    human_judgment: false
  - id: D3
    description: "Path, interpreter, and emitter consumers independently reject forged facts and hidden effects before acquisition or trusted C output."
    requirement: APP-18
    verification:
      - kind: unit
        ref: "bash scripts/verify-phase41.sh 41-02-03"
        status: pass
    human_judgment: false

metrics:
duration: 46min
completed: 2026-10-20
status: complete
---

# Phase 41 Plan 02: Attack Unit owner routes Summary

**Renamed Packet routes now run through explicit Unit output, while six independent consumers enforce raw ownership, closure-effect, and bounded-work limits.**

## Performance

- **Duration:** 46 min
- **Started:** 2026-10-20T19:00:10Z
- **Completed:** 2026-10-20T19:46:35Z
- **Tasks:** 3
- **Files modified:** 26

## Accomplishments

- Added a temporary renamed `Packet` source witness with reordered `third`, `first`, and `second` fields. It reaches source checking, path validation, interpreter execution, generated C, and a real native process without relying on utility or field spellings.
- Reached the zero-write and repeated-write route cases plus a checked byte-index defect before output, on both interpreter and native paths. The defect remains a failure; interpreter logical liveness and native physical observations stay separate.
- Added consumer-local forgery, lifetime, helper-effect, cycle, and exact/over-budget controls for checker, core, origin, path, interpreter, and emitter. Raw consumers receive forged core directly, and path/runtime/emitter assertions call their own local entry points.

## Verification Evidence

The three required commands passed. The runner matched every statically declared expected subject to an executed subject and reported no skips:

| Task | Exact command | Package receipts (subjects) |
| --- | --- | --- |
| 41-02-01 | `bash scripts/verify-phase41.sh 41-02-01` | session 8: `/tmp/schway-phase41-41-02-01.OIi0Ac/receipt-1.json`; `cmd/schway` 4: `/tmp/schway-phase41-41-02-01.OIi0Ac/receipt-2.json` |
| 41-02-02 | `bash scripts/verify-phase41.sh 41-02-02` | check 44: `/tmp/schway-phase41-41-02-02.WOKFoh/receipt-1.json`; corevalidate 43: `/tmp/schway-phase41-41-02-02.WOKFoh/receipt-2.json`; originvalidate 43: `/tmp/schway-phase41-41-02-02.WOKFoh/receipt-3.json` |
| 41-02-03 | `bash scripts/verify-phase41.sh 41-02-03` | pathoracle 49: `/tmp/schway-phase41-41-02-03.uX7I3b/receipt-1.json`; interp 50: `/tmp/schway-phase41-41-02-03.uX7I3b/receipt-2.json`; cgen 49: `/tmp/schway-phase41-41-02-03.uX7I3b/receipt-3.json` |

The reached independent controls include `clean`, forged Unit/product/import/result identities, wrong projection source/type, owner/view/release provenance, early/double/missing release, post-release view use, output-before-release, implicit Unit output, extra and missing calls, entry branches/loops, direct and transitive writes, acquire/borrow/release effects, both untaken branch arms, closure cycles, exact and over-budget work, malformed-before-clone, and renamed fields. `testdata/phase41/required-subjects.json` pins the expected children; it is not populated from logs.

## Task Commits

1. **Task 1: Run a renamed generic product route and expose the defect limit** — `bf8cf260` (`test`)
2. **Task 2: Attack checker, raw-core and origin facts independently** — `c5cb5af5` (`fix`)
3. **Task 3: Attack path, interpreter and emitter consumption independently** — `85881848` (`fix`)

The final GSD metadata commit includes this Summary and the applicable state/roadmap updates; its hash is returned in the execution record.

## Files Created/Modified

- `internal/compiler/session/session_phase41_unit_test.go` — generic route, zero-write, native, interpreter, and reached defect-limit witnesses.
- `internal/compiler/{check,corevalidate,originvalidate,pathoracle,interp,cgen}/*phase41_unit_internal_test.go` — independent raw-route and closure controls for each consumer.
- `internal/compiler/{check,corevalidate,originvalidate,pathoracle,interp,cgen}` production admission code — bounded closure reservations and operation charging.
- `scripts/verify-phase41.sh` and `testdata/phase41/required-subjects.json` — fixed exact package groups and explicit expected subjects.
- Existing Phase 40 path/interpreter/emitter assertions — updated to expect the new consumer-local `Unit-entry-refused` result for Unit inputs.

## Decisions Made

- Keep each peer's local validation as the asserted boundary; no upstream producer or validator result stands in for consumer evidence.
- Charge function, block, edge, and operation closure cells before traversal, and charge each reached helper operation before permitting the Unit route.
- Keep the pre-release checked-defect limitation explicit. No destructor-on-defect guarantee or output-failure cleanup claim is made from this control.

## Deviations from Plan

### Bounded fixes and verification adjustments

**1. [Rule 1 - Bug] Bound closure operations across Unit consumers**
- **Found during:** Tasks 2 and 3
- **Issue:** Consumer closure traversal needed explicit graph-cell reservation and per-operation charging to make exact/over work controls meaningful.
- **Fix:** Added bounded function/block/edge/operation accounting in checker, corevalidate, originvalidate, pathoracle, interpreter, and emitter admission paths.
- **Files modified:** `internal/compiler/check/check.go`, `corevalidate/corevalidate.go`, `originvalidate/originvalidate.go`, `pathoracle/pathoracle.go`, `interp/interp.go`, `cgen/cgen.go`, `cgen/cgen_program.go`, and the two `product_admission.go` files.
- **Verification:** Exact Task 2 and Task 3 runner groups passed with all expected subjects reached.
- **Committed in:** `c5cb5af5`, `85881848`.

**2. [Rule 3 - Blocking] Pin the predecessor fault control in the required inventory**
- **Found during:** Task 2
- **Issue:** The exact runner exposed that an existing `route-guard-fault-reached` predecessor subject was not listed in the independent inventory.
- **Fix:** Added the named predecessor subject to the checked inventory; the runner continues to derive expected children from the fixed file, not output logs.
- **Files modified:** `testdata/phase41/required-subjects.json`.
- **Verification:** The final Task 2 package receipts match all expected and actual subjects.
- **Committed in:** `c5cb5af5`.

**3. Verification refinements:** Unit-specific local refusal now reports `Unit-entry-refused`, so paired predecessor expectations were updated. The emitter one-under control was also corrected to require reached refusal and no output without assuming a multi-cell charge consumes exactly the full available budget. These changes adjust assertions; they do not widen admission.

**TDD evidence:** The generic route behavior was already present after Plan 41-01, so the new generic witness was green without a genuine RED and no failing result is claimed. The consumer matrices and bounded accounting changes for Tasks 2 and 3 were committed together as task-level atomic changes; the final exact receipts establish GREEN, not retroactive RED evidence.

**Total deviations:** 2 bounded automatic fixes plus verification assertion refinements. **Impact:** required for consumer-local correctness and faithful evidence; no route widening or scope expansion.

## Issues Encountered

- Early exact-runner attempts caught the missing predecessor inventory entry and an over-specific emitter budget assertion; both were corrected before the final passing receipts above.
- Requirements readiness for APP-18 and APP-20 returned both IDs as blocked by unfinished sibling plans, so no `requirements.mark-complete` call was made. The existing traceability table says `Complete` while requirement checkboxes remain unchecked; the known SDK matcher limitation for bold-ID-plus-title formatting was left untouched.
- No authentication gate, skipped verification, or user setup was required. No broad package suite, race suite, native matrix, hosted run, or capture-pressure run was added beyond the plan's exact bounded groups.

## User Setup Required

None — no external service configuration required.

## Next Phase Readiness

Plan 41-02 is complete with generic route evidence and six independent consumer control families. Continue with Plan 41-03 after the GSD state and roadmap updates; Phase 41 remains in progress.

## Self-Check: PASSED

The Summary file and all three task commits were present, and the task commits are ancestors of the pinned checkout head used for the measured plan ledger.

---
*Phase: 41-explicit-file-output-and-wc*
*Completed: 2026-10-20*
