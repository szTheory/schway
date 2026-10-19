# Phase 39: Scalar longest_line — Context

**Gathered:** 2026-10-19
**Status:** Ready for planning
**Source:** The user approved the concrete M008 proposal with “yes”. This
context carries those accepted decisions; no new interview or approval is
invented. See [approved milestone context](../../research/M008/APPROVED-CONTEXT.md).

<domain>
## Phase Boundary

Deliver longest_line PATH on both public file engines, using the existing
unary ByteView-to-U64 library and PathToken-to-U64 owner route. APP-15 and
APP-16 are the only owning requirements. No product/Unit entry work belongs
here. The [roadmap](../../ROADMAP.md) and [requirements](../../REQUIREMENTS.md)
are canonical.
</domain>

<decisions>
## Implementation Decisions

### Exact raw-byte result
- **D-01:** Longest line excludes LF delimiters, includes a final unterminated
  suffix, counts CR/NUL/non-ASCII as bytes, and prints one decimal U64 plus LF.
  Empty and LF-only input print zero. No Unicode/locale compatibility claim.
- **D-02:** Use an ordinary-source exported unary longest_line(ByteView) -> U64
  and the existing bounded file/U64 entry. Keep the counting algorithm in
  Schway; no new compiler semantic, host counting primitive or dependency.

### File safety and independent answers
- **D-03:** Keep the binding-specific 65,536-byte cap and cap-plus-one refusal,
  exact existing FileError outcomes and path-free stderr, empty acquisition-
  failure stdout, and exactly-once acquired-owner discharge. Reuse existing
  file adapter/observer boundaries instead of a new I/O authority.
- **D-04:** Public interpreter/native results need independently authored
  literal byte answers and reached wrong-delimiter/final-suffix controls.
  Engine agreement or source reuse alone cannot establish numeric answers.

### Delivery boundary
- **D-05:** Target two plans, leading with a running end-to-end tracer before
  boundary expansion. Each plan names a consumer behavior or safety obligation.
  Required semantic widening or extra plans trigger scoped review. Product
  values, type imports, ScanStats, Unit output and full wc remain Phase 40/41.

### Agent Discretion
Source module/file naming, scalar loop implementation, small fixture layout,
and test factoring can follow existing patterns. Planning uses source/static
checks only, with no project suites or remote dispatch. Future execution must
follow current verification and remote-authorization boundaries; no runtime
or timing receipt is implied by a planned command.
</decisions>

<specifics>
## Specific Ideas

Use examples/crc32 and current Phase 31/36/37 file helpers as analogs. The
first useful command should fit existing source forms; surface an actual
blocker instead of generalizing the compiler preemptively. Keep an authoring
friction note during implementation, without a new benchmark framework or
unmeasured speed claim.
</specifics>

<deferred>
## Deferred Ideas

Flat scalar products/imported type identity/shared ScanStats belong to Phase 40;
Unit file output and wc belong to Phase 41; final hosted receipts to Phase 42.
Retain B1/D-13-02b with separate compilation. z1g/trz/z1s remain dormant at
query/search, bounded capture/replay and formatter/checked-source: no measured
navigation gap, unexplained named failure or contested-form consumer surfaced.
Living roadmap/maturity, seed triggers and the local Dashbit appraisal were
reviewed at this planning transition; no experiment or new requirement arose.
</deferred>
