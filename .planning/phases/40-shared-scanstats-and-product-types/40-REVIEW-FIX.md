---
phase: 40
fixed_at: 2026-10-20T06:54:59Z
review_path: .planning/phases/40-shared-scanstats-and-product-types/40-REVIEW.md
iteration: 1
findings_in_scope: 2
fixed: 2
skipped: 0
status: all_fixed
---

# Phase 40: Code Review Fix Report

**Fixed at:** 2026-10-20T06:54:59Z  
**Source review:** `.planning/phases/40-shared-scanstats-and-product-types/40-REVIEW.md`  
**Iteration:** 1

**Summary:**
- Findings in scope: 2
- Fixed: 2
- Skipped: 0

## Fixed Issues

### CR-01: BLOCKER — Product declarations can retain the incompatible core schema

**Files modified:** `internal/compiler/check/check.go`, `internal/compiler/session/session_phase40_schema_compatibility_test.go`  
**Commits:** `463fb491` (regression), `f0103a22` (fix)  
**Applied fix:** Retaining a valid product declaration now selects `lang.core/1`, independent of function body shape. Added a parsed-source checker-to-core-validator regression with an unused record and only a legacy match-bodied function. Existing absent-product `/0` and `/1` schema and optional-fact checks remain passing.

### CR-02: BLOCKER — Record names can shadow sum-type names

**Files modified:** `internal/compiler/check/check.go`, `internal/compiler/modload/modload_phase40_product_test.go`  
**Commits:** `d19b9131`, `2a016915`, `4c161a0d` (regressions and test corrections), `46dfd418` (fix)  
**Applied fix:** The checker now builds a visible type namespace per unit before type-import and function-contract resolution. It rejects same-unit record/data duplicates, imported product names that collide with local data types, and record names reserved by current scalar, resource, path-token, and byte-view types. Diagnostics use stable codes and source spans. Cross-module same-spelling declarations remain valid when the type is not simultaneously visible; the existing structural helper spellings `Box` and `Pair` remain available.

## Verification

All verification ran in the main checkout on branch `phase26-validation`. No isolated worktree was used. The focused roots passed with `GOCACHE=/tmp/ai-lang-verification-gocache`, `-count=1`, explicit timeouts, and no skips:

- `go test ./internal/compiler/check -run '^(TestPhase40ProductConstructionProjectionAndDiagnostics|TestPhase40ProductDiagnostics)$' -count=1 -v -timeout=180s`
- `go test ./internal/compiler/modload -run '^(TestPhase40ProductTypeImportIdentityAndMergedLimits|TestPhase40ProductVisibleTypeNamespace)$' -count=1 -v -timeout=180s`
- `go test ./internal/compiler/session -run '^(TestPhase40ProductSchemaCompatibility|TestPhase40ImportedProductTracer|TestPhase40LocalProductTracer)$' -count=1 -v -timeout=240s`
- `go test ./cmd/schway -run '^TestPhase40SharedScanPublicTracer$' -count=1 -v -timeout=240s`
- `git diff --check`

The supplied `/tmp/schway40-protected.json` baseline still matches `.planning/config.json` and all five protected research-cache files. Those protected edits remain unstaged. The source `40-REVIEW.md` and retained Phase 39/M007 evidence were not modified.

---

_Fixed: 2026-10-20T06:54:59Z_  
_Fixer: the agent (gsd-code-fixer)_  
_Iteration: 1_

## Procedural disclosure

The fixer reported that commit `2a016915` omitted the required immediate root-pin rerun. The checkout had passed earlier and remained on `phase26-validation`; parent subsequently reran the complete bound guard and reconciled current root/branch and commit ancestry. No rollback/reset or wrong-checkout edit was observed. The miss is retained here rather than silently treating every commit guard as executed. Independent re-review resolved both findings and ran both focused regressions.
