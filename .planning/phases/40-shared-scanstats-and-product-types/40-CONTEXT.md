# Phase 40: Shared ScanStats and product types — Context

**Gathered:** 2026-10-19
**Status:** Ready for research and planning
**Inspection baseline:** `2720a3032266e36318b370e6304b388441d340b8`
**Decision authority:** The user selected all areas and explicitly requested
specialist fan-out, relevant stakeholder lenses, primary-source research,
adversarial synthesis and automatic adoption of coherent recommendations.
Three typed advisors and a separate adversarial synthesis completed. These are
delegated decisions, not fabricated answers to individual questions. Prefer
standard-library/copy-local implementation and shallow dependency boundaries.

<domain>
## Phase Boundary

Deliver REC-01, REC-02, MOD-08, APP-17, MOD-09 and DX-25. One ordinary-source
unary `scan(ByteView) -> ScanStats` computes `lines`, `words`, `bytes` and
`longest_line_bytes` in one pass, keeps scalar loop state, then constructs a
complete immutable U64 product. The running `longest_line PATH` explicitly
imports the type and function, calls this scan, projects its result through
the bounded file-owner route and retains its exact output/error/cleanup laws.
Product-only demos cannot substitute for that runnable refactor. No Unit file
entry, arity-N, new backend, dependency or separate compilation is included.
</domain>

<decisions>
## Implementation Decisions

### Product syntax and explicit module identity

- **D-01:** Add a dedicated nominal `record` declaration, distinct from sum
  `data` and foreign ABI `RecordLayout`. Use `Name { field: local ... }` for
  full construction and `value.field` for named projection. Canonical field
  entries are one per line, whitespace-separated without commas. There is
  one supported spelling, not parallel record/data/alias forms.
- **D-02:** Reuse the existing `type ScanStats` and `fn scan` items in explicit
  import/export blocks. A consumer must explicitly import the returned product
  type even when the call-result local is inferred. Exporting a product type
  exposes its named U64 fields for reading and complete construction; this
  slice does not introduce field privacy, opaque products or re-export syntax.
- **D-03:** Type identity belongs to the defining module and declaration, not
  bare spelling or equal field shape. Refuse hidden, missing, collided,
  mismatched and forged identities deterministically, including two equal
  shapes from different modules. Preserve existing whole-program source/type
  digest invalidation. No external layout, C ABI, serialization, stable size
  or separate-compilation guarantee follows from by-value execution.

### Complete values and calm canonical source

- **D-04:** Require every declared field exactly once with an explicit
  `field: value` label. Accept named fields in any source order; examples use
  declaration order, while the formatter preserves actual field order and
  comment attachment. Do not sort fields or turn order into a nominal identity
  substitute. Reject missing, duplicate, unknown and wrongly typed fields.
- **D-05:** Constructor operands are already-bound U64 values in the current
  scope, including reads of `let` and `var` locals. Construction snapshots
  their current values into an immutable product; later local assignment
  cannot change it. Do not force redundant immutable counter copies. No
  positional, shorthand, omitted/defaulted, spread or expression-valued fields.
- **D-06:** Introduce construction and projection as `let` bindings; function
  results remain bound locals. Admit ordinary unary product returns and
  call-result bindings needed by `scan`, followed by U64 projection. Derive
  abilities structurally from the U64 fields and preserve by-value semantics;
  do not misclassify the value as affine authority. General product parameters,
  explicit copy-expression forms, chained expressions, equality, mutation,
  partial initialization and product loop carries have no consumer here.
- **D-07:** Products remain flat and U64-only. Refuse nested, Bool or other
  non-U64, resource, owner, view, borrow and pointer fields independently.
  All scan counters stay scalar during the loop; construct only after it.
  No new lifetime or authority escape may hide behind a product name.

### Diagnostics and discoverability

- **D-08:** Report bounded independent field/import/projection causes in
  deterministic source order, preserving existing canonical module order and
  diagnostic identity rules. Suppress only dependent cascades when an invalid
  or ambiguous type makes those facts unknowable. Retain the existing parser
  recovery-point ownership, parse-error gate and explicit truncation behavior;
  recovered syntax must not reach checking or native emission.
- **D-09:** Point at the actual offending label/value/import/projection.
  Missing-field diagnostics name missing fields in declaration order and use
  a deterministic constructor anchor compatible with Phase 34's recovery/span
  contract. Research must validate the exact anchor rather than mechanically
  impose a zero-width span. Keep unit attribution and host-path privacy.
- **D-10:** Give actionable absent-form explanations for adjacent unsupported
  product/type-import forms. Selecting a value, deleting a field, changing a
  type or adding a semantic import is a prose hint, not a machine-applicable
  repair. Pin codes, spans, ordering and manifest claims with independent
  controls; rendered line/column/snippets must not perturb semantic identity.
  The installed surface manifest describes exactly the admitted contexts and
  refusals, including the specialized owner route and still-absent Unit route.

### Runnable gain and independent assurance

- **D-11:** Preserve the exact milestone byte contract: LF-count lines; words
  are nonempty runs outside ASCII 9–13 and 32; bytes count every byte; longest
  line excludes LF and includes a final unterminated suffix. Keep algorithms
  in Schway. Refactor `longest_line` to use this actual scan implementation,
  not a copy, four separate scans or a host-side counting primitive. Phase 41
  will consume this same module for `wc`.
- **D-12:** Explicitly widen the specialized file-owner route for the scan's
  product result and checked U64 projection. Establish acquire/view/scan/
  projection/release/U64-return in every relevant independent consumer; release
  remains after the last view read. Keep the binding-specific 65,536-byte cap,
  exact acquisition-error tuple, path-free stderr, empty failure stdout and
  exactly-once acquired-owner discharge. Do not infer this admission from pure
  record returns or allow general owner/scalar interleaving.
- **D-13:** Independently derive construct/project/type/import/authority facts
  in checker, raw-core validator and origin validator; independently establish
  the required lifetime route in path oracle, interpreter and C emitter, with
  module/session/evidence integration. Reach forged-fact, wrong-identity,
  early/double-release and unsupported-neighbor controls. Literal answers for
  all four fields, swapped-field/wrong-count mutations and current public
  longest-line regressions prove different claims from event agreement.
  Check new by-value lowering at existing O0/O3/O3-LTO levels and use the
  existing sanitizer lane for any changed memory-safety subject.
- **D-14:** Target four plans under the milestone's twelve-plan review ceiling.
  Enumerate all independent obligations before widening; every plan names a
  consumer behavior or safety obligation. If the complete work exceeds that
  ceiling, review scope before implementation, retaining controls. Do not
  split off an enabling-only phase or silently reduce accepted requirements.

### Research obligations and agent discretion

- **D-15:** Before planning, inventory source/type-node, merged product-field
  fact and raw-core/validator-work budgets. Choose explicit finite limits with
  exact-limit/limit-plus-one controls at all untrusted boundaries; do not reuse
  the unrelated 4,096 sum-alternative cap merely because it exists. Determine
  representation, nominal identity plumbing, lexical/constructor/projection
  ambiguity handling and deterministic diagnostic anchors from actual source.
  These are implementation research obligations, not open user preferences.
- **D-16:** Reuse current local modules, source digests, bounded process/test
  runners, physical observers and cost lanes. Preserve all M007 raw paths,
  goldens, receipts and archived decisions. Preserve the user's modified
  `.planning/config.json` and research cache. Inspect repeated inventory cost
  before any consolidation; no general registry/evidence refactor is promoted.
  Planning uses source/static checks; runtime receipts follow execution and
  concrete remote actions retain their later commit-specific checkpoint.

Exact helper/file naming, core encoding, compiler work decomposition and
focused deterministic fixtures are delegated within these decisions. Prefer
no new dependency. No latency, human-readability or final two-host claim is
established by this discussion.
</decisions>

<canonical_refs>
## Canonical References

Downstream agents must read the relevant sections before planning/implementing.

### Scope, current frontier and evidence
- `AGENTS.md` — project guarantees, workflow and living-roadmap transitions.
- `.planning/ROADMAP.md` — Phase 40 goal, criteria, required route and launch gate.
- `.planning/REQUIREMENTS.md` — six owning IDs and exact byte/file contracts.
- `.planning/PROJECT.md` — core intent and automated-verification preference.
- `.planning/PRODUCT-ROADMAP.md` — current horizons and scope/cost rules.
- `.planning/LANGUAGE-MATURITY.md` — demonstrated/refused forms and evidence limits.
- `.planning/research/M008/APPROVED-CONTEXT.md` — actual full-scope approval.
- `.planning/research/M008/LANGUAGE.md` — independent semantic consumers.
- `.planning/research/M008/QUALITY.md` — security, preservation and delivery gates.
- `.planning/phases/39-scalar-longest-line/39-TRANSITION.md` — runnable baseline,
  authoring friction, next slices and inventory-maintenance signal.
- `.planning/phases/39-scalar-longest-line/39-VERIFICATION.md` — bounded historical
  Phase 39 acceptance, not current Phase 40 runtime evidence.
- `.planning/phases/34-agent-diagnostics-floor-and-surface-manifest/34-CONTEXT.md`
  — recovery, diagnostics, manifest and privacy contracts.

### Design intent, independent assurance and conditional seeds
- `wiki/syntax-and-cognitive-ergonomics.md` — canonical source goals, not admission.
- `wiki/type-system-and-failure-semantics.md` — nominal data/structural capability
  design intent; broader wiki features remain deferred.
- `.claude/skills/spike-findings-ai-lang/SKILL.md` and
  `.claude/skills/spike-findings-ai-lang/references/differential-verification-harness.md`
  — independent derivations, reached controls and honest assurance boundaries.
- `.planning/seeds/SEED-261008-z1g-bounded-symbol-and-caller-query.md`
- `.planning/seeds/SEED-261008-trz-consumer-triggered-failure-observability.md`
- `.planning/seeds/SEED-261008-z1s-compare-contract-and-source-forms.md`
- `.planning/sources/DASHBIT-AI-ERA.md` — local appraisal and trigger constraints.

### Primary-source analogies consulted
- https://doc.rust-lang.org/reference/types/struct.html — product/layout distinction.
- https://doc.rust-lang.org/reference/expressions/struct-expr.html — explicit labels,
  arbitrary order and optional shorthand compared, not adopted wholesale.
- https://go.dev/ref/spec#Composite_literals — positional/keyed and omitted-field
  tradeoffs; Schway does not adopt omitted zero initialization.
- https://doc.rust-lang.org/rustc/json.html — diagnostic spans and repair applicability.
- https://clang.llvm.org/diagnostics.html — diagnostic/fix guidance.

These are comparison inputs. Schway's decisions above are the contract; no
external language's full syntax, layout or visibility model is imported.
</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable assets
- `examples/longest_line/longest_line.schway` and
  `examples/longest_line/lib/longest_line.schway` — running owner/scan baseline.
- `internal/compiler/syntax/parser.go`, `internal/compiler/syntax/format.go`,
  `internal/compiler/ast/ast.go` — bounded lossless frontend; type import items
  already parse, but construction/projection and record declarations are absent.
- `internal/compiler/modload/merge.go`, `internal/compiler/check/check.go` —
  whole-program function imports; imported data/type imports currently refused.
- `internal/compiler/core/core.go` — sum/payload facts, not source products.

### Established patterns and integration
- `internal/compiler/check/check.go:checkFileBytesOwnerPostAssembly`,
  `internal/compiler/corevalidate/corevalidate.go`,
  `internal/compiler/originvalidate/`, `internal/compiler/pathoracle/pathoracle.go`,
  `internal/compiler/interp/interp.go` and `internal/compiler/cgen/cgen_program.go`
  independently constrain the owner route; all required consumers must move.
- `internal/compiler/surface/` and `internal/compiler/diagnostic/` own discoverable
  admission/refusal claims and locatable stable feedback.
- `cmd/schway/main_phase39_longest_line_test.go`,
  `internal/compiler/session/session_phase39_longest_line_test.go` and
  `internal/compiler/native/native_phase39_longest_line_test.go` separate public
  answers, source mutations, file outcomes and physical cleanup.

Source inspection only in this discussion. No Phase 40 runtime test was run.
</code_context>

<specifics>
## Proposed canonical source

```text
export {
  type ScanStats
  fn scan
}

record ScanStats {
  lines: U64
  words: U64
  bytes: U64
  longest_line_bytes: U64
}

// After the scalar scan loop:
let stats = ScanStats {
  lines: lines
  words: words
  bytes: length
  longest_line_bytes: maximum
}
// The function returns the bound local: stats
```

The consumer explicitly imports `type ScanStats` and `fn scan` from the same
defining module, binds `let stats = scan(view)`, then
`let answer = stats.longest_line_bytes` and returns `answer` under checked
owner discharge. This is the chosen future form, not yet executable syntax.
</specifics>

<deferred>
## Deferred Ideas and Seed Dispositions

Keep shorthand/default/spread/positional/general-expression constructors,
product parameters, nested/non-U64/authority-bearing products, mutable or
loop-carried products, field privacy, arity-N and layout/FFI controls deferred.
Phase 41 owns Unit file output, exact write/partial-output laws, `wc` and the
executable guide; Phase 42 owns final-source hosted evidence. B1/DX-06/D-13-02b
remain with separate compilation. A named key=value/JSON consumer must earn its
own parsing requirements; none is promoted here.

At this transition, trigger metadata and the local Dashbit appraisal were
reviewed against actual witnesses:
- **z1g — retain dormant:** `QueryCommandFile` and ordinary source search located
  the `scan`/`longest_line` author-review boundaries. No measured query accuracy
  or material navigation-cost gap exists for this consumer.
- **trz — retain dormant:** bounded `readApplicationCapture`, replay and current
  physical observers explain the existing file/build subjects. There is no
  unexplained Phase 40 failure; Phase 33 superseded the old allocation concern.
- **z1s — retain dormant:** `syntax.Format` and checked-source review guide this
  syntax choice. Comparing proposals in this discussion does not constitute an
  actual contested-form human experiment or a measured readability result.

No experiment, new requirement, backend or general planning/evidence framework.

## Three next useful capabilities

| User-visible program | Current blocker | Smallest complete slice | Checker / guarantee changes | Evidence / debt | Owner / next action | Observation changing priority |
|---|---|---|---|---|---|---|
| longest_line using shared ScanStats | Products/type imports and specialized result/projection route absent | Phase 40: one scan returns four U64 fields; running utility projects longest line | Independent complete construction, nominal identity, field mapping and owner lifetime | REC-01/02, MOD-08/09, APP-17, DX-25; Phase 39 controls | Language/checker owner researches budgets and plans four target plans | Actual required source refusal or complete safety work exceeds milestone ceiling |
| wc PATH from the same scan | File-backed Unit and explicit output composition absent | Phase 41: exact LINES WORDS BYTES plus LF from shared result | Write/error/output-limit precedence and all-path cleanup independently derived | APP-18/19/20, DX-26/27; final evidence EVD-18 in 42 | Output/file owner resolves current write laws after 40 | Existing write laws require wider authority or fail to compose |
| Named-tool bounded key=value checker | No tool/schema/error policy selected | One finite schema with exact byte/line outcomes and limits | Required parser-state, error and cleanup rules with malformed controls | Conditional living-roadmap landing; no active M008 ID | Future consumer/schema owner names real program before promotion | Direct JSON demand or a smaller format better serves the tool |
</deferred>
