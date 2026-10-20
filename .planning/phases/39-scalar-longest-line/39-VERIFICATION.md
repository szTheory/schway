---
phase: 39-scalar-longest-line
verified: 2026-10-20T00:47:02Z
status: passed
score: 10/10 must-haves verified
covered_files:
  - .planning/phases/39-scalar-longest-line/39-01-PLAN.md
  - .planning/phases/39-scalar-longest-line/39-01-SUMMARY.md
  - .planning/phases/39-scalar-longest-line/39-02-PLAN.md
  - .planning/phases/39-scalar-longest-line/39-02-SUMMARY.md
  - .planning/phases/39-scalar-longest-line/39-ACCEPTANCE.json
  - .planning/phases/39-scalar-longest-line/evidence/doc-gates.jsonl
  - .planning/phases/39-scalar-longest-line/evidence/final-acceptance.jsonl
  - .planning/phases/39-scalar-longest-line/evidence/regression.jsonl
  - cmd/schway/main_phase39_longest_line_test.go
  - examples/longest_line/adapter.c
  - examples/longest_line/adapter.h
  - examples/longest_line/file_bytes.bindings.json
  - examples/longest_line/lib/longest_line.schway
  - examples/longest_line/longest_line.schway
  - internal/compiler/native/native_phase39_longest_line_test.go
  - internal/compiler/session/session_phase28_manifest_test.go
  - internal/compiler/session/session_phase30_prechange_test.go
  - internal/compiler/session/session_phase34_prechange_test.go
  - internal/compiler/session/session_phase36_prechange_test.go
  - internal/compiler/session/session_phase39_fixture_ledger_test.go
  - internal/compiler/session/session_phase39_longest_line_test.go
  - testdata/phase39/new-fixture-ledger.json
covered_digest: "v3:sha256:ecf7128a82817d7be3e17912c3d9b305b403eba8f77b8e6dbfc30794b0009514"
behavior_unverified: 0
overrides_applied: 0
decision_coverage:
  honored: 5
  total: 5
  not_honored: []
---

# Phase 39: Scalar longest_line Verification Report

**Phase Goal:** A developer can run longest_line PATH and obtain the exact maximum byte length between LF delimiters on both public engines without introducing product or new output semantics.
**Verified:** 2026-10-20T00:47:02Z
**Status:** passed
**Re-verification:** No — initial verification.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | The ordinary-source ByteView-to-U64 scan runs through both public engines and returns exact maximum byte lengths between LF delimiters. Empty/LF-only cases return zero; CR, NUL and high bytes count individually; a final unterminated suffix participates. | ✓ VERIFIED | The library checks byte 10, counts every other byte, and compares the trailing accumulator after the loop. The public matrix executes ten independent literal vectors on both engines; the tracer runs the imported file route on both. |
| 2 | Independent answers and reached wrong-delimiter/final-suffix controls distinguish correct output from engine agreement. | ✓ VERIFIED | TestPhase39LongestLinePublicMutationControls checks faithful output first, then runs both mutants on both engines and requires results to differ from literal 4 plus LF. TestPhase39LongestLineAnswersAndDefects independently checks helper answers and mutants. |
| 3 | Both public engines accept 65,536 bytes and preserve exact cap-plus-one, missing-file and unreadable-file outcomes with empty failure stdout and no path disclosure. | ✓ VERIFIED | TestPhase39FileRunOutcomes checks literal outputs, exact exit/stdout/stderr tuples and path markers for both engines. It proves the mode-000 regular file cannot be opened before counting its error row as a pass. Directory refusal is separate. |
| 4 | Injected native read and allocation failures retain the existing typed outcomes without acquisition-failure stdout. | ✓ VERIFIED | TestPhase39LongestLinePhysicalCleanup read-eio and malloc-null subjects assert exit 65, empty stdout, exact FileError text, path secrecy, and expected physical counters. |
| 5 | Actual native frees and descriptor closes are observed for success, cap refusal and acquisition faults; the reached missing-free mutant is detected. | ✓ VERIFIED | The private observer receipt checks allocation, free, double-free, open, close, byte, call and request counters. Faithful success/cap paths free and close once; read EIO frees/closes once; allocation failure closes once without an acquired owner. The missing-free mutant keeps the typed refusal but records zero frees. |
| 6 | A 65,537-byte short-read mutant cannot satisfy the faithful refusal/read assertions. | ✓ VERIFIED | The reached mutant returns truncated 65,536 plus LF after reading 65,536 bytes; the faithful cap-plus-one row requires FileTooLarge, empty stdout and 65,537 bytes read. Both checks are in TestPhase39LongestLinePhysicalCleanup. |
| 7 | Admitted byte counts remain exact U64 integers in [0, 65536], without floating-point conversion or rounding. | ✓ VERIFIED | Source state is inferred as U64. Public tests compare against literal decimal strings for 0, 1, 65,535 and 65,536, plus maximum-size LF cases; the accepted public and physical roots pass. |
| 8 | The example retains the existing FileBytes binding and one imported scan, without compiler or product/output semantic widening. | ✓ VERIFIED | TestPhase39LongestLineBindingIdentity compares adapter, header and manifest byte-for-byte with CRC32, checks the two-file source census and one checked lib.longest_line definition. The phase diff contains no production compiler change; the entry returns U64. |
| 9 | The two source additions have exact live-census admission while current counts and historical Phase 28/30 inventories remain valid. | ✓ VERIFIED | TestPhase28EntryExitClassManifest and its inertness control, TestPhase30PreChangeGolden and its inertness control, and TestLanguageMaturityCountsAreCurrent pass in the accepted evidence. |
| 10 | Phase 34 and Phase 36 independently admit only the two hash-bound Phase 39 sources and reject ledger mutations. | ✓ VERIFIED | TestPhase39FixtureLedgerAdmissions and TestPhase39FixtureLedgerControls pass in both Go package contexts. Fourteen controls per consumer cover malformed/missing/extra/duplicate/unsorted rows, bad hashes/reasons/paths, old-source substitution and tracked-set mismatch; historical JSON snapshots are checked unchanged. |

**Score:** 10/10 truths verified (0 present, behavior-unverified).

## Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| examples/longest_line/lib/longest_line.schway | Exported ordinary-source LF-delimited maximum scan | ✓ VERIFIED | Substantive scalar loop; imported by the entry and exercised on both public engines. |
| examples/longest_line/longest_line.schway | Existing bounded acquire/view/helper/U64-return route | ✓ VERIFIED | Imports and calls the helper once, returns U64, and is passed to both public run commands. |
| cmd/schway/main_phase39_longest_line_test.go | Public literal, mutation, cap and error tests | ✓ VERIFIED | Named tests run through public interpreter/native routes and assert exact tuples. |
| internal/compiler/session/session_phase39_longest_line_test.go | Helper answers and binding/source identity checks | ✓ VERIFIED | Literal helper results and mutants are exercised; binding bytes and source topology are checked. |
| examples/longest_line/adapter.c, adapter.h, file_bytes.bindings.json | Exact existing FileBytes binding copies | ✓ VERIFIED | All three compare byte-for-byte with CRC32; manifest names the adapter, header and expected ABI symbols. |
| internal/compiler/native/native_phase39_longest_line_test.go | Physical allocator/read/close receipts and controls | ✓ VERIFIED | Uses private application, adapter and observer copies; parses and compares actual receipt counters. |
| testdata/phase39/new-fixture-ledger.json | Exact two-source addition ledger | ✓ VERIFIED | Sorted entries contain source hashes and nonblank consumer reasons. |
| session_phase39_fixture_ledger_test.go and Phase 34/36 inventory tests | Independent historical inventory consumers | ✓ VERIFIED | Both validators independently load the ledger and execute admission/rejection controls. |

## Key Link Verification

The automated key-link query could not resolve the seven path-level links because imports, manifest entries, test path helpers and private observer copies resolve them indirectly. Manual tracing through source and executing tests verifies each link:

| From | To | Via | Status | Details |
|---|---|---|---|---|
| examples/longest_line/longest_line.schway | examples/longest_line/lib/longest_line.schway | Module import and longest_line(view) | ✓ WIRED | Entry import matches the helper module; the checked closure contains one exported definition. |
| cmd/schway/main_phase39_longest_line_test.go | examples/longest_line/longest_line.schway | Public source-file run command | ✓ WIRED | phase39RunFixture resolves the source and passes it through phase37RunArgs/captureLangRun. |
| examples/longest_line/file_bytes.bindings.json | examples/longest_line/adapter.c | sources/symbols contract | ✓ WIRED | Manifest names adapter.c/header and the three ABI functions; byte identity matches the established binding. |
| internal/compiler/native/native_phase39_longest_line_test.go | internal/compiler/native/testdata/phase31_observer.c | Private allocator/read/close wrappers | ✓ WIRED | Test reads the observer, adds wrappers in a temporary copy, and includes that copy in the private manifest. |
| testdata/phase39/new-fixture-ledger.json | internal/compiler/session/session_phase34_prechange_test.go | Phase 34 admission | ✓ WIRED | Phase 34 loader reads the ledger and its named tests call the independent validator. |
| testdata/phase39/new-fixture-ledger.json | internal/compiler/session/session_phase36_prechange_test.go | Phase 36 admission | ✓ WIRED | Phase 36 loader reads the ledger and its named tests call the independent validator. |
| testdata/phase39/new-fixture-ledger.json | internal/compiler/session/session_phase39_fixture_ledger_test.go | Admission/control tests | ✓ WIRED | The Phase 36 package tests load the real ledger and exercise the validator. |

## Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|---|---|---|---|---|
| File-backed entry and library scan | view, length, current, maximum | Public CLI path is acquired through FileBytes and passed as a borrowed ByteView to the ordinary-source loop | Yes — tests create real byte files consumed by both public engines; no fixed output or mock scan supplies the result | ✓ FLOWING |
| Native application | FileBytes allocations and reads | Existing adapter executes through observer wrappers in a private copy | Yes — receipt counters reflect actual allocation, free, descriptor and read calls | ✓ FLOWING |

## Behavioral Spot-Checks

Named tests below passed in the accepted raw run at source head 85c3af5e3b02c747d24573ca8061747a6b67f9d5. The implementation/test diff from that head to current HEAD b0ead638223ced918f39195937e4a8faae9a0523 is empty, so the receipts cover the current code.

| Behavior | Named test | Result | Status |
|---|---|---|---|
| Public source tracer and imported helper | TestPhase39LongestLinePublicFileRunTracer | Interpreter and native subjects passed; no skip | ✓ PASS |
| Ten literal vectors on both public engines | TestPhase39LongestLinePublicFileMatrix | 20 engine/vector subjects passed | ✓ PASS |
| Wrong-delimiter and dropped-suffix controls | TestPhase39LongestLinePublicMutationControls | Both faithful baselines and all four reached mutants passed their controls | ✓ PASS |
| Exact public cap/error outcomes | TestPhase39FileRunOutcomes | Both engines passed six success rows, four refusal rows and opaque-path checks | ✓ PASS |
| Native physical cleanup and faults | TestPhase39LongestLinePhysicalCleanup | Six named subjects passed with exact observer counters | ✓ PASS |
| Independent inventory controls | TestPhase39FixtureLedgerAdmissions and TestPhase39FixtureLedgerControls | Phase 34 and 36 contexts passed; 14 controls per consumer | ✓ PASS |

Raw receipt validation: 39-ACCEPTANCE.json matches SHA-256 for all three committed JSONL files. The final acceptance lane records 139 run/pass test-name events and 18 top-level root test runs across three Go packages, with zero failures, skips or stderr. The two ledger roots run in both package contexts. The regression lane records two passing Phase 36 preservation roots. The documentation lane records 73 passing run/pass events for maturity counts and summary-coverage groundedness. These are bounded local macOS arm64 results, not full-suite, race, hosted or Linux receipts.

## Probe Execution

Not applicable: neither plan nor success criterion declares probe-based verification or a probe-*.sh path.

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|---|---|---|---|---|
| APP-15 | 39-01 | Ordinary-source unary scan runs on both public engines with independent literals and reached delimiter/suffix controls | ✓ SATISFIED | Public tracer, 20-case matrix, four public mutants and helper tests pass. |
| APP-16 | 39-01, 39-02 | Binding-specific cap, exact file outcomes, empty failure stdout and acquired-owner discharge | ✓ SATISFIED | Public outcomes and native physical observer/fault controls pass. |

Both plans declare all requirements assigned to Phase 39. REQUIREMENTS.md maps no additional requirement to this phase; no orphaned requirement was found.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---:|---|---|---|
| — | — | No unresolved debt markers, placeholders, disabled requirement tests, empty implementations or hardcoded empty output paths in scoped implementation/tests | — | None |

## Test Quality Audit

| Test files | Linked requirement | Active evidence | Disabled | Circular expected values | Assertion strength |
|---|---|---:|---:|---:|---|
| cmd/schway/main_phase39_longest_line_test.go | APP-15, APP-16 | Public tracer, matrix, mutations and file outcomes | 0 | 0 | Literal output and exact behavioral tuples; expected values are fixed in test tables. |
| internal/compiler/session/session_phase39_longest_line_test.go | APP-15 | Helper answers, reached source mutants and binding identity | 0 | 0 | Returned values and byte-for-byte identity. |
| internal/compiler/native/native_phase39_longest_line_test.go | APP-16 | Physical cleanup/fault controls | 0 | 0 | Exact typed outcomes and independently observed counters. |
| Phase 28/30/34/36 inventory tests and session_phase39_fixture_ledger_test.go | APP-15, APP-16 preservation obligations | Census, golden and ledger admission/control roots | 0 | 0 | Exact paths/hashes, historical snapshots and armed rejection controls. |

Expected byte answers are fixed literals, not generated by the system under test. Tests write input fixtures, private copies, and physical receipts; they do not generate expected output from the system under test. No disabled or circular requirement tests were found; every required root executed in the raw receipt.

## Human Verification Required

None. The objective CLI byte/output and file-lifecycle criteria are covered by exact public tuples and native physical counters. Concurrent-file snapshot consistency, cancellation cleanup, abrupt-process-death cleanup, cross-host behavior and performance are outside the phase claims.

## Gaps Summary

None. Both requirements and all roadmap success criteria are verified. Phase 39 evidence is local to macOS arm64; Phase 42 owns final hosted macOS/Linux evidence. No full/race suite, readability, latency or concurrency guarantee is claimed.

### Decision Coverage

All trackable CONTEXT.md decisions are honored by shipped artifacts. The decision-coverage gate found 5/5 honored and none unhonored.

---

_Verified: 2026-10-20T00:47:02Z_
_Verifier: the agent (gsd-verifier)_
