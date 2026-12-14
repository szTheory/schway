---
phase: 41-explicit-file-output-and-wc
reviewed: 2026-12-14T00:00:00Z
depth: standard
files_reviewed: 31
files_reviewed_list:
  - README.md
  - cmd/schway/main_phase32_routes_test.go
  - cmd/schway/main_phase41_claims_test.go
  - cmd/schway/main_phase41_discovery_test.go
  - cmd/schway/main_phase41_guide_test.go
  - internal/compiler/cgen/cgen.go
  - internal/compiler/cgen/cgen_exit_literals_test.go
  - internal/compiler/cgen/cgen_phase41_output_test.go
  - internal/compiler/core/core_convention_absence_test.go
  - internal/compiler/corevalidate/corevalidate_phase40_product_test.go
  - internal/compiler/native/native_phase41_unit_test.go
  - internal/compiler/session/session_phase272_identity_test.go
  - internal/compiler/session/session_phase28_manifest_test.go
  - internal/compiler/session/session_phase30_prechange_test.go
  - internal/compiler/session/session_phase34_prechange_test.go
  - internal/compiler/session/session_phase34_surface_test.go
  - internal/compiler/session/session_phase35_admission_mutation_test.go
  - internal/compiler/session/session_phase35_prechange_test.go
  - internal/compiler/session/session_phase36_surface_test.go
  - internal/compiler/session/session_phase39_longest_line_test.go
  - internal/compiler/session/session_phase40_product_test.go
  - internal/compiler/session/session_phase41_identity_test.go
  - internal/compiler/surfacemanifest/manifest.go
  - internal/compiler/surfacemanifest/manifest_phase40_product_test.go
  - internal/compiler/surfacemanifest/manifest_test.go
  - internal/compiler/testsupport/testsupport.go
  - testdata/phase16/public-emitter-consumers.json
  - testdata/phase40/surface-census.json
  - testdata/phase40/surface-witnesses.json
  - testdata/phase41/surface-witnesses.json
  - .planning/phases/39-scalar-longest-line/39-RESEARCH.md
findings:
  critical: 0
  warning: 3
  info: 4
  total: 7
  necessity: 0
status: issues_found
---

# Phase 41: Repair Commit Review (c64d7dcc..90c43d62)

**Depth:** standard
**Status:** issues_found

## Summary

No blocker was found. The `cgen.go` change is behaviour-preserving. I found no
allow-list widened beyond the named M008 paths and fields, and no pre-existing
assertion that was loosened. The exit-code control is exact (two `exit(3)` sites,
both in one helper), and the `phase36` source-witness comparison is stricter than
before.

The published wording I spot-checked against a freshly built compiler is true:
a 65-field record is refused by `format` and `check`, a scalar `Unit` function
with a value tail is refused with `type.unit_result`, the declaration cap counts
records, and a `scan` with wrong counting passes `check`.

The weaknesses are in how much some new controls can detect (WR-01, WR-02) and
in the deadline handling of `RunBounded` (WR-03).

Method: diff reading; `schway check` on the extracted refusal witnesses;
mutation runs on a scratch copy of `corevalidate.go`; a timing probe of
`RunBounded` on the same copy; focused `go test` of the Phase 34/35/36 surface
and prechange tests (pass). The full suite and `-race` were not run.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: Several refusal witnesses pin only a generic parse error

**File:** `testdata/phase41/surface-witnesses.json:174-200` (and the
`m008-refuse-unit-value-tail` and `m008-refuse-unit-owner-result` rows);
`testdata/phase40/surface-witnesses.json` (`m008-refuse-private-field-modifier`)

**Issue:** Four Unit-route witnesses (`owner-live-output`, `post-release-view`,
`value-tail`, `owner-result`) expect only `syntax.expected_rbrace`. Each is
refused because any non-write statement or tail after the first write fails to
parse. The owner, the ByteView and the value type play no part:

- `post-release-view` gets the identical result ID when `byte_len(view)` is
  replaced by `stats.words`, which does not touch the view (run and confirmed).
- `value-tail` and `owner-result` produce the identical result ID
  (`result:c8b3b0f4dd5b9e2b85c9cf6c`), so they are one observation recorded
  under two facets.
- A witness stays green if its fixture breaks in some other way that yields the
  same generic code, because no span or message is pinned.

`m008-refuse-private-field-modifier` has the same shape: `syntax.expected_colon`
arises because `private` is read as a field name.

These rows would still fail if the grammar began to accept the construct. They
do not show the ownership property their facet names describe.

**Fix:** Let witnesses pin the diagnostic span or the offending line (for
example an `expected_line` field compared in `phase34CheckSurfaceWitness`), and
rename or re-document the four facets as grammar-ordering refusals. The semantic
`post-release-view` and `output-before-release` cases are separately targeted by
`TestPhase41UnitFileOwnerRoute`
(`internal/compiler/check/check_phase41_unit_internal_test.go`), which mutates
the lowered operations; cite that as their owner.

### WR-02: The uninitialized-field control cannot detect loss of either CFG replay check

**File:** `internal/compiler/corevalidate/corevalidate_phase40_product_test.go:385-436`
(guarded code: `internal/compiler/corevalidate/corevalidate.go:3886` and `:5743`)

**Issue:** The test comment says each replay must check the field places itself.
Mutation results on a scratch copy:

| Check removed | Test result |
|---|---|
| straight-line replay `initialized[value.PlaceID]` | fails (detected) |
| block replay, `corevalidate.go:3886` only | passes (not detected) |
| abstract interpretation, `corevalidate.go:5743` only | passes (not detected) |
| both 3886 and 5743 | fails (detected) |

The post-loop case only shows that at least one of the two CFG checks exists. It
is the replacement control for the `OpConstructProduct` exemption at the top
replay gates, so either half can regress silently.

**Fix:** Isolate the two checks. One option is to add one source-mutation edit
per site to the existing `TestPhase35AdmissionRefusalMutationControls` style
harness, with the other check disabled, so each is proven load-bearing. Another
is a test-only toggle per replay. If the redundancy is intentional and only
"at least one" matters, say that in the comment instead.

### WR-03: `RunBounded` does not enforce the caller's deadline on child process trees

**File:** `internal/compiler/testsupport/testsupport.go:79-94`

**Issue:** `stdout` and `stderr` are non-`*os.File` writers, so `exec` uses pipes
and `Run` waits for every holder of those pipes to exit. Context cancellation
kills only the direct child, and no `WaitDelay` is set. A probe with a 1s
context and `sh -c 'sleep 6; true'` returned after 6.006s with
`signal: killed`. The call sites that run `go run ./cmd/schway surface --json`
and `go build` have exactly this shape, so a hung grandchild hangs the test
binary despite the documented "the caller owns the deadline". The helpers this
replaced behaved the same way, so this is not a regression.

The returned error also does not say the deadline expired. `RunCLIErr` and
`BuildCLIErr` report a typed `testsupport.run_timeout` or `build_timeout`;
`RunBounded` returns a bare `signal: killed`. On overflow it replaces the
command's own error, so an exit status is lost.

**Fix:**
```go
if command.WaitDelay == 0 {
	command.WaitDelay = 10 * time.Second
}
```
Set this before `command.Run()`. `exec.ErrWaitDelay` then surfaces as a failure.
To type the timeout, take the context as a parameter (or check it at the call
sites) and return `testsupport.run_timeout`. Join the command error into the
overflow error with `errors.Join`.

## Info

### IN-01: The "armed control" for the wc disclaimer cannot fail

**File:** `cmd/schway/main_phase41_claims_test.go:25-30`

**Issue:** The control deletes "do not" from the very sentence that `disclaims`
matches exactly. Once the first assertion has passed, the mutated text can only
match if the disclaimer appears twice. The control therefore adds no detection
power. The test also does not notice a compatibility claim added elsewhere in
the guide.

**Fix:** Drop the control, or make it meaningful by also rejecting affirmative
POSIX, Unicode or locale wording outside the disclaimer sentence.

### IN-02: Two witnesses freeze misleading or internal diagnostics as expected output

**File:** `testdata/phase41/surface-witnesses.json`
(`m008-refuse-unit-extra-scalar-call`, `m008-refuse-unit-local-scan`)

**Issue:** The extra-scalar-call program is refused with
`check.file_bytes_owner_product_projection` and the message "each declared U64
product field must be projected once", which describes neither the fault nor the
rule. The local-scan program reports `core.file_bytes_owner_lifecycle` at span
`[0:0]`, a core-validator code reaching the user from `check`. `41-UAT.md`
already lists both as open. Pinning them means a diagnostic fix will require
editing the witnesses.

**Fix:** Mark both rows as known-bad diagnostics in the fixture boundary text, or
open a follow-up so the expected codes are updated deliberately.

### IN-03: `RunBounded` has no direct tests, and one call site drops stderr

**File:** `internal/compiler/session/session_phase41_identity_test.go:122`;
`internal/compiler/testsupport/testsupport.go:82`

**Issue:** `testsupport_internal_test.go` covers `boundedWriter`, but nothing
exercises `RunBounded`'s overflow or failure returns. At line 122 stderr is
discarded, so a failing `git ls-files` reports only the exit status. The `.Output()`
call it replaced kept stderr on the `ExitError`.

**Fix:** Print stderr in the `t.Fatalf`, and add one overflow and one nonzero-exit
test for `RunBounded`.

### IN-04: Refusal call sites are registered as `admitted-dynamic-schema2`

**File:** `testdata/phase16/public-emitter-consumers.json:49-157`

**Issue:** Several added rows point at tests that assert the emitter refuses (for
example `TestPhase40RawProductPayloadOnUnrelatedOperationRefuses`), yet are
classified as admitted. The inventory law requires a witness only for the refusal
classes (`session_phase16_emitter_inventory_test.go:128-130`), so the added
`witness` strings on these rows are descriptive rather than required.

**Fix:** State that the class means "uses the current schema, no frozen
evidence", or introduce a class for typed refusals of current-schema input.

---

_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

## Disposition

- WR-01 fixed: the five grammar refusals pin the refused line; the Phase 41
  witness boundary says they are not ownership proofs.
- WR-02 fixed: `TestPhase40ProductUninitializedFieldEachCFGCheck` calls each CFG
  check directly; removing either one in a scratch copy fails its own subtest.
- WR-03 fixed: `RunBounded` sets `WaitDelay` and keeps the command error on
  overflow. Deadline expiry is still not reported as a typed timeout.
- IN-01 and IN-03 fixed; IN-02 noted in the witness boundary.
- IN-04 left open: the emitter registry class names predate these commits.
