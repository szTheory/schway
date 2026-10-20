---
phase: 40-shared-scanstats-and-product-types
plan: "05"
subsystem: diagnostics
tags: [go, product-types, cli, diagnostics, uat, glow]

# Dependency graph
requires:
  - phase: 40-04
    provides: Product constructors, projections, and scalar-loop product-tail checking
provides:
  - Named, bounded unknown-product-field diagnostics across constructor and projection paths
  - Clear bound-local constructor guidance with the existing literal refusal preserved
  - Fresh CLI and Glow 80-column evidence for the pending G-40-1 human recheck
affects: [phase-40-uat, diagnostic-guidance]

# Actuals (#2632): chars/4 over the realized plan diff; commits measured from the persisted plan ledger.
actuals:
  tokens: 12313
  tasks: 3
  commits: 3
plan_head_before: bb32fd410c2bae8ea85fd41a275001f950a9a630
plan_head_after: 0aebd6ab7a219206ae40769ead130637864cd782

# Tech tracking
tech-stack:
  added: []
  patterns:
    - Bounded declaration-ordered field context shared by related checker diagnostics
    - Retained CLI/rendering evidence checked without requiring Glow in regression environments

key-files:
  created:
    - cmd/schway/main_phase40_diagnostics_test.go
    - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-samples-g40-1.json
    - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-g40-1.md
    - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-g40-1-glow80.txt
  modified:
    - internal/compiler/check/check.go
    - internal/compiler/check/scalar.go
    - internal/compiler/check/check_phase40_diagnostics_test.go
    - internal/compiler/syntax/parser.go
    - internal/compiler/syntax/parser_phase40_refusal_test.go
    - .planning/phases/40-shared-scanstats-and-product-types/40-UAT.md

key-decisions:
  - Keep diagnostic codes, source spans, repair authority, protocol escaping, and admission rules unchanged.
  - Use an explicitly illustrative Count/value example; binding 7 satisfies the existing U64 field type.
  - Retain Glow's raw width-80 output as review evidence while keeping Glow out of test-user prerequisites.

patterns-established:
  - Unknown-field suggestions preserve declaration order and cap context by both item count and ASCII display width.
  - Saved diagnostic evidence is independently checked through the real CLI and retained rendering output.

requirements-completed: [DX-25, REC-02]

# Coverage metadata
coverage:
  - id: D1
    description: Unknown product fields identify the record and offending field with bounded declared-field context.
    requirement: DX-25
    verification:
      - kind: unit
        ref: internal/compiler/check/check_phase40_diagnostics_test.go#TestPhase40NamedProductFieldDiagnostics
        status: pass
      - kind: integration
        ref: cmd/schway/main_phase40_diagnostics_test.go#TestPhase40ProductDiagnosticGuidance/unknown-projection
        status: pass
    human_judgment: false
  - id: D2
    description: Constructor literal refusal explains the existing bound-U64-local rule and its checked correction.
    requirement: DX-25
    verification:
      - kind: unit
        ref: internal/compiler/syntax/parser_phase40_refusal_test.go#TestPhase40ConstructorBoundLocalDiagnostic
        status: pass
      - kind: integration
        ref: cmd/schway/main_phase40_diagnostics_test.go#TestPhase40ProductDiagnosticGuidance
        status: pass
      - kind: unit
        ref: internal/compiler/protocol/protocol_phase34_test.go#TestPhase34HumanSnippetRendering
        status: pass
    human_judgment: false
  - id: D3
    description: Fresh short CLI samples and retained Glow output demonstrate source/caret alignment for human review.
    requirement: REC-02
    verification:
      - kind: integration
        ref: cmd/schway/main_phase40_diagnostics_test.go#TestPhase40ProductDiagnosticReviewEvidence
        status: pass
    human_judgment: true
    rationale: Whether the revised diagnostic copy is immediately clear to a developer remains a user judgment; automated checks establish evidence consistency and marker alignment only.

# Metrics
duration: 11min
completed: 2026-10-20
status: complete
---

# Phase 40 Plan 05: Diagnostic clarity gap closure Summary

**Count diagnostics now name the record and field, bound valid-field context, and explain the checked local-binding correction, with retained Glow 80-column evidence.**

## Performance

- **Duration:** 11 minutes
- **Started:** 2026-10-20T15:44:39Z
- **Completed:** 2026-10-20T15:55:55Z
- **Tasks:** 3
- **Files modified:** 10

## Accomplishments

- Unknown projection and constructor-field diagnostics now name the resolved product and actual label. Optional suggestions follow declaration order and stay within four complete names and 48 ASCII columns; existing codes, offending-token spans, identity behavior, escaping, and repair authority are preserved.
- The non-identifier constructor refusal explains that values must name already-bound U64 locals and includes a short, explicitly illustrative `Count`/`value` example. The bound `7` correction checks, while the direct literal and unbound-name controls remain refused.
- Captured five fresh CLI outcomes, including hidden-type import and the successful bound-local correction. The retained Glow 2.1.2 width-80 transcript has aligned source and caret columns. Its regression reads the artifact and reruns saved inputs through the real CLI without requiring Glow to be installed by test users.
- Appended the G-40-1 implementation follow-up and a new pending human Test 2. The original Test 1, feedback, gap history, missing-fields non-assessment, raw UAT samples, and Phase 39/M007 evidence remain preserved. Human acceptance is still pending.

## Verification

All exact named roots completed with expected children and no skips, using `GOCACHE=/tmp/ai-lang-verification-gocache`:

- `go test ./internal/compiler/check -run '^TestPhase40NamedProductFieldDiagnostics$' -count=1 -v -timeout=60s`
- `go test ./cmd/schway -run '^TestPhase40ProductDiagnosticGuidance$/^unknown-projection$' -count=1 -v -timeout=60s`
- `go test ./internal/compiler/syntax -run '^(TestPhase40ConstructorBoundLocalDiagnostic|TestPhase40UnsupportedProductForms)$' -count=1 -v -timeout=60s`
- `go test ./cmd/schway -run '^TestPhase40ProductDiagnosticGuidance$' -count=1 -v -timeout=60s`
- `go test ./internal/compiler/protocol -run '^(TestPhase34DiagnosticLocations|TestPhase34HumanSnippetRendering)$' -count=1 -v -timeout=60s`
- `go test ./cmd/schway -run '^TestPhase40ProductDiagnosticReviewEvidence$' -count=1 -v -timeout=60s`

Glow was used once to create the retained artifact; no full-package, race, host-matrix, native, sanitizer, or capture-pressure checks were run.

## Task Commits

Each task was committed atomically:

1. **Name unknown product fields in diagnostics** — `6e0d521d` (`feat`)
2. **Explain product constructor local requirement** — `47f93262` (`fix`)
3. **Retain diagnostic clarity review evidence** — `0aebd6ab` (`feat`)

## Files Created/Modified

- `internal/compiler/check/check.go` and `internal/compiler/check/scalar.go` — shared concise missing-field guidance at ordinary and scalar-tail checker sites.
- `internal/compiler/check/check_phase40_diagnostics_test.go` — stable codes, exact spans, bounded declaration order, deterministic cause ordering, and no-repair assertions.
- `internal/compiler/syntax/parser.go` and `internal/compiler/syntax/parser_phase40_refusal_test.go` — contextual constructor-local guidance with refusal behavior pinned.
- `cmd/schway/main_phase40_diagnostics_test.go` — actual CLI guidance/correction tests and retained-evidence validation without a Glow runtime dependency.
- `.planning/phases/40-shared-scanstats-and-product-types/40-UAT.md` — append-only follow-up with Test 2 pending.
- `.planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-samples-g40-1.json` — complete fresh short inputs and raw outcomes.
- `.planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-g40-1.md` and `diagnostic-uat-g40-1-glow80.txt` — review excerpt and retained installed Glow rendering.

## Decisions Made

- Kept product admission, generic refusal catalog guidance for other forms, source spans, codes, escaping, renderer limits, and semantic repair authority unchanged.
- Used `Count { value: U64 }` and `let value = 7` as an explicitly illustrative, verified correction; the example does not claim new literal-constructor support.
- Kept Glow as a one-time evidence-generation tool. Regression checks consume retained output so test users and other platforms need no Glow binary.
- Recorded implementation evidence separately from human acceptance and did not transition Phase 40 to complete or advance to Phase 41.

## Deviations from Plan

None — plan executed exactly as written.

## Issues Encountered

The retained raw Glow output contains renderer padding spaces, so `git diff --cached --check` flagged trailing whitespace. Because this file is evidence of the installed renderer's actual output, it was kept byte-for-byte and committed with only the plan's five Task 3 files staged.

## User Setup Required

None — no external service configuration required.

## Next Phase Readiness

The G-40-1 implementation gap has concrete checker, parser, CLI, and rendering evidence. Test 2 still requires the user's diagnostic-readability judgment; the original UAT concern remains historically recorded. Phase 40 stays in verification pending that human recheck. This plan does not authorize Phase 41 work.

## Self-Check: PASSED

- Summary file exists at the required phase path.
- All three task commit hashes are ancestors of the current HEAD.
- Protected config/cache hashes and the original raw UAT sample JSON match their recorded values.
- Preexisting dirty `.planning/state.json` hash remains unchanged at `2b540245…`.

---
*Phase: 40-shared-scanstats-and-product-types*
*Completed: 2026-10-20*

## Post-execution review amendment — 2026-10-20

Independent review found CR-03: Unicode suggestions were budgeted as UTF-8
bytes although human output escapes them to ASCII. Parent b101196b fixed the
existing48-column obligation and added checker/actual-CLI Unicode controls.
The original measured task window/commit count above stays unchanged.
Final parent evidence is17 exact roots/160 passing events/0 failures or
skips, pinned by `evidence/diagnostic-g40-1-final-checks.json`. Independent
re-review is clean; security delta adds T-40-17/18 (19/19 overall). G-40-1
implementation is reconciled to this plan; human Test2 remains pending.
