---
phase: 40-shared-scanstats-and-product-types
verified: 2026-10-20T16:16:30Z
status: human_needed
score: 37/37 must-haves verified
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
  - examples/longest_line/lib/longest_line.schway
  - examples/longest_line/lib/scan.schway
  - examples/longest_line/longest_line.schway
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
  - internal/compiler/surfacemanifest/manifest_test.go
  - internal/compiler/syntax/format.go
  - internal/compiler/syntax/lexer.go
  - internal/compiler/syntax/parser.go
  - internal/compiler/syntax/parser_phase34_refusal_test.go
  - internal/compiler/syntax/parser_phase40_product_test.go
  - internal/compiler/syntax/parser_phase40_refusal_test.go
  - internal/compiler/syntax/token.go
  - testdata/phase40/new-fixture-ledger.json
covered_digest: "v3:sha256:de8a8d05c5888f8aeaa41da99097cb646d093bfe80661e0e670527fe5ea99322"
behavior_unverified: 0
overrides_applied: 0
decision_coverage:
  honored: 16
  total: 16
  not_honored: []
deferred:
  - truth: Phase 41's wc consumes the same ScanStats implementation as longest_line.
    addressed_in: "Phase 41: Explicit file output and wc"
    evidence: Roadmap Phase 41 success criterion 2 requires both utilities to import and consume the same scan module.
human_verification:
  - test: Recheck the fresh short unknown-projection and unsupported-constructor samples in the retained Glow 2.1.2 width-80 rendering; inspect the named Count/typo cause, source/caret alignment, and the displayed local-binding correction.
    expected: The projection identifies Count and typo at the marker; the constructor explains bound U64 locals and shows a complete Count/value example; the bound-local correction checks while direct literal construction remains refused, with no implied automatic repair.
    why_human: The recorded CLI tests prove codes, spans, marker columns, correction behavior, and refusal stability, but only a human can judge whether the guidance reads clearly for a developer. The prior reviewer understood the hidden import; missing-fields was not explicitly assessed, and neither receives inferred acceptance here.
---

# Phase 40: Shared ScanStats and Product Types Verification Report

**Phase Goal:** A developer can import one source scan returning complete immutable U64 metrics and run longest_line by projecting that result through the bounded file-owner route.
**Verified:** 2026-10-20T16:16:30Z
**Status:** human_needed
**Re-verification:** No — initial-mode refresh; the prior report had no gaps, so its 32 truths are retained and five Plan 05 truths are added.

## Goal Achievement

The roadmap success criteria remain the contract. The previous report established 32 truths for scan/product semantics, the running owner route, independent validators/refusals, and the original diagnostic/surface scope. I retain those results without claiming their historical 106-root/908-event receipt was rerun. Plan 40-05 adds five G-40-1 truths, checked against the current source hashes, fresh short CLI/Glow evidence, the named regression roots, and the current human UAT record.

| # | Observable truth | Status | Evidence |
|---|---|---|---|
| 1 | D01/04/05/06: nominal immutable U64 product, complete labeled construction, bound-value snapshot, field projection and unary return. | ✓ VERIFIED | Parser/checker/core implementation; literal and snapshot controls. |
| 2 | D07/13: checker, raw-core and origin independently refuse malformed/authority-bearing products and derive checked mappings. | ✓ VERIFIED | Separate implementations and product/closure negative controls. |
| 3 | D08/09/10: bounded deterministic diagnostics, missing-field order, parser gate, truthful surface/refusals. | ✓ VERIFIED | Diagnostic/parser controls and exact surface/drift tests; copy clarity is a human check below. |
| 4 | D15: exact/plus-one source, type, raw, merged-field and peer-work boundaries are controlled. | ✓ VERIFIED | Actual admission meters and closure tests observe the boundaries. |
| 5 | D14/16: compatibility/archive evidence is preserved and the new operations reach all six peers. | ✓ VERIFIED | Schema/byte snapshots and six-peer tests. |
| 6 | Equal-shaped records remain nominal; adjacent labels parse separately and duplicates are refused. | ✓ VERIFIED | Parser/checker identity and duplicate-label controls. |
| 7 | Empty products are refused; one-field products work; null is not admitted as U64. | ✓ VERIFIED | Parser/checker and literal execution controls. |
| 8 | Fields accept any order while formatter/comments, diagnostics and declaration-label slot mapping stay deterministic. | ✓ VERIFIED | Formatter, checker mapping and diagnostic tests. |
| 9 | Exact budgets pass; limit-plus-one is refused before clone/traversal without overflow or authority escape. | ✓ VERIFIED | Preflight/meter code and exact/over-limit closure tests. |
| 10 | U64 minimum/maximum survive snapshot/projection; first out-of-range integer is refused. | ✓ VERIFIED | Literal U64 boundary controls. |
| 11 | 20/21 diagnostic truncation, parser recovery ownership and nonempty missing-field anchors hold. | ✓ VERIFIED | Phase40 diagnostic and parser span tests. |
| 12 | Unicode/CRLF rendering leaves semantic identity unchanged; attribution, privacy and exact byte spans hold. | ✓ VERIFIED | Location fixtures and independent identity assertions. |
| 13 | MOD08 unclassified probe remains flagged; no predicate or backstop credit is invented. | ✓ VERIFIED | Flag retained in phase records; it has no executable predicate and is not treated as test evidence. |
| 14 | Modules explicitly export ScanStats/scan and callers explicitly import both, including inferred results. | ✓ VERIFIED | scan.schway and direct entry imports; module checker tests. |
| 15 | Exported U64 fields are visible for use while same-shaped declarations in different modules remain distinct. | ✓ VERIFIED | Checker/module-loader identity tests and actual module sources. |
| 16 | Checker/raw-core/origin reject hidden, missing, collided, mismatched and forged identities; runtime peers resolve the same nominal type. | ✓ VERIFIED | Independent admission code and imported-product controls in runtime peers. |
| 17 | Import diagnostics use offending spans/canonical order; unsupported forms get prose, not semantic repair. | ✓ VERIFIED | Import/refusal tests assert span/order/guidance and no repair payload. |
| 18 | Merged budgets and source/type evidence invalidation have controls; historical bytes stay unchanged. | ✓ VERIFIED | Modload budgets, session digests, ledger consumers and byte snapshots. |
| 19 | File entry acquires/views, calls product scan, projects, releases and returns U64 with owner through last view read. | ✓ VERIFIED | Direct entry source; saved interpreter/native tracer and physical cleanup tests. |
| 20 | Checker/raw-core/origin/path/interpreter/C emitter independently admit route and reject forged facts, early/double release and borrow escape. | ✓ VERIFIED | Separate peer checks and reached negative controls. |
| 21 | 65,536-byte cap and FileError/stdout/stderr laws remain; admitted owner frees/closes exactly once. | ✓ VERIFIED | Phase39 regressions, owner route, native physical observer/cleanup tests. |
| 22 | Actual C17 by-value execution at O0/O3/O3-LTO preserves literals/snapshots, without layout claim. | ✓ VERIFIED | Native product tests compile and execute generated applications at all three levels. |
| 23 | Surface names the exact specialized route; Unit, product params/carries and general owner/scalar interleaving remain refused. | ✓ VERIFIED | Exact manifest and neighboring refusal/drift controls. |
| 24 | Values/owners are invocation-local; concurrent runs use distinct owners and release once; no interruption rollback guarantee is added. | ✓ VERIFIED | Concurrency/lifecycle controls; interruption remains explicitly limited. |
| 25 | One ordinary scan computes LF lines, ASCII 9–13/32 words, every byte and LF-excluded longest line including suffix. | ✓ VERIFIED | scan.schway: one scalar loop/byte_at site; independent literals and seven reached metric-specific mutants. |
| 26 | scan exports type/function, keeps loop state scalar and builds all four fields after the loop from bound values. | ✓ VERIFIED | Source tracer and direct source inspection; literal/snapshot tests. |
| 27 | longest_line directly imports/calls scan, projects longest_line_bytes and discharges owner on both public engines. | ✓ VERIFIED | Direct source; helper only delegates; saved interpreter/native result and cleanup checks. |
| 28 | Independent tuples, reached field mutants, optimization runs and physical cleanup prove distinct claims. | ✓ VERIFIED | 15 literal vectors; seven mutants reached in both engines; native/physical controls in current selector. |
| 29 | Installed JSON surface is exact and diagnostics are locatable/stable. | ✓ VERIFIED | Manifest drift/exactness and diagnostic tests; readability remains pending. |
| 30 | Earlier bounds, U64 behavior and M007/Phase39 raw/archive/golden/receipt bytes are preserved. | ✓ VERIFIED | Historical snapshots and Phase34/36 successor controls; final source closure is three rows. |
| 31 | Empty/six-whitespace/delimiter/suffix/LF-only and exact file-cap vectors have literal results; cap+1 is refused. | ✓ VERIFIED | Independent field vectors and file-boundary/mutation controls. |
| 32 | CR/NUL/non-ASCII count as bytes; 8/14/31/33 are word bytes; equal maxima are stable. | ✓ VERIFIED | Literal per-field and metric-specific controls; no host-side counting path. |
| 33 | Unknown projection and constructor-field diagnostics name the resolved record and actual field, preserve their existing codes and offending-token spans, and bound declaration-ordered field context. | ✓ VERIFIED | `TestPhase40NamedProductFieldDiagnostics` checks both constructor routes and projection, fixed codes/spans, no repairs, declaration ordering, and bounded Unicode/many-field context; its exact root passed in the fresh receipt. |
| 34 | Direct `Count { value: 7 }` remains refused with the existing code/span and explains already-bound U64 locals using a complete example; binding `7` first checks while the direct literal remains refused. | ✓ VERIFIED | Parser refusal test and actual CLI cases pin `surface.unsupported_product_form`, span `[129:130]`, correction success, unbound-name control, and direct-literal refusal; named roots passed. |
| 35 | Fresh short multiline CLI samples preserve source/caret alignment in installed Glow at width 80. | ✓ VERIFIED | Retained actual CLI/Glow transcript; `TestPhase40ProductDiagnosticReviewEvidence` reruns saved inputs through the CLI and checks projection and constructor marker columns against the saved Glow output. |
| 36 | Diagnostic guidance adds no repair authority and does not widen product admission or change other refusal guidance, codes, spans, protocol escaping, or rendering limits. | ✓ VERIFIED | New checker/CLI tests assert empty repairs, stable codes/spans, and refusal/correction controls; protocol location/rendering roots also passed. Production diff is confined to diagnostic construction and the existing non-identifier refusal branch. |
| 37 | G-40-1 implementation evidence is recorded while human diagnostic acceptance remains pending; this evidence does not mark Phase 40 complete or advance to Phase 41. | ✓ VERIFIED | `40-UAT.md` Test 2 remains pending, Plan 05 and its summary distinguish implementation resolution from acceptance, and the transition record does not advance the phase. |

**Score:** 37/37 must-have truths verified (0 present, behavior-unverified). The overall status remains `human_needed` because the fresh DX-25 clarity recheck is pending; the automated evidence does not substitute for that judgment.

### Deferred Items

| Item | Addressed in | Evidence |
|---|---|---|
| The later wc utility consumes this same scan implementation. | Phase 41: Explicit file output and wc | Roadmap Phase41 success criterion 2 requires both utilities to import and consume the shared scan. Phase40 verifies the scan and longest_line consumer. |

### Decision Coverage

SDK decision-coverage check reports 16/16 trackable CONTEXT decisions honored, none unhonored. I checked each decision against implementation and evidence:

| Decision | Verification |
|---|---|
| D-01 | Dedicated nominal record syntax, not sum data or ABI RecordLayout. |
| D-02 | Explicit type/function export and import, including inferred result. |
| D-03 | Defining-module identity; no shape/name fallback or ABI/separate-compilation claim. |
| D-04 | Complete labeled fields in any written order; formatter/comment preservation. |
| D-05 | Bound U64 operands snapshot into immutable products; unsupported shorthand/default/spread refused. |
| D-06 | Let-bound construction/projection and unary product return; general forms refused. |
| D-07 | Flat U64-only values; no hidden authority/lifetime; scan constructs after scalar loop. |
| D-08 | Bounded ordered diagnostics, parser gate and truncation controls. |
| D-09 | Offending spans, declaration-order missing fields, unit attribution and path privacy. |
| D-10 | Prose-only neighboring-form hints and exact truthful surface; no machine repair. |
| D-11 | Exact byte contract; longest_line uses the actual shared Schway scan. |
| D-12 | Narrow file-owner route with preserved cap/error/cleanup law. |
| D-13 | Independent checker/raw-core/origin/path/interpreter/C emitter and evidence controls. |
| D-14 | The original four plans cover consumer/safety work; the fifth is a narrowly evidence-driven UAT gap closure, not a new feature. |
| D-15 | Finite limits with exact/plus-one controls at untrusted boundaries. |
| D-16 | Existing local modules/runners/observers and historic evidence preserved. |

## Required Artifacts

SDK artifact queries passed all 16 plan-declared instances across Plans 40-01 through 40-05. Unique artifacts are listed once; each exists and is substantive, and wiring was traced manually.

| Artifact | Status | Evidence |
|---|---|---|
| internal/compiler/core/core.go | ✓ VERIFIED | Product encoding, schema, type facts, limits and actual work meter. |
| internal/compiler/session/session_phase40_product_test.go | ✓ VERIFIED | Literal answers, snapshot, import identity, mutations and evidence identity controls. |
| internal/compiler/surfacemanifest/manifest_phase40_product_test.go | ✓ VERIFIED | Exact admitted surface and stale/overstated drift controls. |
| internal/compiler/modload/modload_phase40_product_test.go | ✓ VERIFIED | Nominal import/collision and merged-budget boundaries. |
| internal/compiler/check/check.go | ✓ VERIFIED | Product checking and owner-route facts connected to parser/core. |
| internal/compiler/native/native_phase40_product_test.go | ✓ VERIFIED | Actual optimized C17 execution and cleanup controls. |
| internal/compiler/pathoracle/pathoracle_phase40_product_test.go | ✓ VERIFIED | Independent route and forged-lifecycle controls. |
| examples/longest_line/lib/scan.schway | ✓ VERIFIED | Real one-loop scan and post-loop complete product. |
| examples/longest_line/longest_line.schway | ✓ VERIFIED | Direct imported product owner route. |
| testdata/phase40/new-fixture-ledger.json | ✓ VERIFIED | Three exact source-successor rows (two replaced, one new). |
| internal/compiler/session/session_phase40_fixture_ledger_test.go | ✓ VERIFIED | Phase34/36 consumers and historical byte snapshots. |
| internal/compiler/check/check_phase40_diagnostics_test.go | ✓ VERIFIED | Names record/field, preserves diagnostic codes/spans, checks bounded declaration order and no-repair behavior. |
| internal/compiler/syntax/parser_phase40_refusal_test.go | ✓ VERIFIED | Pins the literal refusal and local-binding example while preserving unsupported-form controls. |
| cmd/schway/main_phase40_diagnostics_test.go | ✓ VERIFIED | Exercises real CLI refusals/correction and rechecks saved source and Glow evidence. |
| evidence/diagnostic-uat-samples-g40-1.json, diagnostic-uat-g40-1.md, diagnostic-uat-g40-1-glow80.txt | ✓ VERIFIED | Five fresh actual CLI cases, including the checked correction, plus installed Glow 2.1.2 width-80 output; original raw sample JSON remains byte-identical. |

## Key Link Verification

The SDK key-link heuristic returned “Target not referenced in source” for semantic links and intentionally independent peers. I traced the actual callers/dataflow and tests; independent validators are sibling derivations, not call edges.

| From → To | Via | Status and evidence |
|---|---|---|
| parser.go → check.go | Structured AST/spans and parse-error gate. | ✓ WIRED — checker consumes parser AST; malformed recovery does not reach checking/emission. |
| check.go → core.go | Nominal facts and construct/project operations. | ✓ WIRED — checker builds explicit checked core facts. |
| corevalidate.go → interp.go | Independent validation before execution. | ✓ WIRED — interpreter entry validates before running facts/route. |
| cgen_program.go → native_phase40_product_test.go | Actual emitted application. | ✓ WIRED — native tests compile/run generated C, not text only. |
| modload/merge.go → check.go | Canonical units and declaration origin. | ✓ WIRED — session passes merged loaded modules to checker; no bare-name fallback. |
| check.go → corevalidate.go | Explicit import/export facts rederived. | ✓ WIRED — validator independently checks nominal import identity. |
| session_moduledigests.go → session_phase40_product_test.go | Source/type invalidation. | ✓ WIRED — source/type edits alter current identity; old bytes are asserted separately. |
| originvalidate.go → pathoracle.go | Independent lifecycle derivations from inert core. | ✓ VERIFIED, independent peer — both consume the same facts independently by design. |
| longest_line.schway → scan.schway | Explicit import/call/projection. | ✓ WIRED — direct source chain. |
| lib/longest_line.schway → scan.schway | Compatibility delegation. | ✓ WIRED — helper delegates; no copied scanner. |
| new-fixture-ledger.json → session_phase34_prechange_test.go | Predecessor/current source admission. | ✓ WIRED — successor consumer reads ledger and checks history. |
| check.go → scalar.go | Shared named-field message helper used by ordinary and scalar-tail constructor checking. | ✓ WIRED — both checker paths call `unknownProductFieldMessage`; the fresh checker root exercises both. |
| parser.go → main_phase40_diagnostics_test.go | Parser refusal reaches the actual `schway check` human output. | ✓ WIRED — CLI cases re-run real saved inputs and assert refusal code/span, example text, and local correction result. |
| diagnostic-uat-g40-1.md → diagnostic-uat-g40-1-glow80.txt | Installed Glow `--width 80 --style ascii` rendering. | ✓ WIRED — retained transcript is consumed by the regression that checks source and caret alignment. |

## Data-Flow Trace (Level 4)

| Artifact/value | Source | Status |
|---|---|---|
| scan ByteView and four metrics | Bounded file-owner view, one actual byte loop, then post-loop ScanStats construction. | ✓ FLOWING |
| stats.longest_line_bytes | Direct scan(view) return and projection before owner discharge. | ✓ FLOWING |
| compatibility helper result | Delegation to the same scan. | ✓ FLOWING |

No output terminates at a static return, mock, or hardcoded empty value. The scalar helper delegates and is not a second scan.

## Behavioral Spot-Checks

For the original 32 truths, I checked the saved bounded acceptance receipt and the internal consistency/hash of its log/selector; those roots were not rerun in this refresh. For Plan 05, I independently checked the new source hashes and raw JSONL hash in the fresh focused receipt. I did not execute the tests again; the named roots are recorded in that receipt, and broader execution is outside this verification's allowed cost lane.

| Behavior | Evidence | Result | Status |
|---|---|---|---|
| G-40-1 diagnostic delta and current Phase39 regression roots | `diagnostic-g40-1-final-checks.json` + raw JSONL | All 17 declared package/root pairs equal the passed-pair set; six packages, 160 passing events, zero failures/skips. Nine are the current Phase39 file/public/mutation/cleanup/ledger roots. All six source/test SHA-256 values and raw-log SHA-256 `4692c12a238df4ef71bef0a233b12d07eda33ab7d468722ff5bcf91f6ee6f6a6` match. | ✓ PASS (receipt inspected; not rerun by verifier) |
| Bounded regression | 40-FINAL-LOCAL-ACCEPTANCE.json + final-current-selector.json + final-current.jsonl | At 9d73c4d9: 106 pairs, 908 passing names, 13 packages, 0 failures/skips; 88 Phase40 pairs; raw-log SHA matches receipt. | ✓ PASS |
| Shared-source runtime tracer (historical) | Saved selector at source head `9d73c4d9` includes TestPhase40SharedScanPublicTracer and four children. | Interpreter/native path returns expected value; interpreter fake-PATH sentinel does not invoke Clang. Not rerun for this refresh. | ✓ PASS (historical) |
| Metric correctness and negative controls (historical) | TestPhase40ProductLiteralFields and TestPhase40ScanMetricMutationControls in the selector at `9d73c4d9`. | 15 literal vectors; seven semantic mutants reached in both engines. Not rerun for this refresh. | ✓ PASS (historical) |
| Native execution and owner cleanup (historical) | Native product/owner, physical cleanup and sanitizer roots in the selector at `9d73c4d9`. | Actual C17 execution/optimization and free/close observers recorded passing. Not rerun for this refresh. | ✓ PASS (historical) |
| Build (historical) | Recorded `GOCACHE=/tmp/ai-lang-verification-gocache go build ./...` at the historical source. | Exit 0. No current full-build result is inferred. | ✓ PASS (historical) |

The 106-root/908-event and build records above remain historical at source head `9d73c4d9`; they were not rerun. The new G-40-1 receipt is a focused local macOS arm64 selection, not a package/full suite, race, host matrix, native capture-pressure, or build result. Its six source/test hashes match the files in the current working tree; the subsequent independent review records the Unicode escaped-width correction as clean. No latency or human-readability claim is made.

## Probe Execution

No conventional scripts/*/tests/probe-*.sh exists and no plan declares a runnable probe path. The MOD-08 unclassified entry is a flagged assumption with no predicate, not an executable probe. It remains unresolved, gets no test/backstop credit, and creates no separate human-only gate.

## Requirements Coverage

| Requirement | Plans | Status | Evidence |
|---|---|---|---|
| REC-01 — complete scalar products | 40-01/02/03/04 | SATISFIED | Complete immutable U64 products, unary return/projection and independently expected interpreter/native values. |
| REC-02 — closed product boundary | 40-01/02/03/04/05 | SATISFIED | Independent malformed/forged/authority refusal and exact/plus-one limits; Plan 05 preserves admission while improving refusal guidance. |
| MOD-08 — explicit product identity | 40-02/04 | SATISFIED | Explicit imports, nominal identity/collision, import and digest controls; unclassified probe not credited. |
| APP-17 — product inside owner route | 40-03/04 | SATISFIED | Actual bounded running route, last-read lifetime, exactly-once release. |
| MOD-09 — shared source scan | 40-01/02/04 | SATISFIED FOR PHASE 40; WC DEFERRED | Scan and longest_line verified; Phase41 wc consumer is explicitly assigned by its roadmap criterion 2. |
| DX-25 — discoverable boundary/diagnostics | 40-01/02/03/04/05 | NEEDS HUMAN | Current tests and actual CLI/Glow evidence establish named causes, spans, aligned markers, checked correction, and no semantic repair. Human diagnostic clarity acceptance remains pending in UAT Test 2. |

All six planned IDs match REQUIREMENTS.md; no additional Phase40-mapped requirement is orphaned.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| — | — | No relevant anti-pattern in Plan 05 source/tests. | — | No new TODO/HACK/TBD/FIXME/XXX markers or disabled tests. Broad grep hits are legitimate diagnostic-slice returns and preexisting comments using “placeholder”; none flow to empty user-visible behavior. |

## Human Verification Required

### 1. Fresh developer-facing diagnostic clarity recheck (UAT Test 2)

**Test:** Recheck the fresh short multiline unknown-projection and unsupported-constructor samples in the retained Glow 2.1.2 width-80 rendering. Inspect whether Count/typo is explicit, the marker points to the source token, and the constructor message clearly explains the bound-local correction. Confirm the displayed correction checks and the direct literal remains refused.
**Expected:** The short samples make the actual field/form and supported correction clear, keep source and caret aligned, and do not imply automatic repair. Test 2 remains pending until this user check occurs. The earlier reviewer understood hidden import; missing-fields was not explicitly assessed, so neither receives inferred acceptance.
**Why human:** Tests and saved evidence prove message identity, exact spans, marker columns, refusal behavior, and correction behavior, but only a human can judge whether the CLI guidance reads clearly to a developer. This is not a readability study or population claim.

## Gaps Summary

No implementation gap was found in the Phase40 scan, products, identity/imports, bounded owner route, independent refusals, or the G-40-1 code changes. The original 32 truths and their accepted evidence are retained, while the five new truths are supported by the current source hashes and focused receipt. The status is `human_needed` solely because UAT Test 2 awaits a human clarity recheck; the implementation work does not turn that pending item into acceptance. The later wc consumer remains assigned to Phase 41. MOD-08's unclassified item remains visibly unresolved because it has no testable predicate; no result was inferred.

---

_Verified: 2026-10-20T16:16:30Z_
_Verifier: the agent (gsd-verifier)_
