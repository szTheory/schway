---
phase: 41-explicit-file-output-and-wc
plan: "03"
status: approved
checkpoint_type: decision
gate: blocking-human
date: 2026-10-20
---

# Plan 41-03 signal-boundary checkpoint

## Resolution — 2026-10-20

The user answered **"yes"** to the recommendation to document the observed
Go boundary and continue, preserving current runtime behavior. The narrow
D-07 amendment is approved and recorded in41-CONTEXT.md,41-03-PLAN.md and
41-VALIDATION.md. Resume task2 from retained edits, then complete task3;
do not replay committed task1 or add a signal-preservation mechanism.
The checkpoint and failed probe below describe the state at the decision;
they remain historical evidence rather than passing task receipts.

Task 1 is committed as `cf26eb75`; its exact public byte/mutation group reached
58 subjects. Tasks 2 and 3 are incomplete. Task 2 test edits remain in the
working tree; do not replay or discard them. No 41-03 Summary exists yet.

## Observed conflict

D-07 and task 41-03-02 assumed inherited ignored SIGPIPE survives the public
Go CLI before the native child starts. The disposable C launcher sets ignored
SIGPIPE correctly, but Go 1.24 startup installs its own handler. A handler is
reset on exec into the native program, so that child has default disposition.
The direct native launch retains ignored SIGPIPE and reaches EPIPE/status 3;
the public Go CLI launch returns normalized status 141, without a new
application diagnostic. These are different process boundaries.

Root independently reran on the current working tree:

```sh
go test ./internal/compiler/native \
  -run '^TestPhase41UnitFileBrokenPipeOutcomes$/^(default-direct|default-public|ignored-direct|ignored-public|evidence-raw-signal-wrapper125)$' \
  -count=1 -timeout=120s -v
```

Result: exit 1; four children passed and `ignored-public` failed its old
status-3 assertion. Raw output is `/tmp/schway41-sigpipe-checkpoint.log`.
This is a retained failed attempt, not a passing task receipt. The executor
also reported targeted sink, generated-C fault, physical cleanup/order, and
CLI writer controls passing; the complete fixed task-2 runner/inventory has
not yet been updated or run, and those claims remain narrower than task
completion.

Primary references: [Go 1.24 signal startup source](https://github.com/golang/go/blob/go1.24.0/src/runtime/signal_unix.go#L152-L184)
and [Go os/signal documentation](https://pkg.go.dev/os/signal#hdr-SIGPIPE).
The installed `/usr/local/go/src/runtime/signal_unix.go` was inspected; host
`go version` is `go1.24.0 darwin/arm64`. This is local evidence, not final
two-host coverage or a guarantee about every future Go runtime.

## Recommendation presented at the checkpoint

Keep D-06's native disposition-dependent output behavior. Narrow D-07's
inheritance claim to the actual native process boundary:

- Direct native execution with default SIGPIPE: raw SIGPIPE.
- Direct native execution with SIGPIPE ignored: detected EPIPE, status 3,
  exact transport diagnostic.
- Current public Go CLI under both tested launcher dispositions: native
  default SIGPIPE, public normalized 141, no new application diagnostic.
- Evidence-enabled raw SIGPIPE versus incomplete capture/tool status 125
  remains a separate required control.

Keep the `ignored-public` child, but make it explicitly prove the Go startup
boundary with a positive launcher/disposition witness and the observed
public outcome. Do not delete the test, skip it, suppress the failure, or
substitute a Go writer for native EPIPE evidence. Retain direct ignored C
execution and deterministic emitted-C write/flush controls for EPIPE/status 3.
Phase 42 must check these exact paths on macOS and Linux; any difference
requires a named host/runtime-specific outcome rather than a generic green
claim. Do not change production signal disposition to make outcomes match.

After approval, add a dated D-07 amendment without erasing the original
decision, update plan 41-03 and validation references, then continue task 2
and task 3 with their complete fixed runners. Plan 41-04 and phase-level
verification remain outstanding.

## Alternatives considered

| Option | Benefit | Cost / tradeoff |
| --- | --- | --- |
| Amend the expectation (recommended) | Accurate process contract; preserves native error evidence and ordinary CLI behavior; no new dependency/runtime mechanism | Inherited ignored SIGPIPE is not transparent through the Go CLI; must be documented and tested |
| Design signal preservation now | Could provide a deliberately specified public policy | Original disposition is already lost at Go startup; requires explicit new launch/startup policy or protocol and broader platform/concurrency evidence |
| Defer the failing control | Avoids immediate design work | Leaves a false acceptance claim or missing required evidence; not recommended |

## Why a decision is being surfaced

The executor returned `Gate: blocking-human`. The execute-phase workflow's
checkpoint carve-out says to **"never auto-approve or auto-select"** that gate,
including in auto mode. At that point the checkpoint awaited the user's
choice; the resolution above records the subsequent explicit approval.

User config/cache/state changes are preserved. No remote action, new
dependency, production signal change, or phase completion was performed.
