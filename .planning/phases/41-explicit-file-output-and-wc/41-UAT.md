---
status: complete
phase: 41-explicit-file-output-and-wc
source: [41-VERIFICATION.md]
started: 2026-10-20T22:26:44Z
updated: 2026-12-14T19:09:26.637Z
---

## Current Test

[testing complete]

## Tests

### 1. Resolve the APP-18 concurrency backstop: review whether the finite route adds shared owner/output state or promises arbitrary-interruption behavior beyond the D-06/D-07 process cases.

expected: Record a human decision or an explicit verification specification; keep the backstop unverified unless direct held-out/property evidence is supplied.
result: pass
source: human
decision: "Accept all five (Recommended)" (user, 2026-12-14, answering a question that listed all five boundaries)
evidence: Phase 41 added no threads, locks, signal handlers or atomics; the only new mutable state is the per-process output counter. 320/320 concurrent native and interpreter runs matched independently computed answers (agent probe, 2026-12-14). Guide and surface text promise nothing about interruption or shared stdout.

Reason for human review: This is tagged verification: backstop and is non-inferable from symbol presence. No held-out/property test or direct observation establishes the broad boundary claim.

### 2. Resolve the DX-26 concurrency backstop by reviewing the installed discovery and diagnostics wording against the tested process table.

expected: Confirm the surface does not promise arbitrary-interruption or shared-stdout guarantees outside the observed cases, or preserve the unresolved flag.
result: pass
source: human
decision: "Accept all five (Recommended)" (user, 2026-12-14, answering a question that listed all five boundaries)
evidence: Installed surface and diagnostic examples re-read; TestPhase41InstalledUnitSurface and the two diagnostic tests passed at current source.

Reason for human review: The declared backstop is a scope/claim judgment; automated surface controls cover stated forms and exact outputs, not every implication a reader may infer.

### 3. Resolve the DX-27 concurrency backstop by reviewing the guide's claims about transactional stdout, timing, cleanup and cross-host evidence.

expected: Keep the guide limited to the exact tested local contract and record a human decision for the unresolved backstop.
result: pass
source: human
decision: "Accept all five (Recommended)" (user, 2026-12-14, answering a question that listed all five boundaries)
evidence: TestPhase41WCCleanCheckoutGuide passed; it pins the transactional-stdout, abort-like cleanup and host-matrix disclaimers. The timing disclaimer was read, not pinned.

Reason for human review: Local receipts cannot infer broad absence of implied guarantees; no held-out claim review or final two-host evidence is in Phase 41 scope.

### 4. Review the unresolved prohibition against presenting this byte-defined wc profile as POSIX, Unicode or locale compatible.

expected: Confirm the current boundary disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow.
result: pass
source: human
decision: "Accept all five (Recommended)" (user, 2026-12-14, answering a question that listed all five boundaries)
evidence: Disclaimer present and now pinned with an armed control by cmd/schway/main_phase41_claims_test.go#TestPhase41WCCompatibilityDisclaimer; no compatibility claim found elsewhere.

Reason for human review: The README explicitly disclaims POSIX, Unicode and locale compatibility, but the PLAN prohibition is marked unresolved and has no verification tier/descriptor; it cannot be silently cleared.

### 5. Review the unresolved prohibition against describing the inherited pre-release abort-like exception as guaranteed destructor execution on every terminal defect.

expected: Confirm the current exception disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow.
result: pass
source: human
decision: "Accept all five (Recommended)" (user, 2026-12-14, answering a question that listed all five boundaries)
evidence: Exception stated in the guide (pinned) and diagnostic examples (pinned); no wording found that claims destructor execution on every terminal defect.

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
passed: 5
issues: 0
pending: 0
skipped: 0
blocked: 0

## Repairs found during verification

Repository-wide guard tests that Phase 39-41 focused runs never selected were
failing at HEAD. They are test and bookkeeping drift, not wrong program
behavior. Commit 5ec33472 repaired: unbounded test subprocesses, the emitter
consumer registry, the public route audit, the core convention field set and a
non-command cell in 39-RESEARCH.md. The user then approved one full local
non-race run to find the rest ("Run it once locally").

## Found during the full-suite repair (open)

- Surface text disagrees with the compiler: `product.fields_per_record` omits
  evidence, evidence --validate, explain and format (7 tests fail on this);
  `type:unit`, `statement:write`, `write_*` and `parser.declarations` wording is
  incomplete; `shared_scan_result` publishes the example library's counting as a
  language restriction that `check` does not enforce.
- Misleading diagnostics on correct refusals: assigning to an immutable `let`
  reports the product-form hint; a local `scan` on the Unit route reports only a
  function ID; writes with no projection report `type.scalar_signature`; "each
  declared U64 product field must be projected once" although a subset is accepted.

## Gaps

No implementation failure was found by canonical verification. Phase 41
remains pending human verification. Final same-source macOS/Linux/full/race
evidence remains Phase 42 work.
