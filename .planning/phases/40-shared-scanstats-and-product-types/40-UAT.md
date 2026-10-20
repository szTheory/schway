---
status: complete
phase: 40-shared-scanstats-and-product-types
source: [40-VERIFICATION.md]
started: 2026-10-20T07:32:24.842757+00:00
updated: 2026-10-20T16:47:34.245Z
---

## Current Test

[testing complete]

## Tests

### 1. Developer-facing diagnostic clarity
expected: The four messages identify the problem and supported next step clearly enough for a developer reviewing generated source.
result: issue
severity: major
reported: |
  for the unknown projection one "record has no field with this name" wiath what name?  also looks like the arrow is pointing up at the equals sign? i'm reading this with 'glow' cli command idk if that's munging things screenshot of what i see: [Image #1]  ... ... for unsupported-constructor ...  no i dont understand the issue is it that 7 is not a U64 or something? might help to show an example of how it should look correctly, or the Count struct/record or whatever to easy cross ref? [Image #2]  i'm not trying to make u totally rework this or make it overly verbose just saying no it's not immediately obvious to me what the issue is ... for hidden-type-import yeah i think that makes sense
observations: Hidden-type-import was understandable. Missing-fields was not explicitly assessed. Projection naming/location and literal-constructor guidance need correction; no overall pass is inferred.

### 2. Fresh developer-facing diagnostic clarity recheck
expected: The new short multiline projection and constructor samples make the actual field/form, supported local-binding correction and source marker clear in the retained width-80 Glow rendering, without implying an automatic semantic repair.
result: pass
source: human
reported: "okay cool so yeah lgtm then"
accepted_at: 2026-10-20T16:46:50Z
observations: The user accepted the recheck after conversational clarification that 7 is a valid U64, while direct literal constructor operands are a temporary compiler restriction. This records assisted understanding and approval, not an unassisted diagnostic-readability study. Hidden import was previously understood. Missing-fields has automated evidence but was not separately assessed by the user.

## Summary

total: 2
passed: 1
issues: 1
pending: 0
skipped: 0
blocked: 0

## Gaps

- gap_id: G-40-1
  truth: Product diagnostics identify the actual offending field/form and a concise supported correction, with an unambiguous source marker in the review samples.
  status: resolved
  resolved_by: 40-05-PLAN.md
  resolved_at: 2026-10-20
  reason: See the verbatim user report in Test 1; unknown field is unnamed, the wrapped caret looks misplaced, and constructor guidance leaves literal type versus syntax restriction unclear.
  severity: major
  test: 1
  root_cause: Checker discards available field and record names; constructor parser uses a generic hint cropped to 120 columns; glow width 80 independently wraps the long source and marker despite correct compiler spans.
  artifacts:
    - path: internal/compiler/check/check.go
      issue: Unknown projection/constructor field messages omit known names.
    - path: internal/compiler/check/scalar.go
      issue: Adjacent unknown constructor field message has the same omission.
    - path: internal/compiler/syntax/parser.go
      issue: Non-identifier field value receives generic product guidance instead of the bound-local restriction and a valid example.
    - path: .planning/phases/40-shared-scanstats-and-product-types/40-UAT.md
      issue: Original one-line source exceeds glow width 80 and makes the correctly anchored caret look misplaced.
  missing:
    - Concise named-field/record guidance with bounded valid-field context.
    - Specific literal-constructor guidance and a checked bound-local correction, preserving the refusal code and span.
    - Fresh short multiline CLI samples and width-80 rendering evidence, preserving original raw samples.
  debug_session: .planning/debug/phase40-product-diagnostics.md

The original samples below are retained as the historical inputs to this feedback. G-40-1 is resolved by its executed plan, and Test 2 records the later actual human approval.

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

## G-40-1 implementation follow-up — 2026-10-20

Implementation is demonstrated, and human diagnostic acceptance remains
pending in Test 2. The original Test 1 report, verbatim feedback, failed gap,
and all four original one-line sample blocks above remain historical evidence.
The fresh evidence is [diagnostic-uat-samples-g40-1.json](evidence/diagnostic-uat-samples-g40-1.json),
[diagnostic-uat-g40-1.md](evidence/diagnostic-uat-g40-1.md), and the retained
[Glow 2.1.2 width-80 rendering](evidence/diagnostic-uat-g40-1-glow80.txt).

The checker now names the record and offending field, then shows bounded,
declaration-ordered valid-field context. The parser's direct-literal refusal
keeps its code and selected-token span while explaining that fields name bound
U64 locals. Its explicitly identified Count/value example shows `7` bound
before construction. Fresh short source rows keep the projection token and
constructor literal aligned with their carets in Glow at width 80. The saved
CLI evidence includes fresh missing-fields and hidden-import outcomes, but
those samples do not change the original human observations: hidden import was
understood and missing-fields was not assessed.

This follow-up supersedes the earlier agent wording assessment only for the
projection-name and literal-constructor ambiguities reported in Test 1. It does
not mark Test 1 passed, infer a human readability result, or advance Phase 40.

Reconciliation after execution: G-40-1's implementation is resolved by
40-05-PLAN.md and its matching SUMMARY. Test 1 remains the historical issue;
Test 2 remains pending for the actual human recheck. Independent review also
found and closed a Unicode escaped-width edge case in b101196b. The final
bounded receipt records 17 package/root pairs and 160 passing events, with no
failures or skips: [diagnostic-g40-1-final-checks.json](evidence/diagnostic-g40-1-final-checks.json).

## Human acceptance — 2026-10-20

The reviewer asked whether 7 was a valid U64; the explanation distinguished
its valid type from the temporary identifier-only constructor grammar. The
reviewer then accepted that this staging restriction should not remain in a
polished language, and approved with “okay cool so yeah lgtm then”. Test2
records this actual assisted review. Test1's original failure and all original
samples remain unchanged. The resolved gap is an ordinary structured bullet
list so the SDK can reconcile it; it is not hidden in an illustrative fence.

Direct literal construction is recorded as future polish, not implemented or
promoted into a new Phase40 requirement. No arbitrary expression, evaluation
order, ownership or automatic-repair authority follows from that direction.
