---
phase: 40-shared-scanstats-and-product-types
plan: "02"
subsystem: compiler
tags: [Go, C17, modules, products, core-v1, evidence]

requires:
  - phase: 40-01
    provides: "Flat product core facts, construction/projection operations, and independent product validators."
provides:
  - "Explicit product type imports with defining-module identity and additive lang.core/1 facts."
  - "Independent import visibility checks and a bounded merged product-source budget."
  - "Source/core/evidence digest invalidation and truthful type-import surface claims."
affects: [40-03, 40-04, M008]

actuals:
  tokens: 28130
  tasks: 2
  commits: 4
commits: 4
plan_head_before: 1339d975ddc331d98bc34fbc12886baa1881a619
plan_head_after: b309b1f1267f70e08ede10ecce663bc282fae412

tech-stack:
  added: []
  patterns:
    - "Function and type imports remain separate optional core facts; imported nominal IDs retain their defining module."
    - "Independent peers validate imported visibility from their own raw product and import facts."
    - "Per-file product source limits and the merged-program source limit are measured separately."

key-files:
  created:
    - internal/compiler/modload/modload_phase40_product_test.go
    - .planning/phases/40-shared-scanstats-and-product-types/40-02-01-red-evidence.json
    - .planning/phases/40-shared-scanstats-and-product-types/40-02-02-red-evidence.json
  modified:
    - internal/compiler/modload/merge.go
    - internal/compiler/check/check.go
    - internal/compiler/core/core.go
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/originvalidate/originvalidate.go
    - internal/compiler/pathoracle/pathoracle.go
    - internal/compiler/interp/interp.go
    - internal/compiler/cgen/cgen.go
    - internal/compiler/surfacemanifest/manifest.go

key-decisions:
  - "Type imports are independent from function imports and carry importer unit, defining module, visible name, and nominal type ID in an omitempty core array."
  - "A function's inferred product result is visible only when the caller explicitly imports the defining type; imported fields support complete construction and projection without re-export, field privacy, or external ABI promises."
  - "Keep the 16,384-cell per-source cap and enforce a separate 65,536-cell aggregate across a loaded module program."

requirements-completed: []
coverage:
  - id: D1
    description: "Type-only and function-only imports have distinct behavior; imported product identity, collisions, missing exports, and re-export refusal are checked at source spans."
    requirement: MOD-08
    verification:
      - kind: unit
        ref: "internal/compiler/modload/modload_phase40_product_test.go#TestPhase40ProductTypeImportIdentityAndMergedLimits"
        status: pass
      - kind: unit
        ref: "internal/compiler/check/check.go#resolveTypeImports"
        status: pass
    human_judgment: false
  - id: D2
    description: "Raw-core, origin, and path peers refuse absent, hidden, duplicate, collided, or forged imported identities; interpreter and C emitter refuse direct forged inputs."
    requirement: REC-02
    verification:
      - kind: unit
        ref: "internal/compiler/corevalidate/corevalidate_phase40_product_test.go#TestPhase40ProductImportedRawIdentity"
        status: pass
      - kind: unit
        ref: "internal/compiler/originvalidate/originvalidate_phase40_product_test.go#TestPhase40ProductImportedOriginIdentity"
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
    description: "A loaded imported product can be completely constructed, returned by a real module call, and projected; interpreter and emitted C17 O0 both return 9."
    requirement: MOD-08
    verification:
      - kind: integration
        ref: "internal/compiler/session/session_phase40_product_test.go#TestPhase40ImportedProductTracer"
        status: pass
    human_judgment: false
  - id: D4
    description: "Source edits, defining-module edits, and product shape edits invalidate current source/core/evidence identities; import syntax, privacy, re-export, and ABI surface claims stay bounded."
    requirement: DX-25
    verification:
      - kind: unit
        ref: "internal/compiler/session/session_phase40_product_test.go#TestPhase40ProductImportDigestControls"
        status: pass
      - kind: unit
        ref: "internal/compiler/surfacemanifest/manifest_phase40_product_test.go#TestPhase40TypeImportSurface"
        status: pass
    human_judgment: false
  - id: D5
    description: "Merged source product cells admit exactly 65,536 and refuse 65,537; declaration limits retain independent exact-N controls."
    verification:
      - kind: unit
        ref: "internal/compiler/modload/modload_phase40_product_test.go#TestPhase40ProductTypeImportIdentityAndMergedLimits"
        status: pass
    human_judgment: false

duration: 24min
completed: 2026-10-19
status: complete
---

# Phase 40 Plan 02: Imported Product Type Identity Summary

**Explicit product-type imports now preserve defining-module identity through complete construction, returned module calls, projection, and independent validation.**

## Performance

- **Duration:** 24 minutes
- **Started:** 2026-10-20T02:50:50Z
- **Completed:** 2026-10-20T03:15:07Z
- **Tasks:** 2
- **Files modified:** 23

## Accomplishments

- Admitted explicit `type Name` imports independently from `fn name` imports and recorded the importer unit, defining module, name, and nominal type ID in optional `lang.core/1` facts.
- Rejected missing, hidden, collided, duplicate, mismatched, and forged type identity in source, raw-core, origin, and path validation. Interpreter and C generation refuse forged direct-entry programs through their bounded admission path.
- Kept canonical module/source diagnostic ordering, preserved whole-program source/core/evidence invalidation, and published explicit type visibility without re-export, field privacy, or ABI claims.
- Added an aggregate 65,536 product-source-cell gate across loaded modules while retaining the 16,384 per-file cap.

## Task Commits

Each task has a separate RED and GREEN commit:

1. **Task 40-02-01: Import one exported product/function and project the returned value** — `597b5021` (RED), `4df43a36` (GREEN).
2. **Task 40-02-02: Reject forged imports and pin merged work, diagnostic and digest contracts** — `f64446a8` (RED), `b309b1f1` (GREEN).

The Plan 40-02 commit ledger starts at `1339d975ddc331d98bc34fbc12886baa1881a619`. Four task commits were measured through `b309b1f1267f70e08ede10ecce663bc282fae412`; the summary and state bookkeeping commit follows separately.

## TDD Cycle

- **Task 1 RED:** `TestPhase40ImportedProductTracer` ran its five named children and failed at the planned admission assertion because `type Count` imports were refused as `module.type_import_unsupported`. The complete report is recorded in `40-02-01-red-evidence.json`; the classifier returned `RED_EVIDENCE_OK` and semantic inspection confirmed an intended behavior failure.
- **Task 1 GREEN:** Added defining-module product facts and explicit import resolution. The same root then passed complete import, imported construction, interpreter result `9`, C17 O0 result `9`, and defining-module identity checks.
- **Task 2 RED:** The exact five-root selector executed 74 tests: 48 passed and 26 failed on the planned missing import-visibility, merged-cell, and surface contracts. The digest mutation root already passed. `40-02-02-red-evidence.json` contains the complete report and returned `RED_EVIDENCE_OK` with no build or load failures.
- **Task 2 GREEN:** The five-root selector passed after implementation. The bounded final union also passed the imported tracer, source/raw/origin/path/interpreter/C17 peers, Plan 40-01 schema compatibility, operation dispatch, local product diagnostics, and both surface roots. No root or required child was skipped.
- **Refactor:** None was needed after GREEN.

## Verification

The exact Plan 40-02 selector passed with `GOCACHE=/tmp/ai-lang-verification-gocache`:

```text
go test ./internal/compiler/modload ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/session ./internal/compiler/surfacemanifest \
  -run '^(TestPhase40ProductTypeImportIdentityAndMergedLimits|TestPhase40ProductImportedRawIdentity|TestPhase40ProductImportedOriginIdentity|TestPhase40ProductImportDigestControls|TestPhase40TypeImportSurface)$' \
  -count=1 -v -timeout=180s
```

The fresh final bounded union passed in `/tmp/schway40-02-final-union.DzxqmA`. It also ran the imported-product tracer; direct path, interpreter, and C17 wrong-module/forged-visibility controls; `TestPhase40ProductDiagnostics`; `TestPhase40ProductConstructionProjectionAndDiagnostics`; `TestPhase40ProductSchemaCompatibility`; `TestPhase40LocalProductSurface`; and both core operation-dispatch registry roots. No broad package sweep or host matrix was run.

The merged fixture admitted 65,536 cells and refused 65,537 with `module.product_cell_limit`; the off-by-one mutant refused the exact limit. The separate merged declaration controls admitted 4,096 and refused 4,097. Digest controls changed source, type, and evidence identities after actual imported-body, field-name/order/type, and defining-module mutations, and confirmed the loader reads each source once.

## Files Created/Modified

- `internal/compiler/modload/modload_phase40_product_test.go` — exact imported identity and merged-budget subjects.
- `internal/compiler/modload/merge.go`, `internal/compiler/check/check.go`, and `internal/compiler/core/core.go` — explicit import facts, ordered diagnostics, visibility resolution, and merged-source bound.
- `internal/compiler/corevalidate/corevalidate.go`, `internal/compiler/originvalidate/originvalidate.go`, and `internal/compiler/pathoracle/pathoracle.go` — independently derived imported-type authority and raw preflight accounting.
- `internal/compiler/interp/interp.go` and `internal/compiler/cgen/cgen.go` — imported-fact preflight on direct entry.
- `internal/compiler/session/session_phase40_product_test.go` — imported tracer and digest controls.
- `internal/compiler/surfacemanifest/manifest.go` and `manifest_phase40_product_test.go` — truthful import/visibility claims and drift controls.
- `internal/compiler/syntax/parser.go` — shared merged-source limit constant; parser per-file admission remains unchanged.
- `internal/compiler/native/native.go` and the product peer test files — product transitions are accepted as native evidence events and direct imported identity controls are covered.
- `internal/compiler/check/check_phase30_test.go` — preserve the expected refusal for hidden imported types.
- `40-02-01-red-evidence.json` and `40-02-02-red-evidence.json` — complete, machine-validated RED reports.

## Decisions Made

- Keep type imports as a distinct optional core fact array so existing function-import serialization stays unchanged.
- Permit imported product use only from its exact defining-module identity and an explicit type import, even when an ordinary function call's result local is inferred.
- Expose all named U64 fields to complete construction and projection; do not add re-export, field privacy, external ABI, or separate-compilation guarantees.
- Count the merged product-source budget separately from the existing per-file parser cap and raw-core validation cap.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Accepted product operations in native execution evidence.**
- **Found during:** Task 40-02-01
- **Issue:** The native event transition validator rejected product construction/projection events emitted by the new imported tracer.
- **Fix:** Added the product construction and projection event forms as ordinary checked value transitions, preserving their source/target requirements.
- **Files modified:** `internal/compiler/native/native.go`
- **Verification:** The imported tracer passed on both interpreter and real C17 O0, returning `9`.
- **Committed in:** `4df43a36`.

**2. [Rule 2 - Missing critical functionality] Added a merged product-source budget distinct from the per-file cap.**
- **Found during:** Task 40-02-02
- **Issue:** The checker re-counted product AST cells against one global 16,384-cell budget after modules had been merged, while the module loader had no aggregate source-cell gate.
- **Fix:** Rechecked the 16,384 cap per module, added an aggregate 65,536 merged-source cap with module/span attribution, and published the aggregate bound.
- **Files modified:** `internal/compiler/core/core.go`, `internal/compiler/syntax/parser.go`, `internal/compiler/modload/merge.go`, `internal/compiler/check/check.go`, `internal/compiler/surfacemanifest/manifest.go`, and the focused surface tests.
- **Verification:** Exact 65,536/65,537 and off-by-one controls passed in `TestPhase40ProductTypeImportIdentityAndMergedLimits`.
- **Committed in:** `b309b1f1`.

**Total deviations:** 2 automatic fixes (Rule 1: 1; Rule 2: 1). Both closed blockers directly tied to this plan's imported product behavior and budget contract.

## Issues Encountered

The first GREEN run exposed that a product returned from a function-only import should report `module.product_type_import`, while a same-name type imported from a different defining module should report `module.product_type_identity`. The checker now distinguishes those cases; the exact diagnostic root passes.

## Unresolved Probe

The plan's `MOD-08/unclassified` deterministic-probe result remains visibly flagged and unresolved. This execution does not infer a predicate, dismiss the probe, or treat its absence as a resolved requirement. The named import, identity, collision, and digest controls cover only their explicit subjects.

## User Setup Required

None.

## Known Stubs

None found. The only `placeholder` text in the changed source scan refers to an existing typed place that is intentionally never read and an existing one-byte C layout convention; neither is an unwired feature or deferred behavior.

## Next Phase Readiness

Plan 40-03 can now build on explicit imported-product identity while widening the bounded file-owner route. Plan 40-04 still owns the actual `scan` source and `longest_line` refactor; this plan does not claim that the runnable Phase 40 goal, APP-17, or MOD-09 is complete. The requirements readiness query returned `0/3` for MOD-08, REC-02, and DX-25, so this summary records coverage but leaves their milestone checkboxes and traceability rows pending for the owning phase gate.

---
*Phase: 40-shared-scanstats-and-product-types*
*Completed: 2026-10-19*

## Self-Check: PASSED

- Summary file exists at the required phase path.
- Task commits `597b5021`, `4df43a36`, `f64446a8`, and `b309b1f1` are ancestors of `HEAD`.
