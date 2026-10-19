---
phase: 38-milestone-receipts
verified: 2026-10-19T20:25:30Z
status: human_needed
score: "19/19 observable truths verified"
covered_files:
  - .github/workflows/ci.yml
  - .planning/phases/38-milestone-receipts/38-01-PLAN.md
  - .planning/phases/38-milestone-receipts/38-01-SUMMARY.md
  - .planning/phases/38-milestone-receipts/38-02-PLAN.md
  - .planning/phases/38-milestone-receipts/38-02-SUMMARY.md
  - .planning/phases/38-milestone-receipts/38-03-PLAN.md
  - .planning/phases/38-milestone-receipts/38-03-SUMMARY.md
  - .planning/phases/38-milestone-receipts/38-FREEZE.json
  - .planning/phases/38-milestone-receipts/38-HOST-MACOS.log
  - .planning/phases/38-milestone-receipts/38-HOST-OBSERVATION.md
  - .planning/phases/38-milestone-receipts/38-HOST-RUN.json
  - .planning/phases/38-milestone-receipts/38-HOST-UBUNTU.log
  - .planning/phases/38-milestone-receipts/38-PRE-FREEZE-REVIEW.md
  - .planning/phases/38-milestone-receipts/38-PRE-FREEZE-SECURITY.md
  - .planning/phases/38-milestone-receipts/38-RECEIPT.md
  - .planning/phases/38-milestone-receipts/38-REMOTE-AUTHORIZATION.md
  - .planning/phases/38-milestone-receipts/38-REVIEW.md
  - .planning/phases/38-milestone-receipts/38-SECURITY.md
  - .planning/phases/38-milestone-receipts/38-TRANSITION.md
  - .planning/phases/38-milestone-receipts/38-VALIDATION.md
  - internal/compiler/session/session_phase38_receipts_test.go
  - scripts/check-milestone-binding.sh
  - scripts/verify-phase32.sh
  - testdata/receipts/M007.manifest
covered_digest: "v3:sha256:12b8be925c8333b1ecd3ec93f5b7cc34d4773962bc4bfbaa51b3e9cf9808aede"
behavior_unverified: 0
overrides_applied: 0
flagged_unverified_prohibitions: 1
prohibition_flags:
  - statement: "MUST NOT present hosted receipts as hermetic build, signed provenance, universal language correctness, or physical cleanup evidence beyond their named consumers."
    disposition: unverified
    judge: "Non-authoritative inspection found the claims scoped to named consumers; final human claim review is still recommended."
decision_coverage: "15/15 honored; 0 not honored; no blocking decisions"
human_verification:
  - test: "Review the Phase 38 receipt and transition claim scope against the flagged Plan03 prohibition."
    expected: "Confirm the claims stay within named consumers and do not imply hermetic builds, signed provenance, universal language correctness, or general physical cleanup; correct any overstatement before resolving the flag."
    why_human: "The plan intentionally left this prohibition descriptor-less for judgment-based final claim review; no mechanical pass is defined."
---

# Phase 38: Milestone Receipts Verification Report

**Phase Goal:** After auditing, bind every M007 and earlier pinned native claim to final Ubuntu and macOS receipts, with every pinned case represented per host and no later source drift.  
**Verified:** 2026-10-19T20:25:30Z  
**Status:** human_needed  
**Re-verification:** No — no prior VERIFICATION.md existed.

## Goal Achievement

Current HEAD is `34b2f25205589253b7d17ad31b32a84473b2ec82`. The roadmap has three success criteria; all three and the distinct plan-level truths below are verified. The report remains `human_needed` solely because Plan03 deliberately retains one unresolved, descriptor-less claim-scope prohibition for final human review. This flag is surfaced rather than mechanically passed, converted into a code gap, or silently dropped.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | Final Ubuntu and macOS receipts cover every pinned M007 and earlier program and every pinned case per host. | ✓ VERIFIED | Each retained log reports 106 cases and 17 controls and lists the pinned process programs. Both logs and metadata bind to one successful run/attempt. |
| 2 | The Phase33 generic freeze/receipt gate accepts the exact M007 inventory and final digest, and refuses changed digest or revision. | ✓ VERIFIED | Actual freeze/final commands passed. Named wrong-hosted-head and unstaged-digest-input controls passed. |
| 3 | Final binding follows audit; Phases33–37 have no phase-specific hosted binding; final ingest changes only `.planning`. | ✓ VERIFIED | Actual final candidate `34b2f252…` passes; ingest range from `9381028a…` is planning-only. Historical preparation audit remains correctly bound as preparation, not represented as a new final audit. No earlier phase host receipt was found. |
| 4 | D-01/D-02: M007 explicitly preserves seven M006 programs and 39 inherited case rows while retaining M006’s default producer and generic gates. | ✓ VERIFIED | Manifest contains 106 cases; direct comparison confirms all 39 inherited rows are byte-identical. M007 selection is opt-in. |
| 5 | D-03: CRC fixtures use the real `crc32`/`crc_low` public routes; NUL is a reached direct-dispatch control, never process argv. | ✓ VERIFIED | Explicit manifest consumer/control rows and driver/test wiring; bounded CRC probe passed. |
| 6 | D-04: Pinned helper answers/defects reach selected consumers; unused-Byte and bitwise witnesses are structured evidence. | ✓ VERIFIED | Manifest records structured witnesses and named consumers; both complete host logs contain the expected inventory. |
| 7 | D-05: Hosted selectors cover terminal closure, checked foreign-failure attribution, UTF-8 admission, reason bytes, no-call defects, and compatibility amendments. | ✓ VERIFIED | Manifest names the selector/control inventory; both hosts report all 106 cases and 17 controls. |
| 8 | D-06/D-07: Missing, skipped, empty, partial, unavailable, or malformed evidence refuses; hosted full/race and aggregate jobs remain required; optimization claims stay distinct. | ✓ VERIFIED | Checker delegates generic gates and validates full inventories. Focused refusal controls and workflow wiring are present; authenticated hosted metadata shows the required four jobs and full/race steps succeeded. |
| 9 | D-08/D-09: Freeze followed committed preparation, independent code/security review, scoped verification, and audit; preserved config baseline remains unchanged/unstaged. | ✓ VERIFIED | Freeze binds preparation artifacts and digest. The 18/19 audit with EVD-17 pending is historical preparation evidence. Freeze/final checks pass with config preserved. |
| 10 | Hosted SHA and both log `headsha` values equal the full freeze SHA; digest inputs are clean and post-freeze digest-path changes refuse. | ✓ VERIFIED | Freeze SHA `1058d299827867b21f7ef0edeeda9f47fa7e5e76`, digest `096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a`; both log headers and run metadata agree. Named dirty-input/history controls passed. |
| 11 | Program/control/case inventories are deterministic; host order is immaterial, rows occur once, and duplicate host or mixed run/attempt evidence refuses. | ✓ VERIFIED | Explicit manifest and checker inventory/host validations; authenticated final metadata contains one Linux and one macOS artifact from run/attempt `39305431405/1`, no retry. |
| 12 | Full SHA/digest, decimal tuples, and integer identities retain precision; invalid/overflowing identity values refuse. | ✓ VERIFIED | Checker compares full strings and validates JSON integer ranges without float coercion; source and focused binding/precision controls verify these paths. |
| 13 | D-10: Push/dispatch followed read-only inspection and explicit approval of exact SHA, digest, repository/ref, workflow/inputs, and push scope. | ✓ VERIFIED | Authorization records approval at `2026-10-19T18:46:50.115465Z` for nine commits, 41 paths, and `false` input, followed by execution. |
| 14 | D-11/D-12: One same-freeze successful attempt has both host artifacts, four required jobs, full/race success, and all required cases/controls. | ✓ VERIFIED | Authenticated run `39305431405/1` has four successful jobs and both full/race pairs; artifact IDs `12213746516` and `12213811600`, hashes, and host identities match. No retry. |
| 15 | D-14: At most one same-freeze retry is permitted only for diagnosed transient infrastructure failure; deterministic failure/code fixes do not auto-redispatch. | ✓ VERIFIED | Plan and failure controls specify the bounded retry rule. Selected run is attempt 1 with no retry; dispatch is not an automatic loop. |
| 16 | D-15: Hosted observation does not complete EVD-17; final completion follows copied-byte and final-drift checks. | ✓ VERIFIED | Plans01/02 summaries leave `requirements-completed: []`; Plan03 alone completes EVD-17 after final gates. Final mode was repeated after later commits at current HEAD. |
| 17 | D-12/D-13: Exact raw logs and bounded provenance are durably retained and pass source/run/attempt/inventory/hash checks. | ✓ VERIFIED | Ubuntu: 1,487,714 bytes, SHA-256 `6a2788122acc64d2f7e56d71498eb76242db5bee53ba5ddfa17e7cb076301ea4`. macOS: 1,468,211 bytes, SHA-256 `06c365f249cf1197c58522cdf34d5ec57614103e7d6c7c09d1bbc680b4d4e262`. ZIPs were independently checked as bounded one-member archives; copied bytes match. |
| 18 | D-09/D-15: Actual final planning-only descendant passes ancestry/history and clean digest-worktree checks; config remains unchanged/unstaged. | ✓ VERIFIED | Final gate passed at full candidate `34b2f25205589253b7d17ad31b32a84473b2ec82`; range from ingest base `9381028a6089adf3ddada05bed0da9e217af1ac4` is `.planning` only. |
| 19 | D-14: Missing authority/results or a failed gate leaves EVD-17 pending with a named blocker; failure evidence remains historical. | ✓ VERIFIED | Failure/refusal paths gate lifecycle completion; the selected run has no failure/retry, prior failure observations remain historical, and EVD-17 was completed only after final acceptance. |

**Score:** 19/19 observable truths verified. The one unresolved prohibition is tracked separately and does not count as a failed truth.

## Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `testdata/receipts/M007.manifest` | Process cases, structured witnesses, reached-test inventory | ✓ VERIFIED | 1,052 lines; 106 cases, 17 control roots; 39 M006 rows preserved. |
| `scripts/verify-phase32.sh` | M007 producer and bounded probe | ✓ VERIFIED | Opt-in M007 path; probe is separate from full receipt production. |
| `scripts/check-milestone-binding.sh` | Narrow freeze/run/final binding | ✓ VERIFIED | 572 lines; validates bounded metadata/log identities and delegates generic gates. |
| `internal/compiler/session/session_phase38_receipts_test.go` | Real consumer seam/refusal controls | ✓ VERIFIED | 1,947-line test file; named wrong-head and dirty-input tests passed. |
| `.github/workflows/ci.yml` | Hosted evidence matrix and attempt-specific uploads | ✓ VERIFIED | M007 wired into aggregate; required jobs, full/race, pipefail, and upload error behavior present. |
| `38-FREEZE.json` | Actual source SHA/digest/manifest and preparation evidence | ✓ VERIFIED | Full freeze SHA/digest and preparation links agree. |
| `38-REMOTE-AUTHORIZATION.md`, `38-HOST-OBSERVATION.md` | Exact approval and authenticated run/artifact observations | ✓ VERIFIED | Scope and selected run/attempt recorded. |
| `38-HOST-RUN.json`, both host logs | Bounded provenance and unmodified copied bytes | ✓ VERIFIED | Recorded IDs, sizes, hashes, run, attempt, freeze, and inventories agree. |
| `38-RECEIPT.md` | Final source-bound receipt and evidence limits | ✓ VERIFIED | Names source, run, logs, gates, and explicit claim boundaries. |
| Review/security/validation/transition records | Preparation review, security, final validation and lifecycle | ✓ VERIFIED | Current security: 17/17 secured, 0 open; code review PASS/0 findings; Nyquist 8 tasks/0 gaps; final validation/transition match current receipts. |

SDK artifact queries passed all declared artifacts: Plan01 4/4, Plan02 2/2, Plan03 4/4. Source/use checks also confirm substantive implementation and wiring.

## Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| Driver | M007 manifest | Explicit selection and reached-test inventory | ✓ WIRED | SDK verified; actual logs satisfy inventory. |
| CI | Driver | Evidence aggregate and attempt-specific upload | ✓ WIRED | SDK verified; hosted metadata matches. |
| Binding checker | Generic freeze/receipt checkers | Delegated history and row checks | ✓ WIRED | SDK verified; actual freeze/final commands passed. |
| Freeze record | Remote authorization | Exact source/digest/repository/ref/input/scope | ✓ WIRED (manual) | SDK pattern check cannot prove this documentary link; direct comparison confirms exact approval values. |
| CI | Host observation | Authenticated run/attempt/artifact download | ✓ WIRED (manual) | Direct run/job/artifact identities agree with host-run projection and logs. |
| Host-run metadata | Both logs | Artifact identity and copied length/hash | ✓ WIRED | SDK plus independent byte/hash checks and final gate passed. |
| Receipt | REQUIREMENTS.md | EVD-17 completion after exact-byte/final-HEAD gate | ✓ WIRED (manual) | SDK pattern check cannot prove this lifecycle reference; Plan03 is sole completion owner and actual final gate passed. |

Automated key-link queries passed Plan01 4/4, returned two Plan02 documentary misses and one Plan03 requirements cross-reference miss. These were checked directly and are not disconnected runtime paths.

## Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|---|---|---|---|---|
| Manifest → driver → host logs | Cases, controls, reached tests | Named test consumers and host executions | Yes | ✓ FLOWING |
| Host-run JSON → logs → final checker | Run/attempt, byte count/hash, source SHA | Hosted run and copied artifact bytes | Yes | ✓ FLOWING |
| Final checker → generic gates | Candidate SHA, source digest, receipt inventory | Current Git history/worktree and retained logs | Yes | ✓ FLOWING |

No UI or dynamically rendered data is produced by this phase.

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Wrong hosted revision refuses | `go test ./internal/compiler/session -run '^TestPhase38FinalCandidateControls/wrong-hosted-head$' -count=1 -v -timeout=8s` | Passed, 0.244s | ✓ PASS |
| Dirty digest input refuses | `go test ./internal/compiler/session -run '^TestPhase38FreezeWorktreeControls/unstaged-digest-input$' -count=1 -v -timeout=8s` | Passed, 0.353s | ✓ PASS |
| Actual freeze preparation accepted | `sh scripts/check-milestone-binding.sh freeze .planning/phases/38-milestone-receipts/38-FREEZE.json` | `phase38 freeze-preflight: status=pass` | ✓ PASS |
| Exact retained bytes accepted at current HEAD | `sh scripts/check-milestone-binding.sh final .planning/phases/38-milestone-receipts/38-FREEZE.json .planning/phases/38-milestone-receipts/38-HOST-RUN.json .planning/phases/38-milestone-receipts/38-HOST-UBUNTU.log .planning/phases/38-milestone-receipts/38-HOST-MACOS.log` | `phase38 final: status=pass candidate=34b2f25205589253b7d17ad31b32a84473b2ec82` | ✓ PASS |
| Bounded diagnostic CRC route | `sh scripts/verify-phase32.sh --milestone M007 --probe crc32/check` under SDK 30-second timeout | `phase38 probe result status=pass` | ✓ PASS |

Hosted full/race results are from authenticated run metadata and retained logs. No local full, race, whole-package, whole-producer, broad-matrix or pressure suite was run; `TestPhase33CaptureReadBounded` was not run.

## Probe Execution

| Probe | Command | Result | Status |
|---|---|---|---|
| Bounded M007 CRC probe | `gsd_run run-with-timeout 30 -- env GOCACHE=/tmp/ai-lang-verification-gocache sh scripts/verify-phase32.sh --milestone M007 --probe crc32/check` | Exit 0; pass marker | PASS |

## Requirements Coverage

| Requirement | Source plan | Description | Status | Evidence |
|---|---|---|---|---|
| EVD-17 | 38-01, 38-02, 38-03 | Same-source two-host receipts for pinned programs, bound in the final audited planning-only plan | ✓ SATISFIED | Checked complete after actual retained-byte and final-drift acceptance; only Plan03 claims completion. |

No other Phase38 requirement or orphaned requirement appears in `REQUIREMENTS.md`.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---:|---|---|---|
| — | — | None | — | No unresolved `TBD`, `FIXME`, or `XXX` marker or implementation stub found in changed files. |

Workspace status remains limited to preserved `.planning/config.json`, `.planning/milestone.lock`, and `.planning/research/.cache/`; verification did not modify them.

## Human Verification Required

### Review the retained claim-scope prohibition

**Test:** Review the current claim in `38-RECEIPT.md` and its matching statement in `38-TRANSITION.md` against the unresolved Plan03 prohibition:

> “Current metadata does not sign GitHub provenance or independently attest a hermetic build, universal language correctness, general physical cleanup, human readability or latency distributions. C/Clang/SDK/runtime and authenticated GitHub remain trusted boundaries. Named physical-cleanup controls support their named consumers only.”

**Expected:** Confirm the receipt and transition do not exceed these named evidence limits, or correct any overstatement before resolving the flag.

**Why human:** Plan03 intentionally left this prohibition descriptor-less for final claim review. Independent security and code reviews found the current narrative scoped and reported no overclaim, but there is no mechanical enforcement. Autonomous judgment is non-authoritative; the human-review flag remains visible.

## Gaps Summary

No truth, artifact, or functional link failed. All three roadmap criteria, 16 distinct plan-level truths, and EVD-17 pass on current evidence. The 18/19 preparation audit with EVD-17 pending remains correctly bound as historical preparation. One explicit unresolved claim-scope prohibition requires the human review above. No later Phase38 milestone phase defers an item.

---

_Verified: 2026-10-19T20:25:30Z_  
_Verifier: the agent (gsd-verifier)_
