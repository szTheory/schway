---
phase: 39-scalar-longest-line
plan: "01"
subsystem: compiler
tags: [schway, byteview, file-app, local-modules, go-tests]

requires:
  - phase: 37-crc-32-consumer-interpreter-file-route-and-guide
    provides: [bounded PathToken-to-U64 file route, byte-view loops, unary imported helpers]
provides:
  - Runnable longest_line PATH implementation on the interpreter and native public routes.
  - Independent raw-byte answers and reached delimiter/final-suffix controls for APP-15.
  - Exact FileBytes binding copies and live source-inventory admissions for the two new sources.
affects: [phase-39-plan-02, phase-40, phase-41, M008]

actuals:
  tokens: 7843
  tasks: 3
  commits: 4
commits: 4
plan_head_before: 73bf15e15e96c841e2818bc53d7a8c711d2594d4
plan_head_after: e90e27c948ba04d70f16ecc351fa89aa225c8876

tech-stack:
  added: []
  patterns:
    - Ordinary-source ByteView scans use U64 index/current/maximum state and compare the final suffix after the loop.
    - Public file tests compare each engine to fixed literals before treating engine agreement as relevant.
key-files:
  created:
    - examples/longest_line/longest_line.schway
    - examples/longest_line/lib/longest_line.schway
    - examples/longest_line/adapter.c
    - examples/longest_line/adapter.h
    - examples/longest_line/file_bytes.bindings.json
    - cmd/schway/main_phase39_longest_line_test.go
    - internal/compiler/session/session_phase39_longest_line_test.go
    - .planning/phases/39-scalar-longest-line/deferred-items.md
  modified:
    - internal/compiler/session/session_phase28_manifest_test.go
    - internal/compiler/session/session_phase30_prechange_test.go
    - .planning/LANGUAGE-MATURITY.md

key-decisions:
  - "Keep the scan in ordinary Schway source and reuse the existing bounded file owner route without compiler or host-counting changes."
  - "Complete APP-15 in this plan; leave APP-16 completion to Plan 02's cap, error, and physical-cleanup evidence."

patterns-established:
  - "Byte scan: compare/reset on LF, count every other byte, and compare the trailing accumulator after the loop."
  - "Independent evidence: require each public engine and each reached mutant to run against a hand-authored answer."
requirements-completed: [APP-15]

coverage:
  - id: D1
    description: "Run longest_line PATH with byte-defined LF handling through both public engines."
    requirement: APP-15
    verification:
      - kind: integration
        ref: cmd/schway/main_phase39_longest_line_test.go#TestPhase39LongestLinePublicFileRunTracer
        status: pass
      - kind: integration
        ref: cmd/schway/main_phase39_longest_line_test.go#TestPhase39LongestLinePublicFileMatrix
        status: pass
      - kind: integration
        ref: cmd/schway/main_phase39_longest_line_test.go#TestPhase39LongestLinePublicMutationControls
        status: pass
      - kind: unit
        ref: internal/compiler/session/session_phase39_longest_line_test.go#TestPhase39LongestLineAnswersAndDefects
        status: pass
    human_judgment: false
  - id: D2
    description: "Keep the binding copies, current source inventories, and historical golden bytes exact."
    verification:
      - kind: unit
        ref: internal/compiler/session/session_phase39_longest_line_test.go#TestPhase39LongestLineBindingIdentity
        status: pass
      - kind: integration
        ref: internal/compiler/session/session_phase28_manifest_test.go#TestPhase28EntryExitClassManifest
        status: pass
      - kind: integration
        ref: internal/compiler/session/session_phase30_prechange_test.go#TestPhase30PreChangeGolden
        status: pass
      - kind: unit
        ref: internal/compiler/session/self_describing_docs_test.go#TestLanguageMaturityCountsAreCurrent
        status: pass
    human_judgment: false

duration: 10 min
completed: 2026-10-19
status: complete
---

# Phase 39 Plan 01: Scalar longest_line Summary

**Ordinary-source longest_line PATH on both public engines with independent byte answers and reached delimiter/suffix controls**

## Performance

- **Duration:** 10 min
- **Started:** 2026-10-19T20:10:24-04:00
- **Completed:** 2026-10-19T20:21:01-04:00
- **Tasks:** 3
- **Files modified:** 11

## Accomplishments

- Added an exported ByteView-to-U64 longest-line scan that treats only LF as a delimiter, counts CR/NUL/high bytes as ordinary bytes, and includes the final unterminated suffix.
- Added the file entry using the existing FileBytes acquire/view/consume declarations and imported scalar helper; the three binding files are byte-identical to the established CRC binding.
- Passed independent literal answers for ten byte vectors on both public engines, plus reached wrong-delimiter and dropped-final-suffix mutants on each engine.
- Added exact current Phase 28/30 inventory entries for the two sources and refreshed the live maturity census to 171 programs and 5,632 newlines. Historical golden files and retained M007 receipts remain unchanged.

## Task Commits

Each task was committed atomically:

1. **Task 39-01-01 RED:** 732b5669 (test: failing public tracer)
2. **Task 39-01-01 GREEN:** 68c40c16 (feat: source scan and public entry)
3. **Task 39-01-02:** ea7982e8 (feat: binding identity and independent answers)
4. **Task 39-01-03:** e90e27c9 (test: live source inventory admissions)

Plan metadata is committed with this summary and the sequential state/roadmap updates.

## Files Created/Modified

- examples/longest_line/longest_line.schway — PathToken-to-U64 entry on the existing file owner route.
- examples/longest_line/lib/longest_line.schway — exported ordinary-source LF scan.
- examples/longest_line/adapter.c, examples/longest_line/adapter.h, examples/longest_line/file_bytes.bindings.json — exact copies of the established FileBytes binding.
- cmd/schway/main_phase39_longest_line_test.go — public tracer, fixed answer matrix, and reached public mutants.
- internal/compiler/session/session_phase39_longest_line_test.go — helper answers, helper mutants, source census, and binding identity.
- internal/compiler/session/session_phase28_manifest_test.go, internal/compiler/session/session_phase30_prechange_test.go — exact admissions for the two new source paths.
- .planning/LANGUAGE-MATURITY.md — live corpus count and dated source/evidence amendment.
- .planning/phases/39-scalar-longest-line/deferred-items.md — existing Windows ledger mismatch that prevented the optional cross-phase deviation append.

## Decisions Made

- The source scan remains in Schway, with the existing bounded file adapter providing bytes and lifecycle authority.
- This plan completes APP-15. APP-16 receives raw-byte coverage here but remains incomplete until Plan 02 proves cap/error behavior and physical cleanup.

## TDD Evidence

The RED report below was accepted by gsd-tools with RED_EVIDENCE_OK. The target test failed on its planned output assertion while both public subjects executed successfully; the test did not fail due to parsing, build, loading, timeout, or a skipped subject.

    {
      "command": "GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^TestPhase39LongestLinePublicFileRunTracer$' -count=1 -v -timeout=120s",
      "exitCode": 1,
      "output": "=== RUN   TestPhase39LongestLinePublicFileRunTracer\n=== RUN   TestPhase39LongestLinePublicFileRunTracer/interpreter-with-clang-unavailable\n    main_phase39_longest_line_test.go:109: interpreter longest-line run = (0,\"6\\n\",\"\"), want (0,\"4\\n\",empty)\n=== RUN   TestPhase39LongestLinePublicFileRunTracer/native-private-one-shot\n    main_phase39_longest_line_test.go:121: native longest-line run = (0,\"6\\n\",\"\"), want (0,\"4\\n\",empty)\n--- FAIL: TestPhase39LongestLinePublicFileRunTracer (0.29s)\n    --- FAIL: TestPhase39LongestLinePublicFileRunTracer/interpreter-with-clang-unavailable (0.00s)\n    --- FAIL: TestPhase39LongestLinePublicFileRunTracer/native-private-one-shot (0.29s)\nFAIL\nFAIL\tgithub.com/szTheory/schway/cmd/schway\t0.295s\nFAIL\n",
      "targetTest": "TestPhase39LongestLinePublicFileRunTracer",
      "targetFile": "cmd/schway/main_phase39_longest_line_test.go",
      "expected": "Both public engine subjects exit 0, print 4 plus LF, and produce empty stderr.",
      "actual": "Both subjects executed successfully with exit 0 and empty stderr but printed 6 plus LF (the deliberate baseline returns byte length).",
      "semanticAssessment": "Valid RED. The named Go test and both named public-engine subjects executed. The Schway source closure parsed, checked, and ran through the public file route on each engine; the test failed only because the literal longest-line assertion expected 4 while the deliberate byte-length baseline returned 6. No syntax, load, build, timeout, skip, or unrelated failure produced the red."
    }

GREEN committed the ordinary-source scan and real example, then the tracer verification was rerun before Task 39-01-02. The interactive end-of-phase feedback setting was active; both engine subjects passed again. No REFACTOR change was needed.

Authoring friction: the initial temporary baseline needed let-bound call results to satisfy existing syntax; Clang also rejected no-op self-assignments in generated C under -Werror. The implementation now retains the previous maximum through a distinct saved value, with no compiler widening.

## Verification

- Task 39-01-01: the tracer command passed after GREEN and passed again at the tracer feedback gate. Both named subjects ran, with no skips; interpreter Clang sentinel stayed untouched and native private build output was removed.
- Task 39-01-02: all five named roots passed with no skips. The public matrix ran 20 subjects; faithful source ran first, then all four public mutation subjects executed and differed from the literal answer.
- Task 39-01-03: all five inventory and census roots passed with no skips. Both historical consumers and their armed controls passed; the maturity count matched the source tree.
- Only the plan's bounded focused selectors were run. Full and race suites, remote/hosted receipts, and Plan 02's file-error and physical-cleanup checks were not run.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Avoided generated C self-assignment in the scan branches**
- **Found during:** Task 39-01-01 (GREEN)
- **Issue:** Clang treats assigning the maximum variable to itself in the explicit no-op else branches as an error under -Werror, so the native tracer failed.
- **Fix:** Saved the previous maximum in a distinct local and assigned that saved value in the no-update branches.
- **Files modified:** examples/longest_line/lib/longest_line.schway
- **Verification:** The tracer passed on both engines; the final public matrix also passed for every vector and mutant.
- **Committed in:** 68c40c16

**Total deviations:** 1 auto-fixed (Rule 1: 1).
**Impact:** Correctness was preserved within existing language constructs; no compiler semantics, dependency, or host counting behavior was added.

## Issues Encountered

The optional gsd-tools Windows ledger append was refused because its rendered table disagrees with fenced JSON row 13. The unrelated ledger was left unchanged, and the follow-up is recorded in deferred-items.md. No authentication gate occurred.

## User Setup Required

None — no external service configuration required.

## Next Phase Readiness

Task 39-01 is complete and APP-15 is earned. Plan 02 is ready; it still owns APP-16 cap boundaries, exact refusal tuples, and independent physical free/close evidence. No full/race or hosted result is implied.

---
*Phase: 39-scalar-longest-line*
*Completed: 2026-10-19*

## Self-Check: PASSED

- Summary file exists and coverage classification reports all 2 deliverables automatically covered with no errors.
- All four task commits are ancestors of HEAD.

