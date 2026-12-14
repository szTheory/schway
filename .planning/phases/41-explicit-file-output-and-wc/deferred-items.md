# Phase 41 deferred items

## gofmt drift (found in plan 41-05, unchanged since 31b9c58a)

`gofmt -l internal cmd` (go1.24.0) prints:

- internal/compiler/corevalidate/corevalidate_peer_liveness_test.go
- internal/compiler/corevalidate/corevalidate_quadratic_test.go
- internal/compiler/evidence/canonical_test.go
- internal/compiler/measure/statistics_test.go
- internal/compiler/pathoracle/pathoracle_compose.go
- internal/compiler/reduce/reduce_multifunction_test.go
- internal/compiler/session/session_phase13_injectors_test.go
- internal/compiler/session/session_phase6_explain_test.go

## Accepted Unit-route diagnostic limits (DX-26 override, 2026-12-14)

Every program below is refused. Only the message is wrong or weak.

- An entry `if` or `while` anywhere before the last field projection is
  misreported on a later or neighbouring valid line. Between acquire and the last
  projection it is `syntax.expected_linear_result` on a projection line (same
  output at 31b9c58a). Before acquire it is `syntax.expected_scalar_operand` and
  `syntax.expected_rbrace` on the acquire line (not compared with 31b9c58a).
- A write before acquire, or between acquire and view: the advice omits that
  acquire and view must also precede the first write.
- A Unit `main` with no projection and no write gets the U64 route message.
- A `main` returning `FileBytes` or `ByteView` gets the U64 record route message.
- A stray `let` before acquire is reported at the `path` parameter with advice
  about record construction.
