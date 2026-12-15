---
phase: "43"
slug: "ci-feedback"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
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
| CI-01 | Ordinary and race are separate legs per host; a suite job without the native requirement fails a check | unit (workflow text) | rewritten workflow meta-tests that parse jobs by name | ✅ rewrite | ⬜ pending |
| CI-02 | No step passes a milestone selector or runs a removed replay script | unit, then one hosted log check | rewritten host-matrix and workflow-failure meta-tests | ✅ rewrite | ⬜ pending |
| CI-03 | Drop, double, unlisted skip, missing shard, empty shard and missing package are refused | unit on synthetic artifacts | new shard-verifier tests in the session package | ❌ W0 | ⬜ pending |
| CI-03 | Sharded pass and skip sets equal an unsharded run at one commit | hosted, once | fan-in verifier in compare mode | ❌ W0 | ⬜ pending |
| CI-04 | All 39 case rows run through the built binary | integration | new case-table test in the command package | ❌ W0 | ⬜ pending |
| CI-04 | Every control root has a pass on both hosts in the new layout | hosted, scripted | root list matched against downloaded shard events | ❌ W0 | ⬜ pending |
| CI-05 | Wall and queue time of two green runs against the baseline | manual | recorded in this phase directory | — | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] Case-table test in the command package (CI-04)
- [ ] Shard-verifier control tests and synthetic fixtures in the session package (CI-03)
- [ ] Job-parsing helper for the workflow meta-tests (CI-01)
- [ ] Shard script, verifier script and per-host skip allowlists

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Hosted wall and queue comparison | CI-05 | Needs two hosted runs, which need approval to push and dispatch | Dispatch one after the other, then read run and job timestamps with read-only `gh` |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
