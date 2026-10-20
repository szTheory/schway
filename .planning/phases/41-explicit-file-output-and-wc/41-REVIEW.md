---
phase: 41-explicit-file-output-and-wc
reviewed: 2026-10-20T21:57:21Z
depth: standard
files_reviewed: 48
files_reviewed_list:
  - cmd/schway/main.go
  - cmd/schway/main_phase41_diagnostics_test.go
  - cmd/schway/main_phase41_discovery_test.go
  - cmd/schway/main_phase41_guide_test.go
  - cmd/schway/main_phase41_wc_test.go
  - examples/longest_line/README.md
  - examples/longest_line/wc.schway
  - internal/compiler/cgen/cgen.go
  - internal/compiler/cgen/cgen_phase40_product_test.go
  - internal/compiler/cgen/cgen_phase41_output_test.go
  - internal/compiler/cgen/cgen_phase41_unit_internal_test.go
  - internal/compiler/cgen/cgen_program.go
  - internal/compiler/cgen/export_test.go
  - internal/compiler/cgen/product_admission.go
  - internal/compiler/check/check.go
  - internal/compiler/check/check_phase41_unit_internal_test.go
  - internal/compiler/corevalidate/corevalidate.go
  - internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go
  - internal/compiler/corevalidate/export_test.go
  - internal/compiler/interp/export_test.go
  - internal/compiler/interp/interp.go
  - internal/compiler/interp/interp_phase40_owner_controls_internal_test.go
  - internal/compiler/interp/interp_phase41_output_test.go
  - internal/compiler/interp/interp_phase41_unit_internal_test.go
  - internal/compiler/interp/product_admission.go
  - internal/compiler/native/native_phase41_unit_test.go
  - internal/compiler/originvalidate/export_test.go
  - internal/compiler/originvalidate/originvalidate.go
  - internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go
  - internal/compiler/pathoracle/export_test.go
  - internal/compiler/pathoracle/pathoracle.go
  - internal/compiler/pathoracle/pathoracle_phase40_product_test.go
  - internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go
  - internal/compiler/session/session.go
  - internal/compiler/session/session_phase34_prechange_test.go
  - internal/compiler/session/session_phase36_prechange_test.go
  - internal/compiler/session/session_phase40_product_test.go
  - internal/compiler/session/session_phase41_fixture_ledger_test.go
  - internal/compiler/session/session_phase41_identity_test.go
  - internal/compiler/session/session_phase41_unit_test.go
  - internal/compiler/surfacemanifest/manifest.go
  - internal/compiler/surfacemanifest/manifest_phase40_product_test.go
  - internal/compiler/syntax/parser.go
  - scripts/phase41-receipt-validator.js
  - scripts/verify-phase41.sh
  - testdata/phase41/diagnostic-examples.md
  - testdata/phase41/new-fixture-ledger.json
  - testdata/phase41/required-subjects.json
findings:
  critical: 0
  warning: 1
  info: 0
  total: 1
status: issues_found
---

# Phase 41: Code Review Report

**Reviewed:** 2026-10-20T21:57:21Z  
**Depth:** standard  
**Files Reviewed:** 48  
**Status:** issues_found

## Summary

Reviewed the 48-file Phase 41 source scope against the resolver-provided base. The ownership, output routing, independent admission checks, and bounded evidence paths were traced through their changed call paths. One user-facing documentation defect remains: the example guide describes a type and field names that do not exist in the checked example source.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: [WARNING] Guide names a nonexistent scanner result type and field

**File:** `examples/longest_line/README.md:6-8, 131`
**Issue:** The guide says the scanner returns `Stats` with a `longest` field and that `longest_line` selects `longest`. The actual shared scanner declares `ScanStats` with a `longest_line_bytes` field, and the entry imports `ScanStats` and projects `stats.longest_line_bytes`. The repair instructions later refer to `Stats.bytes`, which also misnames the imported type. A reader using the guide's type or longest-field names cannot match the documented source.
**Fix:** Describe the result as `ScanStats` with fields `lines`, `words`, `bytes`, and `longest_line_bytes`; say that `longest_line` selects `longest_line_bytes`, and change `Stats.bytes` to `ScanStats.bytes`.

---

_Reviewed: 2026-10-20T21:57:21Z_  
_Reviewer: the agent (gsd-code-reviewer)_  
_Depth: standard_
