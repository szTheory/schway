---
status: testing
phase: 41-explicit-file-output-and-wc
source: [41-VERIFICATION.md]
started: 2026-10-20T22:26:44Z
updated: 2026-10-20T22:26:44Z
---

## Current Test

number: 1
name: "Resolve the APP-18 concurrency backstop: review whether the finite route adds shared owner/output state or promises arbitrary-interruption behavior beyond the D-06/D-07 process cases."
expected: |
  Record a human decision or an explicit verification specification; keep the backstop unverified unless direct held-out/property evidence is supplied.
awaiting: user response

## Tests

### 1. Resolve the APP-18 concurrency backstop: review whether the finite route adds shared owner/output state or promises arbitrary-interruption behavior beyond the D-06/D-07 process cases.

expected: Record a human decision or an explicit verification specification; keep the backstop unverified unless direct held-out/property evidence is supplied.
result: [pending]

Reason for human review: This is tagged verification: backstop and is non-inferable from symbol presence. No held-out/property test or direct observation establishes the broad boundary claim.

### 2. Resolve the DX-26 concurrency backstop by reviewing the installed discovery and diagnostics wording against the tested process table.

expected: Confirm the surface does not promise arbitrary-interruption or shared-stdout guarantees outside the observed cases, or preserve the unresolved flag.
result: [pending]

Reason for human review: The declared backstop is a scope/claim judgment; automated surface controls cover stated forms and exact outputs, not every implication a reader may infer.

### 3. Resolve the DX-27 concurrency backstop by reviewing the guide's claims about transactional stdout, timing, cleanup and cross-host evidence.

expected: Keep the guide limited to the exact tested local contract and record a human decision for the unresolved backstop.
result: [pending]

Reason for human review: Local receipts cannot infer broad absence of implied guarantees; no held-out claim review or final two-host evidence is in Phase 41 scope.

### 4. Review the unresolved prohibition against presenting this byte-defined wc profile as POSIX, Unicode or locale compatible.

expected: Confirm the current boundary disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow.
result: [pending]

Reason for human review: The README explicitly disclaims POSIX, Unicode and locale compatibility, but the PLAN prohibition is marked unresolved and has no verification tier/descriptor; it cannot be silently cleared.

### 5. Review the unresolved prohibition against describing the inherited pre-release abort-like exception as guaranteed destructor execution on every terminal defect.

expected: Confirm the current exception disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow.
result: [pending]

Reason for human review: The guide and validation scope the exception out, and a named checked-defect control exists, but the PLAN prohibition remains unresolved without verification-tier/descriptor metadata.

## Review material

The [verification report](41-VERIFICATION.md) records the exact flags and
source-backed result. The [utility guide](../../../examples/longest_line/README.md)
is the primary wording to review; its repository path is
`examples/longest_line/README.md`. The finite route and process cases are
specified in [41-CONTEXT.md](41-CONTEXT.md) D-03 through D-07, including the
dated approved SIGPIPE amendment. Installed discovery/diagnostic examples are
at `testdata/phase41/diagnostic-examples.md` and in the existing surface tests.

These are five claim/scope reviews. They are not requests to implement
concurrency, prove universal cleanup, rerun the passing 632-event local
inventory, or start Phase 42. The prior user approval resolves D-07 only;
none of these five items is recorded as passed from that acknowledgment.

## Summary

total: 5
passed: 0
issues: 0
pending: 5
skipped: 0
blocked: 0

## Gaps

No implementation failure was found by canonical verification. Phase 41
remains pending human verification. Final same-source macOS/Linux/full/race
evidence remains Phase 42 work.
