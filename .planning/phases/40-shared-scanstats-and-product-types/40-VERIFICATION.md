---
phase: 40-shared-scanstats-and-product-types
verified: 2026-12-15T01:44:03Z
status: passed
score: 41/41 must-haves verified
covered_files:
  - .planning/phases/40-shared-scanstats-and-product-types/40-01-PLAN.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-01-SUMMARY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-02-PLAN.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-02-SUMMARY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-03-PLAN.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-03-SUMMARY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-04-PLAN.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-04-SUMMARY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-05-PLAN.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-05-SUMMARY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-DIAGNOSTIC-REVIEW.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-REVIEW.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-SECURITY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-TRANSITION.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-UAT.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-VALIDATION.md
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/40-FINAL-LOCAL-ACCEPTANCE.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-g40-1-final-checks.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-g40-1-final-checks.jsonl
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-g40-1-glow80.txt
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-g40-1.md
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-samples-g40-1.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-uat-samples.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/final-current-selector.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/final-current.jsonl
  - cmd/schway/main_phase39_longest_line_test.go
  - cmd/schway/main_phase40_diagnostics_test.go
  - cmd/schway/main_phase40_longest_line_test.go
  - cmd/schway/main_phase41_diagnostics_test.go
  - examples/longest_line/lib/longest_line.schway
  - examples/longest_line/lib/scan.schway
  - examples/longest_line/longest_line.schway
  - examples/longest_line/wc.schway
  - internal/compiler/ast/ast.go
  - internal/compiler/cgen/cgen.go
  - internal/compiler/cgen/cgen_phase40_closure_test.go
  - internal/compiler/cgen/cgen_phase40_product_test.go
  - internal/compiler/cgen/cgen_program.go
  - internal/compiler/cgen/export_test.go
  - internal/compiler/cgen/product_admission.go
  - internal/compiler/check/check.go
  - internal/compiler/check/check_phase30_test.go
  - internal/compiler/check/check_phase40_diagnostics_test.go
  - internal/compiler/check/check_phase40_owner_route_internal_test.go
  - internal/compiler/check/check_phase40_product_test.go
  - internal/compiler/check/check_phase40_scalar_product_tail_test.go
  - internal/compiler/check/scalar.go
  - internal/compiler/core/core.go
  - internal/compiler/core/core_phase35_test.go
  - internal/compiler/core/core_test.go
  - internal/compiler/corevalidate/corevalidate.go
  - internal/compiler/corevalidate/corevalidate_phase40_closure_test.go
  - internal/compiler/corevalidate/corevalidate_phase40_owner_internal_test.go
  - internal/compiler/corevalidate/corevalidate_phase40_product_test.go
  - internal/compiler/corevalidate/export_test.go
  - internal/compiler/corevalidate/phase40_work_testhook.go
  - internal/compiler/interp/export_test.go
  - internal/compiler/interp/interp.go
  - internal/compiler/interp/interp_phase40_closure_test.go
  - internal/compiler/interp/interp_phase40_owner_controls_internal_test.go
  - internal/compiler/interp/interp_phase40_product_test.go
  - internal/compiler/interp/phase40_work_testhook.go
  - internal/compiler/interp/product_admission.go
  - internal/compiler/modload/merge.go
  - internal/compiler/modload/modload_phase40_product_test.go
  - internal/compiler/native/bindings.go
  - internal/compiler/native/bindings_test.go
  - internal/compiler/native/native.go
  - internal/compiler/native/native_app_test.go
  - internal/compiler/native/native_phase39_longest_line_test.go
  - internal/compiler/native/native_phase40_product_test.go
  - internal/compiler/native/native_phase41_unit_test.go
  - internal/compiler/originvalidate/export_test.go
  - internal/compiler/originvalidate/originvalidate.go
  - internal/compiler/originvalidate/originvalidate_phase40_closure_test.go
  - internal/compiler/originvalidate/originvalidate_phase40_owner_internal_test.go
  - internal/compiler/originvalidate/originvalidate_phase40_product_test.go
  - internal/compiler/pathoracle/export_test.go
  - internal/compiler/pathoracle/pathoracle.go
  - internal/compiler/pathoracle/pathoracle_phase40_closure_test.go
  - internal/compiler/pathoracle/pathoracle_phase40_product_test.go
  - internal/compiler/pathoracle/pathoracle_phase40_scalar_product_tail_test.go
  - internal/compiler/phase40productfixture/fixture.go
  - internal/compiler/session/session_phase28_manifest_test.go
  - internal/compiler/session/session_phase30_prechange_test.go
  - internal/compiler/session/session_phase34_prechange_test.go
  - internal/compiler/session/session_phase36_prechange_test.go
  - internal/compiler/session/session_phase39_longest_line_test.go
  - internal/compiler/session/session_phase40_fixture_ledger_test.go
  - internal/compiler/session/session_phase40_product_test.go
  - internal/compiler/session/session_phase40_schema_compatibility_test.go
  - internal/compiler/surface/refusals.go
  - internal/compiler/surfacemanifest/manifest.go
  - internal/compiler/surfacemanifest/manifest_phase40_product_test.go
  - internal/compiler/surfacemanifest/manifest_phase41_unit_test.go
  - internal/compiler/surfacemanifest/manifest_test.go
  - internal/compiler/syntax/format.go
  - internal/compiler/syntax/format_roundtrip_test.go
  - internal/compiler/syntax/lexer.go
  - internal/compiler/syntax/parser.go
  - internal/compiler/syntax/parser_phase34_refusal_test.go
  - internal/compiler/syntax/parser_phase40_product_test.go
  - internal/compiler/syntax/parser_phase40_refusal_test.go
  - internal/compiler/syntax/token.go
  - testdata/phase40/new-fixture-ledger.json
  - testdata/phase40/surface-witnesses.json
  - testdata/phase41/surface-witnesses.json
covered_digest: "v4:sha256:dcb42d79598f0b0ae38fc895e92746e67baf60162a2fe126cf38b63858a66b98"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 41/41
  gaps_closed:
    - "Data race on a corevalidate test witness during concurrent file runs (085b4a8b); not recorded as a gap by the earlier reports, which missed it"
  gaps_remaining: []
  regressions: []
decision_coverage:
  honored: 16
  total: 16
  not_honored: []
---

# Phase 40: Shared ScanStats and Product Types Verification Report

**Phase Goal:** A developer can import one source scan returning complete immutable U64 metrics and run `longest_line` by projecting that result through the bounded file-owner route.
**Verified:** 2026-12-15T01:44:03Z.
**Status:** passed
**Re-verification:** Yes, after `085b4a8b` (data race fix in covered files) and `d3427a7e` (CI wiring).

## Goal Achievement

The goal, the four roadmap criteria and all 41 must-haves hold on the current tree.

### Earlier reports overclaimed on concurrency

Earlier reports of this phase marked the concurrency truth (40-03, concurrent interpreter runs) VERIFIED on a run of `concurrent-independent-file-runs` without the race detector. A plain run cannot show a data race. The reports listed `-race` under "Not run" but did not lower the verdict.

The defect was real. On `475c0095`, extracted into a temporary directory, the focused race run below fails with three `DATA RACE` reports, all two writes of the same test witness inside `corevalidate.Validate`, reached from two concurrent file runs. Hosted run 49430534707 failed for this reason.

What was right before: each run had its own owner and product values, produced its own output and released once. The raced variable was a test witness, not owner or product storage. What was wrong: concurrent file runs were not race-free.

### Concurrency truth on the current tree

| Check | Result |
|---|---|
| Focused race run on the current tree: `TestPhase40ProductInterpreterOwnerControls` in `internal/compiler/interp`, race detector on, 20 iterations | `ok` |
| Same run on `475c0095` (before the fix) | FAIL, `race detected during execution of test` |

The test detects the defect and the fix removes it. Status: VERIFIED. This covers the interpreter file-run path that the test drives, on darwin, and no other concurrent use of the compiler.

A correction to the cause as recorded in `085b4a8b` and the failed-freeze `RECORD.md`: only the `corevalidate` witness raced between file runs. The other witness that the commit changed, in `interp`, is written by `validateFileApplicationEntry`, which has no non-test caller, and by `interp.Run`, which a file run does not call. Its atomic is harmless hardening. The hosted failed-step log shows only the `corevalidate` writes.

### Roadmap success criteria

| # | Criterion | Status | Evidence |
|---|---|---|---|
| SC1 | One unary `scan(ByteView) -> ScanStats` computes four metrics in one pass; both engines agree. | VERIFIED | Sources unchanged since the previous report; Phase 40 roots pass. |
| SC2 | `longest_line PATH` runs on both engines via the imported type and function. | VERIFIED | Phase 39 and 40 roots pass. |
| SC3 | Malformed, forged, hidden, mismatched, authority-bearing, nested and loop-carried product facts are refused. | VERIFIED | Phase 40 roots pass in all six peers, including the pre-clone gate that reads the changed witness. |
| SC4 | Actionable diagnostics, truthful surface manifest, drift controls. | VERIFIED (warnings) | Diagnostic, manifest and drift roots pass. |

### Plan truths

Truth 24 (invocation-local owners; concurrent runs release once each) was rechecked in full: VERIFIED. The other 40 had regression checks: their test roots pass, and the only non-test changes are the two witness types.

| Plan | Truths | Status |
|---|---|---|
| 40-01 | 1 to 12 (nominal U64 record, peer refusals, diagnostics, limits, schema preservation, formatter stability) | VERIFIED |
| 40-02 | 13 to 18 (export/import identity; the MOD-08 unclassified probe stays flagged) | VERIFIED |
| 40-03 | 19 to 24 (owner route, release once, C17 by value; the "Unit remains refused" clause was superseded by Phase 41) | VERIFIED |
| 40-04 | 25 to 32 (byte contract, shared scan, both engines, surface) | VERIFIED |
| 40-05 | 33 to 37 (diagnostic guidance; human acceptance is recorded in `40-UAT.md`) | VERIFIED |

**Score:** 41/41 (0 present but behaviour-unverified)

## Artifacts, Links and Data Flow

All 16 plan-declared artifacts pass `verify.artifacts`. `verify.key-links` reports 0 of 16, as before: the links are semantic (caller and data flow, or deliberately independent peers), which the text heuristic cannot see. They are WIRED by use. `stats.longest_line_bytes` flows from the byte loop over the file view to the printed result.

## Behavioral Spot-Checks and Tests

All runs used `GOCACHE=/tmp/ai-lang-verification-gocache`.

| Check | Result |
|---|---|
| Focused race run above | `ok` |
| Tests in the 13 Phase 40 packages, `-run '^TestPhase40\|^TestAllOperationKinds\|^TestPhase35CoreShape' -count=1` | All `ok` |
| `go test ./internal/compiler/session ./internal/compiler/native ./cmd/schway -run '^TestPhase39\|^TestPhase41Unit' -count=1` | All `ok` |
| `go test ./internal/compiler/session` on the ten CI and Phase 6 contract tests touched or affected by `d3427a7e` | All PASS |
| `go vet ./internal/compiler/corevalidate ./internal/compiler/interp` | Clean |

Not run: `go test ./...`, the full race suite, whole-package sweeps, any other `-race` run, hosted CI. No probes are declared.

## CI Change (`d3427a7e`)

It changes no Phase 40 behaviour. The Phase 6 step in CI now skips its own suite, race and vet because the `checks` job runs them, and `TestCIWorkflowRunsCurrentAggregateGate` pins that condition. The race per-package limit is now 30 minutes. Whether hosted CI passes with these two commits is not known here; that belongs to Phase 42 (EVD-18).

## Requirements Coverage

| Requirement | Plans | Status |
|---|---|---|
| REC-01 | 01, 03, 04 | SATISFIED |
| REC-02 | 01 to 05 | SATISFIED |
| MOD-08 | 02, 04 | SATISFIED (unclassified probe stays flagged) |
| APP-17 | 03, 04 | SATISFIED |
| MOD-09 | 04 | SATISFIED |
| DX-25 | 01 to 05 | SATISFIED with warnings |

No orphaned ID. The 16 trackable CONTEXT.md decisions are honored.

## Warnings (not blocking)

| # | Finding | Impact |
|---|---|---|
| W1 | Reassigning an immutable `let` in a product-building function reports `surface.unsupported_product_form`, not `ownership.scalar_assignment`. | Misleading cause. Carried; not re-run. |
| W2 | Some neighbouring spellings, such as `c.value = input`, get generic errors. | Not actionable. Carried; not re-run. |
| W3 | A product-building function cannot also do arithmetic after the product; the message does not say why. | Carried; not re-run. |
| W4 | The owner-route shape message is longer than the 120-column crop. | Carried; not re-run. |
| W6 | `format --check` reports the tracked `longest_line.schway`, `wc.schway` and `lib/scan.schway` as non-canonical. | Example sources are not in canonical form. Carried; not re-run. |
| W8 | A scalar-loop product tail in a function with a `U64` parameter is refused with misleading text. | Fail-closed. Carried; not re-run. |
| W9 | A match arm with a payload value formats as `Box(v) => Box` / `(v) Nil => Nil`. | Poor layout only. Carried; not re-run. |
| W10 | `check`, `originvalidate`, `pathoracle` and `cgen` still write plain package-level test witnesses from non-test code. Concurrent in-process compilation would likely race. | Found by reading, not by running. No non-test code in the repository starts goroutines, and no Phase 40 must-have claims concurrent compilation. |

## Anti-Patterns

No TBD, FIXME, XXX or TODO added under `internal/` since `a426fe7f`.

## Advisory (New Scope, Unevidenced)

W10 above: no failing run backs it, so it does not block.

## Human Verification Required

None. `40-UAT.md` is complete and was not edited.

## Gaps Summary

No gaps. No overrides exist or were added. The remaining warnings do not block.

---

_Verified: 2026-12-15T01:44:03Z_
_Verifier: Claude (gsd-verifier)_
