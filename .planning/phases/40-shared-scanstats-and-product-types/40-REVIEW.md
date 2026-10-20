---
phase: 40-shared-scanstats-and-product-types
reviewed: 2026-10-20T06:57:30Z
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
  critical: 0
  warning: 0
  info: 0
  total: 0
status: clean
---

# Phase 40: Code Review Report

**Reviewed:** 2026-10-20T06:57:30Z
**Depth:** standard
**Files Reviewed:** 64
**Status:** clean

## Summary

Re-reviewed the 64-file Phase40 scope after the CR-01 and CR-02 fixes. Product retention now selects core schema 1 even when the only function body uses the legacy match form. The checker builds a per-unit type namespace before resolving type imports or constructing function contracts, refusing local data/record collisions, imported-product/local-data collisions, and reserved primitive/resource names while preserving same-spelled declarations in separate units. The collision diagnostics point to the conflicting declaration or import item, and the fixes do not create ambiguous function contracts. No remaining correctness, security, or quality findings were confirmed.

## Narrative Findings (AI reviewer)

The schema regression and namespace regression both pass with their exact bounded selectors:

- `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestPhase40ProductSchemaCompatibility$' -count=1 -v -timeout=180s`
- `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/modload -run '^TestPhase40ProductVisibleTypeNamespace$' -count=1 -v -timeout=180s`

Together these cover unchanged legacy no-product schema output, unused-product schema selection with a legacy match body, both data/record declaration orders, imported product versus local sum, reserved primitive/resource names, valid separate-module same-spelling types, retained `Box`/`Pair` spellings, and precise refusal spans.

---

_Reviewed: 2026-10-20T06:57:30Z_
_Reviewer: the agent (gsd-code-reviewer)_
_Depth: standard_

## Diagnostic gap delta review — 2026-10-20

Independent typed review inspected only bb32fd41..c8e75dfe: three production
files, their three regression files and retained CLI/Glow evidence. It found
one warning, CR-03: suggestion context counted UTF-8 bytes rather than the
ASCII columns produced by the existing presenter. Four one-rune CJK names
could exceed the promised48-column context bound. A checker regression
failed on that exact case before the fix. Commit b101196b adds escaped-width
accounting and checker/actual-CLI Unicode controls; independent re-review
confirmed the prefix/separators/ellipsis accounting and no remaining finding.
No earlier64-file review is claimed rerun. Canonical status remains clean;
CR-03 is fixed in REVIEW-DISPOSITION.md. Reviewer ran no tests. Parent's
final source-hashed receipt records17 exact roots/160 passing events with
no failures/skips. Human wording Test2 remains pending.
