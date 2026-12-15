---
phase: "43"
slug: "ci-feedback"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-12-14"
---

# Phase 43 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Finalize
> this file before any push or dispatch: the validation-lifecycle test is red
> while a validation file is still a draft.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go standard `testing` (go 1.24) |
| **Config file** | `go.mod` |
| **Quick run command** | `go test ./internal/compiler/session -run 'Inventory\|Groundedness\|Reconciliation\|ValidationLifecycle\|CIWorkflow\|CIHostMatrix\|HostedCIEnv\|CodeDigest\|NoSuppression\|WorkflowControls\|WorkflowFailure' -count=1 -timeout=30m` |
| **Full suite** | Hosted only: the ordinary and race suites, sharded after this phase |
| **Estimated runtime** | Not measured for the quick run; the hosted baseline is 42.6 minutes wall |

---

## Sampling Rate

- **After every task commit:** the focused test for the file touched, plus `actionlint` for the workflow
- **After every plan wave:** the quick run command
- **Before `/gsd-verify-work`:** two green hosted dispatches, a green fan-in, the equivalence comparison archived and every armed control refusing
- **Max feedback latency:** the quick run command

---

## Per-Requirement Verification Map

| Requirement | Secure Behavior | Test Type | Proof | File Exists | Status |
|-------------|-----------------|-----------|-------|-------------|--------|
| CI-01 | Ordinary and race are separate legs per host; a suite job without the native requirement fails a check | unit (workflow text) | rewritten workflow meta-tests that parse jobs by name | ✅ rewrite | ✅ green |
| CI-02 | No step passes a milestone selector or runs a removed replay script | unit, then one hosted log check | rewritten host-matrix and workflow-failure meta-tests; hosted aggregate logs of runs 49588451698 and 49595747140 hold 0 control-events-hex lines | ✅ rewrite | ✅ green |
| CI-03 | Drop, double, unlisted skip, missing shard, empty shard and missing package are refused | unit on synthetic artifacts | new shard-verifier tests in the session package | ✅ W0 | ✅ green |
| CI-03 | Sharded pass and skip sets equal an unsharded run at one commit | hosted, once | fan-in verifier in compare mode (43-EQUIVALENCE.md) | ✅ W0 | ✅ green |
| CI-04 | All 39 case rows run through the built binary | integration | new case-table test in the command package | ✅ W0 | ✅ green |
| CI-04 | Every control root has a pass on both hosts in the new layout | hosted, scripted | root list matched against downloaded shard events; require passed on linux test, linux race, macos test and macos race (87 names) for both runs 49588451698 and 49595747140 | ✅ W0 | ✅ green |
| CI-05 | Wall and queue time of two green runs against the baseline | manual | recorded in 43-TIMING.md: 32.9 and 32.5 minutes wall against 42.6 baseline; the 20-minute goal was MISSED | ✅ | ⚠️ goal missed |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] Case-table test in the command package (CI-04): `TestPhase43ReceiptCaseTable` in cmd/schway/main_phase43_receipt_cases_test.go
- [x] Shard-verifier control tests and synthetic fixtures in the session package (CI-03): session_phase43_shard_test.go
- [x] Job-parsing helper for the workflow meta-tests (CI-01): session_phase43_workflow_test.go
- [x] Shard script, verifier script and per-host skip allowlists: scripts/shard-go-tests.sh, scripts/check-go-shards.sh, scripts/ci/expected-skips-*.txt

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Hosted wall and queue comparison | CI-05 | Needs two hosted runs, which need approval to push and dispatch | Dispatch one after the other, then read run and job timestamps with read-only `gh` |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** validated 2026-12-15 (plan 43-06 Task 1)
