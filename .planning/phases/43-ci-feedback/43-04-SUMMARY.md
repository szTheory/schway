---
phase: 43-ci-feedback
plan: "04"
subsystem: ci
tags: [workflow, job-parser, native-env, race-split, workflow-tests]
requires: [43-03]
provides:
  - "phase43Jobs name-keyed job parser and phase43NativeEnvProblems rule, with armed controls"
  - "checks job matrix over os and mode [test, race]; ordinary and race results come from separate jobs"
affects: [43-05, 43-06, 43-07]
actuals:
  tokens: 14000
  tasks: 2
  commits: 2
plan_head_before: 3f647c8c8f23953344acac065c504ce243741bb6
plan_head_after: dc3402d244bcef2710e1d911fc8e7025c9b61206
key-files:
  created:
    - internal/compiler/session/session_phase43_workflow_test.go
  modified:
    - internal/compiler/session/session_phase32_ci_test.go
    - internal/compiler/session/session_phase42_receipts_test.go
    - internal/compiler/session/session_phase6_test.go
    - .github/workflows/ci.yml
key-decisions:
  - "Exception jobs are named in code: phase26-focused and validation-corpus-receipt must be dispatch-only; shard-completeness (added in 43-05) must run no go test command."
requirements-completed: [CI-01]
status: complete
coverage:
  - id: D1
    description: "Every suite job must set SCHWAY_REQUIRE_NATIVE to 1 in its own job-level env; removing it from any one suite job, adding a suite job without it, or making a named exception non-dispatch-only fails a test regardless of job order"
    requirement: CI-01
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43WorkflowControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase32_ci_test.go#TestPhase32HostedCIEnv"
        status: pass
    human_judgment: false
  - id: D2
    description: "A workflow with no parsed jobs, a missing checks job, a missing evidence-aggregate job or any continue-on-error fails the check, and reordering jobs leaves the verdict unchanged"
    requirement: CI-01
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase43_workflow_test.go#TestPhase43WorkflowControls"
        status: pass
    human_judgment: false
  - id: D3
    description: "The checks job is a matrix over os and mode [test, race]; the ordinary suite runs only in mode test and the race suite and race repeat only in mode race"
    requirement: CI-01
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase42_receipts_test.go#TestPhase42WorkflowControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase6_test.go#TestCIWorkflowRunsCurrentAggregateGate"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase38_receipts_test.go#TestPhase38WorkflowFailureControls"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 04: Job parser, native-environment rule and ordinary/race split Summary

Workflow jobs are now parsed by name and each suite job must pin the native toolchain, then the checks job runs ordinary and race tests as separate matrix legs on Ubuntu and macOS.

## What was built

- Task 1 (73739711): `phase43Jobs` splits the jobs section into name-keyed blocks with a stdlib line scan; `phase43NativeEnvProblems` requires SCHWAY_REQUIRE_NATIVE "1" in each suite job's header, requires checks and evidence-aggregate, rejects continue-on-error, and checks the named exceptions. `phase32HostedCIEnvProblems` now calls them and keeps its verify-phase6 GOFLAGS check. `TestPhase43WorkflowControls` has per-job env-removal subtests plus new-job, exception, reorder, no-jobs, missing-checks, missing-aggregate and continue-on-error controls; the missing-job controls assert the deleted job is named.
- Task 2 (dc3402d2): ci.yml checks gains `mode: [test, race]`, is named `checks (os, mode)`, guards vet, build and the fast-fail guard step with mode test, and runs the concurrency repeat, race suite and spike 008 step only in mode race. `phase42ChecksHeader` and `phase42FullSuiteSteps` were updated to the new exact blocks, `TestCIWorkflowRunsCurrentAggregateGate` requires the mode matrix line, and the fast-fail guard list names TestPhase43WorkflowControls and TestPhase38WorkflowFailureControls.

## Verification

The seven named workflow tests and TestCIWorkflowSelectionPinsPackageOwnership pass; actionlint is clean and `mode: [test, race]` appears once. The fast-fail guard list names resolve through scripts/assert-go-tests.sh.

## Deviations from Plan

Two extra controls beyond the seven listed (new job without the environment, exception not dispatch-only) because the plan's behavior section requires both rules. No other deviations.

## Known Stubs

None.

## Threat Flags

None.
