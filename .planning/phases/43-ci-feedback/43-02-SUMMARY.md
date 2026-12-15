---
phase: 43-ci-feedback
plan: "02"
subsystem: ci
tags: [receipt-cases, table-test, session-profile, linux-container, control-roots]
requires: []
provides:
  - "TestPhase43ReceiptCaseTable: all 39 receipt case rows through a built binary, manifest order and reverse order"
  - "43-PROFILE.md: per-test session timing, half balance, shuffle and half runs, shard decision, Linux case-table result, roots proof"
  - "43-ROOTS.txt: 87 package and test pairs of the replayed control roots plus the case table"
affects: [43-03, 43-05, 43-06]
actuals:
  tokens: 21000
  tasks: 3
  commits: 3
plan_head_before: 2fe9ba4071ebf1bc8b7db34c8bf9e310bf1daeca
plan_head_after: b61795f26975c30465f44246c5d30347633d4101
key-files:
  created:
    - cmd/schway/main_phase43_receipt_cases_test.go
    - .planning/phases/43-ci-feedback/43-PROFILE.md
    - .planning/phases/43-ci-feedback/43-ROOTS.txt
  modified: []
key-decisions:
  - "shard_count 2, with TestPhase36EngineCallMutationControls pinned to shard 1 because the unpinned halves are 40 percent apart."
  - "Linux evidence is an aarch64 container; recorded as arm64 evidence, not amd64."
requirements-completed: [CI-04, CI-03]
status: complete
coverage:
  - id: D1
    description: "All 39 receipt case rows run through a built schway binary with exact exit, stdout and stderr, in manifest and reverse order, and a wrong row count or repeated pair is refused"
    requirement: CI-04
    verification:
      - kind: unit
        ref: "cmd/schway/main_phase43_receipt_cases_test.go#TestPhase43ReceiptCaseTable"
        status: pass
    human_judgment: false
  - id: D2
    description: "Every replayed control root and the case table pass with no skip in an unfiltered suite run, and the case table and living-claims root pass on Linux, before any replay step is removed"
    requirement: CI-04
    verification:
      - kind: integration
        ref: ".planning/phases/43-ci-feedback/43-PROFILE.md"
        status: pass
    human_judgment: false
  - id: D3
    description: "The shard count and pin come from a measured per-test profile"
    requirement: CI-03
    verification:
      - kind: integration
        ref: ".planning/phases/43-ci-feedback/43-PROFILE.md"
        status: pass
    human_judgment: false
---

# Phase 43 Plan 02: Receipt case table, session profile and roots proof Summary

A table test replaces the binary cases the four replay steps ran, the session package is profiled (426 s, halves 177.6 and 248.6 s, shard count 2 with one pin), and all 87 replayed root pairs plus the case table are proven in the suite on macOS, with the case table and living-claims root also proven in a Linux container. No workflow file changed.

## What was built

- `TestPhase43ReceiptCaseTable` (cmd/schway): parses the `# case` rows of the frozen M006 manifest (exactly 39, no repeated program and key, no unknown program, no malformed row), builds the seven programs, runs each row as `app run ARTIFACT -- ARG` and compares exit, stdout and stderr exactly. Rows run in manifest order and again in reverse (separate input directories). A `controls` subtest proves a 38-row, 40-row, repeated-pair, empty, unknown-program and malformed manifest are refused and that an altered exit, stdout or stderr is reported. Missing clang fails under the native policy and skips with `env:clang` otherwise. `sum_to_n` 1 and 15 and `adler32_fixture` 10 (empty stderr asserted) are now ordinary tests.
- `43-PROFILE.md`: total 426.16 s, half 1 177.64 s, half 2 248.64 s, shuffle seed 1797345515619369000 and each half run alone with no order dependence found, shard_count 2, pin TestPhase36EngineCallMutationControls to shard 1, 20 slowest tests, then `linux_case_table: pass` and `roots_proof: pass`.
- `43-ROOTS.txt`: 87 lines generated from the M008 manifest roots and the Phase 27 script, plus the case table.

## Verification

- `go test ./cmd/schway -run '^TestPhase43ReceiptCaseTable$' -v` with `SCHWAY_REQUIRE_NATIVE=1`: 80 PASS lines, no SKIP or FAIL; `go vet ./cmd/schway` clean; `testdata/receipts` unchanged from 58742851.
- Unfiltered `go test -json -count=1 ./...`: all 87 roots final pass, no skipped subtest; the refusal check rejects a list with an added nonexistent name.
- Linux (ubuntu:24.04, user tester, `--network none`, aarch64): case table 39 forward and 39 reversed rows pass, TestPhase32ReceiptLivingClaims and its real-checkout subtest pass.
- Hosted-coverage guard: no change under cmd, internal, native, testdata, examples, scripts, go.mod or .github since edb5109e other than the four files this phase adds.

## Deviations from Plan

None to the plan's tasks. Two observations:

**1. [Process] Pin expressed, not applied.** The 40 percent imbalance means a pin is needed; shard-go-tests.sh from plan 43-01 does not implement pins. Plan 43-05 must apply it before the modulo assignment; 43-06 Task 1 re-measures.

**2. [Rule 3 - Blocking] 43-01-SUMMARY.md had no coverage block**, which failed TestSummaryCoverageGroundedness in every suite run. A coverage block was added to that file in a separate commit (see below).

## Deferred Issues

- `TestPhase20ValidationLifecycle` fails while 43-VALIDATION.md is `status: draft`; known, must be finalized before any hosted dispatch.
- Linux evidence is arm64 (aarch64); an amd64 result is only available from hosted runs.
- Local timings are one host, not hosted runners.

## Known Stubs

None.

## Threat Flags

None. T-43-04 mitigated (exact count 39, duplicate and unknown refusal, armed controls, native policy); T-43-05 mitigated (testsupport bounded helpers); T-43-SC: nothing installed on the host, only Ubuntu archive packages in the throwaway image.

## Self-Check: PASSED

- cmd/schway/main_phase43_receipt_cases_test.go, 43-PROFILE.md and 43-ROOTS.txt exist.
- Commits 9038905a, c2a1941b and b61795f2 are ancestors of HEAD.
