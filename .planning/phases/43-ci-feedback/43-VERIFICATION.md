---
phase: 43-ci-feedback
verified: 2026-12-15T00:00:00Z
status: gaps_found
score: 4/5 must-haves verified
covered_files:
  - ".github/workflows/ci.yml"
  - ".planning/phases/43-ci-feedback/43-01-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-01-SUMMARY.md"
  - ".planning/phases/43-ci-feedback/43-02-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-02-SUMMARY.md"
  - ".planning/phases/43-ci-feedback/43-03-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-03-SUMMARY.md"
  - ".planning/phases/43-ci-feedback/43-04-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-04-SUMMARY.md"
  - ".planning/phases/43-ci-feedback/43-05-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-05-SUMMARY.md"
  - ".planning/phases/43-ci-feedback/43-06-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-06-SUMMARY.md"
  - ".planning/phases/43-ci-feedback/43-07-PLAN.md"
  - ".planning/phases/43-ci-feedback/43-07-SUMMARY.md"
  - "internal/compiler/session/session_phase43_shard_test.go"
  - "internal/compiler/session/session_phase43_workflow_test.go"
  - "scripts/check-go-shards.sh"
  - "scripts/ci/expected-skips-linux.txt"
  - "scripts/ci/expected-skips-macos.txt"
  - "scripts/shard-go-tests.sh"
covered_digest: "v4:sha256:55d1d46afc83673991217f8f058a327fd88747a12ef8b04532d0f4e962bd91c4"
behavior_unverified: 0
gaps:
  - truth: "CI-05 / roadmap SC5: hosted wall time under 20 minutes for two green runs of the new layout"
    status: failed
    reason: "Runs 49588451698 and 49595747140 took 32.9 and 32.5 minutes wall against a 42.6 minute baseline. The miss is reported honestly in 43-TIMING.md (goal_under_20_minutes: missed). The critical path is the macOS race shard 1/2 (32.6 and 23.4 min duration), plus macOS queue time."
    artifacts:
      - path: ".planning/phases/43-ci-feedback/43-TIMING.md"
        issue: "Records the miss; measurement is truthful"
      - path: ".github/workflows/ci.yml"
        issue: "macOS race shard 1/2 dominates wall time"
    missing:
      - "Either meet under 20 minutes wall, or change the goal through the roadmap/requirements (user decision)"
  - truth: "Committed planning docs pass the repo's own groundedness gate"
    status: failed
    reason: "go test ./internal/compiler/session -run TestSummaryCoverageGroundedness fails: 43-07-SUMMARY.md: D2: verification status fail. The coverage block records the missed goal as status: fail, which the summary-coverage test refuses. Every other named focused test passes (TestPhase43|CIWorkflow|CIHostMatrix|HostedCIEnv|Reconciliation|ValidationLifecycle ok)."
    artifacts:
      - path: ".planning/phases/43-ci-feedback/43-07-SUMMARY.md"
        issue: "coverage D2 has status: fail"
    missing:
      - "Record the miss in a form the groundedness test accepts (for example move D2 out of coverage, or mark it with the accepted deferred/unmet shape), or settle the goal so D2 can be pass"
deferred: []
human_verification: []
---

# Phase 43: CI feedback Verification Report

**Phase Goal:** A contributor gets a hosted answer in about half the time, with no test lost on the way.
**Status:** gaps_found
**Re-verification:** No, initial verification

## Per-requirement verdicts

| Req | Verdict | Evidence |
| --- | --- | --- |
| CI-01 | MET | ci.yml `checks` matrix is os x mode(test,race) x shard(1,2) with separate jobs; `SCHWAY_REQUIRE_NATIVE: "1"` plus a Require clang step fail the job without the toolchain; workflow tests pass |
| CI-02 | MET | Evidence aggregate jobs no longer contain closed-milestone replays; 43-07 D4 shows four hosted aggregate logs with 0 control-events hex matches |
| CI-03 | MET | scripts/shard-go-tests.sh and check-go-shards.sh present; `shard-completeness` job; skip allowlists committed (74 and 71 lines); 43-EQUIVALENCE.md shows sharded vs unsharded compare status=pass on all four pairs (8654 entries); session_phase43_shard_test.go exercises drop/double/unlisted skip/missing/empty shard and passes |
| CI-04 | MET | No replay steps remain in ci.yml; 43-ROOTS.txt (87 names) shown passing in hosted events on both hosts and both modes in both runs |
| CI-05 | UNMET | Measurement and comparison exist and the miss is reported, but the stated goal (under 20 minutes wall) was not reached: 32.9 and 32.5 vs 42.6 baseline (about 23 percent faster, not about half) |

## Judgement on the wall-time miss

This is a gap against the requirement and the roadmap goal as written, not just a reporting nuance. CI-05 has two parts: report the comparison (done, honestly) and "the goal is under 20 minutes wall; a miss is reported, not hidden". The requirement text explicitly tolerates a reported miss, so the reporting obligation is satisfied, but the REQUIREMENTS checkbox is correctly still unchecked and the phase goal ("about half the time") is not delivered: wall fell about 23 percent. Treated as a goal gap, the owner decides whether to close or accept it.

Closest honest options (not chosen here):
1. Split the macOS race job finer (more than 2 shards, or rebalance shard 1, which ran 32.6 and 23.4 min against shard 2 at 12.8 and 21.9), since macOS race 1/2 is the critical path.
2. Reduce the scope of the race run (for example race only on packages or tests where it matters, or only on one host), with an explicit coverage trade-off.
3. Accept the miss and amend the CI-05 goal and roadmap SC5 to the measured result (user decision). macOS queue time (up to 8.9 min) is outside the layout's control and bounds what options 1 and 2 can achieve.

Any of 1 or 2 needs a new push and two new green hosted runs, which need fresh user approval.

## Behavioral checks

- `go test ./internal/compiler/session -run 'TestPhase43|CIWorkflow|CIHostMatrix|HostedCIEnv|Reconciliation|ValidationLifecycle' -count=1`: ok.
- Same run with `Groundedness` added: FAIL in TestSummaryCoverageGroundedness, `43-07-SUMMARY.md: D2: verification status fail`. Reproduced alone. This is a red repo test caused by the phase's own documentation, so it blocks.

## Anti-patterns

No debt markers examined beyond the above. Hosted run evidence (runs 49445076540, 49581917407, 49588451698, 49595747140) was taken from 43-TIMING.md and 43-EQUIVALENCE.md; not re-queried via gh in this verification.

## Human verification

None required beyond the user decision on the CI-05 gap.
