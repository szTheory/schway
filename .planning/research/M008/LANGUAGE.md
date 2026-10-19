# M008 language, modules and source-library research

Researched 2026-10-19 at source HEAD `914fbe14527e57beaa536d1f651d9fa90f3b0dea`.
Lens: compiler/PL and standard-library architecture. Source inspection only;
no project tests, edits, or performance measurements by the specialist.

## Minimum useful cut

`longest_line(ByteView) -> U64` and its file-backed `main(PathToken) -> U64`
fit the current CRC owner/view/helper route. It can ship a real scanner without
changing argument arity, aggregate types, or application output semantics.

Full `wc` and shared one-pass metrics expose two independent missing features:

1. A unary `scan(ByteView) -> ScanStats` needs scalar product construction,
   complete initialization, field projection, value returns and explicitly
   exported/imported type identity. Both programs can consume the same result.
2. `main(PathToken) -> Unit` needs bounded owner/scalar/output composition and
   no implicit return-value text. Existing writes provide formatting primitives
   but do not admit this file-backed entry shape.

Arity-N is unnecessary for both APIs. The old statement that wc/longest_line
"forces arity-N" in [M007 research](../M007/SUMMARY.md) is superseded by this
dated source inspection; retain that historical file unchanged.

## Proposed API, not supported syntax

```text
scan(ByteView) -> ScanStats
ScanStats = { lines: U64, words: U64, bytes: U64, longest_line_bytes: U64 }
longest_line(ByteView) -> U64  // projects the scan result after records land
```

This describes semantics, not a settled record keyword or source grammar.
Choose canonical syntax in the owning phase. Initially admit flat immutable
products of U64 fields only; no resource/borrow/view/pointer fields, nested
products, partial initialization/moves, mutable fields, generics, user layout
controls, or record-carrying loop state. Bool fields need their own actual
consumer before promotion. Ordinary calls remain unary and nonrecursive.

The scanner keeps scalar counters inside its loop and constructs the product
after the scan. It returns counts, not a ByteView or owner. Both final programs
must import that same scan implementation. Keep counting logic in Schway;
the trusted adapter only opens, bounds, allocates and releases file bytes.

## Source refusal boundaries

- `internal/compiler/check/check.go:checkFileBytesOwnerPostAssembly` pins a
  PathToken-to-U64 entry and a narrow acquire/view/one-ByteView-call/release/
  optional-U64-tail/return sequence.
- `internal/compiler/corevalidate/corevalidate.go:fileBytesOwnerLifecycleValid`,
  `internal/compiler/pathoracle/pathoracle.go:validateFileBytesOwnerFunction`,
  `internal/compiler/cgen/cgen_program.go:validateFileBytesOwnerFunction`, and
  `internal/compiler/interp/interp.go` independently constrain that route.
- `interp.RunFileApplication` currently serializes the successful result plus
  newline. Unit file output must use explicit writes as the full stdout
  contract, without appending a Unit value.
- `internal/compiler/syntax/parser.go` refuses multiple declaration parameters;
  `check.resolveCallBinding` and `check/scalar.go` require one call argument.
- `core.DataType` supplies sum/payload forms, not ordinary product values.
  Existing foreign `RecordLayout` is not source-level product support.
- `check.go` refuses type imports and `modload/merge.go` refuses imported data.
  Local modules merge source into one program; no separate compilation follows.

## Independent obligations

| Boundary | Required facts for the proposed extension |
|---|---|
| check | Product field names/types and complete initialization; explicit type visibility; bound file-entry composition. |
| corevalidate | Derive construct/project consistency and type identity from raw core, including forged/missing facts. |
| originvalidate | Preserve scalar-only product classification; reject any route hiding a view, owner or borrowed origin. |
| pathoracle | Derive owner lifetime through the final read; exactly-once release; no borrowed escape; permitted post-release writes. |
| interp / cgen | Same by-value results and field mapping; Unit explicit output; consistent defects and resource outcomes. |
| modules/session/evidence | Whole-program imported type identity and source digests; declare supported routes and causal/value evidence limits honestly. |

No peer should accept a producer's claim as its independent answer. An
execution observer may prove causal structure without knowing pure numeric
results; do not turn event agreement into a value theorem.

Current anchors include `TestPhase36RawCallShapeAndFreshness`,
`TestPhase36OriginCallFreshnessAndTransfer`,
`TestPhase36ScalarCallAuthorityBoundaries`,
`TestPhase36InterpreterCallAnswersAndDefects`,
`TestPhase36NativeDynamicInvocationPaths`,
`TestPhase37InterpreterFileApplication`, `TestPhase37CRC32Consumers`,
`TestPhase31FileBytesNeighborRefusals`, `TestPhase31FileBytesSeededFaults`,
`TestPhase31FileErrorStderrTable`, `TestPhase31ReleaseExactlyOnce`, and
`TestPhase31BoundedReadMutants`. These were found in source, not executed.

## Ordering and stop conditions

Ship scalar longest_line first. Then estimate flat product values/type exports
and refactor the running utility to consume scan's projected result. Add Unit
file output/full wc only as its own complete consumer slice. This keeps new
semantics tied to visible programs rather than an enabling-only phase.

If complete independent controls cannot fit the plan budget, review scope
before starting the wider slice. Do not silently substitute predicate reuse
for shared scan results or call a line-only program full wc. B1/D-13-02b stay
with the separate-compilation owner; no package registry, standard namespace,
backend, general record system or parser framework is justified here.
