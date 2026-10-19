---
phase: "39"
slug: "scalar-longest-line"
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-10-19"
---

# Phase 39 — Validation Strategy

Planning contract, not execution evidence. APP-15/16 and D-01..05 are approved;
the test roots below are planned files to be created by their owning tasks.
No project suite, program, benchmark or host receipt was run during planning.

## Test Infrastructure

| Property | Value |
|---|---|
| Framework | Go testing, existing Go 1.24 module and public CLI harness |
| Config file | go.mod; no additional dependency or framework |
| Quick command | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway ./internal/compiler/session -run '^TestPhase39LongestLine' -count=1 -v -timeout=120s` |
| Physical lane | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/native -run '^TestPhase39LongestLinePhysicalCleanup$' -count=1 -v -timeout=600s` |
| Full/race | Existing hosted jobs; no local whole-project suite in this planning task |
| Latency | Unmeasured; timeouts are ceilings, not measured runtimes |

## Sampling Rate

Use the owning task's exact focused selector after the change. Require actual
RUN/PASS for each root and nonzero subjects; a successful no-match or skip is
not acceptance. Bound each subprocess with the existing harness deadlines.
Use the physical lane only for the owner/fault obligations; do not repeat all
old Phase 37 suites. Final-source macOS/Linux receipt binding belongs to 42.

## Per-Task Verification Map

Initial task allocation; the planner must align exact task IDs/selectors with
its final plans and preserve every obligation here.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure behavior | Type | Planned verification | File exists | Status |
|---|---|---|---|---|---|---|---|---|---|
| 39-01-01 | 01 | 1 | APP-15 | T-39-01 | Source-owned LF scan, no new I/O authority | integration | Public interpreter/native tracer with literal expected stdout | No; created by task | Pending |
| 39-01-02 | 01 | 1 | APP-15 | T-39-02 | Independent answers reject delimiter/suffix mutations | mutation | Reached wrong-delimiter and omitted-suffix controls; no-match guard | No; created by task | Pending |
| 39-02-01 | 02 | 2 | APP-16 | T-39-03 | Cap/cap-plus-one and exact path-free FileError results | integration | Exact public process tuple matrix including NUL/non-ASCII and unavailable inputs | No; created by task | Pending |
| 39-02-02 | 02 | 2 | APP-16 | T-39-04 | Exactly-once physical release and close, including fault paths | native observer | Existing observer pattern plus reached physical cleanup mutant | No; created by task | Pending |

## Wave 0 Requirements

Existing infrastructure covers the phase; owning tasks create their actual
test files before their verify commands run. No standalone stub/Wave 0 plan.
Planned files: cmd/schway/main_phase39_longest_line_test.go,
internal/compiler/session/session_phase39_longest_line_test.go and
internal/compiler/native/native_phase39_longest_line_test.go. A path probe
must classify these as pending_creation, never pretend they already exist.

## Manual-Only Verifications

None is required by this objective byte/file contract. Scope or remote-action
authority remains distinct from program UAT. Do not promise abrupt-exit
cleanup, concurrent file snapshot consistency, Unicode semantics or measured
latency that the current single-invocation contract does not establish.

## Validation Sign-Off

- [ ] Final plan tasks each have automated verify and observable fails_when.
- [ ] APP-15/16 and D-01..05 are assigned without a dropped scope item.
- [ ] Focused roots execute nonzero subjects; reached controls reject faults.
- [ ] Physical cleanup is observed independently of model event logs.
- [ ] Future summaries cite actual passing coverage references.
- [ ] Actual execution evidence supports nyquist_compliant before completion.

**Approval:** Scope approved; validation execution pending.
