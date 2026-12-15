---
phase: 43-ci-feedback
plan: "06"
subsystem: ci
tags: [sharding, equivalence, skip-allowlists, hosted-run]
requires: [43-05]
provides:
  - "first public push of phase26-validation and tags vM005, vM006, vM007, under recorded approval push-branch-and-tags"
  - "hosted run 49581917407 at the pushed commit proving sharded and unsharded events agree on all four host and mode pairs"
  - "committed skip allowlists (63 linux, 59 macos entries) grouped under reason comments"
  - "reference job and shard_reference input removed from ci.yml"
affects: [43-07]
actuals:
  tokens: 40000
  tasks: 3
  commits: 4
plan_head_before: 9b0b4db6
plan_head_after: 295c152f6cdf0308e38afa9a46ce7f322bced719
key-files:
  created:
    - .planning/phases/43-ci-feedback/43-PUSH-SCOPE.md
    - .planning/phases/43-ci-feedback/43-EQUIVALENCE.md
  modified:
    - scripts/ci/expected-skips-linux.txt
    - scripts/ci/expected-skips-macos.txt
    - .github/workflows/ci.yml
    - scripts/shard-go-tests.sh
    - scripts/check-go-shards.sh
    - internal/compiler/session/session_phase43_workflow_test.go
key-decisions:
  - "Allowlist test and race skip sets are identical on both hosts, so no entry carries a mode word."
  - "The workflow test now requires the reference job to be absent instead of checking it while present."
requirements-completed: [CI-03]
status: complete
coverage:
  - id: D1
    description: "Sharded and unsharded runs at one commit agree: compare passes for linux and macos, test and race (8654 entries each)"
    requirement: CI-03
    verification:
      - kind: other
        ref: "sh scripts/check-go-shards.sh compare <reference> <artifacts> OS MODE 2 over run 49581917407 artifacts (4 pairs, status=pass)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Committed skip allowlists cover every shard skip (check-go-shards.sh all passes all four pairs) and every entry sits under a '# reason: ' comment and appears in the reference skips"
    requirement: CI-03
    verification:
      - kind: other
        ref: "sh scripts/check-go-shards.sh all <artifacts> 2 1ca4f01e..."
        status: pass
    human_judgment: false
  - id: D3
    description: "The temporary reference job and shard_reference input are gone; shard-completeness remains"
    requirement: CI-03
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43ShardWorkflowControls"
        status: pass
      - kind: other
        ref: "actionlint .github/workflows/ci.yml"
        status: pass
    human_judgment: false
duration: 150min
completed: 2026-12-15
---

# Phase 43 Plan 06: Push, reference run and equivalence Summary

**One hosted run at the pushed commit showed the 2-shard layout matches an unsharded run on all four host and mode pairs; the skip baseline (63 linux, 59 macos) is now committed and the temporary reference job is removed.**

## What happened

- Rehearsal found and fixed two defects locally before any push (duplicate name across test packages in the shard listing; a bare `exec.Command` in the phase 43 workflow test).
- User approval "Push branch and tags" recorded in 43-PUSH-SCOPE.md and committed (1ca4f01e) before any remote action. Then one fast-forward push of phase26-validation, the tags vM005, vM006, vM007, and one dispatch of ci.yml with shard_reference=true.
- Run 49581917407 (https://github.com/szTheory/schway/actions/runs/49581917407), head sha 1ca4f01e, equal to the pushed commit. All 8 checks legs, both evidence aggregates and all 4 reference jobs succeeded. Shard completeness failed with only `unlisted_skip` (63 per linux mode, 59 per macos mode), as expected with empty allowlists.
- Allowlists generated from the reference events, grouped by reason (opt-in cost reading, platform-only, missing export seam, payload replay, corpus agreement, witnessed elsewhere). Compare passed for all four pairs; `all` passed.
- Reference job and input removed; workflow test updated to require the job's absence.

## Deviations from Plan

**1. [Rule 3 - Blocking] Workflow test still armed controls on the removed reference job**
- **Found during:** Task 3 verify
- **Fix:** dropped the reference-specific checks and two armed controls; added a check that the reference job is absent; gofmt'd the const block.
- **Files modified:** internal/compiler/session/session_phase43_workflow_test.go
- **Commit:** 295c152f

## Known Stubs

None.

## Self-Check: PASSED

295c152f, 1ca4f01e present; 43-EQUIVALENCE.md and both allowlists exist; focused session tests pass; actionlint clean.
