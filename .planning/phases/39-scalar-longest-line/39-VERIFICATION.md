---
phase: 39-scalar-longest-line
verified: 2026-10-20T16:49:16Z
status: passed
score: 9/9 must-haves verified
covered_files:
  - .planning/phases/39-scalar-longest-line/39-01-PLAN.md
  - .planning/phases/39-scalar-longest-line/39-01-SUMMARY.md
  - .planning/phases/39-scalar-longest-line/39-02-PLAN.md
  - .planning/phases/39-scalar-longest-line/39-02-SUMMARY.md
  - .planning/phases/39-scalar-longest-line/39-ACCEPTANCE.json
  - .planning/phases/39-scalar-longest-line/evidence/final-acceptance.jsonl
  - .planning/phases/39-scalar-longest-line/evidence/regression.jsonl
  - .planning/phases/40-shared-scanstats-and-product-types/40-REVIEW.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-SECURITY.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-TRANSITION.md
  - .planning/phases/40-shared-scanstats-and-product-types/40-UAT.md
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/40-FINAL-LOCAL-ACCEPTANCE.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-g40-1-final-checks.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/diagnostic-g40-1-final-checks.jsonl
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/final-current-selector.json
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/final-current.jsonl
  - .planning/phases/40-shared-scanstats-and-product-types/evidence/phase39-verification-before-successor-refresh.md
  - cmd/schway/main_phase39_longest_line_test.go
  - cmd/schway/main_phase40_longest_line_test.go
  - examples/longest_line/adapter.c
  - examples/longest_line/adapter.h
  - examples/longest_line/file_bytes.bindings.json
  - examples/longest_line/lib/longest_line.schway
  - examples/longest_line/lib/scan.schway
  - examples/longest_line/longest_line.schway
  - internal/compiler/native/native_phase39_longest_line_test.go
  - internal/compiler/session/session_phase39_fixture_ledger_test.go
  - internal/compiler/session/session_phase39_longest_line_test.go
  - internal/compiler/session/session_phase40_fixture_ledger_test.go
  - testdata/phase39/new-fixture-ledger.json
  - testdata/phase40/new-fixture-ledger.json
covered_digest: "v3:sha256:d81d7502adaed9986ce37505ecc0e23194b7d40079f59d75531132d6f3297ec9"
behavior_unverified: 0
overrides_applied: 0
---

# Phase 39: Scalar longest_line — Verification Report

**Phase Goal:** A developer can run longest_line PATH and obtain the exact maximum byte length between LF delimiters on both public engines without introducing product or new output semantics.
**Verified:** 2026-10-20T16:49:16Z
**Status:** passed
**Re-verification:** No — the prior report had no gaps; this dated refresh records the current successor's human UAT closeout without rerunning Phase 39.

## Successor Amendment and Evidence Scope

Phase 39 was accepted at source commit 85c3af5e3b02c747d24573ca8061747a6b67f9d5. That source has the original two-file scalar shape: the entry imports and calls the unary helper, and lib.longest_line contains the LF scan. Phase 39 introduced no product syntax, compiler widening, or new output semantics. Its acceptance record remains historical evidence for that source and is not being recaptured.

Phase 40 Plan 40-04 explicitly authorized the later product and shared-scan change. The current entry imports ScanStats and scan from lib.scan, calls the shared scanner, projects longest_line_bytes, and returns U64 through the existing file-owner route. The old unary helper now delegates to scan and projects the same field. The Phase 40 successor ledger contains exactly those two replaced source files and the one new scanner file, with predecessor and current hashes matching the working tree. This is an authorized later change, not a Phase 39 regression. The Phase 39 public byte, file-error, and cleanup contract is checked against the current successor; the original scalar strategy is treated as historical.

The former Phase 39 verification had status passed and no gaps, but its file and source checks described the pre-successor implementation. Its exact bytes are preserved at .planning/phases/40-shared-scanstats-and-product-types/evidence/phase39-verification-before-successor-refresh.md with SHA-256 62d5363046f40c05acc095df0299e45c25edc959e1e74a5429d63125687b834a.

This dated refresh checks the current authorized successor after Plan 40-05's diagnostic-only changes. The source-hashed `diagnostic-g40-1-final-checks.json` receipt records nine current Phase 39 package/root pairs alongside eight diagnostic and compatibility pairs. Its raw JSONL hash is `4692c12a238df4ef71bef0a233b12d07eda33ab7d468722ff5bcf91f6ee6f6a6`; all 17 pairs passed, with 160 passing test events and no failures or skips. The nine Phase 39 roots cover both public engines, public file outcomes and mutations, physical cleanup, independent answers, binding identity, and both frozen-ledger controls. This refresh did not rerun the earlier 106-root/908-event Phase 40 selection; that receipt remains historical at source head `9d73c4d9`. The Phase 39 acceptance record, raw ledger, and M007 evidence bytes remain unchanged.

Phase 40's actual UAT Test 2 later passed at `2026-10-20T16:46:50Z` after the user clarified that `7` is a valid U64 but direct constructor operands remain under a temporary identifier-only grammar restriction. The linked UAT and transition amendment record assisted approval, not an unassisted readability study. This closes the successor's human checkpoint only; it adds no Phase 39 test result. The separate closeout's two focused CLI roots passed with 12 events, while neither the 17-root receipt above nor the historical 106-root receipt was rerun in that closeout.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | Both public engines produce the independently expected longest-line decimal plus LF for empty, LF-only, CRLF, NUL-containing, high-byte, and final-unterminated inputs; LF is excluded and CR counts as a byte. | ✓ VERIFIED | Current-source TestPhase39LongestLinePublicFileMatrix ran both engines for its literal vectors. TestPhase39LongestLinePublicFileRunTracer also exercises the real file entry on both engines. Both roots passed in the Phase 40 current-source receipt. |
| 2 | A 65,536-byte file succeeds; 65,537-byte, missing, unreadable, and directory cases retain their exact public exit/stdout/stderr outcomes, with no acquisition-failure stdout, path disclosure, or leaked acquired owner. | ✓ VERIFIED | TestPhase39FileRunOutcomes checks fixed public tuples on both engines, including a real unreadable regular file. TestPhase39LongestLinePhysicalCleanup observes actual allocation/free/close counters and fault paths. Both roots passed on current source. |
| 3 | Independent expected answers and reached wrong-delimiter and dropped-final-suffix controls distinguish correct output from engine agreement. | ✓ VERIFIED | TestPhase39LongestLinePublicMutationControls runs both public engines against faithful source and both reached mutants. TestPhase39LongestLineAnswersAndDefects provides separate helper evidence. Current roots passed; Phase 40 also has public successor mutation controls. |
| 4 | Injected native read and allocation failures preserve their typed FileError output, exit 65, and empty stdout. | ✓ VERIFIED | The current physical cleanup test executes read-EIO and malloc-null subjects against private adapter copies and checks exact outcomes and physical counters. Its current-source root passed. |
| 5 | Longest-line counts remain exact U64 values in the admitted range, including 0, 1, 65,535, and 65,536, with no floating-point conversion or rounding. | ✓ VERIFIED | The source uses U64 byte length and scalar counters; the current public literal/boundary roots assert exact decimal strings, and native physical tests exercise the maximum accepted file. Phase 40's independent current-source metric matrix also checks the longest_line_bytes projection on both engines. |
| 6 | A reached 65,537-byte short-read mutant cannot satisfy the faithful refusal and physical-read assertions. | ✓ VERIFIED | TestPhase39LongestLinePhysicalCleanup runs the short-read mutant and checks that its truncated success/read count differs from the faithful FileTooLarge refusal. The current-source root passed. |
| 7 | The example keeps the established FileBytes adapter, header, and binding manifest bytes and guards their identity. | ✓ VERIFIED | The three current example binding files compare byte-for-byte with the CRC32 versions. TestPhase39LongestLineBindingIdentity passed in the current-source receipt. |
| 8 | At Phase 39 acceptance, the runnable utility used the existing unary scalar route without product or compiler widening; subsequent widening is owned by Phase 40. | ✓ VERIFIED | The accepted source at 85c3af5e has the original entry-to-helper call and scalar helper loop. The Phase 39 acceptance metadata binds that source. Phase 40 Plan 40-04 and its transition document the later, explicitly authorized successor. |
| 9 | Phase 39's two source additions remain admitted by its exact historical ledger, while Phase 40 admits only the exact three-source successor closure and preserves frozen historical inputs. | ✓ VERIFIED | TestPhase39FixtureLedgerAdmissions and TestPhase39FixtureLedgerControls pass against the retained Phase 39 ledger. Phase 40's two independent ledger consumers pass their exact successor admissions and controls. The current three source hashes match testdata/phase40/new-fixture-ledger.json; the accepted Phase 39 ledger and acceptance bytes remain unchanged. |

**Score:** 9/9 truths verified (0 present, behavior-unverified).

## Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| examples/longest_line/lib/longest_line.schway | Phase 39 exported unary byte helper | ✓ VERIFIED | Present and substantive as the compatibility helper; it calls lib.scan and projects longest_line_bytes. Its former loop is historical Phase 39 source. |
| examples/longest_line/longest_line.schway | Bounded file entry returning U64 | ✓ VERIFIED | Acquires and borrows through the existing binding, calls scan, projects a U64, and returns it through the existing checked cleanup route. |
| examples/longest_line/lib/scan.schway | Authorized Phase 40 source successor | ✓ VERIFIED | One scalar byte loop reads ByteView data; it updates the four metrics and constructs ScanStats after the loop. |
| cmd/schway/main_phase39_longest_line_test.go | Current public behavior, literal answers, mutations, and file outcomes | ✓ VERIFIED | Present, substantive, wired to the public source-file command; current named roots pass. |
| internal/compiler/session/session_phase39_longest_line_test.go | Helper answers and binding identity | ✓ VERIFIED | Present; answers are fixed literals and source/binding checks are explicit. |
| internal/compiler/native/native_phase39_longest_line_test.go | Physical allocation, free, close, and fault controls | ✓ VERIFIED | Present; exercises the actual current source closure in private copies and checks physical receipts. |
| testdata/phase39/new-fixture-ledger.json | Original two Phase 39 source admissions | ✓ VERIFIED | Historical ledger retained; current Phase 39 ledger roots pass. |
| testdata/phase40/new-fixture-ledger.json | Exact authorized successor admission | ✓ VERIFIED | Exactly three rows: two replaced sources and the new scan source; all current SHA-256 values match. |
| examples/longest_line/adapter.c, adapter.h, file_bytes.bindings.json | Existing bounded FileBytes authority | ✓ VERIFIED | All three files match the CRC32 copies byte-for-byte. |

## Key Link Verification

The generic verify.key-links query returned “Target not referenced in source” for each Phase 39 plan link. Direct tracing confirms that its literal path matcher does not resolve Go ProjectPath helpers or runner argument construction, and the original entry-to-helper link has been intentionally replaced by the Phase 40 link below. The implementation links were checked against the source and named current-source tests.

| From | To | Via | Status | Details |
|---|---|---|---|---|
| examples/longest_line/longest_line.schway | examples/longest_line/lib/scan.schway | Explicit import, scan(view), projection, U64 return | WIRED | Direct source import/call/projection; public tracer and matrix roots pass on both engines. |
| examples/longest_line/lib/longest_line.schway | examples/longest_line/lib/scan.schway | Compatibility helper delegates and projects | WIRED | The helper contains no second scan; its fixed-answer helper root passes. |
| cmd/schway/main_phase39_longest_line_test.go | examples/longest_line/longest_line.schway | ProjectPath source selection and public run harness | WIRED | The test builds the example path and invokes the public interpreter/native runner; tracer, matrix, mutation, and file-outcome roots pass. |
| examples/longest_line/file_bytes.bindings.json | examples/longest_line/adapter.c and adapter.h | Binding source/header/symbol contract | WIRED | Current files are byte-identical to the established CRC32 binding; identity test passes. |
| testdata/phase40/new-fixture-ledger.json | Phase34 and Phase36 inventory consumers | Exact predecessor/successor validation | WIRED | Independent consumers verify the fixed three-row closure and reject ledger defects; both admission and control roots pass. |

## Data-Flow Trace (Level 4)

| Artifact | Data | Source | Produces real data | Status |
|---|---|---|---|---|
| examples/longest_line/longest_line.schway | longest_line_bytes | PathToken → FileBytes acquire → borrowed ByteView → lib.scan byte_len/byte_at loop → ScanStats projection → U64 output | Yes; the current public engines run against actual fixture files and the matrix checks literal results. | ✓ FLOWING |

There is no static result or host-side counting fallback. The current entry returns the scan projection, and the existing CLI route supplies the decimal-plus-LF output contract.

## Behavioral Spot-Checks

| Behavior | Evidence command/receipt | Result | Status |
|---|---|---|---|
| Current Phase 39 public and physical behaviors | Phase 40 `evidence/diagnostic-g40-1-final-checks.json` and its raw JSONL | Nine exact Phase 39 package/root pairs passed: `TestPhase39FileRunOutcomes`, `TestPhase39LongestLinePublicFileMatrix`, `TestPhase39LongestLinePublicFileRunTracer`, `TestPhase39LongestLinePublicMutationControls`, `TestPhase39LongestLinePhysicalCleanup`, `TestPhase39FixtureLedgerAdmissions`, `TestPhase39FixtureLedgerControls`, `TestPhase39LongestLineAnswersAndDefects`, and `TestPhase39LongestLineBindingIdentity`. The whole bounded receipt contains 17 pairs and 160 passing test events across six packages, with zero failures or skips. | ✓ PASS |
| Historical broad Phase 40 selection containing Phase 39 roots | Phase 40 `evidence/40-FINAL-LOCAL-ACCEPTANCE.json` | 106 package/root pairs and 908 passing names across 13 packages at source head `9d73c4d9b3e36bd170a8655d76c9c2a7ac79d342`; retained as historical evidence and not rerun for this refresh. | HISTORICAL — not rerun |
| Historical build receipt | `GOCACHE=/tmp/ai-lang-verification-gocache go build ./...` in the 106-root acceptance receipt | Exit 0 at the recorded historical source. No current full-build result is inferred from that receipt. | HISTORICAL — not rerun |

These are bounded local macOS arm64 results. The fresh nine-root Phase 39 receipt verifies the current successor's focused public and physical contracts; the broader 106-root selection and build remain at their recorded source. No full suite, race suite, Linux or hosted run, latency distribution, or human-readability claim is made. The historical Phase 39 acceptance record's 139 runs refer only to its original source snapshot, not the current successor.

## Probe Execution

Not applicable. Phase 39 is a source utility phase and declares no probe script.

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|---|---|---|---|---|
| APP-15 | 39-01, 39-02 | Scalar longest-line behavior with independent byte answers and reached semantic controls | SATISFIED | Current source and public literal/mutation roots pass on both engines. |
| APP-16 | 39-01, 39-02 | Exact bounded file outcomes, path privacy, and exactly-once acquired-owner discharge | SATISFIED | Current public error tuples and physical observer roots pass. |

No additional REQUIREMENTS.md items are assigned to Phase 39 outside these two plan IDs.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| — | — | None in the three Schway source files. Array literals reported by the broad pattern check occur in test fixtures and case tables. | — | No placeholder, empty implementation, or debt marker affects user-visible behavior. |

Phase 39's security report records seven planned threats closed and zero open; its code review was clean for its original 14-file scope. The Phase 40 successor security re-audit records 17/17 declared threats closed, and the current 64-file Phase 40 review is clean after its two checker fixes. The security auditor verified supplied closure logs without rerunning tests; runtime evidence is reported separately above.

## Human Verification Required

None. The goal is a deterministic command-line byte contract with current named tests exercising both engines and physical cleanup.

## Gaps Summary

No Phase 39 goal or APP-15/APP-16 requirement is missing. The current public contract works through the Phase 40-authorized shared product scan; Phase 39's original scalar shape and no-widening boundary remain supported by its accepted source snapshot and preserved acceptance record. Cross-host and broader suite claims remain outside this verification's evidence.

---

_Verified: 2026-10-20T16:49:16Z_
_Verifier: the agent (gsd-verifier)_
