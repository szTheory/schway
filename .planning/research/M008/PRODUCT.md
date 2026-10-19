# M008 product and feedback research

Researched 2026-10-19 at source HEAD `914fbe14527e57beaa536d1f651d9fa90f3b0dea`.
Lens: product, consumer value, feedback signal. Read-only specialist fan-out
requested by the user. This is a recommendation, not active requirements.

## Recommendation and alternatives

Start with a bounded `longest_line` utility and grow toward `wc`, using ordinary
Schway source for the algorithms and local modules for reuse. A scalar first
consumer provides feedback before any product-type expansion.

| Candidate | Value and dependency | Disposition |
|---|---|---|
| `longest_line` and `wc` | Recognizable byte/file tools; exercise loops, imports, cleanup and real library use. Full multi-field output needs an application composition the current file route does not admit. | Immediate recommendation; start with the scalar result. |
| Fixed-schema key=value checker | Builds bounded line parsing and useful typed errors, but no actual consuming tool or schema is named. | Near term, conditional on naming a real consumer. |
| Byte-copy / `cat` | Clear binary-output witness, but requires raw-byte output and partial-write/error semantics. | Challenger when actual byte-output demand appears. |
| JSON configuration validator | Useful for a real JSON consumer, but needs a bounded grammar/schema and parser-state contract. | Mid term; direct JSON demand may bypass key=value. |

## Proposed program contracts

- `longest_line PATH` prints maximum bytes between LF delimiters. Include a
  final unterminated suffix; count CR as a byte. Empty input and LF-only input
  print `0\n`; `cat\nx` and `cat` print `3\n`.
- `wc PATH` prints `LINES WORDS BYTES\n`, decimal fields separated by one space,
  without a filename. Lines count LF bytes; words are maximal runs outside
  ASCII whitespace bytes 9 through 13 and 32; bytes count all raw input bytes.
  Empty input prints `0 0 0\n`. This defines a byte utility, not locale-aware
  compatibility with another implementation.
- Reuse the sample FileBytes binding's 65,536-byte cap and existing fixed
  FileError outcomes, with empty stdout on acquisition failure and exactly-once
  owner discharge. The cap belongs to the binding, not the entire language.
- Keep Unicode counting, general strings, package management, raw byte output,
  streaming, and resource-carrying back edges outside this consumer.

## First signal and honest reuse

First exercise tiny longest-line inputs through the public interpreter and
native file routes. Pin independent expected byte answers, then add cap and
file-error cases. Existing unary ByteView-to-U64 APIs fit this first slice.

Sharing `is_lf` or `is_ascii_space` is predicate reuse. Computing multiple
statistics through separate scalar helpers entails separate scans; do not
describe it as a reusable one-pass scan. A multi-field scan result is a
stronger library dividend, with a larger compiler cost described by the
[language lens](LANGUAGE.md). A file-backed Unit entry is a separate output
composition question; existing scalar writes do not prove that combination.

Each feature phase should end with a runnable consumer. Do not follow an
enabling-only phase with another without reviewing scope. No numerical
speedup or feedback-latency claim is supported by this research.

## Evidence and uncertainty

Source-inspected anchors: `TestPhase36ScalarCallLoweringAndTypePairs`,
`TestPhase36CallImportAndRefusalBoundaries`,
`TestPhase36NativeFileByteViewLoopHelpers`,
`TestPhase36ByteViewArgumentOrderMutationControls`,
`TestPhase27WriteAdmission`, `TestPhase27OutputExactLimit`,
`TestPhase37CRC32Consumers`, `TestPhase37CRC32SingleCopyAndIdentity`,
`TestPhase37FileReaderFaults`, `TestPhase37FileReaderBoundControls`, and
`TestPhase37CRC32PhysicalCleanup`. Test definitions are evidence anchors,
not newly passing checks.

M007's archived hosted run 39305431405/1 is historical evidence for its own
programs/source. It supplies no M008 receipt. No project tests or performance
measurements were executed by this lens.

Retain z1g, trz and z1s dormant: no measured navigation gap, unexplained failure
or contested source-form consumer was identified. Relevant witnesses are
query/search, capture/replay and formatter/checked-source review. See the
[local Dashbit appraisal](../../sources/DASHBIT-AI-ERA.md).

The main unresolved product question is the cost of the coherent stats/output
slice relative to the first scalar utility. Name that cost at phase planning
before admitting a broader feature set. Farther horizons remain conditional
consumer landings, not assigned milestone scope.
