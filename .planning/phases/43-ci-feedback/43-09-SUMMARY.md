---
phase: 43-ci-feedback
plan: "09"
subsystem: ci
tags: [gap-closure, sharding, weights]
requires: [43-08]
provides:
  - "weighted heaviest-first dealing in scripts/shard-go-tests.sh with a weights file, SHARD_WEIGHTS and SHARD_PLAN_ONLY"
  - "per-mode shard counts, `weights` and `balance` subcommands in scripts/check-go-shards.sh"
  - "header-only scripts/ci/shard-weights-test.txt and shard-weights-race.txt"
affects: [43-10, 43-11, 43-12]
actuals:
  tokens: 40000
  tasks: 2
  commits: 2
plan_head_before: abb437afe905de363039641a9d64b3635c27212b
plan_head_after: 9755f4c1baddd16fa62b23f9053b5e1039ee5d77
key-files:
  created:
    - scripts/ci/shard-weights-test.txt
    - scripts/ci/shard-weights-race.txt
  modified:
    - scripts/shard-go-tests.sh
    - scripts/check-go-shards.sh
    - internal/compiler/session/session_phase43_shard_test.go
    - internal/compiler/session/session_phase43_workflow_test.go
key-decisions:
  - "Dealing is greedy: heaviest item first onto the lightest shard, ties by kind, name, then lowest index; packages weigh package_factor (0.6) times their seconds."
  - "The default hand pin is empty; the pin mechanism and both pin refusals stay."
  - "balance models package cost as the larger of the heaviest package and factor times the sum, deliberately not the number the dealing used."
requirements-completed: []
requirements-unmet: [CI-05]
status: complete
coverage:
  - id: D1
    description: "The shard script deals session tests and packages by weight; every test and package lands on exactly one shard (synthetic module at count 2 and 3, pair check passes), refusals weights_missing, bad_weights, empty_assignment, unknown_pin, bad_pin are tested, and assignment-only mode writes the plan without running tests"
    requirement: CI-05
    verification:
      - kind: other
        ref: "go test ./internal/compiler/session -run '^(TestPhase43ShardPins|TestPhase43ShardCheckEndToEnd|TestPhase43ShardCheckRefusals|TestPhase43ShardWorkflowControls)$' -count=1: ok"
        status: pass
    human_judgment: false
  - id: D2
    description: "The verifier accepts a count per mode, refuses the malformed specs with exit 2, and provides weights and balance subcommands covered inside the kept test names"
    requirement: CI-03
    verification:
      - kind: other
        ref: "go test ./internal/compiler/session -run '^(TestPhase43ShardCompareAndRequire|TestPhase43ShardCheckRefusals|TestPhase43ShardCheckEndToEnd|TestPhase43ShardPins)$' -count=1: ok"
        status: pass
    human_judgment: false
  - id: D3
    description: "The real script deals the real repo with the header-only weights (race 1 of 3, assignment-only: 222 tests, 11 packages) and the focused session meta-test run is green"
    requirement: CI-05
    verification:
      - kind: other
        ref: "SHARD_PLAN_ONLY=1 sh scripts/shard-go-tests.sh race 1 3 DIR: shard plan line, exit 0; go test ./internal/compiler/session -run 'TestPhase43|CIWorkflow|CIHostMatrix|HostedCIEnv|Reconciliation|ValidationLifecycle|Groundedness|Inventory|NoSuppression|CodeDigest|WorkflowControls|WorkflowFailure' -count=1: ok"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 09: Weighted shard dealing Summary

The shard script now deals session tests and packages by measured weight (greedy, heaviest first onto the lightest shard), the verifier checks a different shard count per mode and can generate and score weights, and header-only weight files let the real repo run at every commit until plan 43-10 supplies measured data.

## Accomplishments

- scripts/shard-go-tests.sh: weights file grammar (test, package, default test, default package, package_factor), `SHARD_WEIGHTS`, `SHARD_PLAN_ONLY`, refusals `weights_missing`, `bad_weights`, `empty_assignment`; the hard-coded heavy-package rule and the default pin are gone. Output is byte-identical between two runs of one shard.
- scripts/check-go-shards.sh: `all ARTDIR N|test=N,race=M`, `weights MIN HOST MODE COUNT ARTDIR...`, `balance WEIGHTS MAXRATIO SHARDDIR...`; the weights grammar is parsed identically in awk and python.
- Tests keep their names. TestPhase43ShardPins now covers default weights, weighted dealing, pins, plan-only mode and every refusal; the end-to-end test runs count 3 and passes the pair check.

## Task Commits

1. Task 1: 73072953 (feat(43-09): deal shard work by measured weight with a weights file)
2. Task 2: 9755f4c1 (feat(43-09): per-mode shard counts plus weights and balance subcommands)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Test assumption] Shard 1 deals no package at the fixture weights**
- **Found during:** Task 2
- **Issue:** TestPhase43ShardCompareAndRequire fed shard 1's empty packages.jsonl to `skips`, which refuses empty events. At the fixture weights (tests 3 s, packages 0.6 s) every package lands on shard 2.
- **Fix:** the skips input list omits shard 1's packages.jsonl.
- **Files modified:** internal/compiler/session/session_phase43_shard_test.go
- **Commit:** 9755f4c1

The plan commit ledger file was not created before the first commit; `plan_head_before` is the HEAD recorded at plan start (abb437af).

## Working tree

`.planning/state.json` (modified) and `.planning/research/.cache/` (untracked) were left as found. Nothing was pushed or dispatched.

## Known Stubs

None. The weight files are header-only by design; plan 43-10 fills them.

## Self-Check: PASSED
