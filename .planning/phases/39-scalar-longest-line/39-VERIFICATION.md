---
phase: 39-scalar-longest-line
verified: 2026-12-14T19:45:20Z
status: passed
score: 10/10 must-haves verified
covered_files:
  - ".planning/phases/39-scalar-longest-line/39-01-PLAN.md"
  - ".planning/phases/39-scalar-longest-line/39-01-SUMMARY.md"
  - ".planning/phases/39-scalar-longest-line/39-02-PLAN.md"
  - ".planning/phases/39-scalar-longest-line/39-02-SUMMARY.md"
  - "cmd/schway/main_phase39_longest_line_test.go"
  - "examples/longest_line/adapter.c"
  - "examples/longest_line/adapter.h"
  - "examples/longest_line/file_bytes.bindings.json"
  - "examples/longest_line/lib/longest_line.schway"
  - "examples/longest_line/lib/scan.schway"
  - "examples/longest_line/longest_line.schway"
  - "internal/compiler/native/native_phase39_longest_line_test.go"
  - "internal/compiler/session/session_phase39_fixture_ledger_test.go"
  - "internal/compiler/session/session_phase39_longest_line_test.go"
  - "testdata/phase39/new-fixture-ledger.json"
  - "testdata/phase40/new-fixture-ledger.json"
covered_digest: "v4:sha256:007fe71309d11910929d4b391d574cb38700ccf86b273bf5bdd9ebcc97524519"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 9/9
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 39: Scalar longest_line Verification Report

**Phase Goal:** A developer can run `longest_line PATH` and obtain the exact maximum byte length between LF delimiters on both public engines without introducing product or new output semantics.
**Verified:** 2026-12-14T19:45:20Z, source commit ac8df308, macOS arm64
**Status:** passed
**Re-verification:** Full re-check of a stale report. The previous report had no gaps. Its evidence was Phase 40 receipts; this one rests on checks run now.

## Goal Achievement

### Observable Truths

Truths 1-3 are the ROADMAP success criteria. Truths 4-10 are added by the plan frontmatter.

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | Both public engines print the expected decimal plus LF for empty, LF-only, CRLF, NUL, high-byte and unterminated inputs; LF is excluded and CR counts. | VERIFIED | `TestPhase39LongestLinePublicFileMatrix` and `PublicFileRunTracer` pass. Independently of the repo tests, 50 inputs (hand cases plus seeded random bytes up to 65,536) on a freshly built CLI, both engines, matched `max(len(x) for x in data.split(b"\n"))`: 100 runs, 0 mismatches. |
| 2 | 65,536 bytes runs; 65,537, missing and unreadable give the exact FileError tuples, with no stdout or path disclosure, and the acquired owner is discharged once. | VERIFIED | `TestPhase39FileRunOutcomes` (both engines, real mode-000 file) and `TestPhase39LongestLinePhysicalCleanup` pass. A direct CLI run gave status 65, empty stdout and the expected FileError line for over-cap, missing, directory and /dev/null on both routes. |
| 3 | Independent answers and reached wrong-delimiter and final-suffix controls catch wrong implementations on both engines. | VERIFIED | `TestPhase39LongestLinePublicMutationControls` passes: unique anchors, faithful baseline first, four mutant subjects run cleanly and differ from 4. |
| 4 | Injected read and allocation faults give exit 65, empty stdout and the typed FileError line. | VERIFIED | `read-eio` and `malloc-null` subjects ran and passed. |
| 5 | Frees and closes are observed physically on success, cap-plus-one and faults, with no double free and a reached cleanup mutant. | VERIFIED | The native observer compares exact counters. The `missing-free-mutant` subject reaches the typed refusal with 0 frees. |
| 6 | A reached short-read mutant cannot satisfy the faithful refusal and physical-read assertions. | VERIFIED | `short-read-mutant` returns success 65536 after 65,536 bytes read, against the faithful refusal after 65,537. |
| 7 | Counts are exact U64 integers over [0, 65536]. | VERIFIED | Literal assertions for 0, 1, 65,535 and 65,536 on both engines; the source uses only U64 scalars. |
| 8 | Adapter, header and binding manifest equal the CRC32 bytes, with a checked identity guard. | VERIFIED | `cmp` on all three is identical; `TestPhase39LongestLineBindingIdentity` passes. |
| 9 | Phase 39 itself added no product, compiler or output semantics, and admitted its two sources to the live census. | VERIFIED | `git diff 73bf15e1..85c3af5e -- internal cmd ':!*_test.go'` is empty. The source at 85c3af5e is the two-file scalar form. Phase 28/30 manifest tests, their inertness controls and `TestLanguageMaturityCountsAreCurrent` pass now. |
| 10 | The two additions are hash-bound in a closed ledger, with historical ledger bytes unchanged and later changes admitted separately. | VERIFIED | `TestPhase39FixtureLedger{Admissions,Controls}` pass in both package contexts. `testdata/phase39` is unchanged since 85c3af5e. The three current hashes match `testdata/phase40/new-fixture-ledger.json`. |

**Score:** 10/10 truths verified (0 present, behavior-unverified).

### Effect of Phases 40 and 41

- The running `longest_line.schway` now calls `scan(view)` and projects `stats.longest_line_bytes`. It no longer calls the unary helper. APP-17 explicitly requires this route, so it is not a regression.
- `lib/longest_line.schway` now delegates to `scan`. No shipped entry imports it.
- The original APP-15 composition still works at HEAD. I put the 85c3af5e entry over the current library files in a scratch copy, and both engines printed 4 for `ab\nxyzw\n`.
- Output is still the U64 decimal plus LF. `wc.schway` is a Phase 41 sibling and does not change the `longest_line` result.

### Required Artifacts

`verify.artifacts` passed 4/4 for each plan.

| Artifact | Status | Details |
|---|---|---|
| `examples/longest_line/longest_line.schway` | VERIFIED | Acquire, borrow, scan, project, return U64. |
| `examples/longest_line/lib/longest_line.schway` | VERIFIED (compatibility helper) | Delegates to `scan`; exercised by the helper answer test, not by the shipped entry. |
| `examples/longest_line/lib/scan.schway` | VERIFIED | One byte loop with final-suffix update. |
| `cmd/schway/main_phase39_longest_line_test.go` | VERIFIED | Four roots pass. |
| `internal/compiler/session/session_phase39_longest_line_test.go` | VERIFIED | Helper answers and binding identity pass. |
| `internal/compiler/native/native_phase39_longest_line_test.go` | VERIFIED | Six physical subjects pass. |
| `testdata/phase39/new-fixture-ledger.json` and ledger tests | VERIFIED | Admission and controls pass. |

### Key Link Verification

`verify.key-links` reported 0/7 ("Target not referenced in source"). Its literal path matching does not resolve `testsupport.ProjectPath` calls, module imports or manifest-relative names, so I traced each link by hand.

| From | To | Status | Details |
|---|---|---|---|
| entry | `lib.longest_line` (planned) | SUPERSEDED | Replaced by the entry to `lib.scan` link, which is WIRED (APP-17). |
| Phase 39 CLI test | entry source and binding | WIRED | `phase39RunFixture` builds both paths and runs the public commands. |
| binding manifest | `adapter.c`, `adapter.h` | WIRED | Manifest names both; native build succeeded. |
| native test | `phase31_observer.c` | WIRED | Copied, instrumented and added to the private manifest; receipts parsed. |
| Phase 39 ledger | Phase 34 and Phase 36 consumers | WIRED | Admission and control roots pass in both. |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Status |
|---|---|---|---|
| entry | `longest_line_bytes` | PATH, bounded acquire, ByteView, `scan` loop, projection, U64 output | FLOWING; random-input differential against an independent answer agreed. |

### Behavioral Spot-Checks

| Check | Result |
|---|---|
| `go test ./cmd/schway -run '^TestPhase39'` | PASS, no skips |
| `go test ./internal/compiler/native -run '^TestPhase39LongestLinePhysicalCleanup$'` | PASS, no skips |
| `go test ./internal/compiler/session` with the Phase 39 roots, Phase 28/30 manifest roots and the maturity census root | PASS, no skips |
| Phase 40/41 fixture-ledger roots; the five `TestPhase37FileReader*` roots in `interp` | PASS |
| Fresh CLI build, 50-input differential on both engines, refusal probes | 0 mismatches; exact tuples |

No full or race suite, Linux host or hosted run was executed here.

### Probe Execution

Not applicable; the phase declares no probe script.

### Requirements Coverage

| Requirement | Source Plan | Status | Evidence |
|---|---|---|---|
| APP-15 | 39-01, 39-02 | SATISFIED | Truths 1, 3, 9. The running program reaches it through the APP-17 successor route. |
| APP-16 | 39-01, 39-02 | SATISFIED | Truths 2, 4-7. |

REQUIREMENTS.md maps only APP-15 and APP-16 to Phase 39; none is orphaned.

### Anti-Patterns Found

No TBD, FIXME, XXX, TODO, HACK, PLACEHOLDER or `t.Skip` in the Phase 39 tests or the longest_line example files.

| Severity | Note |
|---|---|
| Info | The `drop-final-suffix` mutant inverts the final comparison rather than deleting the update. On `x\nlast` the effect is the same (result 1). |
| Info | No committed test runs an entry that imports `lib.longest_line` through to `lib.scan`; it was checked by hand above. |
| Info | Interpreter file-descriptor closing is established by `filebytes_reader.go` (one close on each path after open) and the Phase 37 reader tests, not by a longest_line physical receipt. |
| Info | `deferred-items.md` still records an open `.planning/WINDOWS.md` bookkeeping mismatch. It does not affect the goal. |

### Human Verification Required

None. The goal is a deterministic command-line byte contract.

### Gaps Summary

None. The phase goal holds at ac8df308. Concurrent file mutation and cleanup under cancellation or abrupt exit remain outside the phase's claims.

---

_Verified: 2026-12-14T19:45:20Z_
_Verifier: Claude (gsd-verifier)_
