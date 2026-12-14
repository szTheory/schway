---
phase: 42-final-source-evidence
reviewed: 2026-12-14T21:56:10Z
depth: deep
files_reviewed: 24
files_reviewed_list:
  - .github/workflows/ci.yml
  - internal/compiler/session/session_phase42_inventory_test.go
  - internal/compiler/session/session_phase42_receipts_test.go
  - scripts/check-milestone-binding.sh
  - scripts/verify-phase32.sh
  - testdata/receipts/M008.manifest
  - testdata/phase42/wc-adjacent-whitespace-09-10-11-12-13-32.out
  - testdata/phase42/wc-ascii-separator-09.out
  - testdata/phase42/wc-ascii-separator-10.out
  - testdata/phase42/wc-ascii-separator-11.out
  - testdata/phase42/wc-ascii-separator-12.out
  - testdata/phase42/wc-ascii-separator-13.out
  - testdata/phase42/wc-ascii-separator-32.out
  - testdata/phase42/wc-crlf-lines.out
  - testdata/phase42/wc-empty.out
  - testdata/phase42/wc-final-unterminated-word.out
  - testdata/phase42/wc-lf-only.out
  - testdata/phase42/wc-maximum-adjacent-pairs.out
  - testdata/phase42/wc-maximum-lf-bytes.out
  - testdata/phase42/wc-maximum-minus-one.out
  - testdata/phase42/wc-maximum-non-whitespace-bytes.out
  - testdata/phase42/wc-non-ascii-bytes.out
  - testdata/phase42/wc-nul-bytes.out
  - testdata/phase42/wc-one-byte.out
findings:
  critical: 0
  warning: 5
  info: 4
  total: 9
  necessity: 0
status: issues_found
---

# Phase 42: Code Review Report

**Reviewed:** 2026-12-14T21:56:10Z
**Depth:** deep
**Range:** `ee187fd2..9aa23ec5`, excluding `.planning`
**Files Reviewed:** 24
**Status:** issues_found

## Summary

No blocker was found. M007 behavior is not weakened: the generalised
inherited-row comparison is equivalent to the old one for the M007 profile
(`# case ` rows only, same order and multiplicity), the M007 literals are
unchanged in the profile table, the driver changes are renames for the M007
path, and the `TestPhase38*` and `TestPhase42*` selections pass in a clean
clone. Mixed run IDs and attempts, a wrong head SHA or codedigest, and
cross-profile schema, manifest path and artifact names are all refused by code
that was read.

The gaps are in what proves completeness. The binder alone accepts an M008
manifest with no M008 subjects, so completeness rests entirely on one Go test.
Several of that test's checks, and most of the CI wiring control, can be removed
or bypassed with the tests still green.

Verification performed, all in a scratch clone at `9aa23ec5`:

- `go test ./internal/compiler/session -run 'TestPhase42|TestPhase38'`: pass.
- `dash scripts/verify-phase32.sh --milestone M008` on macOS: pass, 148 cases,
  30 controls, 2.98 MB log (below the binder's 16 MiB limit).
- Manifest mutations through binder `run` mode (synthetic logs) and through the
  inventory comparator; code and workflow mutations against the focused tests.

Not verified: any hosted runner, Ubuntu execution in this review, full and race
suites.

## Narrative Findings (AI reviewer)

## Warnings

### WR-01: Binder accepts an M008 evidence set with no M008 subjects

**File:** `scripts/check-milestone-binding.sh:44-61`, `scripts/check-milestone-binding.sh:205-293`
**Issue:** The M008 profile only requires the manifest to be a superset of M007.
It requires no M008 program, case or control. These manifests, each with
self-consistent logs, freeze record and preparation records, all printed
`phase42 binding: status=pass`:

- M007 content relabelled `label=phase42` (no `longest_line`, no `wc`).
- M008 with every `longest_line` and `wc` case and reached row removed.
- M008 with only the `wc empty` case removed.
- M008 with the `m008-inventory` control removed.
- M008 with `wc empty`'s native reached row retargeted to the `one-byte` event.

The inventory comparator rejects all of these, but it runs only in
`go test ./...` and in the `m008-inventory` control, which the manifest under
test declares itself. The binder's only evidence that it ran is the
`"full": "success"` string in the operator-supplied run record. An honest hosted
run on the frozen source fails on the Go test, so this is a missing second
barrier rather than a bypass of the whole pipeline.

**Fix:** Make the binder require the control that proves the comparator ran on
this codedigest, then add a refusal test that removes it:

```python
# in the M008 profile
"required_events": {"m008-inventory": ("TestPhase42SubjectInventory",
                                       "TestPhase42SubjectInventory/clean")},
# at the end of manifest_inventory()
for control, names in profile.get("required_events", {}).items():
    if not set(names) <= event_sets.get(control, set()):
        refuse("control_inventory")
```

Also require `roots[control][0] == "./internal/compiler/session"` for it. For
M007 leave the key absent.

### WR-02: Inventory checks that can be deleted with the test still passing

**File:** `internal/compiler/session/session_phase42_inventory_test.go:340-365`, `:399-401`, `:415`, `:438`, `:446`, `:453-465`
**Issue:** Each of the following was disabled in turn and
`TestPhase42SubjectInventory` stayed green:

- the whole reached-row comparison (line 465);
- the control-name comparison (line 438);
- the "root has no source declaration" check (line 400);
- the "event outside its control pattern" check (line 445);
- the one-line exclusion reason check (line 415);
- the inherited case row alteration check (line 340).

The reached-row comparison is the important one. It is the only check that binds
each new case to its exact test event (see WR-01, retargeted row), and it has no
`missing-`, `extra-` or `duplicate-reached` child, unlike programs, cases, roots
and events.

**Fix:** Add `missing-reached`, `extra-reached`, `duplicate-reached` and
`swapped-reached` children, plus one child for each other check above (an
altered inherited row such as `# case checksum zero 0 65537 -`, an extra name in
`controls=`, and a `changed.declared` entry deleted). Each new child also needs
its two `# event m008-inventory` rows in `M008.manifest`, which changes the
codedigest, so do this before the freeze.

### WR-03: Structured rows are outside the inventory, so an extra one is accepted

**File:** `internal/compiler/session/session_phase42_inventory_test.go:216-265`, `scripts/check-milestone-binding.sh:287-292`
**Issue:** `phase42Parse` has no `# structured ` branch. Appending
`# structured phantom ./cmd/schway TestPhase41WCPublicTracer phantom=999`
produced an empty comparator problem list and `phase42 binding: status=pass`.
The binder only checks that the non-`=` tokens name events of one control, so an
unsupported claim in the frozen manifest passes both gates. A removed or altered
inherited row is still refused by the binder.

**Fix:** Parse `# structured ` rows in `phase42Parse`, require exactly the M007
set with `phase42Compare("structured row", ...)` (M008 adds none), and add an
`extra-structured` child.

### WR-04: M008 inherited root, event and structured protection is untested

**File:** `internal/compiler/session/session_phase42_receipts_test.go:346-367`
**Issue:** Changing the M008 `inherited_rows` to `("# case ", "# reached ")`
leaves `TestPhase42BindingControls` and `TestPhase42ReceiptTracer` passing. Only
removed or altered case and reached rows are exercised, so a later edit can drop
three of the five inherited row kinds unnoticed.

**Fix:** Add table entries that remove one inherited `# event `, one `# root `
(or change its pattern to a wider one) and one `# structured ` row, each
expecting `inherited_manifest_changed`.

### WR-05: CI wiring control does not detect a skipped or non-failing producer

**File:** `internal/compiler/session/session_phase42_receipts_test.go:387-467`
**Issue:** `phase42WorkflowProblems` only checks that wanted substrings are
present. `TestPhase42WorkflowControls` stayed green with each of these added to
`ci.yml`:

- `if: ${{ false }}` on the M008 producer step;
- `continue-on-error: true` on the producer step;
- `continue-on-error: true` on the `evidence-aggregate` job;
- `set +o pipefail` after the `mkdir` line, which makes `tee` mask a producer
  failure under `set -e`.

The committed workflow is correct, and a missing or failing log would still be
refused by the upload step, the receipt gate or the binder. The control just
cannot catch the regression. Also, the child named `armed-producer-pipefail`
(line 452) removes the `mkdir` line, not `set -o pipefail`.

**Fix:** Compare the producer step, upload step and job header against their
exact expected blocks (equality rather than containment), or reject any `if:` or
`continue-on-error:` in the producer and job blocks and any `set +`. Point the
armed control at the `pipefail` line and add armed controls for `if:` and
`continue-on-error:`.

## Info

### IN-01: Inventory comparator accepts a split `programs=` line

**File:** `internal/compiler/session/session_phase42_inventory_test.go:232-235`
**Issue:** The parser appends every `programs=` and `controls=` line. The shell
driver and gate read only the first `programs=` line. Splitting it gives an empty
comparator problem list; the gate then refuses (`receipt_gate_rejected`), so it
fails closed, but late, after the hosted run.
**Fix:** Report a problem when either key appears more than once.

### IN-02: Some M008 refusals are labelled `phase38`

**File:** `scripts/check-milestone-binding.sh:62-63`, `scripts/verify-phase32.sh:45`
**Issue:** A refusal raised before the schema is read (unreadable or malformed
M008 freeze JSON, wrong key set) prints `phase38 ...`, as does an invalid M008
selector. This can mislead whoever reads a failed M008 log.
**Fix:** Use a neutral prefix such as `binding` until a profile is selected.

### IN-03: The driver accepts one reached engine where the binder requires two

**File:** `scripts/verify-phase32.sh:415-431`
**Issue:** The driver requires at least one reached row per new case, then prints
`stdout=exact stderr=exact status=pass` for it without running a binary itself.
A manifest with only the interpreter row passes the driver and the two-host gate
and is refused only by the binder. The synthesised rows follow the M007 design.
**Fix:** Say in the script header that new-case rows are derived from test
events, and do not treat the gate output as sufficient without the binder.

### IN-04: Evidence jobs have no `timeout-minutes`

**File:** `.github/workflows/ci.yml:52`, `.github/workflows/ci.yml:93`
**Issue:** Pre-existing, not introduced here. This range adds another long
producer pass to `evidence-aggregate`, which is bounded only by the 360 minute
platform default. The per-control limits (600 s and 660 s) do apply.
**Fix:** Set a job-level `timeout-minutes` from observed hosted durations.

---

_Reviewed: 2026-12-14T21:56:10Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: deep_

## Dispositions (2026-12-14, added by the orchestrator, not the reviewer)

| Finding | Disposition |
|---------|-------------|
| WR-01 | Fixed in `85e2d419` |
| WR-02 | Fixed in `2c9979e2` |
| WR-03 | Fixed in `2cc27c07` |
| WR-04 | Fixed in `8f91c4f2` |
| WR-05 | Fixed in `d7b715af` |
| IN-01 | Fixed in `9380ce1b` |
| IN-02 | Open: changing it would change M007 refusal output |
| IN-03 | Documented in `ce5e2a88` |
| IN-04 | Open: needs observed hosted durations |

The fixes were checked by the agent that wrote them, with mutation proofs on
temporary copies. No second reviewer has read them.
