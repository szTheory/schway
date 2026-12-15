---
phase: 43-ci-feedback
plan: "07"
subsystem: ci
tags: [timing, hosted-run, root-coverage]
requires: [43-06]
provides:
  - "two green hosted runs of the final layout at one commit (c0364ec1): 49588451698 and 49595747140"
  - "43-TIMING.md with wall, queue and duration, critical paths, cache state and the goal verdict (missed)"
  - "hosted root check: require passes on all four host and mode pairs for both runs"
affects: []
actuals:
  tokens: 30000
  tasks: 3
  commits: 2
plan_head_before: 5b35160292bb286aa761e1dd90c14de83cc3b007
plan_head_after: 3b65aaa3
key-files:
  created:
    - .planning/phases/43-ci-feedback/43-TIMING.md
  modified:
    - .planning/phases/43-ci-feedback/43-PUSH-SCOPE.md
    - .planning/phases/43-ci-feedback/43-VALIDATION.md
    - .planning/PRODUCT-ROADMAP.md
key-decisions:
  - "The 20-minute goal is reported as missed (32.9 and 32.5 minutes wall); no tuning or re-dispatch was done."
requirements-completed: [CI-02, CI-04]
requirements-unmet: [CI-05]
status: complete
coverage:
  - id: D1
    description: "Two green hosted runs of the final layout at one commit, dispatched one after the other (run 2 created 16:56:09Z, after run 1 completed 16:55:52Z)"
    requirement: CI-05
    verification:
      - kind: other
        ref: "gh run view 49588451698 and 49595747140: conclusion success, headSha c0364ec1c0b62538a4ab0b87ecdc1aa5dc736ba8"
        status: pass
    human_judgment: false
  - id: D2
    description: "Wall time under 20 minutes for both new runs"
    requirement: CI-05
    verification:
      - kind: other
        ref: "43-TIMING.md: 32.9 and 32.5 minutes wall; goal_under_20_minutes: missed"
        status: fail
    human_judgment: true
    rationale: "The goal is a measured wall figure that the layout missed (32.9 and 32.5 minutes against under 20). The verification status stays at the failed value on purpose. The owner decides whether to close it through gap-closure plans 43-09 to 43-12 or to amend the goal; 43-TIMING.md holds the measurement."
  - id: D3
    description: "Every process case and control root has a pass in the hosted events on both hosts, in both modes"
    requirement: CI-04
    verification:
      - kind: other
        ref: "sh scripts/check-go-shards.sh require <run artifacts> {linux,macos} {test,race} 2 43-ROOTS.txt: status=pass names=87 for all four pairs, run 1 and run 2"
        status: pass
    human_judgment: false
  - id: D4
    description: "Hosted aggregate step logs contain no control-events hex line"
    requirement: CI-02
    verification:
      - kind: other
        ref: "four aggregate logs (run 1 and run 2, linux and macos) non-empty, name scripts/verify-phase6.sh, 0 control-events-hex matches"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 07: Hosted measurement Summary

Two green hosted runs of the sharded layout cut wall time from 42.6 to 32.9 and 32.5 minutes, but the 20-minute goal was missed, and every replayed root still has a hosted pass on both hosts.

## What happened

- Task 1: the user approved (option id `approve`, words "Approve"); recorded in 43-PUSH-SCOPE.md and committed (c0364ec1) before any remote action.
- Task 2: fast-forward push of phase26-validation (1ca4f01e to c0364ec1, no force, no tags), then two sequential ci.yml dispatches with no inputs at that head sha.
  - Run 1: 49588451698, https://github.com/szTheory/schway/actions/runs/49588451698, 32.9 min wall, success.
  - Run 2: 49595747140, https://github.com/szTheory/schway/actions/runs/49595747140, 32.5 min wall, success, created 17 seconds after run 1 completed.
  - `require` over the 87-line 43-ROOTS.txt: pass on linux test, linux race, macos test and macos race, for run 1 (the plan's check) and also run 2.
  - Four aggregate logs: non-empty, each names scripts/verify-phase6.sh (19 mentions each in run 1), 0 control-events-hex lines.
- Task 3: 43-TIMING.md written; 43-VALIDATION.md hosted rows marked; dated delivery entry appended to PRODUCT-ROADMAP.md. LANGUAGE-MATURITY.md needs no change. Focused session meta-tests pass.

## Timing (see 43-TIMING.md)

- Wall: baseline 42.6; run 1 32.9; run 2 32.5. goal_under_20_minutes: missed.
- Queue is separate: worst job queues were macOS (6.4 and 3.1 in run 1; 8.9 and 3.3 in run 2).
- Critical path in both runs: checks (macos-latest, race 1/2), then shard completeness.
- Cold caches for baseline and new runs; warm unmeasured. Runner minutes rose from 91.7 to 113.5 and 116.4. Two runs are a small sample.

## Deviations from Plan

The plan's verify command passes host names `linux` and `macos`, not the job-matrix names; I used those. The plan asks to save "aggregate job logs"; I saved the two "current evidence aggregate" jobs per run, the jobs that run scripts/verify-phase6.sh. Otherwise none.

CI-05 is not met: the measurement exists and is truthful but the goal was missed. A tuned re-run needs a new approval and was not done.

### Gap closure

The goal is still missed. D2 is a human-judgment coverage entry because its verification did not succeed and the groundedness test accepts that only for human checkpoints. Plans 43-08 to 43-12 retune the shard layout and re-measure.

## Known Stubs

None.

## Self-Check: PASSED
