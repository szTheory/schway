---
phase: 40-shared-scanstats-and-product-types
verified: 2026-12-14T23:58:43Z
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
covered_digest: "v4:sha256:371c5b99279044ac3df595acafecc90f9f363d4bdf2cfda4933ea0d13ff72c2a"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 41/41
  gaps_closed: []
  gaps_remaining: []
  regressions: []
decision_coverage:
  honored: 16
  total: 16
  not_honored: []
---

# Phase 40: Shared ScanStats and Product Types Verification Report

**Phase Goal:** A developer can import one source scan returning complete immutable U64 metrics and run `longest_line` by projecting that result through the bounded file-owner route.
**Verified:** 2026-12-14T23:58:43Z.
**Status:** passed
**Re-verification:** Yes, after a history rewrite that replaced a local path and re-pinned commit IDs and content hashes; commit IDs here are the rewritten ones. In the covered files only the five PLAN files (two `@` include paths each) and one pinned hash in `session_phase30_prechange_test.go` changed. Non-test code is identical. Earlier in the day `7f011891` and `4fd5241c` closed the two formatter defects (previously 40/41).

## Goal Achievement

The goal, the four roadmap criteria and all 41 must-haves hold. Both formatter defects of the joined-token class are closed.

### Closed gap

- One-line constructors, a collapsed `ScanStats` literal, one-line assignments and `Box<Box<U64>>right` now format to parseable output. `evidence` accepts the one-line constructor program, gives the same ID after formatting, and `--validate` passes.
- The extended `TestFormatPreservesParsedSource` passes now and fails against the parents of `7f011891` and `4fd5241c`, so it detects both defects.
- W7: the reproduction now formats to source that checks, and `evidence` accepts the original.
- All tracked `.schway` files format identically across both commits.

### Attempts to break it

| Probe (current CLI) | Result |
|---|---|
| Every tracked `.schway` source and the hand-written programs as written, on one line, and one token per line (540 variants) | Token stream kept, output parses, idempotent |
| A comment inserted at each token boundary of the hand-written programs and `lib/scan.schway` (1,273 variants) | Same, no failure |
| Before `4fd5241c`: comments at each boundary of the smaller tracked sources (11,838 variants) | No failure; not repeated since |
| `match` after a write-free assignment chain, after a projection, and with block arms | Parses, idempotent |
| Collapsed imported `longest_line` modules, formatted, then run | Interpreter and native print 7, as the originals do |

### Roadmap success criteria

| # | Criterion | Status | Evidence |
|---|---|---|---|
| SC1 | One unary `scan(ByteView) -> ScanStats` computes four metrics in one pass; both engines agree. | VERIFIED | `lib/scan.schway` read: one `while`, one `byte_at` site, constructor after the loop; Phase 40 roots pass. |
| SC2 | `longest_line PATH` runs on both engines via the imported type and function. | VERIFIED | Fresh runs on a CR/NUL input, both engines; Phase 39 and 40 roots pass. |
| SC3 | Malformed, forged, hidden, mismatched, authority-bearing, nested and loop-carried product facts are refused. | VERIFIED | Phase 40 roots pass in all six peers. |
| SC4 | Actionable diagnostics, truthful surface manifest, drift controls. | VERIFIED (warnings) | Diagnostic, manifest, drift and mutation roots pass. |

### Plan truths

Truth 01-8 ("fields may be supplied in any order; formatter/comment order and deterministic diagnostic order remain stable") was rechecked in full: VERIFIED. The other 40 had regression checks: their test roots pass and the only compiler changes since the 41/41 report are `format.go` and `native.go`.

| Plan | Truths | Status |
|---|---|---|
| 40-01 | 1 to 12 (nominal U64 record, peer refusals, diagnostics, limits, schema preservation, formatter stability) | VERIFIED |
| 40-02 | 13 to 18 (export/import identity; the MOD-08 unclassified probe stays flagged) | VERIFIED |
| 40-03 | 19 to 24 (owner route, release once, C17 by value; the "Unit remains refused" clause was superseded by Phase 41) | VERIFIED |
| 40-04 | 25 to 32 (byte contract, shared scan, both engines, surface) | VERIFIED |
| 40-05 | 33 to 37 (diagnostic guidance; human acceptance is recorded in `40-UAT.md`) | VERIFIED |

**Score:** 41/41 (0 present but behaviour-unverified)

## Artifacts, Links and Data Flow

All 16 plan-declared artifacts pass `verify.artifacts`. `verify.key-links` still reports 0 of 16: the links are semantic (caller and data flow, or deliberately independent peers), which the text heuristic cannot see. They are WIRED by use: real source runs through parser, checker, core, modload and both engines. `stats.longest_line_bytes` flows from the byte loop over the file view to the printed result.

## Behavioral Spot-Checks and Tests

All runs used `GOCACHE=/tmp/ai-lang-verification-gocache`, and every row below was rerun on the rewritten tree.

| Check | Result |
|---|---|
| `go test ./internal/compiler/syntax -count=1` | `ok` |
| `go test ./internal/compiler/syntax ./internal/compiler/session ./cmd/schway -run '^TestPhase40' -count=1` | All `ok` |
| `go test ./internal/compiler/syntax ./internal/compiler/check ./internal/compiler/core ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen ./internal/compiler/modload ./internal/compiler/native ./internal/compiler/surfacemanifest ./internal/compiler/session ./cmd/schway -run '^TestPhase40\|^TestAllOperationKinds\|^TestPhase35CoreShape' -count=1` | All 13 packages `ok` |
| `go test ./internal/compiler/session ./internal/compiler/native ./cmd/schway -run '^TestPhase39\|^TestPhase41Unit' -count=1` | All `ok` |
| `go test ./cmd/schway ./internal/compiler/surfacemanifest ./internal/compiler/session -run 'TestPhase41\|SurfaceManifest\|Manifest\|Phase34\|Ledger' -count=1` | All `ok` |
| `go test ./internal/compiler/native -run '^TestPhase27ApplicationReturnShapeCoupling$' -count=1` | `ok` (covers the `21d9b506` change) |

Not run: `go test ./...`, whole-package sweeps of session or cmd/schway, `-race`, hosted matrix. No probes are declared.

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
| W6 | `format --check` reports the tracked `longest_line.schway`, `wc.schway` and `lib/scan.schway` as non-canonical. | Example sources are not in canonical form; output parses. |
| W8 | A scalar-loop product tail in a function with a `U64` parameter is refused as "constructor is missing declared fields" plus "must name an already-bound local", though both hold in the source. `ByteView` parameters work. | Fail-closed, within the bounded route, misleading text. Same at `1a475d8a`. |
| W9 | A match arm with a payload value formats as `Box(v) => Box` / `(v) Nil => Nil`. | Poor layout only; output parses. Same at `1a475d8a`. |

W5 (`7f011891`) and W7 (`4fd5241c`) are closed.

## Anti-Patterns

No TBD, FIXME or XXX added by `7f011891` or `4fd5241c`.

## Advisory (New Scope, Unevidenced)

None.

## Human Verification Required

None. `40-UAT.md` is complete and was not edited.

## Gaps Summary

No gaps. No overrides exist or were added. The remaining warnings do not block.

---

_Verified: 2026-12-14T23:58:43Z_
_Verifier: Claude (gsd-verifier)_
