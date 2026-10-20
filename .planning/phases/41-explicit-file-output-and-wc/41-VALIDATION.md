---
phase: "41"
slug: "explicit-file-output-and-wc"
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-10-20"
---

# Phase 41 — Validation Strategy

Planning contract only. No Phase41 behavior checks have run. The planner
must replace the provisional rows with actual task IDs, exact package/root
pairs and unique threat references before planning can pass.

## Test Infrastructure

| Property | Value |
| --- | --- |
| Framework | Existing Go1.24 standard-library tests, C17/installed Clang and existing observers |
| Config | `go.mod`; existing test/fixture inventories |
| Quick command | Each task's exact named selectors, `GOCACHE=/tmp/ai-lang-verification-gocache`, `-count=1`, explicit timeout and expected reached inventory |
| Phase regression | Combined exact Phase41 and changed predecessor roots; reject missing/extra/duplicate/skipped required subjects |
| Full/race | Existing hosted macOS/Linux lane, final-source binding owned by Phase42; no full local or whole-package sweep |
| Runtime | Unmeasured; command timeouts are ceilings, not latency measurements |

## Sampling Rate

Run the task's meaningful check after its last source edit and before its
commit. After each plan, check its complete bounded inventory; repeat only
for changed source, failures or unresolved concerns. Final verification uses
source-hashed evidence with exact scopes. Do not substitute a full suite,
race sweep, native matrix or capture-pressure run for targeted evidence.

## Per-Task Verification Map — provisional pending planner

| Owning task | Requirement | Secure behavior | Test type | Proposed subject | Exists | Status |
| --- | --- | --- | --- | --- | --- | --- |
| Planner assigns | APP-18, APP-19 | Runnable sibling wc consumes the actual shared scan; Unit emits only explicit bytes | Public tracer | New exact public tracer plus predecessor U64 control | New tests required | Pending |
| Planner assigns | APP-18, APP-20 | Each independent peer derives closed shape, helper effects, provenance and release-before-output within work budgets | Peer/refusal controls | New checker/core/origin/path/interpreter/emitter roots | New tests required | Pending |
| Planner assigns | APP-19 | Literal byte answers and reached whitespace/final-word/field-order mutants | Independent oracle/mutation | Actual wc on interpreter/native; exact shared-source join | New tests required | Pending |
| Planner assigns | APP-20 | Correct cap/transport/flush/SIGPIPE precedence, physical cleanup, effects once; pre-release defect limitation disclosed | Runtime/physical/subprocess | Reduced cap; emitted-C short write/final flush; Go sink/transport; default and ignored pipe; capture distinction | New tests required | Pending |
| Planner assigns | DX-26, DX-27 | Installed manifest/refusals and deterministic guide describe exactly the admitted boundary | Public discovery/guide | Installed surface drift; short multiline diagnostic examples; both utility/engine guide cases | New tests required | Pending |

The exact outcome table is41-CONTEXT.md D-06/D-07. Existing Phase39/40
answers and cleanup roots are historical foundations and regression
consumers, not freshly executed Phase41 evidence. Research's proposed test
names are future targets, not proof those roots exist; the planner verifies
every reused existing root and declares every new one.

## Wave 0 and Controls

Use the existing framework; no installation is needed. Each plan creates
its named tests before the change they guard, observes a meaningful red
direction where applicable, and records reached mutant/control inventories.
No empty selector or skipped required native subject passes. A Go failing
writer is distinct from emitted C stdio failure. Exactly-once cleanup needs
physical observation; event agreement alone is insufficient.

## Manual-Only Verification

No objective phase criterion requires manual UAT. Preserve genuine wording
feedback if reported; do not claim an unassisted readability study. Concrete
remote actions/final hosted binding remain Phase42 authority checkpoints.

## Validation Sign-Off

- [ ] Every real task is mapped to exact automated verification and threat refs.
- [ ] Every new selector's test is created by its owning task; legacy names exist.
- [ ] Required controls are actually reached and accepted inventories checked.
- [ ] No implicit Unit/LF, legacy U64 drift, helper effect or cleanup gap is hidden.
- [ ] No watch mode, broad local suite or unmeasured latency claim.
- [ ] Post-execution audit sets validated/compliance fields from actual evidence.

Approval: pending execution and validation audit.
