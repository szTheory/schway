---
phase: 40-shared-scanstats-and-product-types
verified: 2026-12-14T20:27:21Z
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
  - internal/compiler/native/native_phase39_longest_line_test.go
  - internal/compiler/native/native_phase40_product_test.go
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
  - internal/compiler/syntax/lexer.go
  - internal/compiler/syntax/parser.go
  - internal/compiler/syntax/parser_phase34_refusal_test.go
  - internal/compiler/syntax/parser_phase40_product_test.go
  - internal/compiler/syntax/parser_phase40_refusal_test.go
  - internal/compiler/syntax/token.go
  - testdata/phase40/new-fixture-ledger.json
  - testdata/phase40/surface-witnesses.json
  - testdata/phase41/surface-witnesses.json
covered_digest: "v4:sha256:398c133f75374b9c3ebac3a71a5151715cb540b05baf386f2f54e7a69a780ac0"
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
**Verified:** 2026-12-14T20:27:21Z at `bea0d448` (go1.24.0 darwin/arm64)
**Status:** passed, with four warnings on diagnostics and manifest wording
**Re-verification:** No gap closure. The previous report (41/41 at `ac8df308`) went stale when plan 41-05 and its review fixes changed checker refusals, parser recovery, manifest wording and witnesses. The diff `ac8df308..bea0d448` was read for those files; the Phase 40 and 39 test roots, public-engine runs and refusal probes were run again. Evidence for unchanged source is carried forward.

## Goal Achievement

The goal holds in the current source. Both public engines print the expected longest-line value, `longest_line.schway` imports `ScanStats` and `scan` and projects `longest_line_bytes`, and editing the shared scan changes the consumer's answer.

### Roadmap success criteria

| # | Criterion | Status | Evidence |
|---|---|---|---|
| SC1 | One unary `scan(ByteView) -> ScanStats` computes four metrics in one pass, scalar loop state, product built after the loop; both engines agree. | VERIFIED | `lib/scan.schway` read: one `while`, one `byte_at` site, constructor after the loop. `TestPhase40ProductLiteralFields` and `ScanMetricMutationControls` pass. Through `wc`, four fresh inputs matched host `LC_ALL=C wc`. |
| SC2 | `longest_line PATH` runs on both engines via the imported type and function; a scan change reaches it without copying the algorithm. | VERIFIED | Fresh CLI runs, interpreter and native: empty 0, LF-only 0, CR/NUL mix 5, unterminated suffix 14, 65,536 bytes 65536; 65,537 bytes and a missing file exit 65 with the FileError line and empty stdout. Changing `longest_line_bytes: maximum` to `words` in a scratch copy printed 2 instead of 14 on both engines. |
| SC3 | Malformed, forged, hidden, mismatched, authority-bearing, nested and loop-carried product facts are refused by the peers. | VERIFIED | Phase 40 roots pass in all six peers. Fresh CLI probes refused hidden type export, result type not imported, unknown, duplicate, missing, nested and ByteView fields, product parameter and product loop carry. The owner routes now also refuse an entry-local consumer record at `check` (`check.file_bytes_owner_product_route`); the peers already refused it later. |
| SC4 | Locatable actionable diagnostics, truthful installed surface manifest, swapped-field, wrong-count and drift controls. | VERIFIED (warnings) | Diagnostic, manifest, drift and mutation roots pass; CLI names record and field and marks the offending span. Installed `surface --json` states the imported-record rule and the current work formula. See W1 to W4. |

### Plan truths

| # | Plan truth | Status | Evidence |
|---|---|---|---|
| 1 | 01: nominal immutable U64 record, any label order, snapshot of bound `let`/`var`. | VERIFIED | `ProductRuntimeValue` (includes `var` mutated after construction), checker and C17 mapping roots. |
| 2 | 01: checker, raw-core, origin refuse malformed/authority products; path, interpreter, emitter derive mapping. | VERIFIED | Per-peer roots pass; product preflight still called in every peer. |
| 3 | 01: bounded diagnostics, offending spans, missing-field order, parser gate, exact claims. | VERIFIED (W1, W2) | Checker diagnostic matrix and surface roots pass. |
| 4 | 01: 1 and 64 fields admitted, 0 and 65 refused; cell, type-node, raw and work limits. | VERIFIED | Boundary roots pass. |
| 5 | 01: old schemas, legacy JSON and archive bytes preserved; new operations at every site. | VERIFIED | `ProductSchemaCompatibility`, operation-kind registry and `Phase35CoreShape` pass. |
| 6 | 01: equal-shaped records distinct; duplicate labels refused. | VERIFIED | Checker identity and duplicate controls. |
| 7 | 01: empty records refused; one-field works. | VERIFIED | Parser and checker roots. |
| 8 | 01: any field order; formatter and diagnostic order stable. | VERIFIED | Syntax and checker roots. |
| 9 | 01: exact limits pass, plus one refused before clone or traversal. | VERIFIED | Closure and preflight roots. |
| 10 | 01: U64 min/max preserved, max+1 refused. | VERIFIED | Checker `U64-zero`, `U64-max`, `U64-max-plus-one`. |
| 11 | 01: diagnostic 20/21 truncation and nonempty anchors. | VERIFIED | Diagnostic roots. |
| 12 | 01: Unicode/CRLF rendering changes no semantic identity. | VERIFIED | Location-invariance subjects. |
| 13 | 02: MOD-08 unclassified probe stays flagged. | VERIFIED | Still flagged in the plan; no test credit is claimed for it. |
| 14 | 02: explicit export and import of both type and function. | VERIFIED | Example modules; CLI refusals for a hidden type and an unimported result type. |
| 15 | 02: exported fields usable; same shape in two modules stays distinct. | VERIFIED | `ImportedProductTracer`, `ProductTypeImportIdentityAndMergedLimits`. |
| 16 | 02: peers reject forged identity and import facts. | VERIFIED | Raw and origin imported-identity roots, runtime wrong-module subjects. |
| 17 | 02: import diagnostics use item spans and canonical order. | VERIFIED | Modload roots; CLI marks the `type Count` item. |
| 18 | 02: merged limits and digest invalidation; old bytes unchanged. | VERIFIED | Modload budget, `ImportDigestControls` and ledger roots. |
| 19 | 03: acquire, view, scan, project, release, return U64. | VERIFIED | Example source; `ProductOwnerTracer`; CLI runs. |
| 20 | 03: six peers admit the route and reject forged facts, early or double release, borrow escape. | VERIFIED | Owner-route controls per peer. |
| 21 | 03: 65,536 cap and FileError laws; free and close exactly once. | VERIFIED | Phase 39 cleanup and outcome roots and Phase 40 native owner cleanup pass. |
| 22 | 03: C17 by-value at O0, O3, O3-LTO. | VERIFIED | Native lowering roots pass. |
| 23 | 03: surface names the route; neighbours stay refused. | VERIFIED | The "Unit remains refused" clause was superseded by Phase 41 (APP-18), which admits it as a separate route. Product parameters, loop carries and interleaving are still refused. |
| 24 | 03: invocation-local owners; concurrent runs release once each. | VERIFIED | `concurrent-independent-file-runs` passes and counts one release per run. |
| 25 | 04: byte contract of the one-pass scan. | VERIFIED | Literal vectors and fresh `wc` comparison. |
| 26 | 04: scan exports type and function, builds product after the loop. | VERIFIED | Source and `SharedScanSourceIdentity`. |
| 27 | 04: `longest_line` imports, projects, releases, returns on both engines. | VERIFIED | SC2. |
| 28 | 04: independent tuples, reached mutants, optimization runs, physical cleanup. | VERIFIED | Session, CLI and native roots pass. |
| 29 | 04: installed JSON surface exact, diagnostics stable. | VERIFIED (W4) | Surface roots pass with the re-bound Phase 40 witnesses; installed JSON read from the built CLI. |
| 30 | 04: earlier behaviour and historical ledger bytes preserved. | VERIFIED | Phase 39 and 40 ledger admissions and controls pass. |
| 31 | 04: delimiter, suffix and cap boundary vectors. | VERIFIED | Literal fields and public matrix. |
| 32 | 04: CR, NUL, non-ASCII count as bytes. | VERIFIED | Literal fields; CR/NUL CLI case. |
| 33 | 05: unknown field diagnostics name record and field, bounded context. | VERIFIED | `record "Count" has no field "typo"; ... (fields: value)`. |
| 34 | 05: literal constructor operand refused with a bound-local example. | VERIFIED | CLI output matches the pinned message. |
| 35 | 05: short samples keep source and caret aligned at width 80. | VERIFIED | `ProductDiagnosticReviewEvidence` passes. |
| 36 | 05: guidance adds no repair authority, widens nothing. | VERIFIED | Diagnostic roots assert empty repairs. |
| 37 | 05: plan left human acceptance pending and made no Phase 41 transition. | VERIFIED | Historical at plan execution; `40-UAT.md` Test 2 later records the user's acceptance. |

**Score:** 41/41 (0 present but behaviour-unverified)

The previous deferred item, `wc` consuming the same scan, is now delivered: `examples/longest_line/wc.schway` imports `lib.scan`.

## Required Artifacts

All 16 plan-declared artifact entries (re-run) pass `verify.artifacts` (exist and are substantive). Wiring was checked by use, below.

## Key Link Verification

`verify.key-links` reports 0 of 16 links, all "Target not referenced in source". The links are semantic (caller and data flow, or deliberately independent peers), which the text heuristic cannot see. Manual check:

| Link | Status | Evidence |
|---|---|---|
| parser to checker to core to peers | WIRED | Real source runs on both engines; refusals surface through `schway check`. |
| modload merge to checker to raw validator | WIRED | Imported product runs; hidden and unimported type refused. |
| `longest_line.schway` and helper to `lib/scan.schway` | WIRED | Mutating the scan changed the answer. |
| emitter to native tests | WIRED | Generated C is compiled and executed. |
| originvalidate and pathoracle | Independent peers | No call edge by design. |
| ledger to Phase 34/36 consumers | WIRED | Ledger roots pass. |
| diagnostics to CLI and saved Glow evidence | WIRED | CLI diagnostic roots pass. |

## Data-Flow Trace

| Value | Source | Status |
|---|---|---|
| `stats.longest_line_bytes` | Byte loop over the acquired file view, then constructor, then projection | FLOWING |

## Behavioral Spot-Checks and Tests

| Check | Result |
|---|---|
| `go test ./internal/compiler/syntax ./internal/compiler/check ./internal/compiler/core ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen ./internal/compiler/modload ./internal/compiler/native ./internal/compiler/surfacemanifest ./internal/compiler/session ./cmd/schway -run '^TestPhase40\|^TestAllOperationKinds\|^TestPhase35CoreShape' -count=1` | 13 packages `ok`, 99 top-level passes, no failures or skips |
| `go test ./internal/compiler/session ./internal/compiler/native ./cmd/schway -run '^TestPhase39' -count=1` | All `ok` |
| `go test ./cmd/schway ./internal/compiler/surfacemanifest ./internal/compiler/session -run 'TestPhase41UnitRouteNeighbor\|TestPhase41InstalledUnitSurface\|TestPhase41Unit\|SurfaceManifest\|Manifest\|Phase34\|Ledger' -count=1` | All `ok` |
| `go test ./internal/compiler/session -run 'Groundedness\|ValidationLifecycle' -count=1` | `ok` with this report in place |
| CLI: `longest_line` and `wc`, interpreter and native, eight inputs | Engines agree; `wc` equals host `LC_ALL=C wc`; over-cap and missing exit 65 |
| CLI: scan mutation and refusal probes | As listed above |

Not run here: `go test ./...`, whole-package sweeps of session or cmd/schway, `-race`, hosted matrix.

**Probes:** none declared and none under `scripts/*/tests/probe-*.sh`.

## Test Quality Audit

No skipped Phase 40 subjects. The two Phase 40 manifest assertions and surface witnesses changed by 41-05 were re-bound to the new wording, not weakened (the work-formula check gained a clause). Expected metrics are literal values, and the `wc` comparison used the host tool as an independent source. No circular or existence-only proof found for any phase requirement. One limit: neighbouring-form tests pin particular spellings, so other spellings can fall through (W2).

## Requirements Coverage

| Requirement | Plans | Status | Evidence |
|---|---|---|---|
| REC-01 | 01, 03, 04 | SATISFIED | Construction, return, projection on both engines. |
| REC-02 | 01, 02, 03, 04, 05 | SATISFIED | Closed admission and forged-fact controls in independent peers. |
| MOD-08 | 02, 04 | SATISFIED | Explicit export/import, nominal identity, digest controls; unclassified probe stays flagged. |
| APP-17 | 03, 04 | SATISFIED | Running owner route, release once. |
| MOD-09 | 04 | SATISFIED | One scan consumed by `longest_line` and now `wc`. |
| DX-25 | 01, 02, 03, 04, 05 | SATISFIED with warnings | See below. |

All six IDs appear in PLAN frontmatter and in REQUIREMENTS.md as Phase 40; no orphaned ID.

### Decision Coverage

All trackable CONTEXT.md decisions are honored by shipped artifacts (16/16).

## Warnings (not blocking)

All four were probed with a CLI built from `bea0d448`. W1 to W3 are unchanged from the previous report.

| # | Finding | Impact |
|---|---|---|
| W1 | In a function that builds a product, reassigning an immutable `let` (`let a = input` then `a = input`) reports `surface.unsupported_product_form` instead of `ownership.scalar_assignment`. | Correct refusal and span, misleading cause. Without a product the same source reports `ownership.scalar_assignment`. |
| W2 | Some neighbouring spellings get generic errors instead of an absent-form explanation: `c.value = input` (expected `}`), `private value: U64` (expected `:`), `value: U64 = 0` (expected identifier), `Count(input)` (unresolved call). | Refused safely, but not the actionable wording DX-25 asks for on these spellings. |
| W3 | A function that builds a product (without a preceding loop) cannot also do arithmetic; `let s = r + 1` or `a = a + 1` reports only "expected `identifier`". | The staging limit follows D-06; the message does not explain it. |
| W4 | The U64 owner-route shape message is longer than the 120-column crop: a second projection prints "... one ByteView call returning an imported record, one n...". | The rule is cut off before the projection limit it is reporting. The earlier message was also over the crop, so this is not a regression. |

The previous W4 (stale `product.charged_work` manifest formula) is fixed: the installed text now counts raw product cells plus one cell per function, block, edge and operation.

## Anti-Patterns

No TBD, FIXME or XXX blocker found in the phase's source.

## Human Verification Required

None. `40-UAT.md` is complete (assisted acceptance of the diagnostic recheck, Test 2) and was not edited. The accepted projection and constructor messages are unchanged in this diff and reproduced from the current CLI. The new file-route messages are pinned by Phase 41 tests.

## Gaps Summary

No gap blocks the phase goal. The four warnings are diagnostic and wording polish.

---

_Verified: 2026-12-14T20:27:21Z_
_Verifier: Claude (gsd-verifier)_
