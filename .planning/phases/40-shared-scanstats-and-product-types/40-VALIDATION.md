---
phase: "40"
slug: "shared-scanstats-and-product-types"
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-10-19"
---

# Phase 40 — Validation Strategy

This is a planned validation contract, not an execution receipt. The planner
must replace the provisional plan groups below with its final per-task rows,
exact root/subtest inventories, threat IDs and commands before plan checking.

## Test Infrastructure

| Property | Value |
|---|---|
| Framework | Existing Go 1.24 standard-library tests and bounded native runners |
| Config | go.mod; existing native lane helpers; no installation |
| Quick lane | Exact affected Phase 40 roots in the task's owning packages, GOCACHE=/tmp/ai-lang-verification-gocache, count=1, JSON output and explicit timeout |
| Phase acceptance lane | Union of named Phase 40 roots plus justified Phase 39/operation-registry/inventory regressions; explicit roots/subtests, no required skips |
| Full/race/host lanes | Existing CI, final-source binding owned by Phase 42; no local go test ./... or whole-package sweep |
| Runtime | Unmeasured; timeouts are upper bounds, not latency measurements |

## Sampling Rate

- Every task: run its exact acceptance selector and check the expected root
  names. A zero-test exit, missing subject, skipped required subject, timeout,
  truncated log or nonzero exit is failure/unavailable evidence, never a pass.
- Every plan: run the bounded union for its changed capability; keep RED/GREEN
  and reached mutation controls attributable to that capability.
- Before phase verification: run final-source bounded phase acceptance and
  preservation selectors after the last implementation change. Distinguish
  source inspection, newly executed checks and historical receipts.
- Use existing O0/O3/O3-LTO and focused sanitizer lanes for changed lowering;
  independent numeric answers and physical cleanup are separate obligations.

## Provisional Verification Groups — planner expands to per-task map

| Group | Requirements | Secure behavior | Planned evidence |
|---|---|---|---|
| Local products | REC-01, REC-02, DX-25 | Complete U64-only immutable values; deterministic bounded source/raw facts | Syntax/formatter, independent construction/projection/origin refusal controls, literal values, var snapshots, exact limits |
| Imported nominal identity | MOD-08 | Defining-module identity, explicit visibility, no merge-order collision resolution | Source/core identity, hidden/missing/mismatched/collided imports, digest changes, merged limits |
| File-owner product route | APP-17, REC-02 | Last view read precedes release, no authority escape, exact file outcomes | Each independent peer's valid/forged route, native by-value lanes, physical release/error controls |
| Shared one-pass consumer | MOD-09, DX-25, APP-17 | One Schway scan supplies four correct fields and running longest_line | Literal field matrix, metric-specific reached mutants, public output/error matrix, surface drift, exact inventory successors |

## Wave 0 Requirements

- [ ] Create the exact Phase 40 test roots and subjects assigned by final plans.
- [ ] Keep all operation-registry consumers exhaustive for new product facts.
- [ ] Add source/inventory successors without rewriting historical ledgers.
- [ ] Pin metric-specific wrong-answer controls: a words-only mutant is checked
  through a words projection, not an unchanged longest_line result.
- [ ] Finalize schema compatibility and exact source/merged/raw-core work limits.

Existing infrastructure covers test execution. No framework/dependency install.

## Manual-Only Verifications

None anticipated for the objective phase criteria. Human readability and
whole-loop cold/warm distributions remain unmeasured. Remote authority and
final hosted receipts retain their Phase 42 owner.

## Validation Sign-Off

- [ ] All final tasks have automated checks and concrete failure signals.
- [ ] Sampling continuity: no three consecutive tasks lack verification.
- [ ] Final per-task map and root/subtest inventory match actual plans.
- [ ] Every required subject is reached; no empty selectors or required skips.
- [ ] Required independent peers, numeric controls and cleanup lanes are covered.
- [ ] No watch flags, broad local suites or unmeasured latency claim.
- [ ] Execution evidence supports nyquist_compliant: true before promotion.

**Approval:** draft; execution evidence pending.
