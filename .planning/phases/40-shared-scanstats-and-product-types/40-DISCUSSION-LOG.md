# Phase 40: Shared ScanStats and product types — Discussion Log

> Audit trail only. Do not use as input to planning, research or execution
> agents. Decisions are captured in 40-CONTEXT.md.

**Date:** 2026-10-19
**Areas:** Product syntax/module interface; construction/formatting;
repair feedback/independent guarantees.
**Method:** The user selected all areas and requested repeated relevant
specialist fan-out, primary sources, breadth/depth, adversarial review and
automatic coherent recommendations. Three typed `gsd-advisor-researcher`
agents returned, followed by a fourth independent adversarial synthesis.
Model/effort came from the resolver: gpt-6-luna/xhigh. All were read-only.
No runtime checks, human study or latency measurement occurred.

## Product syntax and module interface

| Option | Pros | Cons / risk | Complexity | Disposition |
|---|---|---|---|---|
| Dedicated nominal record | Clear product form, explicit labels and field projection; existing type items fit | New frontend/core/engine facts; nominal identity must survive module merge | Frontend, module/type resolution, six semantic/execution peers | Selected |
| Extend sum data | Superficial nominal machinery reuse | Blurs product with variant tags/matches and imported-sum rules | Sum grammar/checking/lowering plus same product consumers | Rejected for this consumer |
| Structural alias | Compact shape declaration | Transparent aliases do not supply required defining-module nominal identity | New alias/type-literal resolution and same value machinery | Deferred |

**Delegated selection:** `record`, explicit complete constructor, dot projection;
export/import `type ScanStats` and `fn scan`; public fields fully constructible;
no layout/ABI claim. Equal shapes from different modules remain different types.

Primary comparisons: [Rust struct types](https://doc.rust-lang.org/reference/types/struct.html),
[Rust construction](https://doc.rust-lang.org/reference/expressions/struct-expr.html),
[Go definitions/aliases](https://go.dev/ref/spec#Type_declarations).
These support distinctions and tradeoffs, not measured Schway usability.

## Construction and formatting

| Option | Pros | Cons / risk | Complexity | Disposition |
|---|---|---|---|---|
| Explicit labels in declaration order; immutable locals only | Narrow obvious lowering | Extra order refusal and counter snapshots do not improve immutable U64 safety | Still needs missing/duplicate/unknown/type checks plus extra restrictions | Initial advisor recommendation rejected in synthesis |
| Explicit labels in any order; already-bound let/var U64 values | Names define mapping; no hidden evaluation; avoids redundant local copies | Same-type wrong values remain possible; need independent field answers | Named mapping in all peers; preserved order/comments | Selected |
| Shorthand, positional or general-expression constructors | Shorter expressions | Multiple spellings, swapped-position risk, expression/evaluation-order obligations | Broader parser/lowering/validation and formatting | Deferred without consumer |

**Delegated selection:** Every field exactly once, explicit labels, bound U64
operands, let-bound construction/projection and bound-local returns. Canonical
entries are whitespace-separated without commas and one per line. Preserve
order/comments, never sort. Product snapshots var counter values and remains
immutable/copyable by structural abilities. No new general parameter/copy syntax.

**Adversarial correction:** Neither declaration-order refusal nor immutable
counter copies close a demonstrated hole. Named mapping is required regardless.
The proposed reuse of the 4,096 sum-alternative cap was also rejected as an
unjustified aggregate budget. The researcher must derive finite merged/core
field/work limits from actual consumers and name exact-boundary controls.

Primary comparisons: [Go composite literals](https://go.dev/ref/spec#Composite_literals),
[Rust named fields and shorthand](https://doc.rust-lang.org/reference/expressions/struct-expr.html).
Schway adopts complete explicit labels and preserves order; omission, shorthand,
spread and expression construction are not imported from these languages.

## Repair feedback and independent guarantees

| Option | Pros | Cons / risk | Complexity | Disposition |
|---|---|---|---|---|
| Bounded independent causes; suppress dependent cascades | Multiple useful repairs per pass without invented facts | Needs exact cause/span/order/truncation controls | Existing parser/check/module/diagnostic/manifest seams | Selected |
| First error per unit | Simple fail-closed | Hides independent sibling errors, repeated repair cycles | Smaller local policy but conflicts with recovery intent | Use only inside unresolved dependent subtree |
| Best-effort semantic recovery | More broken-program analysis | Can invent facts and allow recovered syntax into execution | Recovery semantics across downstream consumers | Deferred without IDE consumer |

**Delegated selection:** Keep exact spans, unit attribution, canonical ordering,
parser-error gate, truncation and privacy. Missing-field order follows the type
declaration; precise anchor is researched against Phase 34. Semantic choices are
prose hints, not machine-applicable edits. Pin accepted and refused manifest
claims independently. No general recovery AST or repair framework is introduced.

**Independent obligations:** Checker/core/origin construction and identity;
module visibility and digest participation; owner lifecycle in checker/core/
origin/path/interpreter/C; exact numeric field answers and reached swapped-field/
wrong-count controls; early/double-release, forged type/projection/construct and
authority-bearing neighbor refusals. Product-return admission alone cannot
satisfy APP-17. Preserve file cap/errors and physical cleanup regressions.

Primary sources: [rustc JSON diagnostics](https://doc.rust-lang.org/rustc/json.html),
[Clang diagnostic guidance](https://clang.llvm.org/diagnostics.html),
[Clang recovery internals](https://clang.llvm.org/docs/InternalsManual.html#handling-errors).
Rendering, structural event agreement and numeric correctness remain distinct.

## Agent discretion and stopping rule

The user delegated selection; no new interactive questions were presented after
that instruction. Source representation, naming, precise budgets, diagnostics
anchors and four-plan decomposition remain researcher/planner responsibilities
within context decisions. Three specialist returns and one adversarial pass
resolved all source-facing decisions. Further fan-out without a new concrete
conflict would repeat the same tradeoffs, so discussion stops here.

Persistent auto_advance remains enabled. Context capture proceeds into normal
planning, with no additional dependency or remote authority. Preserve dirty
user config/cache and all historical M007 evidence paths/bytes.

## Deferred ideas and seed review

General product expressions/parameters, shorthand/default/spread/positional
construction, richer fields, mutation, loop carries and layout/FFI controls
remain deferred. Unit file output/wc/guide are Phase 41; final hosted evidence
is Phase 42. Named key=value/JSON has no selected consumer. B1/DX-06/D-13-02b
remain separate compilation. Query, observability and source-form seeds stay
dormant: current source search, bounded capture/observers and formatter review
showed no named trigger. See the canonical context for source witnesses and
the three ranked capability rows.
