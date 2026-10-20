---
phase: 40-shared-scanstats-and-product-types
reviewed: 2026-10-20T06:44:47Z
depth: standard
files_reviewed: 64
files_reviewed_list:
  - cmd/schway/main_phase39_longest_line_test.go
  - cmd/schway/main_phase40_longest_line_test.go
  - examples/longest_line/lib/longest_line.schway
  - examples/longest_line/lib/scan.schway
  - examples/longest_line/longest_line.schway
  - internal/compiler/ast/ast.go
  - internal/compiler/cgen/cgen.go
  - internal/compiler/cgen/cgen_phase40_product_test.go
  - internal/compiler/cgen/cgen_program.go
  - internal/compiler/cgen/export_test.go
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
  - internal/compiler/corevalidate/corevalidate_phase40_owner_internal_test.go
  - internal/compiler/corevalidate/corevalidate_phase40_product_test.go
  - internal/compiler/corevalidate/export_test.go
  - internal/compiler/interp/interp.go
  - internal/compiler/interp/interp_phase40_owner_controls_internal_test.go
  - internal/compiler/interp/interp_phase40_product_test.go
  - internal/compiler/modload/merge.go
  - internal/compiler/modload/modload_phase40_product_test.go
  - internal/compiler/native/bindings.go
  - internal/compiler/native/native.go
  - internal/compiler/native/native_phase39_longest_line_test.go
  - internal/compiler/native/native_phase40_product_test.go
  - internal/compiler/originvalidate/export_test.go
  - internal/compiler/originvalidate/originvalidate.go
  - internal/compiler/originvalidate/originvalidate_phase40_owner_internal_test.go
  - internal/compiler/originvalidate/originvalidate_phase40_product_test.go
  - internal/compiler/pathoracle/export_test.go
  - internal/compiler/pathoracle/pathoracle.go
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
  - internal/compiler/cgen/product_admission.go
  - internal/compiler/interp/product_admission.go
findings:
  critical: 2
  warning: 0
  info: 0
  total: 2
status: issues_found
---

# Phase 40: Code Review Report

**Reviewed:** 2026-10-20T06:44:47Z  
**Depth:** standard  
**Files Reviewed:** 64  
**Status:** issues_found

## Summary

Reviewed the 62-file canonical Phase40 scope and the two connected consumer admission implementations. The shared scanner and owner route appear consistent with their stated byte and release contracts. Two checker defects remain: products can be emitted under the legacy core schema, and record names are not checked against sum-type names in the shared type namespace. No tests were run during this read-only review.

## Narrative Findings (AI reviewer)

## Critical Issues

### CR-01: BLOCKER — Product declarations can retain the incompatible core schema

**File:** `internal/compiler/check/check.go:184-219`  
**Issue:** The checker appends each valid declaration to `Program.ProductTypes` without upgrading `Program.Schema`; the program starts as `lang.core/0` at line 97. The schema is upgraded later only on selected function-lowering paths. A module with a product declaration and only a legacy match-bodied function therefore returns `lang.core/0` with product facts, which `corevalidate` rejects as `core.product_schema_required` (`corevalidate.go:547-549`). This makes otherwise accepted source fail at downstream validation/emission based on an unrelated function body shape.
**Fix:** Upgrade the program schema when the first product declaration is retained (or perform an equivalent post-declaration check), while preserving the existing `/1` schema rules:

```go
if len(product.Fields) == len(declaration.Fields) {
    productsByID[product.ID] = product
    result.Program.ProductTypes = append(result.Program.ProductTypes, product)
    result.Program.Schema = core.Schema1
}
```

### CR-02: BLOCKER — Record names can shadow sum-type names

**File:** `internal/compiler/check/check.go:156-203, 351-353, 2670-2700`  
**Issue:** Data declarations and records are indexed in separate maps, and record identity checks only detect duplicate records. The import collision map likewise contains only records. A `data Count` and `record Count` can therefore coexist, although source type references use the unqualified spelling `Count`. Match-bodied functions resolve it through the data-type map, while product lowering resolves it through `productsByUnit`; `functionContract` also assigns the product return identity to any function whose return spelling matches a record. The same type name can consequently denote different nominal identities based on body form, or an imported product can shadow a local sum type. This violates the declared no-shadowing rule and can produce inconsistent call/type facts.
**Fix:** Build one per-unit namespace for all type declarations before resolving imports or function contracts. Reject a record/data duplicate and reject imported product names that collide with any local visible type; only then populate the product lookup used for lowering.

---

_Reviewed: 2026-10-20T06:44:47Z_  
_Reviewer: the agent (gsd-code-reviewer)_  
_Depth: standard_
