# Phase 41 deferred items

## gofmt drift (found in plan 41-05, unchanged since 95c300b5)

`gofmt -l internal cmd` (go1.24.0) prints:

- internal/compiler/corevalidate/corevalidate_peer_liveness_test.go
- internal/compiler/corevalidate/corevalidate_quadratic_test.go
- internal/compiler/evidence/canonical_test.go
- internal/compiler/measure/statistics_test.go
- internal/compiler/pathoracle/pathoracle_compose.go
- internal/compiler/reduce/reduce_multifunction_test.go
- internal/compiler/session/session_phase13_injectors_test.go
- internal/compiler/session/session_phase6_explain_test.go
  status: acknowledged

## Accepted Unit-route diagnostic limits (DX-26 override, 2026-12-14)

Every program below is refused. Only the message is wrong or weak.

- An entry `if` or `while` anywhere before the last field projection is
  misreported on a later or neighbouring valid line. Between acquire and the last
  projection it is `syntax.expected_linear_result` on a projection line (same
  output at 95c300b5). Before acquire it is `syntax.expected_scalar_operand` and
  `syntax.expected_rbrace` on the acquire line (not compared with 95c300b5).
- A write before acquire, or between acquire and view: the advice omits that
  acquire and view must also precede the first write.
- A Unit `main` with no projection and no write gets the U64 route message.
- A `main` returning `FileBytes` or `ByteView` gets the U64 record route message.
- A stray `let` before acquire is reported at the `path` parameter with advice
  about record construction.
  status: acknowledged

## Accepted limits, 2026-12-14 (pre-freeze review)

Accepted by szTheory before the M008 freeze. No code change is planned in M008.

- Three refused programs report an unhelpful message: `write_u64(stats.lines)`
  says "expected `)`"; a write in a `U64` entry, and in an entry returning
  `ScanStats`, say "expected `}`".
- Native `longest_line` uses the implicit `U64` output and does not check that
  write. It can exit 0 after stdout refused the bytes, where the interpreter
  exits 3 and native `wc` reports the failure. Follow-up belongs to the next
  milestone.
- With `--evidence=events`, a missing input exits 125, the capture wrapper
  status, and not 65.
  status: acknowledged
