---
phase: 43-ci-feedback
plan: "01"
subsystem: ci
tags: [go-test-json, sharding, completeness-check, posix-sh, python3-stdlib]
requires: []
provides:
  - "scripts/shard-go-tests.sh: discovery, total partition and JSON event capture for one shard"
  - "scripts/check-go-shards.sh: pair, all, compare, skips, require, summarize"
  - "TestPhase43ShardCheckEndToEnd, TestPhase43ShardCheckRefusals, TestPhase43ShardCompareAndRequire"
affects: [43-03, 43-05, 43-06, 43-07]
actuals:
  tokens: 14500
  tasks: 3
  commits: 1
plan_head_before: c3a827015489205743c8f8c96e43be8f2d24b2c5
plan_head_after: 05616a0b26db03f20065b9bd02a103317a59be07
tech-stack:
  added: []
  patterns: ["sh wrapper exec python3 heredoc", "refusal by named reason, all problems collected", "mutate-then-assert-changed armed controls"]
key-files:
  created:
    - scripts/shard-go-tests.sh
    - scripts/check-go-shards.sh
    - internal/compiler/session/session_phase43_shard_test.go
  modified: []
key-decisions:
  - "Extra reasons beyond the plan list: missing_file, skip_file_bad, empty_require_list, compare_mismatch, bad_usage (fail closed on unknown input)."
  - "When a shard's events file is empty, event-derived checks for that file are skipped so empty_events is the single reason reported."
  - "The fixture refuses (t.Fatalf) on non linux/darwin hosts instead of skipping, because the witness registry allows only a closed set of env: citations."
requirements-completed: [CI-03]
status: complete
coverage:
  - id: D1
    description: "The shard script and checker refuse each loss mode by name and accept a clean run"
    requirement: CI-03
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_shard_test.go#TestPhase43ShardCheckRefusals"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 01: Shard script and completeness checker Summary

A POSIX shard script and a stdlib-only completeness checker, proven to refuse each loss mode by name on a synthetic module using real `go test -json` events. No workflow file changed.

## What was built

- `scripts/shard-go-tests.sh MODE INDEX COUNT OUTDIR`: lists session tests with `go test -list`, assigns by sorted position modulo COUNT, deals non-session packages (heavy ones to shard 1, others round-robin over 2..COUNT), runs both groups without piping, writes `meta.json`, prints a short summary, exits nonzero if either run failed. Refuses an OUTDIR inside the repo (`outdir_inside_repo`).
- `scripts/check-go-shards.sh`: `pair` refuses 20 reasons (duplicate_test, dropped_test, missing_shard, unexpected_shard, empty_events, bad_event, meta_mismatch, list_mismatch, package_list_mismatch, not_run, unexpected_test, unlisted_skip, package_missing, package_twice, session_incomplete, failed_test, shard_failed, skip_file_missing, plus missing_file and skip_file_bad). `all` runs the four fixed (os, mode) pairs with caller-fixed COUNT. `compare`, `skips`, `require`, `summarize` as specified.
- Tests: 26 refusal rows, each copying clean artifacts, asserting bytes changed, then asserting exit 1 and exactly that one reason; clean pair and `all` pass; `all` with a missing pair refused; compare/skips/require each with pass and refusal cases, reference from plain `go test -json ./...`.

## Verification

- `go test ./internal/compiler/session -run '^TestPhase43Shard' -count=1 -v`: all three PASS, no SKIP.
- `sh -n` on both scripts: ok.
- Quick meta set (Inventory, Groundedness, Reconciliation, CIWorkflow, CIHostMatrix, HostedCIEnv, CodeDigest, NoSuppression, WorkflowControls, WorkflowFailure, Suppression, Witness): pass except `TestPhase20ValidationLifecycle`, see Deferred Issues.

## Deviations from Plan

**1. [Process] Tasks 2 and 3 were implemented together with Task 1, one commit.** The checker and test file are each a single file and the full design was written at once, so the per-task commit split was not made (hash 05616a0b covers all three tasks). Tests were run against the finished implementation, with armed per-reason rows that prove refusals, rather than a separate RED commit.

**2. [Rule 1 - Bug] Fixture skip witness.** First draft used `t.Skip("env:goos ...")`; the witness registry rejected the citation (closed environmental set). Replaced by `t.Fatalf` on unsupported hosts. Commit 05616a0b.

**3. [Rule 1 - Bug] Test assertion matched the detail line.** The compare negative check matched `only_shards=0` in the detail text; narrowed to the line prefix with the module name.

## Deferred Issues

- `TestPhase20ValidationLifecycle` fails because `.planning/phases/43-ci-feedback/43-VALIDATION.md` is `status: draft`. Pre-existing from phase planning, not caused by this plan; it must be finalized before any hosted dispatch (RESEARCH pitfall 3).
- `gofmt -l` lists `session_phase13_injectors_test.go` and `session_phase6_explain_test.go`; pre-existing, out of scope.

## Known Stubs

None.

## Threat Flags

None. Mitigations T-43-01 to T-43-03 applied: fixed pair list and caller COUNT, strict JSON decode with duplicate-key refusal, names filtered to Test/Fuzz/Example identifiers.

## Self-Check: PASSED

- scripts/shard-go-tests.sh, scripts/check-go-shards.sh and the test file exist and are tracked.
- Commit 05616a0b is an ancestor of HEAD.
