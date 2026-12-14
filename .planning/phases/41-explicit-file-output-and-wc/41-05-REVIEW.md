---
phase: 41-explicit-file-output-and-wc
reviewed: 2026-12-14T20:21:25Z
depth: deep
files_reviewed: 11
files_reviewed_list:
  - internal/compiler/check/check.go
  - internal/compiler/syntax/parser.go
  - internal/compiler/surfacemanifest/manifest.go
  - internal/compiler/surfacemanifest/manifest_phase40_product_test.go
  - internal/compiler/surfacemanifest/manifest_phase41_unit_test.go
  - cmd/schway/main_phase41_diagnostics_test.go
  - cmd/schway/main_phase41_discovery_test.go
  - testdata/phase40/surface-witnesses.json
  - testdata/phase41/surface-witnesses.json
  - testdata/phase41/diagnostic-examples.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-VERIFICATION.md
findings:
  critical: 0
  warning: 5
  info: 1
  total: 6
  necessity: 0
status: issues_found
---

# Phase 41 Plan 05: Code Review Report

**Reviewed:** 2026-12-14T20:21:25Z
**Depth:** deep
**Range:** `1129937d..e0bbcd20`
**Status:** issues_found

## Summary

I found no change to what is accepted or how it compiles. I found false or
incomplete guidance in three of the new diagnostics, and route wording that was
corrected in one place but not in others. WR-01 to WR-03 bear directly on DX-26,
so they should be fixed before the gap is called closed.

Checked and found sound:

- **New checker refusals.** `product.Module == module` in both file-owner
  functions mirrors the imported-record condition in `corevalidate` and
  `pathoracle`, and sits after every earlier rule. A local record was refused
  before (`core.file_bytes_owner_lifecycle`) and is refused now.
- **New dispatch branch.** It only covers a `PathToken` parameter, which
  `checkScalarFunction` already rejects (`check/scalar.go:46-53`).
- **Accepted controls.** A local consumer returning an imported record, on both
  the `Unit` and `U64` routes, checks and prints the same result on both engines
  with the old and new binaries.
- **Parser.** The new path returns early for `}` and every caller-owned
  boundary, so valid source is untouched. Its recovery matches `expect`. The
  probes showed the same diagnostic count, code and span as before; only the
  message differs.
- **Work-limit text.** "Raw product cells plus one cell per function, block,
  edge and operation" matches the preflight counters in the peers.

Probes used CLIs built from `1129937d` and `e0bbcd20` in a temporary directory.
Focused `go test -run` selections for the neighbor, guidance, installed-surface
and manifest tests passed. I did not rerun the baseline core and debug-map
corpus comparison.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: A missing closing brace is reported as a statement-ordering error

**File:** `internal/compiler/syntax/parser.go:714-718`

**Issue:** The new message fires for any token that is not `}` or a
caller-owned boundary. `record`, `export`, `type` and stray punctuation are not
boundaries. When the entry's `}` is missing and one of those follows the last
write, the diagnostic says "for now only writes may follow the first write:
move bindings above it and remove any result value". There is no binding or
result value to move. The old message, "expected `}`", was correct. Reproduced
with:

```
  write_newline()
record Extra {
  a: U64
}
```

The same happens with `export {}`, `type X = A` and `;`. Code, span and count
are unchanged.

**Fix:** Use the route message only when the token can start a binding,
statement or value. Otherwise fall through to the generic `expect`.

```go
next := p.peek()
startsBodyText := next.Kind == TokenLet || next.Kind == TokenVar || next.Kind == TokenIf ||
	next.Kind == TokenWhile || next.Kind == TokenMatch || next.Kind == TokenDefect ||
	next.Kind == TokenDiscard || next.Kind == TokenIdentifier
if !startsBodyText {
	return body
}
```

`record`, `export` and `type` have their own token kinds (`syntax/lexer.go:12-16`),
so this list excludes them. Add a missing-brace-before-`record` case to the
neighbor test.

### WR-02: The advised correction after the first write is often itself refused

**File:** `internal/compiler/syntax/parser.go:718`,
`cmd/schway/main_phase41_diagnostics_test.go:582-599`

**Issue:** "move bindings above it" is wrong for any binding that is not a
projection. For the pinned `post-release-view` case, moving
`let n = byte_len(view)` above the first write gives
`check.file_bytes_owner_product_projection` ("for now only projections ... may
follow"). For `post-release-loop`, and for a bare call such as `tweak(value)`,
there is no binding or result value at all, so neither suggested action applies.

The test does not catch this. With no `correction` set, it checks the unchanged
`base` program as the "corrected" one (line 596), which shows only that the
original fixture still compiles.

**Fix:** State the rule and a correction that always works, for example
"for now only writes may follow the first write: remove this, or project the
record field before writing". Give each case a real correction that applies the
advice to the mutated program.

### WR-03: The missing-projection advice assumes the consumer returns a record

**File:** `internal/compiler/check/check.go:513-517`

**Issue:** The branch matches any `PathToken -> Unit` entry that acquires first
and has statements. It does not look at what the consumer returns. With a
consumer `fn scan(bytes: ByteView) -> U64` and `let value = scan(view)`, the
message is "add `let n = result.field` after the consumer call". `value` is a
`U64` and has no field. Following the advice leads to a second refusal. The
user's real change is to return an imported record, which the message does not
mention.

**Fix:** Name the record requirement, keeping within 120 characters:

```go
"the Unit file route needs the consumer to return an imported record and a U64 field projected before writing"
```

Or resolve the consumer's contract here and choose the message by whether
`ReturnProductID` is empty.

### WR-04: The projection-only message says something false about writes

**File:** `internal/compiler/check/check.go:5762`

**Issue:** "for now only projections of declared U64 fields, each at most once,
may follow the file route consumer call". Writes also follow the consumer call,
and the route requires them there. `diagnostic-examples.md:217` words this
correctly ("a binding may only project ..."); the diagnostic does not. The same
wrong text is pinned in the tests and in the `extra-scalar-call` witness.

**Fix:** "for now a binding after the consumer call may only project a declared
U64 field, each field at most once". Update the test constant and the witness
`expected_hint`.

### WR-05: "Imported function" wording remains in the manifest and checker

**File:** `internal/compiler/surfacemanifest/manifest.go:195`;
`internal/compiler/check/check.go:5715`, `:5739`, `:5977`

**Issue:** This change establishes that only the record type must be imported; a
local consumer is accepted on both routes. The Unit route's syntax string was
fixed, but the U64 route still publishes `imported scan(ByteView) -> record`,
directly above a constraint sentence that now says otherwise. Three checker
messages also still require an "imported product call" or "imported unary
ByteView-to-product call". A reader would move the function to a library and
could still be refused if the record stays in the entry.

**Fix:** Use "unary function returning an imported record" in the U64 syntax
string and the three messages. Update the two `expected_form` rows at
`testdata/phase40/surface-witnesses.json:345` and `:366` through the
replacement mechanism the phase already uses.

## Info

### IN-01: The groundedness guard was satisfied by removing the command spans

**File:** `.planning/phases/40-shared-scanstats-and-product-types/40-VERIFICATION.md:210-211`

**Issue:** The two rows were reworded so that no code span begins with
`go test`. The guard passes because it no longer checks these rows, not because
their evidence became checkable. The plan discloses this.

**Fix:** If the package list is recoverable, restore the commands with explicit
package operands. Otherwise say in the row that the command is not reproducible.

---

_Reviewed: 2026-12-14T20:21:25Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: deep_

## Disposition

WR-01 to WR-05 fixed. The route message now fires only on tokens that can be
route body text; each neighbor test applies the advised correction to the
refused program; and the missing-projection, projection-only, consumer and U64
route wording match the enforced rule. The `pathoracle` internal problem text is
peer source and stays. IN-01 is left as recorded.
