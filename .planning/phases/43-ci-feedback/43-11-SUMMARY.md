---
phase: 43-ci-feedback
plan: "11"
subsystem: ci
tags: [gap-closure, sharding, workflow]
requires: [43-09, 43-10]
provides:
  - "ci.yml layout of three race shards and two ordinary shards per host, with matching job name, shard step env and completeness spec"
  - "CONTEXT [Jobs] bound revised on the record"
affects: [43-12]
actuals:
  tokens: 40000
  tasks: 2
  commits: 2
plan_head_before: 8869b9c17b87d1f03083559618a3b4e6092ed4f3
plan_head_after: 2e0dffbb
key-files:
  created: []
  modified:
    - .github/workflows/ci.yml
    - internal/compiler/session/session_phase43_workflow_test.go
    - internal/compiler/session/session_phase42_receipts_test.go
    - internal/compiler/session/session_phase6_test.go
    - .planning/phases/43-ci-feedback/43-CONTEXT.md
key-decisions:
  - "Count is stated as the expression matrix.mode == 'race' && 3 || 2 in the job name and the step env, and as test=2,race=3 in the completeness call; one meta-test check compares all three."
requirements-completed: []
requirements-unmet: [CI-05]
status: complete
coverage:
  - id: D1
    description: "Workflow runs race as shards 1 to 3 and ordinary as shards 1 and 2 (test shard 3 excluded); job name, SHARD_COUNT env and completeness spec test=2,race=3 agree, pinned by the existing meta-tests with new armed controls (exclusion removed, name expression, env expression, spec changed or dropped)"
    requirement: CI-05
    verification:
      - kind: other
        ref: "actionlint clean; the eight named session workflow tests pass; focused meta-test regex run ok; 48 fast-fail guard names derived from ci.yml pass through scripts/assert-go-tests.sh"
        status: pass
    human_judgment: false
  - id: D2
    description: "Local rehearsal of ordinary mode at two shards on the real repo on macOS: pair check (695 tests, 32 packages, 59 skips) and 87-name root check pass; assignment-only deal of all five legs is total for tests and packages"
    requirement: CI-05
    verification:
      - kind: other
        ref: "shard-go-tests.sh test 1|2 of 2 with SCHWAY_REQUIRE_NATIVE=1; check-go-shards.sh skips, pair, require 43-ROOTS.txt: pass; SHARD_PLAN_ONLY deal race 1-3 of 3 and test 1-2 of 2: union equals list.txt, no name twice; package union equals all-packages minus session, no path twice"
        status: pass
    human_judgment: false
  - id: D3
    description: "CONTEXT.md records the revised [Jobs] bound with its evidence; scripts/check-milestone-binding.sh is byte-identical to 4576f7b4; 43-VALIDATION.md still validated"
    requirement: CI-05
    verification:
      - kind: other
        ref: "grep of the revised bullet; git diff --quiet 4576f7b4 -- scripts/check-milestone-binding.sh; grep '^status: validated$'"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 11: Retuned workflow layout Summary

ci.yml now runs three race shards and two ordinary shards per host, every pinned text states the same counts, and the ordinary mode was rehearsed on the real repo locally.

## What was done

- Task 1 (da5dab74): matrix shard list 1 to 3 with `test` shard 3 excluded; job name and `SHARD_COUNT` env carry `matrix.mode == 'race' && 3 || 2`; completeness call passes `test=2,race=3`. Meta-tests keep their names with rewritten bodies; a "three count statements agree" problem and armed controls for exclusion removed, name and env expression changed, spec changed and spec dropped were added. No new top-level test function.
- Task 2 (2e0dffbb): CONTEXT.md bullet `[Jobs, revised by gap closure 43-08 to 43-12, 2026-12-15]` quotes the superseded answer and gives the evidence. Rehearsal results are in the coverage block; vet, focused meta-tests, the whole derived guard list and actionlint are green; the binder is unchanged.

## Limits

- Race mode was not run locally: its only difference is the flag set, already pinned by phase43ScriptProblems, and a full race run exceeds a sensible local budget.
- The rehearsal's skip file is built from the same run's events, so its `pair` check can only show the run agrees with itself on skips; it cannot detect a new skip. The unlisted-skip guard is exercised against the committed hosted allowlists only by the hosted completeness job (and by the synthetic-fixture refusal tests).

## Deviations from Plan

None. The shell used for the guard-name derivation was zsh, which does not word-split; the first run failed on a malformed name list and was rerun under bash (no code change).

## Known Stubs

None.

## Self-Check: PASSED

Commits da5dab74 and 2e0dffbb are on the branch; ci.yml and the three test files carry the new text. Nothing was pushed, tagged or dispatched; `.planning/state.json` and `.planning/research/.cache/` left as found.
