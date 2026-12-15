# Requirements Archive: vM008 Composable Byte Scans and File Utilities

**Archived:** 2026-12-14
**Status:** SHIPPED

For current requirements, see `.planning/REQUIREMENTS.md`.

---

# Requirements: Schway M008

**Milestone:** M008 — Composable Byte Scans and File Utilities

**Status:** Closed 2026-12-14 with 14/14 validated. The user approved the scope with “yes” on 2026-10-19.

**Date:** 2026-10-19

**Basis:** [Research synthesis](../research/M008/SUMMARY.md), [language boundary](../research/M008/LANGUAGE.md), [quality and retention constraints](../research/M008/QUALITY.md).

## Outcome and exact byte contract

A developer can run `longest_line PATH` and `wc PATH` through the public interpreter and native routes, using one ordinary-source local `scan(ByteView) -> ScanStats` module. The host adapter acquires and releases bounded file bytes; counting algorithms remain Schway source. Calls stay unary. Source product syntax is chosen in Phase 40.

`longest_line` prints the maximum number of bytes between LF delimiters, including a final unterminated suffix, as bare decimal followed by LF. LF is excluded from the line length; CR counts as a byte. Empty and LF-only input produce `0\n`.

`wc` prints `LINES WORDS BYTES\n`, with one space between decimal fields and no filename. Lines count LF bytes. Words are maximal nonempty runs outside ASCII whitespace bytes 9–13 and 32. Bytes count every raw byte, including NUL, CR, LF and non-ASCII bytes. Empty input produces `0 0 0\n`. This is a byte-defined utility, with no locale or Unicode interpretation claim.

Both utilities accept at most 65,536 bytes through their file binding. This cap is binding-specific, not a new global language limit. Existing `FileError` acquisition outcomes remain exact and path-free, acquisition failure produces no stdout, and every successfully acquired owner is released exactly once. Explicit-write failures have their own Phase 41 source-contract gate; this accepted scope does not invent atomic output or a new stream-error mapping.

## M008 Requirements

Phases 39 and 40 are complete. Phase 41 is complete; its verification report owns the verdict. EVD-18 is complete; the Phase 42 receipt records it. IDs continue after M007 APP-14, MOD-07, DX-24 and EVD-17; REC is new.

### Scalar runnable utility

- [x] **APP-15 — Scalar longest line:** A developer can run ordinary-source `longest_line(ByteView) -> U64` from a bounded file-backed U64 entry using current unary calls on both public engines, with the byte result specified above. Independent literal answers and reached wrong-delimiter/final-suffix controls distinguish correct output from engine agreement.
- [x] **APP-16 — Scalar file boundary:** The scalar utility accepts the 65,536-byte boundary and refuses 65,537 bytes, missing and unreadable files with the existing exact `FileError` outcomes, empty stdout on acquisition failure, and exactly-once owner discharge. Empty, LF-only, CRLF, NUL and unterminated input cases are pinned independently.

### Flat products and one shared scan

- [x] **REC-01 — Complete scalar products:** A developer can declare a flat immutable product of named U64 fields, construct all fields exactly once, return the value through an ordinary unary call and project a named field. Interpreter and emitted C17 agree by value on independently specified results; canonical syntax and formatting are Phase 40 decisions.
- [x] **REC-02 — Closed product boundary:** Source admission and independent raw-core/origin validation refuse missing, duplicate, unknown or wrongly typed fields and forged construct/projection/type facts. Nested, mutable, partially initialized, resource/owner/view/borrow/pointer-containing products, non-U64 fields, and product loop carries remain refused; no new authority or lifetime escape is admitted.
- [x] **MOD-08 — Explicit product type identity:** A local module can explicitly export `ScanStats` and `scan`, and a consumer can explicitly import the type and function with consistent field/type identity. Hidden, mismatched, collided and forged imported identities are refused independently; imported source/type changes participate in existing whole-program identity and evidence. Separate compilation is not claimed.
- [x] **APP-17 — Product result inside the file-owner route:** A bounded file-backed U64 entry can acquire its owner/view, call `scan(ByteView) -> ScanStats`, project `longest_line_bytes`, release the owner and return U64. Checker, core validator, origin validator, path oracle, interpreter and native emitter agree on this narrow widening, preserving view lifetime through its last read and forbidding borrowed escape. The running `longest_line` exercises this route.
- [x] **MOD-09 — Shared source scan:** An ordinary-source local `scan` computes `lines`, `words`, `bytes` and `longest_line_bytes` in one pass using scalar loop state, then constructs `ScanStats` after the loop. The running `longest_line` imports that implementation and projects its result. Literal per-field answers and reached swapped-field/wrong-count controls establish the library contract; Phase 41's `wc` consumes the same module rather than copying or rescanning it.
- [x] **DX-25 — Discoverable product boundary:** Product/type-import forms and their refusals have locatable diagnostics and truthful `schway surface --json` entries. Unsupported neighboring product forms receive actionable absent-form diagnostics. Deterministic manifest/diagnostic controls reject stale or overstated admission claims.

### Unit output and complete wc

- [x] **APP-18** — **Explicit-output file entry:** A developer can run a bounded file-backed `main(PathToken) -> Unit` that obtains the shared scan result, discharges the file owner and emits output through explicit writes. Both public engines produce only those writes, with no implicit Unit text or return-value newline, under the existing application-output bound. This is a distinct admission capability from Phase 40's U64 entry.
- [x] **APP-19** — **Full byte-defined wc:** `wc PATH` imports the same `scan` implementation used by `longest_line` and prints the exact three-field contract above on both engines. Independently expected LF, word and raw-byte counts cover all six ASCII whitespace bytes, adjacent delimiters, final words, CRLF, NUL, non-ASCII, empty and maximum-size input; reached wrong-whitespace/last-word/field-order controls must fail.
- [x] **APP-20** — **File/output failure composition:** Before admitting the widened Unit route, its owner resolves the current source contracts into an exact success/file-error/write-error/output-limit table covering stdout, stderr, exit class and cleanup. Acquisition failures preserve the existing `FileError` outcomes and empty stdout; writes cause no duplicate execution, and acquired owners are discharged exactly once on all admitted success and failure paths. Stream-failure cases pin the resolved partial-output policy and interpreter/native outcome mapping without assuming transactional stdout.
- [x] **DX-26** — **Discoverable Unit-output boundary:** Unit file-entry admission and refused adjacent entry/owner/output shapes are accurately described by locatable diagnostics and the installed surface manifest, with independent drift controls. Existing U64 file programs keep their declared route and stdout behavior.
- [x] **DX-27** — **Executable utility guide:** A clean-checkout guide runs both utilities with pinned output and error examples on both public engines, explains the exact byte semantics, 65,536-byte binding cap, shared scan API, explicit-output boundary and supported/refused product forms, and is executed by a deterministic test. Generated artifacts stay in ignored output paths.

### Final evidence

- [x] **EVD-18 — Final-source utility evidence:** After implementation, acceptance metadata, producer inventories and milestone audit stabilize, one accepted final-source evidence set covers the M008 utilities and inherited pinned programs on hosted macOS and Ubuntu through existing full/race and aggregate jobs. Reuse freeze/receipt/digest tooling with an M008 inventory and independent exact-subject enumeration plus missing/extra/duplicate controls before expensive runs. Bind actual same-attempt receipt bytes to source and fixtures; historical M007 success cannot substitute, and deterministic correction requires a new freeze. Concrete remote actions remain separately authorized.

## Traceability

| Requirement | Phase | Status |
|-------------|----------------|--------|
| APP-15 | Phase 39 | Complete |
| APP-16 | Phase 39 | Complete |
| REC-01 | Phase 40 | Complete |
| REC-02 | Phase 40 | Complete |
| MOD-08 | Phase 40 | Complete |
| APP-17 | Phase 40 | Complete |
| MOD-09 | Phase 40 | Complete |
| DX-25 | Phase 40 | Complete |
| APP-18 | Phase 41 | Complete |
| APP-19 | Phase 41 | Complete |
| APP-20 | Phase 41 | Complete |
| DX-26 | Phase 41 | Complete |
| DX-27 | Phase 41 | Complete |
| EVD-18 | Phase 42 | Complete |

**Coverage:** 14 active requirements; 14 assigned exactly once; 0 orphaned; 0 duplicate owners. Phase totals: 2 / 6 / 5 / 1. [Roadmap](vM008-ROADMAP.md) owns goals, dependencies, observable criteria and scope gates.

## Scope and launch gates

The target plan envelope is 2 / 4 / 4 / 2 across Phases 39–42. Twelve plans is a review ceiling, not an estimate validated by implementation, a commitment to fixed plan sizes, or a safety waiver. Before each semantic widening, phase planning must account for every independent admission/lifetime/execution obligation within the remaining envelope. Exceeding twelve triggers explicit scope review before that widening; independent controls stay intact.

**Allocation review — 2026-10-20, Phase41 discussion:** Actual Phase39=2 and Phase40=5, with the fifth plan justified by actual G-40-1 diagnostic feedback. Retain the full approved outcome and provisional Phase41=4 / Phase42=2, projecting13 after explicit review. The remaining runnable/admission/failure/cleanup/discovery/guide obligations and conditions for combining or adding plans are recorded in `phases/41-explicit-file-output-and-wc/41-CONTEXT.md` D-12. No requirement or independent control is dropped; further growth requires another named-obligation review.

The honest smaller cut is scalar `longest_line` on the current file/U64 route plus its applicable guide and final evidence, under revised approved requirements. If Phase 40 is already accepted and complete, a revised cut may retain its shared scan and running `longest_line`, explicitly deferring Unit output and `wc`. Neither cut may claim the full M008 two-consumer outcome. Revise this accepted scope and obtain scope approval; do not silently omit requirements, controls or the second consumer.

## Deferred boundaries

Arity-N, general/nested/resource-carrying records, Bool fields without a consumer, product loop carries, strings, writable byte buffers, raw byte output, Unicode/locale semantics, streaming, broader file authority, package registry/standard namespace, separate compilation and HTTP are deferred. Keep B1/DX-06/D-13-02b with the separate-compilation owner. Bounded key=value and JSON parsing require a named tool/schema and separately owned limits and error semantics. No general parser, evidence or planning framework is added.

Historical M007 prose predicting arity-N is superseded only for these consumers by the dated [language inspection](../research/M008/LANGUAGE.md); retain archived text and source-bound summaries unchanged. M007 metadata omissions remain disclosed through their existing owner/coverage/consumer joins.

**Kickoff evidence status (historical):** Research and proposal validation were not M008 runtime execution; no runtime receipt was claimed at kickoff.

**Current evidence — 2026-10-20:** Phase39 and Phase40 are complete with their eight requirements checked above. Phase40 has current canonical verification and actual assisted diagnostic approval; its source-hashed local receipts retain their exact scopes. Phase41 implementation passed 12 targeted groups / 23 package receipts / 632 test-subtest executions after audit repairs. **Update 2026-12-14:** Phase41 verification passed with one accepted diagnostic limit. Phase42 has since completed: hosted run 49445076540 passed at the frozen source and EVD-18 is checked above (see the Phase 42 receipt). No independent readability study or cold/warm latency distribution is claimed.

## Future requirements ownership

Named-schema key=value and JSON consumers remain conditional roadmap candidates,
not assigned requirement IDs. The current scope preserves unary calls and the
existing runtime/backend. Exact product syntax and the stream-failure table
remain decisions in their owning phases, within this approved scope.
