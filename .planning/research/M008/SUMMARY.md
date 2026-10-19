# M008 Research Summary — Composable Byte Scans and File Utilities

**Project:** Schway  
**Status:** Proposed M008 direction; awaiting user approval. Research supports a roadmap recommendation, not an accepted milestone contract.  
**Researched:** 2026-10-19  
**Confidence:** MEDIUM

## Executive Summary

Schway’s next useful language step is a bounded byte utility that grows from a scalar `longest_line` program into a shared one-pass scan used by both `longest_line` and `wc`. Keep algorithms in ordinary Schway modules and keep the trusted C adapter responsible only for bounded file acquisition and release. This gives an immediate runnable result, then compounds it through one reusable library implementation and a second real consumer.

The complete proposal adds two distinct semantic capabilities after the scalar starting point: flat immutable U64 product values with explicit imported type identity, and a bounded file-backed `PathToken -> Unit` entry whose stdout comes only from explicit writes. Each needs independent admission, validation, interpreter and native behavior, and a runnable program. Preserve the existing 65,536-byte file bound, fixed `FileError` outcomes, and exactly-once owner cleanup. Do not claim a shared scan until both programs consume the same `scan` result, and do not widen to general records, multi-argument calls, strings, streaming, or resource-carrying loop state.

Recommend Phases 39–42 with 12 plans (2/4/4/2), subject to requirements and planning review. The quality lens’s tighter three-phase/12-plan budget fits a scalar-only cut; the wider proposal earns its extra capability work through the independent product and Unit-output obligations, each ending in a runnable consumer. Phase 42 is only final evidence closure after source stabilization; it does not justify feature scope. If the controls do not fit the proposed budget, stop and review scope before the wider slice rather than dropping independent controls or growing the plan count automatically. No M008 test, hosted receipt, performance result, or measured feedback-latency improvement exists yet.

## Key Findings

### Stack and product direction

Keep the documented Go 1.24 standard-library host and readable C17 emitted to installed Clang. Implement scanner logic in Schway source and reuse it through the existing local-module, whole-program composition model. No new dependency, backend, standard namespace, package registry, or separate-compilation claim is warranted by these consumers.

M008’s required runnable utilities are:

- `longest_line PATH`: maximum bytes between LF delimiters, including a final unterminated suffix; CR counts as a byte. Empty and LF-only files produce `0\n`.
- `wc PATH`: three decimal fields (`LINES WORDS BYTES`) separated by spaces, with one final newline and no filename. Lines count LF bytes, words are runs outside ASCII whitespace bytes 9–13 and 32, and bytes count every raw input byte. Empty input produces `0 0 0\n`.
- Both use the same bounded scan implementation. Reusing predicates while rescanning is not the same library dividend.

Keep the 65,536-byte cap binding-specific, reuse the current `FileError` outcomes, leave stdout empty on acquisition failure, and discharge the owner exactly once. Unicode semantics, general strings, raw byte output, streaming, and broader file capabilities are deferred.

### Language and architecture boundary

The narrow proposed library API is `scan(ByteView) -> ScanStats`, where `ScanStats` is initially a flat immutable product of U64 fields (`lines`, `words`, `bytes`, `longest_line_bytes`). `longest_line(ByteView) -> U64` can project its result. Construct the result after scanning; keep scalar state inside the loop and return no view or owner. Both programs must import the same scan implementation.

Product construction/projection and explicit imported type identity are one obligation. `PathToken -> Unit` with explicit output and no implicit Unit serialization is another. The checker, core validator, origin validator, path oracle, interpreter, native emitter, module loader, and evidence identity must agree on the admitted facts and refuse forged or authority-bearing variants. Preserve ordinary unary calls: arity-N is not required. The 2026-10-19 source inspection supersedes the contrary historical sentence in [M007 research](../M007/SUMMARY.md); keep that archive unchanged.

The syntax for products remains for phase ownership to choose. Admit only complete flat immutable U64 products. Defer nested or mutable products, partial initialization/moves, generic records, custom layout, Bool fields without a consumer, products containing owners/views/pointers, and product-carrying back edges.

### Main pitfalls and controls

1. **Overgeneralizing products or entries:** state the narrow type and entry contracts; independently check type identity, initialization, lifetime, and output composition at every consumer.
2. **Calling predicate reuse a shared scan:** require `longest_line` and `wc` to consume the same returned `ScanStats`; use independent literal byte answers and delimiter/unterminated-suffix/whitespace controls.
3. **Losing file safety while adding output:** keep the binding cap and error table; test empty stdout on failure and exactly-once release on success and error paths.
4. **Trusting one producer’s evidence inventory:** compare exact producer inventory with independently enumerated subjects and missing/extra/duplicate controls before expensive lanes. Reuse existing freeze, receipt, and digest tooling; do not create a duplicate evidence framework.
5. **Treating historical evidence as M008 evidence:** test definitions are anchors, not passing checks, and M007’s hosted receipt proves only its own source and programs. Bind any M008 receipt only after code, manifests, and acceptance metadata stabilize; remote execution still needs its concrete authorization.

## Implications for Roadmap

### Proposed phases and planning envelope

| Phase | Budget | Runnable result and scope | Main proof obligations |
|---|---:|---|---|
| **39 — Scalar `longest_line`** | 2 plans | Add `longest_line(ByteView) -> U64` on the current unary call route and a bounded file-backed U64 entry. Verify byte semantics through public interpreter and native routes. | Independent expected values, empty/LF-only/final-suffix/CR cases, cap and file-error behavior, cleanup. No new product semantics. |
| **40 — Shared `ScanStats`** | 4 plans | Add flat U64 product construction/projection and explicit type export/import. Implement one-pass `scan`; refactor the already-running `longest_line` to project its field from that result. | Complete initialization and forged-field/type controls across independent peers; by-value parity; preserve owner/view refusals. Choose canonical product syntax here. |
| **41 — Unit output and `wc`** | 4 plans | Admit the bounded file-backed `PathToken -> Unit` composition with explicit writes. Add full byte-defined `wc`; make both utilities use the imported scan module. | Exact output and independent word/line/byte answers; no implicit Unit text; file failures, size bound, and exactly-once cleanup. |
| **42 — M008 evidence and closeout** | 2 plans | After source and acceptance metadata stabilize, run the accepted M008 evidence lanes and bind any final receipt to the exact source and fixtures. | Existing full/race and aggregate controls plus appropriate macOS/Linux receipts; honest scope, source identity, and residual reporting. No hosted dispatch is authorized by this research. |

**Budget gate:** 12 plans is a proposal, not a measured estimate. Treat 12 as a review ceiling, not a reason to omit independent controls. A larger count or a second enabling-only phase requires explicit scope review and a named user or safety obligation. Each feature phase ends with a runnable consumer. Phase 42 is conditional on accepted M008 receipt requirements; ordinary milestone audit and closeout still apply.

### Four-horizon direction

- **Immediate — M008 byte utilities:** Start with `longest_line` so the current unary file route produces a visible result before expanding language semantics. Blocker: M008 remains unapproved and phase requirements are not assigned. Smallest slice: Phase 39 with literal interpreter/native answers and bounded file controls. Owner: next-milestone requirements and language/checker planning. Change priority if existing byte operations cannot express the contract or another named byte consumer has greater value.
- **Near term — reusable library scan:** Land the product/type capability only with a running `longest_line` refactor, then use it from `wc`. This local module is a standard-library building block, without creating a standard namespace or package system. The dividend is one canonical scan implementation whose fixes and conformance cases benefit two programs. Blocker: source product values and imported type identity are refused today. Checker guarantees: complete scalar fields, consistent type identity/projection, no authority-bearing fields. Evidence: independently expected stats and forged-type/field controls. Owner: M008 language/checker and library phase owners. Reprioritize if product cost cannot fit the accepted budget; do not substitute two scans and call that reuse.
- **Mid term — bounded configuration consumer:** Keep the fixed-schema key=value checker as the next candidate only after a real tool and schema are named. Blocker: there is no named consumer or schema. Smallest slice: one bounded parser with exact success/refusal outcomes and only the byte/index/control-flow guarantees it needs. Evidence: malformed, truncated, over-limit, and wrong-result cases with independent answers. Owner: the selected tool and language/checker maintainers. Promote when that consumer exists; a direct JSON consumer may make key=value the wrong intermediate step.
- **Long term — conditional JSON and broader language growth:** Consider a bounded JSON configuration validator when a Schway program needs a named schema, byte/depth limits, and typed failures. Keep general records, raw output, streaming, resource-carrying loop state, and separate compilation behind concrete consumers and independent safety plans. Continue measuring the whole generate → verify → run → observe → repair loop with cold/warm distributions; there are no current M008 latency numbers. Reprioritize only on measured consumer friction or a concrete safety obligation, not ecosystem forecasts.

### Ordering and quality rationale

The order gives feedback at the smallest semantic boundary, then earns library reuse, then admits a separate output composition required by the second user-visible program. The product and Unit-output changes have distinct independent validators and should not be collapsed to satisfy a nominal phase cap. Keep M008’s semantic work bounded to those obligations; leave parser experiments, unrelated metadata repair, and new test frameworks outside it.

Use three cost lanes: focused admission/refusal/lifecycle controls per changed boundary; semantic integration with literal answers on public interpreter/native routes; then existing full/race CI and final hosted evidence only after stabilizing the source. No new M008 evidence was executed by researchers. Anchors such as `TestPhase36ScalarCallLoweringAndTypePairs`, `TestPhase36CallImportAndRefusalBoundaries`, `TestPhase37InterpreterFileApplication`, `TestPhase37CRC32Consumers`, `TestPhase37FileReaderFaults`, and `TestPhase37CRC32PhysicalCleanup` were found in source; they are not fresh receipts.

### Transition and retained seeds

Current [PRODUCT-ROADMAP](../../PRODUCT-ROADMAP.md) and [LANGUAGE-MATURITY](../../LANGUAGE-MATURITY.md) name the byte utility as the next runnable gain after M007. Keep M007’s raw phase directories and failed receipt histories at their exact original paths; continue numbering at 39. The standard new-milestone `phases.clear` behavior would move retained evidence, so skip that cleanup narrowly. The SDK’s read-only milestone/progress projections do not recognize this archived M007 shape consistently: use explicit milestone/phase routing, then `state.milestone-switch` after the approved roadmap is written and reconcile the phase set. Do not replay Phase 33, restore retired root `REQUIREMENTS.md`, or patch the SDK for this transition. See [archival presence](../../milestones/vM007-CLOSEOUT/ARCHIVAL-PRESENCE.json).

Retain all three conditional seeds dormant: `z1g` at bounded query/search because no measured navigation gap exists; `trz` at capture/replay because the named M007 failures have source/inventory explanations and the prior capture-read concern was superseded by bounded reading; `z1s` at formatter/checked-source because no concrete source-form dispute exists. The byte utility is already the selected roadmap consumer, not a seed experiment. Revisit each seed only if its trigger names a consumer and a current witness; do not schedule experiments from the Dashbit essay alone.

## Confidence and Gaps

| Area | Confidence | Basis and limit |
|---|---|---|
| Stack and product direction | HIGH | The host/compiler route and proposed byte-program contracts are grounded in repository docs and current examples. No new dependency choice is needed. |
| Language design | MEDIUM | Current source clearly refuses the required product/type and Unit-entry shapes; the exact source grammar and implementation cost remain untested. |
| Architecture | MEDIUM | The six semantic consumers, local-module route, and FileBytes boundary are identified in source. M008 interoperability has not been implemented or exercised. |
| Quality and evidence | MEDIUM | M007 provides concrete inventory/receipt lessons and retained history. M008 has no test, cross-host, or performance receipt yet; the 12-plan budget is a planning proposal. |

**Overall: MEDIUM.** The immediate program and the dependency order are clear. The biggest planning gap is the cost of independent product/type evidence plus PathToken-to-Unit output across all consumers. Phase planning must estimate and assign those controls before implementation. Also keep the distinction between M007 historical receipts, source-inspected anchors, and newly executed M008 checks explicit.

## Sources

### M008 research

- [PRODUCT.md](PRODUCT.md) — byte utility contracts, consumer value, output/error bounds, and uncertainty.
- [LANGUAGE.md](LANGUAGE.md) — unary scalar starting point, product/type boundary, Unit output composition, and independent semantic consumers.
- [QUALITY.md](QUALITY.md) — plan/budget dissent, test inventory drift, evidence cost lanes, seed dispositions, and SDK/archive exception.

### Repository and historical witnesses

- [Living product roadmap](../../PRODUCT-ROADMAP.md) and [language maturity](../../LANGUAGE-MATURITY.md) — current next-capability direction and refusal/evidence history.
- [Dashbit source appraisal](../../sources/DASHBIT-AI-ERA.md) and [z1g](../../seeds/SEED-261008-z1g-bounded-symbol-and-caller-query.md), [trz](../../seeds/SEED-261008-trz-consumer-triggered-failure-observability.md), [z1s](../../seeds/SEED-261008-z1s-compare-contract-and-source-forms.md) — conditional triggers and current dormant dispositions.
- `examples/checksum/` and `examples/crc32/` — current local modules, FileBytes adapters, byte consumers, and failure contracts.
- `internal/compiler/check/check.go`, `internal/compiler/corevalidate/corevalidate.go`, `internal/compiler/originvalidate/`, `internal/compiler/pathoracle/`, `internal/compiler/interp/interp.go`, `internal/compiler/cgen/cgen_program.go`, and `internal/compiler/modload/merge.go` — source refusal and independent consumer boundaries; inspected, not executed for this research.
- [M007 research](../M007/SUMMARY.md), [M007 archive](../../milestones/vM007-CLOSEOUT/ARCHIVAL-PRESENCE.json), and `.planning/phases/38-milestone-receipts/` — historical claim to supersede, retained paths, and receipt lessons. M007 evidence is not M008 evidence.

---
*Research synthesis completed: 2026-10-19.*
*Roadmap recommendation: yes; canonical M008 requirements and phase ownership await user approval.*
