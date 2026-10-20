---
phase: 40-shared-scanstats-and-product-types
plan: "01"
subsystem: compiler
tags: [Go, C17, compiler, products, core-v1]

requires: []
provides:
  - "Local nominal immutable U64 products with let construction, call return, local return, and named projection."
  - "Independent product identity, field-map, authority, and bounded-work checks across compiler peers."
  - "Exact local-product diagnostics, surface claims, and backward-compatible core/evidence serialization."
affects: [40-02-imported-products, 40-03-owner-products, 40-04-shared-scan]

actuals:
  tokens: 57307
  tasks: 3
  commits: 6
commits: 6
plan_head_before: 8799f88bb1249be91af6b10883f46683d11d034b
plan_head_after: 4dd723b806bb9fc56c953a4b6d5ad3c6d15e4001

tech-stack:
  added: []
  patterns:
    - "Optional lang.core/1 product facts omit when absent so legacy /0 and /1 JSON remains stable."
    - "Independent consumers derive nominal field mappings and reject forged facts before execution."

key-files:
  created:
    - internal/compiler/session/session_phase40_product_test.go
    - internal/compiler/session/session_phase40_schema_compatibility_test.go
    - internal/compiler/native/native_phase40_product_test.go
    - internal/compiler/corevalidate/corevalidate_phase40_product_test.go
    - internal/compiler/originvalidate/originvalidate_phase40_product_test.go
    - internal/compiler/pathoracle/pathoracle_phase40_product_test.go
    - internal/compiler/interp/interp_phase40_product_test.go
    - internal/compiler/cgen/cgen_phase40_product_test.go
    - internal/compiler/surfacemanifest/manifest_phase40_product_test.go
  modified:
    - internal/compiler/ast/ast.go
    - internal/compiler/syntax/parser.go
    - internal/compiler/check/check.go
    - internal/compiler/core/core.go
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/originvalidate/originvalidate.go
    - internal/compiler/pathoracle/pathoracle.go
    - internal/compiler/interp/interp.go
    - internal/compiler/cgen/cgen_program.go
    - internal/compiler/surface/refusals.go
    - internal/compiler/surfacemanifest/manifest.go

key-decisions:
  - "Represent products additively in lang.core/1 with optional facts, keeping legacy schemas and absent-fact bytes unchanged."
  - "Use immutable nominal U64 slots and internal C17 by-value structs without claiming an external ABI or layout."
  - "Keep product parameters, imported product types, owner routes, and unsupported construction forms refused until their assigned plans."

patterns-established:
  - "Treat product copyability as a consequence of checked U64 fields, not as an independent authority grant."
  - "Run bounded, direct-entry negative controls at each independent consumer as well as the source tracer."

requirements-completed: []

coverage:
  - id: D1
    description: "A unary helper returns a local nominal U64 product; both interpreter and real C17 O0 return literal 7 after projection."
    requirement: REC-01
    verification:
      - kind: integration
        ref: "internal/compiler/session/session_phase40_product_test.go#TestPhase40LocalProductTracer"
        status: pass
      - kind: integration
        ref: "internal/compiler/native/native_phase40_product_test.go#TestPhase40LocalProductNativeTracer"
        status: pass
    human_judgment: false
  - id: D2
    description: "Closed U64 product facts, exact input/work limits, and forged identity/field-map controls are checked independently across peers."
    verification:
      - kind: unit
        ref: "internal/compiler/syntax/parser_phase40_product_test.go#TestPhase40ProductSyntaxAndBounds"
        status: pass
      - kind: unit
        ref: "internal/compiler/check/check_phase40_product_test.go#TestPhase40ProductConstructionProjectionAndDiagnostics"
        status: pass
      - kind: unit
        ref: "internal/compiler/corevalidate/corevalidate_phase40_product_test.go#TestPhase40ProductRawCoreFactsAndPreflight"
        status: pass
      - kind: unit
        ref: "internal/compiler/originvalidate/originvalidate_phase40_product_test.go#TestPhase40ProductOriginFactsAndBounds"
        status: pass
      - kind: unit
        ref: "internal/compiler/pathoracle/pathoracle_phase40_product_test.go#TestPhase40ProductPathFactsAndBounds"
        status: pass
      - kind: unit
        ref: "internal/compiler/interp/interp_phase40_product_test.go#TestPhase40ProductRuntimeValue"
        status: pass
      - kind: unit
        ref: "internal/compiler/cgen/cgen_phase40_product_test.go#TestPhase40ProductC17FieldMapping"
        status: pass
    human_judgment: false
  - id: D3
    description: "Product diagnostics, installed local surface, operation dispatch, and legacy schema/evidence behavior are pinned."
    verification:
      - kind: unit
        ref: "internal/compiler/check/check_phase40_diagnostics_test.go#TestPhase40ProductDiagnostics"
        status: pass
      - kind: unit
        ref: "internal/compiler/surfacemanifest/manifest_phase40_product_test.go#TestPhase40LocalProductSurface"
        status: pass
      - kind: unit
        ref: "internal/compiler/session/session_phase40_schema_compatibility_test.go#TestPhase40ProductSchemaCompatibility"
        status: pass
      - kind: unit
        ref: "internal/compiler/core/core_test.go#TestAllOperationKindsRegistered"
        status: pass
      - kind: unit
        ref: "internal/compiler/core/core_test.go#TestAllOperationKindsHandledAtEverySite"
        status: pass
    human_judgment: false

duration: 51m
completed: 2026-10-19
status: complete
---

# Phase 40 Plan 01: Shared ScanStats and product types Summary

**Local nominal U64 products now construct, return, snapshot, and project through independently checked interpreter and C17 paths.**

## Performance

- **Duration:** 51 minutes
- **Started:** 2026-10-20T01:57:18Z
- **Completed:** 2026-10-20T02:48:30Z
- **Tasks:** 3
- **Files modified:** 36

## Accomplishments

- Added local record declarations, complete named U64 construction, call-result binding, bound-local return, and named projection with arbitrary field order and snapshot semantics.
- Added independent product fact validation and bounded preflight controls across core validation, origin, path, interpreter, and C generation. The native witness executes emitted C17 at O0 and produces 7.
- Published exact local admission/refusal claims and stable diagnostics while preserving legacy `/0` and `/1` serialization and evidence mappings.

## Task Commits

1. **Task 1: Execute one local record return and projection through every peer** — `f2c054b0` (RED), `a53363a9` (GREEN).
2. **Task 2: Close flat-value admission, snapshot and bounded raw-fact boundaries** — `e6a1d663`.
3. **Task 3: Publish exact local diagnostics and preserve schema/evidence compatibility** — `fa46c312` (RED), `fdfd3a1f` (GREEN), `4dd723b8` (temporary-fixture correction).

Plan commit counts are measured from `8799f88bb1249be91af6b10883f46683d11d034b` through `4dd723b806bb9fc56c953a4b6d5ad3c6d15e4001`: 6 task commits. The plan metadata commit follows this summary.

## Verification

All named Plan 40-01 roots passed after the final code change, with no skips or empty selectors. This included the local interpreter/core/origin/path and native C17 O0 tracer, seven syntax/check/peer bound roots, schema compatibility, surface drift controls, and operation dispatch at every consumer. The dispatch source is embedded in the Go test and written only under `t.TempDir()`.

Raw final logs remain available at `/tmp/schway40-tracer-final.ql4HCP`, `/tmp/schway40-task2-final.mRrKIG`, and `/tmp/schway40-task3-final.UYKCN7`. The three RED evidence records passed `gsd_run check tdd-red-evidence` with `RED_EVIDENCE_OK`:

- `.planning/phases/40-shared-scanstats-and-product-types/40-01-01-red-evidence.json`
- `.planning/phases/40-shared-scanstats-and-product-types/40-01-02-red-evidence.json`
- `.planning/phases/40-shared-scanstats-and-product-types/40-01-03-red-evidence.json`

The run was limited to the selectors named in the plan. No broad package sweep, full race matrix, or unrelated native matrix was run.

## Files Created/Modified

The source changes span AST/syntax, checking, core facts, five independent compiler peers, C17 lowering, and the installed refusal/surface manifest. Focused phase tests were added for syntax, checking/diagnostics, raw facts, origin, path, interpreter, C17 mapping, the source tracer, native execution, schema/evidence compatibility, and surface drift. Three RED evidence JSON records preserve the expected pre-implementation failures.

## Decisions Made

- Product declaration and operation facts are additive under `lang.core/1` and omitted when absent, keeping legacy bytes stable.
- Product values contain a nominal identity and immutable declaration-ordered U64 slots. C17 structs are internal implementation details with no external layout/ABI promise.
- Imports, product parameters, file-owner product routes, and unsupported constructor/projection shapes remain refused for their later owning plans.

## Deviations from Plan

### Automatic corrections

**1. [Rule 1 - Bug] Prevented loop headers from being parsed as product constructors.**
- **Found during:** Task 2
- **Issue:** A product-body lookahead could mistake a loop bound followed by `{` for a constructor.
- **Fix:** Require the constructor’s preceding assignment context and explicitly refuse product loop-carry forms.
- **Files modified:** `internal/compiler/syntax/parser.go`, `internal/compiler/syntax/parser_phase40_refusal_test.go`
- **Verification:** Product neighbor tests and the complete bounded Plan 40-01 selectors passed.
- **Committed in:** `e6a1d663`.

**2. [Rule 1 - Bug] Kept formatted product syntax parseable and canonical.**
- **Found during:** Task 3
- **Issue:** Product declarations, construction, and projections needed stable formatter output to round-trip.
- **Fix:** Preserve product field syntax and verify idempotent formatting.
- **Files modified:** `internal/compiler/syntax/format.go`, `internal/compiler/syntax/parser.go`, and focused syntax tests.
- **Verification:** Formatting idempotence and final syntax roots passed.
- **Committed in:** `fdfd3a1f`.

**3. [Plan constraint correction] Moved the operation-dispatch source from a tracked fixture into `t.TempDir()`.**
- **Found during:** Task 3 review
- **Issue:** A tracked source fixture conflicted with the plan’s rule that test-only source remains embedded until Plan 04.
- **Fix:** Keep the six-consumer dispatch assertion and write its embedded source only into a temporary directory.
- **Files modified:** `internal/compiler/core/core_test.go`; removed `testdata/phase40/local_product_dispatch.schway`.
- **Verification:** `TestAllOperationKindsHandledAtEverySite` and the full Task 3 selector passed without skips.
- **Committed in:** `4dd723b8`.

### TDD commit-scope deviation

Task 2’s RED run was valid (`40-01-02-red-evidence.json` reports the expected syntax, diagnostic, and independent-peer failures), but its tests and implementation were included in the same commit, `e6a1d663`, rather than separate RED and GREEN commits. The behavior and evidence are complete; the commit boundary did not follow the canonical test-only RED commit scope.

**Total deviations:** 3 automatic corrections and 1 TDD commit-scope deviation. All changes stay within Plan 40-01’s owned compiler surface.

## Issues Encountered

The first focused registry run after removing the tracked fixture exposed a stale path in the fixture list. The test now supplies its temporary path directly; the repeated exact selector passed. The read-only shared-requirement gate reports REC-01 blocked by later Phase 40 plans, so the phase-level checkbox and traceability row remain unchecked/Pending even though this plan's local REC-01 witness is covered. The SDK completion handler also reported a partial write because its checkbox matcher does not accept this file's bold-title formatting; the transient mark was restored rather than retaining a premature completion.

## User Setup Required

None.

## Known Stubs

None found in the plan’s changed source and test files. A targeted scan found no TODO/FIXME, placeholder, “coming soon,” or “not available” markers; no UI placeholders are part of this compiler-only change.

## Next Phase Readiness

Plan 40-01 establishes the local product foundation for the imported-type and file-owner work assigned to Plans 40-02 and 40-03. Imported product types and the specialized owner route remain refused. This plan covers REC-01’s local source-to-native witness, but the shared requirement remains pending until the later sibling obligations clear the readiness gate. REC-02 and DX-25 also remain shared requirements with later phase obligations. Plan 40-04’s actual shared scanner and public metrics are not implemented by this plan.

## Self-Check: PASSED

The summary file exists, all six measured task commits are ancestors of `HEAD`, and the protected config/cache hashes still match their dispatch baseline.
