---
status: diagnosed
trigger: "G-40-1: unknown projection does not name typo or Count; caret appears under equals in glow; constructor literal 7 guidance does not explain already-bound-local restriction or give a concise valid example"
created: 2026-10-20
updated: 2026-10-20
audit_acknowledged:
  milestone: vM008
  at: 2026-12-14
  status: diagnosed
---

## Current Focus

goal: find_root_cause_only
symptoms_prefilled: true
hypothesis: The projection message drops names available to the checker; the generic product refusal omits a local-binding example; glow wraps the retained long source and marker separately.
test: Compare width-80 versus unwrapped glow output; build current CLI to /tmp and check original literal constructor and single-change bound-local correction.
expecting: Original constructor remains surface-refused, while binding 7 to a U64 local before construction checks successfully; unwrapped projection marker aligns with typo.
next_action: Return ROOT CAUSE FOUND to the parent; targeted implementation/planning and fresh human acceptance remain owned by the parent workflow.
bug_class: bohrbug
strategy: Deterministic raw-output reproduction and differential rendering/source experiments; SBFL skipped because no per-test coverage spectrum exists, and no automated failure exists for wording clarity. No git bisect needed after direct diagnostic-site localization.
candidate_causes:
  - code: Checker emits generic projection text; parser emits a shared product refusal; source span could be incorrect.
  - data: Long one-line UAT source and marker exceed review width.
  - environment: Installed glow independently wraps code and whitespace marker.
and_gate: Yes for visual misalignment: retained 96-column sample AND width-80 glow wrapping are both necessary in this reproduction. Projection and constructor message omissions are independent code causes.

## Symptoms

expected: Product diagnostics name the offending field/form and explain a concise supported correction with an unambiguous source marker, preserving stable codes, spans, language boundaries and no automatic repair.
actual: Unknown projection says "record has no field with this name" without typo or Count; its caret appears under equals in installed glow; constructor value 7 receives generic guidance that does not make the already-bound-local restriction or a valid correction clear.
errors: check.product_projection; surface.unsupported_product_form
reproduction: Render the original one-line CLI samples in 40-UAT.md with installed glow; inspect evidence/diagnostic-uat-samples.json and run the exact unsupported constructor plus a bound-local correction.
started: Phase 40 diagnostic clarity UAT, 2026-10-20. Hidden import understood; missing fields not assessed. No overall UAT pass.

## Eliminated

- hypothesis: Projection span points to equals rather than typo.
  evidence: Saved source bytes [146:150] are exactly typo; raw source and marker both place it at zero-based column 83. Installed glow width 80 wraps source and marker independently.
  timestamp: 2026-10-20
- hypothesis: Constructor literal 7 is rejected for not having U64 type.
  evidence: Parser's linearBody at parser.go:1569 refuses non-identifier field values before checker type validation; [122:123] selects 7. Numeric local bindings are explicitly supported at parser.go:1519 and check.go:4472.
  timestamp: 2026-10-20
## Evidence

- timestamp: 2026-10-20
  checked: AGENTS.md, 40-UAT.md, STATE.md, saved diagnostic-uat-samples.json, skill/bootstrap and root pin
  found: UAT G-40-1 contains all necessary symptoms. Saved projection text reports [146:150], line 4 column 84 with 83 marker spaces. Constructor text reports [122:123], line 4 column 59. Root pin passed; no configured debugger skills or project skills were found.
  implication: Diagnose only inside delegated GSD workflow; preserve existing unrelated config/state/cache edits. No source edits, commits, full suites or human questions.

- timestamp: 2026-10-20
  checked: .planning/debug/knowledge-base.md and common-bug-patterns.md
  found: No prior entry matches projection wording, constructor-literal guidance or Markdown code-block caret wrapping. Relevant candidates were error-message omissions and presentation/environment mismatch. No semantic recall tool is available in the active tool inventory.
  implication: No prior diagnosis was assumed. Deterministic reproduction is sufficient; no failing/passing per-test coverage spectrum exists for SBFL.

- timestamp: 2026-10-20
  checked: check.go:4531 and :4564-4590, scalar.go:206, parser.go:1275-1280 and :1549-1583, surface/refusals.go:45-49
  found: Projection checker already resolves the product declaration and ProjectionField but emits the constant "record has no field with this name" at ProjectionFieldSpan. Constructor unknown-field branches emit the same unnamed text. Parser refuses a non-identifier constructor field value at its token and calls reportSurfaceRefusal, which copies the common catalog Hint rather than describing that specific form. The common 171-character product hint has no example or explicit literal-versus-local distinction.
  implication: Naming information exists at the diagnostic site; omission is message construction. The constructor failure is the deliberately narrow source grammar, before U64 type checking.

- timestamp: 2026-10-20
  checked: Saved diagnostic-uat-samples.json byte slices and raw output columns
  found: Projection source[146:150] is exactly "typo"; the source line is 96 ASCII characters, typo starts at zero-based index 83, and the marker has 83 spaces before ^~~~. Constructor source[122:123] is exactly "7", at zero-based column 58; marker has 58 spaces before ^.
  implication: Both compiler spans and raw source markers are correct. There is no equals-sign span bug to repair.

- timestamp: 2026-10-20
  checked: Installed /opt/homebrew/bin/glow version 2.1.2; glow --width 80 --style ascii .planning/phases/40-shared-scanstats-and-product-types/40-UAT.md, compared with --width 0 and --width 120
  found: At width 80, the projection continuation row is "  = count.typo result }" (equals at zero-based index 2, typo at 10), followed by a blank row and "  ^~~~" (caret at index 2). At widths 0 and 120, typo and caret both occur at rendered index 87 after glow's four-column code inset. The same width-80 rendering was reproduced on the original retained UAT content, without changing it.
  implication: This exactly reproduces the apparent marker under equals. The AND-gate is long one-line sample plus renderer width/wrapping: glow wraps source words and whitespace marker rows independently. protocol/presentation.go uses a fixed 120-column source budget, so the 96-column line is not cropped before Markdown consumption.

- timestamp: 2026-10-20
  checked: Fresh cmd/schway build, bounded CLI checks, and shortened-source width-80 differential
  found: Default go build could not write the sandbox-protected user Go cache; using GOCACHE=/tmp/ai-lang-verification-gocache built /tmp/schway40-g40-diagnosis-cli successfully. Fresh original projection and constructor inputs exit 2 and reproduce the saved diagnostic IDs/codes/spans/messages. Replacing only "let count = Count { value: 7 }" with "let value = 7 let count = Count { value: value }" exits 0 with check pass. Replacing only 7 with absent exits 2 with name.unknown at absent saying "constructor value must name an already-bound local", plus missing-field fallout. Reflowing the projection onto its own 25-character source line preserves refusal and gives typo/caret at rendered index 25 in width-80 glow.
  implication: Literal 7 is valid U64 when bound first; a valid correction can be shown without widening constructor grammar. Short multi-line actual CLI samples resolve the review artifact's marker ambiguity without changing production spans or presentation security rules.
  raw_experiment_files: /var/folders/f3/f0clj9rd2zb85n2c849wcsrc0000gn/T/schway40-g40-diagnosis-l2jeaqh5/cli-results.json; glow-w80.txt; glow-w0.txt; glow-w120.txt; glow-short-w80.txt

- timestamp: 2026-10-20
  checked: check_phase40_product_test.go:33-36 and :193-216; syntax/parser_phase40_refusal_test.go:10-44; protocol/protocol_phase34_test.go:226-327; 40-DIAGNOSTIC-REVIEW.md:7-15
  found: Existing projection tests assert refusal code/absence of repairs but not the missing field/type names. Syntax refusal checks require only "local" and "U64", correct token span, and no repairs. Protocol tests cover raw alignment, hostile escaping and 120-column crop, not Markdown renderer wrapping. Historical agent assessment accepted the generic prose but explicitly deferred concrete developer feedback; this UAT supplies it.
  implication: Existing structural gates did not express the reported copy or width-80 review requirements. No claim that current acceptance tests fail; no full/package/race/host tests were run.

- timestamp: 2026-10-20
  checked: SHA256 comparison against /tmp/schway40-protected.json and final git status --short
  found: Protected config and all five protected cache files match their saved SHA256 hashes. git status retains exactly the preexisting dirty paths plus this debug file. No source or other planning file was edited by this diagnosis; no git mutation was performed.
  implication: User config/cache and concurrent/preexisting changes are preserved.

## Resolution

root_cause:
  - Projection content: checkProductFunction resolves Count and typo, then discards both in the constant message at check.go:4589. Unknown constructor field branches at check.go:4531 and scalar.go:206 have the same adjacent omission.
  - Constructor content: parser.go:1569-1572 rejects literal field values by the intended identifier-only rule but routes them through the omnibus surface.unsupported_product_form hint at surface/refusals.go:48. It states broad restrictions instead of explaining this trigger and showing a valid bound-local form. Human presentation further crops this 171-character hint to 120 escaped ASCII columns (presentation.go:159 and :464-470).
  - Review marker: the retained 96-column one-line projection sample plus width-80 glow word/whitespace wrapping destroys the source-to-caret row alignment. Raw compiler byte spans and columns are correct; the presentation crop budget is 120, not the Markdown consumer's narrower width.
fix: Not applied; diagnosis only.
verification:
  source: Direct inspection of diagnostic generation, identifier-only parser gate, U64 literal and constructor binding semantics, shared refusal metadata, and escaped 120-column presentation.
  original_cli: Fresh current CLI reproduces both original refusals with same IDs, codes and spans; both exit 2.
  semantic_counterfactual: Binding 7 first then constructing Count checks successfully (exit 0); an unbound identifier is rejected by name.unknown (exit 2).
  rendering_counterfactual: Installed glow 2.1.2 at width 80 reproduces equals/caret index 2 mismatch; widths 0 and 120 align typo/caret at index 87; shorter multiline input aligns at index 25 with width 80.
  protected_files: SHA256 comparison passed for config and five cache files; final status adds only the owned debug artifact to preexisting changes.
  limits: No source fix, acceptance claim, archived-session/KB update, commit, full suite, package-wide test, race test, host matrix or user verification. Hidden import remains understood; missing-fields remains unassessed.
smallest_fix_direction:
  - Keep check.product_projection and ProjectionFieldSpan unchanged; compose a concise message naming the offending field and resolved record (for example record "Count" has no field "typo"), optionally showing a short declaration-ordered list of available fields within the existing presentation budget. Apply equivalent naming at adjacent unknown constructor-field sites without widening admission.
  - At the non-identifier constructor-value parser refusal, retain surface.unsupported_product_form and the exact offending-token span, but explain that field values must name already-bound U64 locals. Put a complete short example early enough to survive the 120-column safe presentation limit. Checked example fragment: "let value = 7 let count = Count { value: value }". The surrounding record remains "record Count { value: U64 }". No semantic repair action.
  - Regenerate review evidence from short multiline source including the record declaration; keep source/marker lines within width-80 glow's available code width. Demonstrate with installed glow at width 80 and preserve raw CLI evidence. Do not change compiler spans or remove escaping/crop bounds to accommodate Markdown wrapping. A broader terminal-width-aware renderer is unnecessary for this UAT sample correction.
  - Add focused copy/span/no-repair assertions for projection names and literal-field refusal, plus the checked bound-local example. Preserve existing source identity, hostile-text escaping, bounds and refusal tests. Refresh the historical agent assessment with a dated correction rather than claiming the original UAT passed.
files_changed: [.planning/debug/phase40-product-diagnostics.md]
