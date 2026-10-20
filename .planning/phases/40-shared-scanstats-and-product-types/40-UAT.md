---
status: testing
phase: 40-shared-scanstats-and-product-types
source: [40-VERIFICATION.md]
started: 2026-10-20T07:32:24.842757+00:00
updated: 2026-10-20T07:32:24.842757+00:00
---

## Current Test

number: 1
name: Developer-facing diagnostic clarity
expected: |
  Read the four actual CLI samples below. Each should identify the offending
  form/location and make the supported next step understandable, without
  implying an automatic semantic repair.
awaiting: user response

## Tests

### 1. Developer-facing diagnostic clarity
expected: The four messages identify the problem and supported next step clearly enough for a developer reviewing generated source.
result: [pending]

## Summary

total: 1
passed: 0
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps

None reported. The verifier requires human feedback on wording even though the objective DX-25 criteria and all 32 plan truths are verified. This is not a human-readability study claim.

## Actual CLI samples

Generated from synthetic inputs with the current built CLI and `schway check FILE`; all four intentionally fail at the intended diagnostic. Only the temporary directory prefix is abbreviated here. Full inputs and unmodified output are retained in [diagnostic-uat-samples.json](evidence/diagnostic-uat-samples.json).

### missing-fields

```text
result:d3bc6a94b8a8b7a947383a35 check invalid
diagnostic:6b80ef1f613b782d134f28c1 check.product_missing_fields [112:116] <fixture-dir>/missing-fields/main.schway:5:42: constructor is missing declared fields: second
fn main(input: U64) -> Pair { let pair = Pair { first: input } pair }
                                         ^~~~
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=437 recomputed_work=69
```

### unknown-projection

```text
result:630a799b59a410982b3b3606 check invalid
diagnostic:ec654bbbe300ad37d4ba5601 check.product_projection [146:150] <fixture-dir>/unknown-projection/main.schway:4:84: record has no field with this name
fn main(input: U64) -> U64 { let count = Count { value: input } let result = count.typo result }
                                                                                   ^~~~
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=494 recomputed_work=75
```

### unsupported-constructor

```text
result:ca94034c8f34dd1c419a5eff check invalid
diagnostic:efc570340dd9b2d921012e2b surface.unsupported_product_form [122:123] <fixture-dir>/unsupported-constructor/main.schway:4:59: Use a fully initialized local U64 record with named fields bound to U64 locals; product parameters, nested/resource f...
fn main(input: U64) -> Count { let count = Count { value: 7 } count }
                                                          ^
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=538 recomputed_work=62
```

### hidden-type-import

```text
result:b500d88d486571a9978fc1b1 check invalid
diagnostic:133172abbef2a923f0dff8ed module.not_exported [43:53] <fixture-dir>/hidden-type-import/main.schway:2:20: module lib.count does not export type "Count"
import lib.count { type Count
                   ^~~~~~~~~~
metrics elapsed_ns=0 peak_rss=unavailable output_bytes=374 recomputed_work=138
```

## Gate provenance

The GSD verifier Step 8 says: “Always needs human: … error message clarity.” The execute-phase workflow routes `human_needed` to UAT and says: “Do NOT advance the phase from this branch.” The separate agent diagnostic assessment is retained in `40-DIAGNOSTIC-REVIEW.md`; it is not substituted for a user response.
