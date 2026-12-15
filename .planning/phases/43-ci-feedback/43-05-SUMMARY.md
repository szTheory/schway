---
phase: 43-ci-feedback
plan: "05"
subsystem: ci
tags: [workflow, sharding, shard-completeness, reference-job, pins]
requires: [43-01, 43-02, 43-04]
provides:
  - "checks matrix shard [1, 2] running scripts/shard-go-tests.sh per leg, uploading events even on failure"
  - "shard-completeness job running check-go-shards.sh all over suite-* artifacts, failing unless every checks leg succeeded"
  - "temporary dispatch-only unsharded reference job (input shard_reference), artifacts reference-OS-MODE"
  - "header-only scripts/ci/expected-skips-linux.txt and expected-skips-macos.txt"
affects: [43-06, 43-07]
actuals:
  tokens: 26000
  tasks: 3
  commits: 1
plan_head_before: b498aa87
plan_head_after: 701a97a43d34adad8227024f5afc3c461624cea4
key-files:
  created:
    - scripts/ci/expected-skips-linux.txt
    - scripts/ci/expected-skips-macos.txt
  modified:
    - .github/workflows/ci.yml
    - scripts/shard-go-tests.sh
    - internal/compiler/session/session_phase6_test.go
    - internal/compiler/session/session_phase42_receipts_test.go
    - internal/compiler/session/session_phase43_workflow_test.go
    - internal/compiler/session/session_phase43_shard_test.go
key-decisions:
  - "Shard pins live in the script as NAME:SHARD words (default TestPhase36EngineCallMutationControls:1, per 43-PROFILE.md), applied before the modulo assignment over the unpinned names; SHARD_PINS overrides, empty meaning none; an absent name is refused with unknown_pin."
  - "actions/download-artifact@v4 accepted at the same major as the pinned upload-artifact@v4: a GitHub-owned workflow action, not a Go module or registry package; cache and job outputs cannot pass shard events between jobs."
requirements-completed: [CI-03, CI-01]
status: complete
coverage:
  - id: D1
    description: "The checks job runs two shards per host and mode through the shard script with COUNT 2 and uploads each shard's events with if always(); a changed COUNT, a removed always() on the upload, continue-on-error on the job, or a script without -race fails a test"
    requirement: CI-03
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43ShardWorkflowControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase42_receipts_test.go#TestPhase42WorkflowControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase6_test.go#TestCIWorkflowRunsCurrentAggregateGate"
        status: pass
    human_judgment: false
  - id: D2
    description: "The shard-completeness job needs checks, runs under always(), downloads suite-* with COUNT 2 and the commit sha, and ends with a result step whose command exits nonzero for failure, skipped, cancelled and empty results and zero only for success (run under sh)"
    requirement: CI-03
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43ShardWorkflowControls"
        status: pass
    human_judgment: false
  - id: D3
    description: "The reference job exists only on workflow_dispatch with shard_reference, never calls the shard script, and uploads the directory holding events.jsonl; the guard list names every Phase 43 shard test and each is discovered by the assert script"
    requirement: CI-03
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43WorkflowControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase43_shard_test.go#TestPhase43ShardCheckEndToEnd"
        status: pass
    human_judgment: false
  - id: D4
    description: "A pinned session test lands on its pinned shard and the rest keep sorted positions among unpinned names; a pin for a nonexistent name or a shard beyond COUNT is refused"
    requirement: CI-03
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43ShardPins"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 05: Sharded checks, completeness job and reference job Summary

The checks matrix now runs the Go suite as two shards per host and mode, each uploading its events, with an always-run fan-in job that fails the run on any lost, doubled, skipped or silent leg, plus a one-time dispatch-only unsharded reference.

## What was built

- Workflow: `shard: [1, 2]` on checks (job named `checks (os, mode N/2)`, 45 minute timeout; vet, build and the guard step only on mode test shard 1; concurrency repeat and spike 008 only on mode race shard 1). A "suite shard" step calls the shard script; "Upload suite shard results" runs under `if: always()` with `overwrite: true`. `shard-completeness` is last in the file, needs checks, and its final step compares `needs.checks.result` to success. `reference` (input `shard_reference`) runs plain `go test -json` per host and mode and uploads the directory holding events.jsonl. The header comment describes the new layout.
- Script: pinned-name support (see decisions) with `bad_pin` and `unknown_pin` refusals.
- Allowlists: two comment-only files stating the format and that entries come from the reference run.
- Tests: `TestPhase43ShardWorkflowControls` (armed controls for COUNT, upload, always(), needs, pattern, result step, reference, continue-on-error, script without -race, and the result command run under sh for five result values), `TestPhase43ShardPins`; phase42 header and suite-step blocks and `TestCIWorkflowRunsCurrentAggregateGate` updated; guard list names the five Phase 43 tests.

## Verification

actionlint is clean; the named workflow, shard and CIHostMatrix tests pass; `shard: [1, 2]` appears once, the reference upload path once, and every setup-go step sets `cache: false`. The full session package run fails only TestPhase20ValidationLifecycle (43-VALIDATION.md still draft, finalized in 43-06). No hosted run was made; nothing was pushed.

## Deviations from Plan

**1. [Rule 3 - Blocking] phase43Env sets SHARD_PINS empty.** The synthetic fixture module has no TestPhase36EngineCallMutationControls, so the real default pin would be refused there. `session_phase43_shard_test.go` (not in the plan's file list) now empties SHARD_PINS for fixture runs; the pin controls unset it and edit the script copy's default instead.

**2. Single commit.** The three tasks edit the same workflow and test files and were committed together (701a97a4) rather than per task.

## Known Stubs

The two allowlist files are intentionally header-only until plan 43-06 fills them from the reference run.

## Threat Flags

None.

## Self-Check: PASSED
