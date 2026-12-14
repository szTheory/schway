---
phase: 42-final-source-evidence
plan: "01"
subsystem: testing
tags: [receipts, manifest, binder, ci, evidence]

requires:
  - phase: 41-explicit-file-output-and-wc
    provides: the M008 utilities (longest_line, wc) and the Phase 41 required (package, root) pairs
provides:
  - testdata/receipts/M008.manifest with 148 cases and 30 controls, a strict superset of M007
  - "--milestone M008 producer path and an M008 binder profile keyed on the freeze schema"
  - independent subject inventory comparator, binder refusal controls and CI wiring controls
  - M008 producer and upload CI steps and a 20 minute per-package full-suite timeout
  - local two-platform rehearsal record
affects: [42-02 freeze, hosted attempt and EVD-18 closeout]

actuals:
  tokens: 60800
  tasks: 3
  commits: 4
plan_head_before: 2f542c0fc4f994be12fc5bd0ddb227a127f0a0c1
plan_head_after: 5676e6e1e98b7cb77381600de8be3d42cffa6851

tech-stack:
  added: []
  patterns:
    - one binder with a per-freeze-schema profile table
    - source-derived subject inventory compared against the committed manifest

key-files:
  created:
    - testdata/receipts/M008.manifest
    - testdata/phase42/
    - internal/compiler/session/session_phase42_inventory_test.go
    - internal/compiler/session/session_phase42_receipts_test.go
    - .planning/phases/42-final-source-evidence/42-VALIDATION.md
  modified:
    - scripts/verify-phase32.sh
    - scripts/check-milestone-binding.sh
    - .github/workflows/ci.yml

key-decisions:
  - "The binder selects its milestone profile from the freeze schema and refuses cross-profile manifests, run schemas and artifact names."
  - "M008 keeps the inherited M007 case, root, event, reached and structured rows as an ordered byte-identical subset."
  - "42-VALIDATION.md is in-progress, not draft, because the lifecycle guard refuses draft validation records."

requirements-completed: []

coverage:
  - id: D1
    description: "M008 manifest, driver and binder path produce, gate and bind 148 cases and 30 controls"
    requirement: EVD-18
    verification:
      - kind: integration
        ref: "scripts/verify-phase32.sh --milestone M008 and scripts/check-receipts.sh on macOS and Ubuntu logs"
        status: pass
    human_judgment: false
  - id: D2
    description: "Independent inventory rejects missing, extra and duplicate program, case, root and event subjects"
    requirement: EVD-18
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase42_inventory_test.go#TestPhase42SubjectInventory"
        status: pass
    human_judgment: false
  - id: D3
    description: "Binder accepts the real manifest and refuses cross-profile, stale, mixed, altered and unreached inputs"
    requirement: EVD-18
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase42_receipts_test.go#TestPhase42BindingControls"
        status: pass
    human_judgment: false
  - id: D4
    description: "CI declares the M008 producer, upload and full-suite timeout"
    requirement: EVD-18
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase42_receipts_test.go#TestPhase42WorkflowControls"
        status: pass
    human_judgment: true
    rationale: "The steps have not run on a hosted runner; plan 42-02 owns the hosted attempt."
  - id: D5
    description: "Local rehearsal of M006, M007 and M008 on macOS and Ubuntu at one codedigest"
    requirement: EVD-18
    verification:
      - kind: manual_procedural
        ref: ".planning/phases/42-final-source-evidence/42-VALIDATION.md"
        status: pass
    human_judgment: true
    rationale: "Local, aarch64 only for Linux, and not hosted evidence."

duration: 28min
completed: 2026-12-14
status: complete
---

# Phase 42 Plan 01: M008 Producer, Binder and Two-Host Rehearsal Summary

The M008 receipt path now runs from manifest to producer, two-host gate, binder and CI declaration, and passes locally on macOS and Ubuntu with 148 cases and 30 controls at codedigest `f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d`.

## Performance

- **Duration:** about 28 minutes
- **Started:** 2026-12-14T21:16:13Z
- **Tasks:** 3 of 3

## Accomplishments

- `M008.manifest` declares 148 cases, 30 controls, 59 root pairs, 718 new event rows and 84 new reached rows.
- A go/parser-based comparator enumerates subjects independently of producer output, with 12 missing, extra and duplicate mutations and an explicit exclusion table.
- One binder serves M007 and M008 from a profile table. `TestPhase42BindingControls` binds the real manifest and checks each refusal reason.
- macOS and an offline Ubuntu container passed M006, M007 and M008, all three two-host gates, and binder `run` mode on the real M008 logs.

## Task Commits

1. **Task 1: one wc path through manifest, driver, binder, CI and test** - `bc79e579` (feat)
2. **Task 2: full inventory, independent enumeration and refusal controls** - `c8c65d92` (test, RED), `4201faa6` (feat, GREEN)
3. **Task 3: two-platform rehearsal record** - `5676e6e1` (docs)

## TDD Gate Compliance

Task 2 has a RED commit (`c8c65d92`), where the comparator failed against the Task 1 manifest with 25 missing-case reports, followed by the GREEN commit (`4201faa6`). `TestPhase42BindingControls` and `TestPhase42WorkflowControls` went into the GREEN commit: they test binder and CI behavior that Task 1 had already built, so they had no RED state.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Validation record status is `in-progress`, not `draft`**
- **Found during:** Task 3
- **Issue:** The plan asks for `status: draft` and also for the guard filter to pass over the new document. `TestPhase20ValidationLifecycle` refuses any draft validation record.
- **Fix:** Used `status: in-progress`, a value already present in the corpus. No guard changed. Plan 42-02 still sets `validated` at freeze.
- **Files modified:** `.planning/phases/42-final-source-evidence/42-VALIDATION.md`
- **Commit:** `5676e6e1`

**2. [Rule 3 - Blocking] Recorded Phase 42 test command uses the plain selector**
- **Found during:** Task 3
- **Issue:** The groundedness guard cannot split a parenthesised `-run` alternation and reported it as R2b.
- **Fix:** Ran `-run 'TestPhase42'`, which reached the same four roots with no skip, and recorded that command.
- **Commit:** `5676e6e1`

**Total deviations:** 2 auto-fixed, both Rule 3. **Impact:** documentation only; no source, assertion, M007 literal or subject list changed because of them.

## Issues Encountered

- The first run of the new binding controls failed eight subtests from two faults in the new test fixture: a freeze-mode subtest left its altered freeze record on disk, and run logs lacked byte counts for `final` mode. Both were fixed in the test before the GREEN commit.
- The first guard run over the validation record failed three tests (deviations 1 and 2).

## Local Environment Changes

- Appended `.DS_Store` to `.git/info/exclude`, as the plan directs. The file was not deleted or staged.
- The rehearsal clone and raw logs remain in `/tmp/schway-phase42-rehearsal/`.
- The rehearsal image was removed and containers ran with `--rm`. Docker build cache was not pruned.

## Limits

Full and race suites were not run locally. amd64 Linux, current hosted runner images and the new CI steps on a hosted runner are unverified. EVD-18 stays unchecked.

## Next Phase Readiness

Plan 42-02 can start. Its precondition holds: `sh scripts/codedigest.sh` equals the codedigest in the rehearsal section of `42-VALIDATION.md`. Any change under the digest paths requires repeating the rehearsal.

## Self-Check: PASSED

All five listed files or directories exist and all four commits are ancestors of HEAD.
