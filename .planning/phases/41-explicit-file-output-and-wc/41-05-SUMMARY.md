---
phase: 41-explicit-file-output-and-wc
plan: "05"
subsystem: compiler/diagnostics
tags: [diagnostics, unit-output, file-routes, surface-manifest, gap-closure]

requires:
  - phase: 41-04
    provides: "The bounded PathToken -> Unit file route, its diagnostic fixtures and installed surface witnesses."
provides:
  - "Located, route-naming diagnostics for the refused neighbors of the Unit file route."
  - "A checker refusal for an entry-declared consumer record on both product file routes."
  - "Accurate product.charged_work and file-route import text in the installed surface."
affects: [phase-41-verification, phase-42-host-validation, installed-cli-discovery]

actuals:
  tokens: 10653
  tasks: 3
  commits: 4
commits: 4
plan_head_before: 1129937d15042e12bf35711fcb59a25d631aaf18
plan_head_after: 83687e412bbb23b45be95f7f9d23a5b6dca44883

tech-stack:
  added: []
  patterns:
    - "A new checker refusal sits after every other rule, so it can only move an already-refused program to an earlier, located diagnostic."

key-files:
  created:
    - .planning/phases/41-explicit-file-output-and-wc/deferred-items.md
  modified:
    - internal/compiler/check/check.go
    - internal/compiler/syntax/parser.go
    - internal/compiler/surfacemanifest/manifest.go
    - cmd/schway/main_phase41_diagnostics_test.go
    - testdata/phase40/surface-witnesses.json
    - testdata/phase41/surface-witnesses.json
    - testdata/phase41/diagnostic-examples.md
    - .planning/phases/41-explicit-file-output-and-wc/41-UAT.md
    - .planning/phases/40-shared-scanstats-and-product-types/40-VERIFICATION.md

key-decisions:
  - "The import requirement is on the consumer's record type, not the consumer function; an entry-local consumer returning an imported record stays accepted."
  - "The refusal reuses check.file_bytes_owner_product_route; no new diagnostic codes."
  - "Text after the first write keeps syntax.expected_rbrace and changes only its message, in the uncensused fileBytesUnitBody."

requirements-completed: [DX-26]

coverage:
  - id: D1
    description: "An entry-declared consumer record is refused at the consumer call on the Unit and U64 product routes, with both accepted local-consumer forms still checking."
    requirement: DX-26
    verification:
      - kind: integration
        ref: "cmd/schway/main_phase41_diagnostics_test.go#TestPhase41UnitRouteNeighborDiagnostics"
        status: pass
    human_judgment: false
  - id: D2
    description: "Missing projection, extra entry calls and text after the first write report the Unit-route rule and a correction, one diagnostic each."
    requirement: DX-26
    verification:
      - kind: integration
        ref: "cmd/schway/main_phase41_diagnostics_test.go#TestPhase41UnitRouteNeighborDiagnostics"
        status: pass
    human_judgment: false
  - id: D3
    description: "Installed work-limit and file-route constraint text match the enforced rules."
    requirement: DX-26
    verification:
      - kind: unit
        ref: "internal/compiler/surfacemanifest#TestPhase40ProductWorkManifestUsesExactContract"
        status: pass
    human_judgment: false
  - id: D4
    description: "Programs accepted at 31b9c58a produce byte-identical core and debug-map output; no lowering or peer source changed."
    verification:
      - kind: e2e
        ref: "baseline core and debug-map comparison against 31b9c58a (206 identical accepted outputs)"
        status: pass
    human_judgment: false

duration: 5min
completed: 2026-12-14
status: complete
---

# Phase 41 Plan 05: DX-26 diagnostics gap closure Summary

**Refused neighbors of the Unit file route now report a located, route-naming diagnostic, and the installed surface states the real work bound and record import rule.**

## Performance

- **Duration:** about 5 min (approximate; the start time was not recorded)
- **Completed:** 2026-12-14
- **Tasks:** 3
- **Commits:** 4 code commits before this summary

## Accomplishments

- A consumer whose record is declared in the entry file is refused by the checker at the `scan` token instead of by corevalidate with only a function ID.
- A Unit entry that writes without projecting reports the missing projection at the first write instead of `type.scalar_signature`.
- Extra entry calls report the rule the checker enforces; a subset of fields is still accepted.
- A statement or value after the first write keeps `syntax.expected_rbrace`, with route guidance and exactly one diagnostic.
- `product.charged_work` now says C includes function, block, edge and operation cells. The value stays 262160.

## Task Commits

1. **Task 1 (tracer): located refusal for an entry-local consumer record** - `d305349a` (fix)
2. **Task 2: Unit-route messages** - `2a11d391` (test, failing first), `c4532f92` (fix)
3. **Task 3: limit text, route wording, UAT line, guard repair** - `83687e41` (fix)

## Decisions Made

- **Manifest wording limit.** The compiler does not require the consumer function to be imported. A function defined in the entry module that returns an imported record passes `check`. The installed sentences naming an "explicitly imported" consumer function were broader than the enforced rule. Both constraint sentences now require an imported record type. Admission did not change.
- **W4 statement confirmed.** The preflight in corevalidate, originvalidate, pathoracle and interp (and cgen) computes C as raw product cells plus one cell per function, block, edge and operation, so the new sentence is true of all of them.

## Deviations from Plan

**1. Pre-existing guard drift repaired (planned in Task 3)**
- At 31b9c58a `TestVerificationGroundednessFrontierIsPinned` failed on two table rows in 40-VERIFICATION.md whose command spans named no package. Only the first cell of each row was reworded. Results and findings are unchanged.

No auto-fixed deviations.

## Issues Encountered

- **The plan's format check does not pass.** `gofmt -l internal cmd` prints eight files. All are unchanged since 31b9c58a and none was touched here, so they were left alone and listed in `deferred-items.md`. The files changed by this plan are not in the list. Two of the eight sit in peer directories that this plan required to stay unchanged.
- The new tests failed before each change, as intended.

## Known limits left in place

- The `syntax` strings of the two file-route surface entries still say "imported" consumer. The plan required entry forms to stay unchanged.
- The "Still open, misleading diagnostics" paragraph in 41-UAT.md is now partly out of date: the local-record, missing-projection and at-most-once items are fixed here; the immutable `let` item remains. The plan limited the UAT edit to the item 4 evidence line.
- The missing-projection refusal is located at the first entry statement. In a body with no projection that starts with `if` or `while`, it points there rather than at a write.
- Out of scope as planned: 40-VERIFICATION W1, W2, W3 and the two Info anti-patterns in 41-VERIFICATION.md.

## User Setup Required

None.

## Next Phase Readiness

The DX-26 diagnostics gap is ready for re-verification. Full-suite, race and two-host evidence remain Phase 42 work.

## Self-Check: PASSED

- `d305349a`, `2a11d391`, `c4532f92` and `83687e41` are ancestors of HEAD.
- The focused tests in the plan's verify blocks passed, as did the baseline identity comparison and the empty peer and lowering diff. The one failing verify command is the format check described above.

---
*Phase: 41-explicit-file-output-and-wc*
*Completed: 2026-12-14*
