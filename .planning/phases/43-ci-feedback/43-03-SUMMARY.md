---
phase: 43-ci-feedback
plan: "03"
subsystem: ci
tags: [workflow, replay-removal, go-cache, workflow-tests]
requires: [43-02]
provides:
  - "evidence-aggregate job without the M007, M008, Phase 27 and default Phase 32 replay steps or uploads"
  - "workflow tests that refuse any re-added replay step or receipt artifact name"
  - "cache: false on all four setup-go steps"
affects: [43-05, 43-06, 43-07]
actuals:
  tokens: 14000
  tasks: 3
  commits: 2
plan_head_before: fde08b6b6ef848e4b4fbca8d9f6960590a8339c6
plan_head_after: 30c0287faf6068e5d997c61dc461433ecf460afa
key-files:
  created: []
  modified:
    - .github/workflows/ci.yml
    - internal/compiler/session/session_phase38_receipts_test.go
    - internal/compiler/session/session_phase42_receipts_test.go
    - internal/compiler/session/session_phase32_ci_test.go
    - internal/compiler/session/session_phase27_host_test.go
    - examples/phase27/README.md
key-decisions:
  - "Tasks 1 and 2 landed in one commit because the replay steps sit in one contiguous block of ci.yml and the four rewritten tests read the same file."
requirements-completed: [CI-02, CI-04]
status: complete
coverage:
  - id: D1
    description: "No workflow step replays a closed-milestone receipt; re-adding the M007, M008, Phase 27 or Phase 32 producer or upload step fails a named test through an armed row"
    requirement: CI-02
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase38_receipts_test.go#TestPhase38WorkflowFailureControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase42_receipts_test.go#TestPhase42WorkflowControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase32_ci_test.go#TestPhase32CIHostMatrix"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase27_host_test.go#TestPhase27CIHostMatrix"
        status: pass
    human_judgment: false
  - id: D2
    description: "The verify-phase6, 23, 24 and 25 gates and both Phase 15 seams remain in the aggregate job, and every setup-go step sets cache: false"
    requirement: CI-04
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase27_host_test.go#TestPhase27CIHostMatrix"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase32_ci_test.go#TestCIWorkflowRunsCurrentAggregateGate"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 03: Remove closed-milestone replays and turn the Go cache off Summary

The four replay steps and their uploads are gone from the aggregate job, all four setup-go steps set `cache: false`, and the four workflow tests keep their names but now refuse any re-added replay.

## What was built

- Precondition held: 43-PROFILE.md has `linux_case_table: pass` and `roots_proof: pass`, and 43-ROOTS.txt has 87 lines.
- ci.yml: deleted the scripts/verify-phase27.sh and default scripts/verify-phase32.sh steps, the M007 and M008 steps and the four upload steps with their comment block. The verify-phase24, 25, 23 and 6 steps and both Phase 15 seam steps are unchanged and in order. `grep -c -e '--milestone'` is 0, `grep -cE 'verify-phase(27|32)\.sh'` is 0, actionlint is clean, and `cache: false` appears 4 times for 4 setup-go steps.
- TestPhase38WorkflowFailureControls now asserts no milestone selector and no phase38-receipt name, with armed producer and upload re-adds.
- TestPhase42WorkflowControls and phase42WorkflowProblems keep the header, full-suite and key-after-steps checks and gain an armed M008 producer re-add; phase42ProducerStep and phase42UploadStep are deleted.
- TestPhase32CIHostMatrix and phase32CIHostMatrixProblems report any removed script, receipt artifact name or continue-on-error, with four armed re-adds. TestPhase27CIHostMatrix asserts the matrix, the four retained gates, no continue-on-error and no driver, with one armed re-add.
- examples/phase27/README.md now says CI ran the driver through Phase 42 and the receipts stay recheckable at their tags.

## Verification

The named workflow tests all pass. A full `go test ./internal/compiler/session ./scripts/...` fails only TestPhase20ValidationLifecycle (43-VALIDATION.md is draft until plan 43-06, expected).

## Deviations from Plan

Tasks 1 and 2 share one commit (bdc0b3ca) and the cache change is in it too, because the edits to ci.yml and the tests are not separable by file; the README change is a second commit (30c0287f). No other deviations.

## Known Stubs

None.

## Threat Flags

None.

## Self-Check: PASSED
