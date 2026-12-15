---
gsd_state_version: "1.0"
milestone: M009
milestone_name: Honest Outcomes and Faster Feedback
current_phase: 43
current_phase_name: CI feedback
status: verifying
stopped_at: Completed 43-11-PLAN.md
last_updated: "2026-12-15T18:44:51.137Z"
last_activity: 2026-12-15
last_activity_desc: Phase 43 execution started
state_head: 2e0dffbbcb327fe906bc9c28e39a20a3ed8d31bd
progress:
  total_phases: 4
  completed_phases: 0
  total_plans: 12
  completed_plans: 11
  percent: 0
---

<!-- schway-current:start -->
Current publication identity (2026-09-28): Schway uses the Go module `github.com/szTheory/schway`, the `schway` and `schway-repair` commands, `.schway` source files, `schway.*` and `schway:*` protocol identifiers, and `schway_` and `SCHWAY_` native ABI symbols. Preserve older spellings only where they document historical implementation evidence.
<!-- schway-current:end -->

Historical public repository follow-up (2026-09-30; superseded by the acceptance receipts below): `szTheory/schway` `main` is at
`856790af`. Hosted run `36688618461` passed full Ubuntu/macOS checks, including
both race suites, but both Phase 6 aggregates failed because Phase16 makes the
Phase 4 release fixture refusal-only. Commit `ff3b3052` records that exact
refusal operationally and skips only the superseded Phase 4/5 live-control
greps, while the Go suites validate frozen evidence. Its committed privacy
audit passed with 1,569 public commits, three tags, zero personal home/contact
candidates, and zero unclassified phone/secret candidates. Hosted run
`36696297255` then failed on both hosts because the new lines shifted the
registered `session.go:EmitNative` call from line 2780 to 2784. That row is
updated. Hosted run `36697168016` found a second shifted call in
`session_phase5.go`, from line 25 to 26 due to the new import; both source rows
are updated. Hosted run `36698133810` passed both Go check suites, then both
aggregates exposed the remaining Phase6 conditions: QLT-02's single ratified
machine does not match the hosted runner, and the cleanup injector's Phase 4
fixture hits the explicit Phase16 foreign-call refusal. The aggregate change
keeps D-06-18 observations unratified and names the M004 refusal; it does not
ratify the runner or claim either live control passed. The Go suite remains the
receipt for QLT-02 mutation checks and digest-bound historical emission
evidence. Hosted run `36704285082` then failed the same
`TestPhase6RequiredControlsMatchScript` on both hosts because its parser treats
case patterns beginning with `control:` as identifiers. The runtime branch is
unchanged; its shell globs now begin with `*` so only the actual declared
control list is parsed. Do not run project suites locally.

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-14)

**Core value:** Give AI agents and human reviewers the shortest reliable path
from intent to sound, reproducible evidence without wasting iteration time or
hiding runtime costs.
**Current focus:** Phase 43 — CI feedback

M007 closes EVD-17 with retained39305431405/1 receipts at841a3f28/D096. Earlier M006 receipts retain their historical scope; final closeout checks preserve the M007 binding.

**Checkout location (2026-10-03):** This is the current, canonical `schway`
checkout, renamed from `schway-public`. The active branch is
`phase26-validation`. The original pre-publication checkout, including
its uncommitted planning material and private audit records, is preserved in
the sibling `schway-archive` directory. Keep those private files outside this
Git tree. The directory move does not change source or phase completion. PR #1
is integrated. Phases 22–25 all pass fresh verification. The
`$gsd-new-milestone` route recorded at this 2026-10-01 handoff has since
started M005. Preserve completed UAT and do not replay completed implementation
plans.

**Durable context (survives context clears — read before re-deriving):**

  - **Name decision:** Schway is the chosen public language and project name (2026-09-28). The current source and tools use `github.com/szTheory/schway`, `schway`/`schway-repair`, `.schway`, `schway.*`/`schway:*`, and `schway_`/`SCHWAY_`; earlier commit trees remain historical evidence. The initial isolated publication audit preserved 1,538 original commits, 18 merges, and three milestone tags; later coordinated history cleanup and source updates are recorded in this quick task's chronological plan. The latest full-history audit at `15b3a518` reports 1,573 reachable commits and zero personal home paths, message/contact candidates, and unclassified phone/secret candidates. Hosted run 36705094434 passed both host check suites and evidence aggregates. Hosted run 36707529870 passed Ubuntu/macOS checks and evidence aggregates; Phase 23's current verifier passes 11/11. Phase 24's verifier passes 5/5 at source `ed94ef79`; hosted run 36856048690 passed full/race suites and evidence aggregates on Ubuntu and macOS. No local suite or UAT was rerun for Phase 24 closeout. Phase 25's seven plans are complete; run 36971855722 closes all 18 family/host/lane receipts, and the current goal-backward verifier passes 6/6 truths and 5/5 roadmap criteria. PR #1 is merged with successful final-head CI; all M004 phases now pass fresh verification. M005 planning now supersedes the former `$gsd-new-milestone` next-command pointer. Private audit artifacts remain in the original checkout under this quick task's `audit/` directory.
- `.planning/LANGUAGE-MATURITY.md` — Phase 26 completion snapshot and source-bound
  hosted receipts. Checked addition, `<`/Bool, and scalar loops now run;
  resource/loan back-edge carries remain refused.
- `.planning/PRODUCT-ROADMAP.md` — living capability order and current three
  recommendations. M004 is complete; M005 practical computation is active.
- `.planning/sources/DASHBIT-AI-ERA.md` — critical, source-bound appraisal and
  links to three dormant conditional experiments; it does not change Phase 27
  ownership or the current recommendation order.

- `.planning/STANDING-VERDICTS.md` — already-researched verdicts (deps,
  anti-features, the six dispatch sites, why `-flto` is load-bearing).

- **GSD no-loop rule:** Before repeating a routed command, compare its inputs
  and expected state transition with the previous attempt. Rerun only when the
  evidence, inputs, or requested action changed. If the same blocker remains,
  stop and reconcile the conflicting source or identify the exact owner of the
  required update; do not present the same command as progress. When STATE,
  ROADMAP, and live GSD routing disagree, inspect the structured resolver,
  record the discrepancy in the handoff, and use the next action that advances
  the earliest real blocker. Report what changed and what evidence proves it.
  Before recommending a verification command, inspect the existing UAT and
  VERIFICATION artifacts and the canonical status. If UAT is already complete
  and only the report fingerprint is stale, refresh the verifier report while
  preserving UAT; do not rerun UAT or echo a stale router command. After closing
  a blocker, re-query `init.progress` and update STATE/handoff from its result;
  never carry forward an old next-action pointer.

- **Shift-left verification default:** Turn objective acceptance criteria into
  deterministic checks at the lowest layer that proves the claim: unit, seam,
  smoke, integration, or end-to-end. Put a check in recurring CI when its
  regression value justifies its runtime and maintenance cost. Keep expensive
  measurements bounded to the runs that need them, with a cheaper recurring
  structural or receipt-binding guard when that provides continuing value.
  Target zero human UAT when automated evidence covers the criteria; hand off
  only irreducibly subjective, external, or user-authority decisions.

- **Stale-report route:** A complete UAT and a stale verification fingerprint
  are different states. `$gsd-verify-work` handles UAT and can route back to
  itself when the report is stale; it does not refresh that report. When
  `init.execute-phase N` reports zero incomplete plans, use
  `$gsd-execute-phase N` to resume at the phase gates and verifier without
  replaying plans. Preserve completed UAT, then re-query `init.progress` and
  update this file with the exact next route.

- **Go test cache in this workspace:** The default Go cache path is outside
  the writable sandbox. Prefix Go test commands with
  `GOCACHE=/tmp/ai-lang-verification-gocache`.

## Current Position

Phase: 43 (CI feedback) — EXECUTING
Plan: 7 of 7
Status: Phase complete — ready for verification
Last activity: 2026-12-15 — Phase 43 execution started
Progress: [░░░░░░░░░░] 0%

## M009 Planning

Roadmap created 2026-12-14 from the research synthesis's four-phase order.
Requirements are in [REQUIREMENTS.md](REQUIREMENTS.md), phase detail in
[ROADMAP.md](ROADMAP.md).

| Phase | Name | Requirements |
|-------|------|--------------|
| 43 | CI feedback | CI-01, CI-02, CI-03, CI-04, CI-05 |
| 44 | Honest output and exit status | EMIT-01, OUT-01, OUT-02, OUT-03 |
| 45 | Checked programs build | BLD-01, BLD-02 |
| 46 | Final evidence | EVD-19 |

Phases 43 and 46 need hosted dispatches; pushing and dispatching need the
user's approval at execution time. Phase directories 33–42 stay where they are.
No new language surface or dependency.


## M008 activation — 2026-10-19

The user approved the complete reviewed M008 scope with “yes”, including
activation and Phase 39 planning. [Approved context](research/M008/APPROVED-CONTEXT.md)
retains the decision; canonical [requirements](milestones/vM008-REQUIREMENTS.md) own 14 pending
IDs mapped exactly once across [Phases 39–42](ROADMAP.md). The SDK milestone
switch reset current state. Source libraries own counting; calls remain unary.

Phase 39 planning is complete: two checked plans/six tasks cover scalar
longest_line and bounded file errors. Next execute those plans,
then product/shared scan and separate Unit/wc slices. Target twelve plans,
subject to review before widening; every feature phase ends runnable. No
implementation or hosted evidence is claimed by activation.

All eight M007 raw phase directories, audits, raw host bytes and failed
histories retain their paths/bytes. The conflicting phase-relocation cleanup
was skipped narrowly. Fresh init.progress and roadmap.analyze now report
M008, exactly four phases and next Phase 39; the earlier stale-33 route no
longer controls current milestone progress. Archived lookups retain their
historical limits; no M007 plan or UAT is replayed. z1g/trz/z1s remain dormant
at the source witnesses recorded in the rolling roadmap and approved context.

## M007 Planning

Roadmap created 2026-10-13 from the M007 research synthesis's suggested order.
Phase numbering continues after 32.1. Diagnostics (34) precede bitwise (35);
DX-22's hint set covers only constructs still absent after M007, and the
dynamic-shift-amount refusal lands with BIT-02 in Phase 35 as a registered
`surface.unsupported_*` code, so no hint is rewritten. EVD-17 is its own final
phase (38), run after `/gsd-audit-milestone` and any gap-closure phase it
inserts. Phase 33 is capped at 5 plans; other phases target about 8. No hosted
receipt binding before Phase 38.

| Phase | Name | Requirements | Research |
|-------|------|--------------|----------|
| 33 | Carried Debt, Bounded Capture Read, and Generic Freeze Gate | QLT-13, QLT-14, QLT-15, EVD-16 | Standard (cap 5 plans) |
| 34 | Agent Diagnostics Floor and Surface Manifest | DX-20, DX-21, DX-22, DX-23 | Standard |
| 35 | Bitwise Operators, Literal Shifts, and Hex Literals | BIT-01, BIT-02, BIT-03, BIT-04 | Standard |
| 36 | Scalar Helper Calls | CALL-01, CALL-02 | Moderate |
| 37 | CRC-32 Consumer, Interpreter File Route, and Guide | APP-13, MOD-07, APP-14, DX-24 | Moderate |
| 38 | Milestone Receipts (after audit) | EVD-17 | Standard |

## M006 Planning

Roadmap created 2026-10-10 from the research synthesis's five-phase order, with
one deviation: MOD-06 (second consumer) is owned by Phase 31 instead of
Phase 30, because its library-mutation control flips the `checksum`
application's output and both consumers need the Phase 31 path input.

| Phase | Name | Requirements | Research |
|-------|------|--------------|----------|
| 28 | Exit Classes, Verify Report, and Entry Pruning | DX-17, DX-18, EVD-13 | Standard |
| 29 | Byte Views and the Adler-32 Library | BYTE-01, BYTE-02, BYTE-03, APP-10 | Spike first |
| 30 | Local Modules | MOD-03, MOD-04, MOD-05 | Deeper research + spike |
| 31 | Bounded File Checksum and Second Consumer | APP-11, APP-12, MOD-06, EVD-14 | Moderate |
| 32 | Clean-Checkout Guide and Final Receipts | DX-19, EVD-15 | Standard |

Carry-over: W2/W3/N3 → Phase 28 (DX-17), N1 → Phase 28 (EVD-13), N2 → last
plan of Phase 32 (EVD-15). N4, R1b, and the D-27.1-10 dispositions stay
tracked but unscheduled.

## M005 Planning

The user approved nine M005 requirements on 2026-10-02. Phase 26 owns U64-01,
FLOW-01, FLOW-02, and APP-07, delivering caller-run `sum_to_n`. Phase 27 owns
U64-02, APP-08, APP-09, EVD-12, and DX-16, delivering FizzBuzz and the complete
cross-program evidence and documentation contract. The comparison/Bool subset
needed by `sum_to_n` starts in Phase 26; U64-02 closes only when remainder and
zero-divisor behavior are present in Phase 27. Every phase has a runnable
witness. At roadmap approval, the next action was `$gsd-plan-phase 26`; Phase 26
execution and goal verification are now complete. The dated handoff below
records the current command.

M005 research inspected source and prior receipts but ran no new tests or
native checks. The M004 Phase 25 dual-host receipt is historical evidence at
its recorded revision; M005 will need its own macOS/Linux native evidence.
Resource/loan loop back edges remain refused. Keep the Go standard library,
existing interpreter, C17/Clang emitter, and application runner.

Planning-complete amendment — 2026-10-02 (historical): Phase 26 has five committed plans in
four waves. After clearing context, run `$gsd-execute-phase 26`. After Phase 26
execution and verification, continue with `$gsd-discuss-phase 27`.

## M003 Closeout (archived)

M003 shipped on 2026-09-26: Phases 14–20, 7 phases, 85 plans, 114 tasks, and
33/33 requirements with all seven phase verifications passing. The audit status
is `tech_debt`, with partial Nyquist coverage in Phases 14, 17, and 18 and four
open unowned debt items within the five-item cap. Phase 21 is the provisional
M004 follow-on and is now filed under `.planning/milestones/M004-phases/`,
outside M003's outgoing cleanup. The user chose to skip quick-task archival;
completed quick tasks remain under `.planning/quick/`.

- Full phase history: `.planning/milestones/M003-phases/`
- Roadmap: `.planning/milestones/M003-ROADMAP.md`
- Requirements: `.planning/milestones/M003-REQUIREMENTS.md`
- Audit: `.planning/milestones/M003-MILESTONE-AUDIT.md`

## M004 Handoff

M004 opened 2026-09-27 under the user's explicit authorization to apply the
second specialist review automatically. The SDK switched STATE/state.json from
M003 to M004; outgoing phase cleanup found zero physical phase directories.
New phases start at 22. Phase 21 remains completed, archived prework with six
plans and seven preserved UAT cases; do not replay it.

The accepted scope is a single-run native application boundary, a real live
foreign allocation owned through Schway, acquisition-based obligations and
per-operation contracts, transfer/error cleanup, and bounded shared/exclusive
read-copy pointers with no additional alias attributes. Arithmetic/loops and
FizzBuzz move to the following milestone. See PROJECT and PRODUCT-ROADMAP.

Phase 21's archive is
`.planning/milestones/M004-phases/21-native-emission-ownership-and-resource-discharge-m004/`.
Its historical verification passed 6/6 at its recorded revision. This kickoff
amends the D-12-43 debt disposition and historical Phase 16 ownership guard;
those inputs occur in archived Phase 16/21 fingerprints. Their receipts remain
historical, not freshly verified at this revision. Focused planning/debt checks
are separate evidence; completed UAT is preserved.

D-12-43's Phase 18 wrong-slot witness is now reflected in the authored debt and
canonical generated view. Current qualified unowned debt is three:
D-10-C04, D-14-46, D-14-47. M003's four-item closeout count remains historical.

The final roadmap assigns all 24 pending requirements exactly once across
Phases 22–25: application execution, live local allocation, call/error transfer,
and separate pointer successors plus the integrated utility. Each has a public
source/input/output witness and five observable success criteria. Local native
cleanup proof is required in Phase 23, with transfer/error controls in Phase 24;
the Phase 25 coverage owner does not defer family evidence. No production
implementation or new runtime verification occurred during roadmap creation.

### Kickoff routing snapshot — 2026-09-27 (historical)

Next command: After hosted Ubuntu CI receipt at c50430d or later: $gsd-execute-phase 23 (verifier-only; no plan or UAT replay).
Context-clear handoff: Phase 22's `22-CONTEXT.md` now captures the approved
decisions and explicitly requires the milestone research and living roadmap.
`init.plan-phase 22` must discover that context before planning. The just-finished
work was M004 kickoff/requirements/roadmap; Phase 21 remains the latest completed
implementation phase. Phase 22 has no plans yet. After its plans and checks
complete, proceed to `$gsd-execute-phase 22`.
Routing checked after creating the four empty phase directories: `init.progress`
reports M004, four unstarted phases and next phase 22; `state.validate --strict`
passes. The canonical state-contract publisher reports `plan phase 22` through
`/gsd:progress --next`. No implementation plan or completion is implied.
The installed resolver may not identify latest completed `M00x` milestones;
M003 is the shipped predecessor and Phase 21 is archived M004 prework. Do not
reset numbering or infer that archived Phase 21 must run again.

### Planning-complete amendment — 2026-09-27 (current route)

This dated amendment supersedes the kickoff snapshot's next-command pointer.
Phase 22 planning is complete, and plans 22-01, 22-02, and 22-03 are committed
under `.planning/phases/22-native-application-build-and-single-execution/`.
Phase 22 is ready to execute. The exact next command is `$gsd-execute-phase 22`.
Phase 21 remains the last completed implementation phase; its archived prework
is complete and must not be replayed.

## M002 Phase Map

| Phase | Name | Requirements | Status |
|-------|------|--------------|--------|
| 07 | Calls, Signatures, and Call-Graph Refusal | 5 | Complete |
| 08 | Interprocedural Loan Liveness in `check` | 2 | Complete |
| 09 | Peer Re-Derivation and D-03-02 Closure | 6 | Complete |
| 10 | Trusted Interprocedural Oracle | 6 | Complete |
| 11 | Multi-Function Native Emission and Equivalence | 7 | Complete |
| 12 | `Result` Payloads | 2 | Complete |
| 13 | Agent Loop for Interprocedural Defects | 3 | Complete (DX-06/DX-07 partial) |

Phase numbering continues from M001 (which ended at Phase 06). Numbering continues
into M003 — never restart at 01. Full detail: `.planning/milestones/M002-ROADMAP.md`;
execution artifacts in `.planning/milestones/M002-phases/`.

## Performance Metrics

**Velocity:**

- Total plans completed: 359
- Average duration: 11 min
- Total execution time: 105 min

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01–20 (archived aggregate) | 181 | - | - |
| 21 | 6 | - | - |
| 22 | 3 | - | - |
| 23 | 7 | - | - |
| 24 | 3 | - | - |
| 25 | 7 | - | - |
| 26 | 5 | - | - |
| 27 | 10 | - | - |
| 27.1 | 3 | - | - |
| 27.2 | 3 | - | - |
| 27.3 | 4 | - | - |
| 28 | 8 | - | - |
| 29 | 13 | - | - |
| 30 | 10 | - | - |
| 31 | 10 | - | - |
| 32 | 11 | - | - |
| 32.1 | 11 | - | - |
| 33 | 5 | - | - |
| 34 | 8 | - | - |
| 35 | 8 | - | - |
| 36 | 8 | - | - |
| 37 | 9 | - | - |
| 37.1 | 4 | - | - |
| 37.2 | 5 | - | - |
| 38 | 3 | - | - |
| 39 | 2 | - | - |
| 40 | 5 | - | - |
| 41 | 5 | - | - |
| 42 | 2 | - | - |

The archived aggregate preserves the cumulative project total. The detailed
rows above are the M004 subset; do not recompute the project total from that
subset alone.
**Per-Plan Metrics:**

| Plan | Duration | Tasks | Files |
|------|----------|-------|-------|
| Phase 01 P01 | 10 min | 3 tasks | 18 files |
| Phase 01 P02 | 4 min | 3 tasks | 9 files |
| Phase 01 P03 | 16 min | 3 tasks | 14 files |
| Phase 02 P01 | 10 min | 2 tasks | 14 files |
| Phase 02 P02 | 9 min | 3 tasks | 6 files |
| Phase 02 P03 | 12 min | 2 tasks | 8 files |
| Phase 02 P04 | 13 min | 2 tasks | 4 files |
| Phase 02 P05 | 12min | 2 tasks | 8 files |
| Phase 02 P06 | 10 min | 2 tasks | 9 files |
| Phase 02 P07 | 9 min | 2 tasks | 8 files |
| Phase 03 P01 | 95 min | 3 tasks | 19 files |
| Phase 03 P02 | 70 min | 3 tasks | 26 files |
| Phase 03 P06 | 70 min | 3 tasks | 17 files |
| Phase 03 P03 | 100 min | 3 tasks | 6 files |
| Phase 03 P04 | 95 min | 3 tasks | 7 files |
| Phase 03 P05 | 95 min | 3 tasks | 7 files |
| Phase 03-borrowed-views-and-cfg-lifetimes P07 | 130min | 3 tasks | 13 files |
| Phase 03 P08 | 11 min | 2 tasks | 4 files |
| Phase 03 P09 | 22 min | 3 tasks | 8 files |
| Phase 03 P10 | 45 min | 3 tasks | 9 files |
| Phase 04 P01 | ~5h | 4 tasks | 25 files |
| Phase 04 P02 | 3h | 3 tasks | 16 files |
| Phase 04 P03 | ~2h | 3 tasks | 15 files |
| Phase 04 P04 | ~2h | 3 tasks | 19 files |
| Phase 04-fallible-resources-and-c-boundary P05 | ~2h | 3 tasks | 11 files |
| Phase 04 P06 | ~2h | 3 tasks | 9 files |
| Phase 04 P07 | 55 min | 3 tasks | 7 files |
| Phase 04 P08 | 30 min | 3 tasks | 3 files |
| Phase 04 P09 | 25 min | 2 tasks | 2 files |
| Phase 04 P10 | 20min | 2 tasks | 3 files |
| Phase 04 P11 | 35 min | 2 tasks | 3 files |
| Phase 04 P12 | 45min | 3 tasks | 5 files |
| Phase 04 P13 | 30 min | 4 tasks | 10 files |
| Phase 05 P01 | 110 min | 3 tasks | 8 files |
| Phase 05 P02 | ~70min | 3 tasks | 3 files |
| Phase 05 P03 | 35 min | 3 tasks | 2 files |
| Phase 05 P04 | 90 min | 3 tasks | 8 files |
| Phase 05 P05 | ~140min | 3 tasks | 8 files |
| Phase 05 P06 | 75 min | 3 tasks | 5 files |
| Phase 05 P07 | 180 min | 3 tasks | 4 files |
| Phase 05 P08 | 95min | 3 tasks | 13 files |
| Phase 05 P09 | 36min | 3 tasks | 6 files |
| Phase 05 P10 | ~110min | 3 tasks | 4 files |
| Phase 05 P11 | 45min | 3 tasks | 3 files |
| Phase 05 P12 | 95min | 3 tasks | 8 files |
| Phase 05 P13 | ~50min | 2 tasks | 5 files |
| Phase 05 P14 | ~35 min (continuation) | 3 tasks | 5 files |
| Phase 06-agent-feedback-and-performance-ratification P01 | 40min | 3 tasks | 3 files |
| Phase 06 P02 | 55 min | 3 tasks | 6 files |
| Phase 06-agent-feedback-and-performance-ratification P04 | 55 min | 3 tasks | 4 files |
| Phase 06 P08 | 35min | 3 tasks | 4 files |
| Phase 06-agent-feedback-and-performance-ratification P11 | 18 min | 3 tasks | 3 files |
| Phase 06-agent-feedback-and-performance-ratification P03 | 70min | 3 tasks | 4 files |
| Phase 06 P05 | 55min | 3 tasks | 4 files |
| Phase 06 P12 | ~35 min | 3 tasks | 13 files |
| Phase 06 P06 | 65min | 3 tasks | 8 files |
| Phase 06 P13 | 55min | 3 tasks | 6 files |
| Phase 06 P07 | 95min | 3 tasks | 8 files |
| Phase 06-agent-feedback-and-performance-ratification P14 | 50 min | 3 tasks | 11 files |
| Phase 06 P09 | 55min | 3 tasks | 4 files |
| Phase 06 P10 | 55min | 3 tasks | 9 files |
| Phase 06 P15 | ~40 min | 3 tasks | 12 files |
| Phase 07 P01 | 55min | 3 tasks | 8 files |
| Phase 07 P02 | 90 min | 3 tasks | 11 files |
| Phase 07 P03 | 55 min | 3 tasks | 16 files |
| Phase 07 P04 | ~70 min | 3 tasks | 14 files |
| Phase 07 P05 | ~140min | 3 tasks | 10 files |
| Phase 07 P06 | 95min | 3 tasks | 12 files |
| Phase 07 P07 | 150 min | 3 tasks | 13 files |
| Phase 07 P08 | 64min | 2 tasks | 11 files |
| Phase 07 P09 | 90 min | 4 tasks | 11 files |
| Phase 07 P10 | 105min | 3 tasks | 9 files |
| Phase 07 P11 | 90 min | 3 tasks | 12 files |
| Phase 07 P12 | 55min | 3 tasks | 12 files |
| Phase 08 P01 | ~33min | 3 tasks | 5 files |
| Phase 08 P02 | ~50 min | 3 tasks | 2 files |
| Phase 08 P03 | 30 min | 3 tasks | 12 files |
| Phase 08 P04 | ~55min | 3 tasks | 3 files |
| Phase 08 P05 | 65min | 3 tasks | 8 files |
| Phase 08 P06 | ~45min | 3 tasks | 4 files |
| Phase 09 P01 | 33min | 3 tasks | 9 files |
| Phase 09 P02 | 45min | 3 tasks | 7 files |
| Phase 09 P03 | 55min | 3 tasks | 5 files |
| Phase 09 P04 | 55min | 3 tasks | 2 files |
| Phase 09 P05 | 55min | 3 tasks | 3 files |
| Phase 09 P07 | 55min | 3 tasks | 2 files |
| Phase 09 P06 | 50min | 3 tasks | 7 files |
| Phase 09 P09 | ~5h | 4 tasks | 10 files |
| Phase 09 P10 | 50min | 3 tasks | 5 files |
| Phase 10-trusted-interprocedural-oracle P01 | 55 min | 3 tasks | 4 files |
| Phase 10 P02 | 95min | 3 tasks | 11 files |
| Phase 10-trusted-interprocedural-oracle P03 | 100min | 3 tasks | 10 files |
| Phase 10-trusted-interprocedural-oracle P04 | 45min | 3 tasks | 3 files |
| Phase 10 P05 | 85 min | 2 tasks | 5 files |
| Phase 10-trusted-interprocedural-oracle P06 | 40min | 3 tasks | 4 files |
| Phase 10-trusted-interprocedural-oracle P07 | 65 min | 3 tasks | 6 files |
| Phase 10 P08 | 140min | 3 tasks | 5 files |
| Phase 10-trusted-interprocedural-oracle P09 | 70min | 3 tasks | 9 files |
| Phase 11 P01 | 25 min | 3 tasks | 3 files |
| Phase 11 P02 | 55min | 3 tasks | 3 files |
| Phase 11 P03 | 70 min | 3 tasks | 13 files |
| Phase 11-multi-function-native-emission-and-interprocedural-equivalen P04 | 95min | 3 tasks | 9 files |
| Phase 11 P05 | 100min | 3 tasks | 12 files |
| Phase 11 P06 | 105min | 3 tasks | 4 files |
| Phase 11 P08 | 70min | 3 tasks | 6 files |
| Phase 11 P07 | 45 min | 3 tasks | 7 files |
| Phase 11-multi-function-native-emission-and-interprocedural-equivalen P09 | 65min | 3 tasks | 6 files |
| Phase 12 P01 | 38 min | 3 tasks | 3 files |
| Phase 12 P02 | 95min | 3 tasks | 13 files |
| Phase 12 P03 | 130min | 3 tasks | 11 files |
| Phase 12 P04 | 24 min | 3 tasks | 9 files |
| Phase 12-result-payloads P05 | 55min | 3 tasks | 6 files |
| Phase 12-result-payloads P06 | 35 min | 3 tasks | 3 files |
| Phase 12-result-payloads P07 | 45min | 3 tasks | 6 files |
| Phase 12 P08 | 25 min | 3 tasks | 1 files |
| Phase 13-agent-loop-for-interprocedural-defects P01 | 27 min | 3 tasks | 7 files |
| Phase 13 P02 | 58min | 3 tasks | 2 files |
| Phase 13 P03 | 62min | 3 tasks | 5 files |
| Phase 13 P04 | 60min | 3 tasks | 12 files |
| Phase 13 P05 | 55min | 3 tasks | 5 files |
| Phase 13 P06 | 95min | 3 tasks | 8 files |
| Phase 13 P07 | ~25min active | 3 tasks | 5 files |
| Phase 14 P01 | 15min | 3 tasks | 1 files |
| Phase 14 P02 | 15 min | 3 tasks | 17 files |
| Phase 14 P03 | 9 min | 3 tasks | 2 files |
| Phase 14-evidence-instrument-and-honest-scoping P04 | 6 min | 3 tasks | 14 files |
| Phase 14 P05 | 55min | 3 tasks | 4 files |
| Phase 14 P06 | 55min | 3 tasks | 1 files |
| Phase 14-evidence-instrument-and-honest-scoping P07 | 26 min | 4 tasks | 19 files |
| Phase 14-evidence-instrument-and-honest-scoping P08 | 9 min | 3 tasks | 5 files |
| Phase 14 P09 | 385min | 3 tasks | 20 files |
| Phase 14 P11 | 40min | 3 tasks | 7 files |
| Phase 14 P13 | 15min | 2 tasks | 1 files |
| Phase 14 P12 | 55min | 3 tasks | 4 files |
| Phase 16 P01 | 2 min | 2 tasks | 3 files |
| Phase 16 P04 | 2 min | 2 tasks | 2 files |
| Phase 16-branch-match-emitter-port P02 | 8m 26s | 2 tasks | 3 files |
| Phase 16 P05 | 3 min | 1 tasks | 1 files |
| Phase 16-branch-match-emitter-port P03 | 4min | 2 tasks | 2 files |
| Phase 16-branch-match-emitter-port P06 | 12 min | 2 tasks | 6 files |
| Phase 16-branch-match-emitter-port P15 | ~15 min | 2 tasks | 2 files |
| Phase 16 P19 | 15 min | 2 tasks | 2 files |
| Phase 16 P20 | 9 min | 1 tasks | 1 files |
| Phase 16 P18 | 50min | 2 tasks | 5 files |
| Phase 16 P17 | 12min | 2 tasks | 3 files |
| Phase 16 P16 | 4min | 1 tasks | 5 files |
| Phase 16 P21 | 20 min | 2 tasks | 6 files |
| Phase 18 P1 | 15min | 3 tasks | 6 files |
| Phase 18 P2 | 31min | 2 tasks | 11 files |
| Phase 18 P03 | 23min | 2 tasks | 4 files |
| Phase 18 P4 | 35m | 3 tasks | 11 files |
| Phase 18 P5 | 24min | 3 tasks | 9 files |
| Phase 18 P6 | 11min | 3 tasks | 6 files |
| Phase 18 P07 | 3m | 2 tasks | 2 files |
| Phase 18 P08 | 64m | 2 tasks | 2 files |
| Phase 19 P02 | 4min | 2 tasks | 4 files |
| Phase 19 P03 | 9min | 2 tasks | 8 files |
| Phase 19 P4 | 10m | 2 tasks | 7 files |
| Phase 19 P05 | 13min | 2 tasks | 8 files |
| Phase 19 P6 | 9min | 2 tasks | 5 files |
| Phase 19 P07 | 17 | 2 tasks | 7 files |
| Phase 20 P01 | 5min | 2 tasks | 3 files |
| Phase 18 P09 | 63min | 2 tasks | 12 files |
| Phase 21 P01 | 4min | 2 tasks | 2 files |
| Phase 21 P02 | 11 | 2 tasks | 10 files |
| Phase 21 P03 | 10 | 3 tasks | 2 files |
| Phase 18 P10 | 8min | 2 tasks | 4 files |
| Phase 23 P23-01 | 25min | 2 tasks | 16 files |
| Phase 23 P23-02 | 17min | 2 tasks | 6 files |
| Phase 23 P23-03 | 13min | 2 tasks | 5 files |
| Phase 23 P23-04 | 76min | 2 tasks | 6 files |
| Phase 23 P23-05 | 209min | 2 tasks | 6 files |
| Phase 23 P23-06 | 3h | 2 tasks | 9 files |
| Phase 23 P23-07 | 2h 1m | 2 tasks | 12 files |
| Phase 24 P01 | 200min | 3 tasks | 17 files |
| Phase 24 P02 | 41min | 3 tasks | 15 files |
| Phase 25 P01 | 12m | 2 tasks | 6 files |
| Phase 25 P2 | 13min | 2 tasks | 5 files |
| Phase 25 P3 | 45m | 2 tasks | 10 files |
| Phase 25 P4 | 52min | 2 tasks | 10 files |
| Phase 25 P05 | 219m | 1 tasks | 10 files |
| Phase 25 P07 | 7min | 2 tasks | 5 files |
| Phase 26 P1 | 100min | 2 tasks | 17 files |
| Phase 26 P02 | 93 min | 2 tasks | 11 files |
| Phase 26 P03 | 31min | 2 tasks | 9 files |
| Phase 26 P04 | 90min | 2 tasks | 24 files |
| Phase 26 P5 | 217 | 2 tasks | 14 files |
| Phase 27 P01 | 40 min | 2 tasks | 7 files |
| Phase 27 P02 | 30 min | 2 tasks | 6 files |
| Phase 27 P03 | 8 min | 2 tasks | 7 files |
| Phase 27 P04 | 38min | 2 tasks | 7 files |
| Phase 27 P05 | 38min | 2 tasks | 10 files |
| Phase 27 P06 | 11min | 2 tasks | 6 files |
| Phase 27 P07 | 43m | 2 tasks | 10 files |
| Phase 27 P08 | 34m | 2 tasks | 11 files |
| Phase 27 P09 | 25min | 2 tasks | 4 files |
| Phase 27 P10 | 95min | 2 tasks | 14 files |
| Phase 27.1 P01 | 25 min | 3 tasks | 5 files |
| Phase 27.1 P02 | 15 min | 3 tasks | 8 files |
| Phase 27.2 P01 | 25 min | 3 tasks | 8 files |
| Phase 27.2 P02 | 20 min | 2 tasks | 3 files |
| Phase 27.3 P01 | 25 min | 3 tasks | 7 files |
| Phase 27.3 P02 | 15 min | 3 tasks | 6 files |
| Phase 27.3 P03 | 10 min | 2 tasks | 3 files |
| Phase 28 P01 | 30min | 2 tasks | 3 files |
| Phase 28 P02 | 25min | 3 tasks | 14 files |
| Phase 28 P03 | 20min | 3 tasks | 7 files |
| Phase 28 P04 | 45min | 2 tasks | 13 files |
| Phase 28 P05 | 25min | 2 tasks | 10 files |
| Phase 28 P06 | 25min | 3 tasks | 9 files |
| Phase 28 P07 | 20min | 3 tasks | 10 files |
| Phase 29 P00 | 35 min | 2 tasks | 15 files |
| Phase 29 P01 | 25min | 2 tasks | 6 files |
| Phase 29 P02 | 15min | 2 tasks | 5 files |
| Phase 29 P03 | 60min | 3 tasks | 10 files |
| Phase 29 P04 | 20 min | 2 tasks | 7 files |
| Phase 29 P05 | 10 min | 2 tasks | 6 files |
| Phase 29 P06 | 40 min | 3 tasks | 15 files |
| Phase 29 P07 | 40 min | 3 tasks | 9 files |
| Phase 29 P08 | 15 min | 2 tasks | 2 files |
| Phase 29 P09 | 35 min | 3 tasks | 10 files |
| Phase 29 P10 | 25min | 3 tasks | 9 files |
| Phase 29 P11 | 15min | 2 tasks | 4 files |
| Phase 29 P12 | n/a (checkpointed) | 3 tasks | 6 files |
| Phase 30 P00 | 40 min | 3 tasks | 11 files |
| Phase 30 P01 | 22 min | 3 tasks | 7 files |
| Phase 30 P02 | 8 min | 2 tasks | 9 files |
| Phase 30 P03 | 25 min | 3 tasks | 9 files |
| Phase 30 P05 | 20 min | 3 tasks | 4 files |
| Phase 30 P04 | 20 min | 3 tasks | 7 files |
| Phase 30 P06 | 25 min | 3 tasks | 9 files |
| Phase 30 P07 | 20 min | 2 tasks | 3 files |
| Phase 30 P08 | 26 min | 3 tasks | 17 files |
| Phase 30 P09 | 38 min | 3 tasks | 12 files |
| Phase 31 P00 | 15min | 2 tasks | 13 files |
| Phase 31 P01 | 60min | 2 tasks | 16 files |
| Phase 31 P02 | 15m | 2 tasks | 3 files |
| Phase 31 P03 | 25min | 2 tasks | 8 files |
| Phase 31 P05 | 25m | 3 tasks | 7 files |
| Phase 31 P04 | 20min | 3 tasks | 2 files |
| Phase 31 P06 | 25min | 3 tasks | 8 files |
| Phase 31 P07 | ~25min | 3 tasks | 6 files |
| Phase 31 P08 | 25min | 3 tasks | 4 files |
| Phase 31 P09 | 20min | 3 tasks | 7 files |
| Phase 32 P01 | 20 min | 2 tasks | 4 files |
| Phase 32 P02 | 10min | 2 tasks | 3 files |
| Phase 32 P03 | 35min | 3 tasks | 12 files |
| Phase 32 P04 | 20min | 2 tasks | 2 files |
| Phase 32 P05 | 25min | 2 tasks | 2 files |
| Phase 32 P06 | 25 min | 2 tasks | 2 files |
| Phase 32 P07 | 8 min | 2 tasks | 1 files |
| Phase 32 P08 | 4 min | 2 tasks | 4 files |
| Phase 32 P09 | 15min | 3 tasks | 4 files |
| Phase 32 P11 | 20min | 2 tasks | 9 files |
| Phase 32.1 P01 | 5 min | 2 tasks | 3 files |
| Phase 32.1 P02 | 25 min | 3 tasks | 11 files |
| Phase 32.1 P03 | 12min | 2 tasks | 3 files |
| Phase 32.1 P04 | 20 min | 2 tasks | 4 files |
| Phase 32.1 P05 | 15min | 2 tasks | 2 files |
| Phase 32.1 P06 | 20min | 3 tasks | 9 files |
| Phase 32.1 P07 | 25min | 3 tasks | 5 files |
| Phase 32.1 P08 | 10min | 2 tasks | 9 files |
| Phase 32.1 P09 | 15min | 2 tasks | 1 files |
| Phase 33 P01 | 5min | 3 tasks | 10 files |
| Phase 33 P02 | 11min | 3 tasks | 10 files |
| Phase 33 P03 | 20min | 3 tasks | 7 files |
| Phase 33 P04 | 12min | 3 tasks | 11 files |
| Phase 33 P05 | 18min | 3 tasks | 16 files |
| Phase 34 P01 | 13 min | 3 tasks | 7 files |
| Phase 34 P02 | 19 min | 3 tasks | 24 files |
| Phase 34 P03 | 14 min | 2 tasks | 13 files |
| Phase 34 P04 | 16 min | 2 tasks | 13 files |
| Phase 34 P05 | 35m | 3 tasks | 43 files |
| Phase 34 P6 | 15min | 3 tasks | 32 files |
| Phase 34 P07 | 33min | 3 tasks | 40 files |
| Phase 34 P08 | 32min | 3 tasks | 23 files |
| Phase 35 P01 | 24 min | 2 tasks | 5 files |
| Phase 35 P2 | 22min | 3 tasks | 13 files |
| Phase 35 P03 | 11 min | 3 tasks | 6 files |
| Phase 35 P4 | 1h 04m | 3 tasks | 4 files |
| Phase 35 P05 | 8m | 3 tasks | 9 files |
| Phase 35 P06 | 37min | 2 tasks | 9 files |
| Phase 35 P7 | 20min | 3 tasks | 9 files |
| Phase 35 P08 | 16min | 3 tasks | 9 files |
| Phase 36 P01 | 9min | 2 tasks | 3 files |
| Phase 36 P2 | 23min | 3 tasks | 7 files |
| Phase 36 P03 | 22m | 3 tasks | 7 files |
| Phase 36 P04 | 27min | 3 tasks | 4 files |
| Phase 36 P05 | 28m | 3 tasks | 9 files |
| Phase 36 P06 | 38min | 3 tasks | 13 files |
| Phase 36 P07 | 35min | 2 tasks | 9 files |
| Phase 36 P08 | not recorded | 2 tasks | 3 files |
| Phase 37 P01 | 21min | 3 tasks | 18 files |
| Phase 37 P02 | 20min | 2 tasks | 12 files |
| Phase 37 P03 | 18min | 2 tasks | 5 files |
| Phase 37 P04 | 11m | 2 tasks | 4 files |
| Phase 37 P5 | 7min | 2 tasks | 4 files |
| Phase 37 P06 | 13min | 2 tasks | 3 files |
| Phase 37 P07 | 14m | 3 tasks | 12 files |
| Phase 37 P08 | 24min | 3 tasks | 8 files |
| Phase 37 P09 | 21min | 2 tasks | 9 files |
| Phase 37.1 P01 | 33 | 3 tasks | 6 files |
| Phase 37.1 P02 | 18m 32s | 2 tasks | 7 files |
| Phase 37.1 P03 | 42m | 2 tasks | 9 files |
| Phase 37.1-close-gap-legacy-terminal-outcomes P04 | 47m | 3 tasks | 9 files |
| Phase 37.2 P01 | 4min | 2 tasks | 5 files |
| Phase 37.2 P02 | 13min | 3 tasks | 9 files |
| Phase 37.2 P03 | 14min | 3 tasks | 14 files |
| Phase 37.2 P04 | 22min | 3 tasks | 6 files |
| Phase 37.2 P05 | 205min | 3 tasks | 13 files |
| Phase 37.2 P04 | 15min | 3 tasks | 6 files |
| Phase 39 P01 | 10 min | 3 tasks | 11 files |
| Phase 39 P02 | 14min | 3 tasks | 7 files |
| Phase 40 P01 | 51m | 3 tasks | 36 files |
| Phase 40 P02 | 24m | 2 tasks | 23 files |
| Phase 40 P03 | 45m | 3 tasks | 25 files |
| Phase 40 P04 | 55m | 3 tasks | 37 files |
| Phase 40 P5 | 11min | 3 tasks | 10 files |
| Phase 41 P01 | 40m | 3 tasks | 24 files |
| Phase 41 P41-02 | 46 min | 3 tasks | 26 files |
| Phase 41 P03 | 41min | 3 tasks | 15 files |
| Phase 41 P04 | 21m | 3 tasks | 16 files |
| Phase 41 P05 | 5 min | 3 tasks | 11 files |
| Phase 42 P01 | 28min | 3 tasks | 24 files |
| Phase 43 P01 | 40min | 3 tasks | 3 files |
| Phase 43 P02 | approx 1h | 3 tasks | 3 files |
| Phase 43 P03 | 25min | 3 tasks | 6 files |
| Phase 43 P04 | 15min | 2 tasks | 5 files |
| Phase 43 P05 | 40min | 3 tasks | 8 files |
| Phase 43 P06 | 150min | 3 tasks | 8 files |
| Phase 43 P07 | 95m | 3 tasks | 4 files |
| Phase 43 P08 | 5min | 2 tasks | 1 files |
| Phase 43 P09 | 25min | 2 tasks | 6 files |
| Phase 43 P10 | 20min | 2 tasks | 3 files |
| Phase 43 P11 | 45min | 2 tasks | 5 files |

## Accumulated Context

Historical decisions and blocker records below retain their dated scope.
Current M007 blockers are resolved; the two summary metadata limitations and
prior inherited debt retain the explicit final-audit dispositions.

### Decisions

Full decision log lives in PROJECT.md (Key Decisions) and the provenance-rich
`wiki/` research ledger. Per-phase decisions from M001 are archived with their
phase artifacts under `.planning/milestones/M001-phases/`.

Standing architectural commitments carried into M002:

- Vertical source-to-native slices, not layered compiler construction.
- Go 1.24 stdlib for Stage 0; readable C17 through Clang as the reversible
  native path.

- The deterministic interpreter is the semantic oracle.
- Syntax stays provisional; stable typed-core, diagnostic, and evidence
  identities are the asset.

- Trust-crossing facts are re-derived independently (`corevalidate`,
  `originvalidate`), never trusted from the producer.

**Phase 22 decisions (2026-09-27):**

- Keep the first public app ABI to checked `U64 -> U64` input/output and one
  bounded opaque argument; wider input and general IO remain future work.
- Keep ordinary application execution/capture separate from explicit
  differential replay; a capture report never claims semantic verification.
- Treat the local C manifest as explicit build authority, not a Lang foreign-call
  admission. Known build inputs are identity-bound, while incomplete host closure
  keeps app receipts non-cacheable; evidence remains macOS-only so far.

- [Phase ?]: 10-03: pathoracle composes callee paths across OpCall via its own EnumeratePaths (composeCall/composeCarriesOwnLoan), re-deriving per-path (never per-function-contract) whether a loan survives the call; MaxCompositionDepth + compositionCycleError guard recursion independently of MaxPaths/EnumeratePaths' own back-edge guard; D-10-14 discriminating fixture (two-arm callee, one borrows one owns) proven via the D-10-55 seeded contract-hop fault, stitched across two separately-checked fixtures since the shape cannot be one joint Callable program
- [Phase ?]: Groundedness lint (EVD-01) shipped end-to-end: static Go test index over *_test.go, Tier-A document scanner via phaseArtifactGlob, R1/R2/unparseable classification, 26-record pinned violation frontier, three-fault non-inertness proof. Fixed a real backtick-awareness bug in table-row splitting and a Contains-vs-HasPrefix substring bug found via testing against the live corpus. — Both bugs were caught by running the lint against the real .planning/** corpus rather than trusting the plan's literal algorithm description -- exactly the discipline this phase exists to install.
- [Phase ?]: 14-02: recoverRegion advances past the unexpected token before measuring the discarded extent, so causes[0].span never overlaps primary_span; the third spiral member's skipped region lands at exactly one token.
- [Phase ?]: 14-02: skipped_region cause attached only when recoverRegion actually discarded >=1 token, confining published-ID churn to fixtures that reach the declaration-recovery arm with a non-empty discard.
- [Phase ?]: 14-02: diagnostic_distinctness_test.go lives in package check_test (not package check) since session.CheckCommandFile would otherwise create a check->session->check import cycle.
- [Phase ?]: [Phase 14]: 14-03: DX-09 closed -- unrepairable decline now carries DiagnosisCodes/DeclineReason/BestApplicability, populated via a new classifyDecline sibling (not a widened selectRepair, to keep antitheater_test.go/repair_test.go byte-unchanged); DiagnosisCodes is a comparable diagnosisCodeList string type (custom JSON marshaling) since a bare []string broke Outcome's existing == comparison in antitheater_test.go; no_diagnostics decline sets diagnosis_code to the reason itself rather than leaving it empty, honoring the plan's unqualified never-empty truth
- [Phase ?]: 14-04: mechanized PRC-01's closed owning-phase vocabulary (P<NN>|CLOSED(sha)|UNOWNED(witness)) inside checkDebtRegister and migrated all twelve pre-existing debt registers to it cell-format-only, via a documented rule (CLOSED only on explicit closure language, P<NN> on a single named phase, else UNOWNED); D-09-53 migrated CLOSED (not the P10 its own cell text implies) since PHASE-10-DEBT.md's D-10-27/D-10-30 explicitly withdrew its premise — PRC-01 requires every debt item to name a resolvable owning phase; the prior law only checked non-empty
- [Phase ?]: 14-04: opened PHASE-14-DEBT.md and closed EVD-07's outstanding half by registering the -flto multi-function inertness claim (D-14-45) with an owning-phase cell; PROJECT.md's DX-06/-flto text confirmed already correct (commit d21db90), not re-edited — the debt row was the one remaining task; the text correction had already landed
- [Phase ?]: 14-06: D-14-11 role-based document scoping wired with promotion; grep execution (R3) and per-branch groundedness (R2b) wired; frontier re-pinned 26->125 entries (full .planning/**/*.md scope, no documents yet declare the proposal exemption)
- [Phase ?]: Task 2's per-row-exclusion removal shipped as a single test commit (no separate GREEN): Task 1's collapse already made the real mutation table satisfy the check; RED was demonstrated by temporarily clearing the real EscapeID field, observing failure, then reverting before commit. — Data already valid post-Task1, but genuine RED evidence was still produced rather than asserted from memory.
- [Phase ?]: Found and fixed two stale PENDING-05-08 prose occurrences beyond the plan's named five sites (a test's own negative-assertion literal, and a witness_registry_test.go hand-off comment), since the plan's acceptance criterion is a repo-wide grep, not a fixed site list. — Rule 2 - missing critical: satisfying the literal 'marker survives nowhere' truth required a full repo scan, not just the five research-identified sites.
- [Phase ?]: EVD-02 grade cap: declared grade authored at its derived ceiling (capped, never MUTATION-KILLED) across all 14 migrated VALIDATION docs; 6 rows derive below shipped verdict, recorded as PHASE-14-DEBT.md rows D-14-48..54 rather than suppressed
- [Phase ?]: Run-record generation for the ~230-row corpus is genuinely several minutes (not milliseconds as T-14-56 first assumed); a parallelism attempt thrashed and was reverted to sequential, documented in scripts/evidence-run-record.sh
- [Phase ?]: 14-11: raised evidenceRunRecordTimeout 300s->480s with a measured-honest doc comment, added a 0.75 margin fraction that fails closed on a near-timeout run, and replaced raw-pattern run-record batching with resolvedPkgPatterns (anchored, index-resolved names) -- closing WR-01/WR-02; corpus-wide measured elapsed dropped 269-347s -> ~90s
- [Phase ?]: 14-13: buildConstraintAllowlist (darwin/linux/amd64/arm64/cgo) closes EVD-04's inert //go:build branch; scanSuppressionSurfaces reordered so MatchFile gates only AST passes, never the textual constraint pass, closing T-14-13-02's constraint-hides-itself hole
- [Phase ?]: 14-12: removed 14-VALIDATION.md's file-scoped grade-bar exemption, confirmed the corpus-wide >=EXERCISED bar with a complete run record (90-92s vs 480s budget), added the row-scoped validationGradeBarRowExemptions narrowing (5 entries, each debt-witnessed) since Task 2's own ship-empty expectation was falsified by real execution, and closed D-14-121/D-14-53 as CLOSED(128ecec). EVD-02 and PRC-01 complete.
- [Phase 21]: Phase 21 Plan 01: exit and discharge rules are machine-checkable; contract structure does not admit emitters or prove runtime cleanup.
- [Phase 21]: Retire unreachable program-lowering bodies and their exclusive helpers while retaining metadata/classification APIs and all refusal boundaries.
- [Phase 21]: Treat archived foreign and by-pointer fixtures as historical evidence, not proof of current emitted behavior.
- [Phase 21]: Use the existing Phase 14 multi-function fixture and run direct emitProgram output through the shared interpreter/-O0/-O3/-O3 -flto comparator.
- [Phase 21]: Keep compiler measurement opt-in; behavioral equality does not prove optimizer activity, performance, cleanup, or other hosts/toolchains.
- [Phase 23]: Keep PathToken as direct bounded argv data and admit only the frozen straight-line owner shape. — This preserves the existing one-token app-run boundary, bounds untrusted path input, and refuses broader ownership shapes.
- [Phase 23]: Check each C symbol against its own function type and prove record layout in the shared C17 header. — The compiled host probe must fail on a mismatched acquire, use, release, or target record layout before the native app is accepted.
- [Phase 23]: Keep each peer owner-lifecycle validator independently authored while enforcing the same narrow PathToken-to-U64 contract. — Independent evidence prevents the validators from trusting checker-produced facts or one another.
- [Phase 23]: Tie borrow and release obligations to successful acquire identity and exact resource place. — Mutating symbol names or surviving release lists must not erase the acquired owner obligation.
- [Phase 23]: Refuse discarded successful acquisition at source admission with an operation and source-place diagnostic. — A dropped owner must be rejected before lowering can lose its cleanup obligation.
- [Phase 23]: Gate malformed owner candidates before C serialization using exact operation contracts and owner facts. — The sole emitter must not trust candidate shape alone after independent mutation.
- [Phase 23]: Keep descriptor closure and partial-allocation cleanup inside the C adapter before publishing acquisition failure. — A failed acquisition must return initialized error state with no leaked descriptor or allocation.
- [Phase 23]: Reject embedded NUL in the retained Go runner before launching the native app. — The operating-system process boundary cannot transport embedded NUL as an argv byte.
- [Phase 23]: Supply deterministic outcomes per checked foreign operation and never treat model results as host IO. — Semantic model receipts must remain separate from native file access and physical cleanup evidence.
- [Phase 23]: Keep release local and consuming, borrow obligation-preserving, and transfer contract-only until Phase 24. — The current implementation proves local discharge without prematurely admitting ownership transfer.
- [Phase 23]: Preserve the archived Phase 21 contract and leave shared requirements pending until every phase plan passes. — New evidence belongs in a successor artifact, and shared IDs are phase-level until their remaining plans finish.
- [Phase 23]: Keep physical pointer lifetime receipts separate from compiler semantic events. — Semantic events describe language execution and cannot prove actual allocation identity or cleanup.
- [Phase 23]: Emit the checked function.returned semantic event for the specialized local-owner body. — The application evidence decoder requires a valid schema-2 execution event, while physical resource claims remain independently witnessed by the native observer.
- [Phase 23]: Route only PathToken/FileByteOwner facts through the narrow local-owner emitter. — Unrelated foreign operations retain their existing refusal behavior and evidence paths.
- [Phase 23]: Phase 23 focused verification runs once in the existing Ubuntu/macOS evidence-aggregate matrix. — It gives recurring coverage on both host priorities without duplicating the full, race, vet, or sanitizer lanes; macOS measurements are 18–23s cold and 8–11s warm.
- [Phase 23]: Phase 23 host validation remains in progress until a Linux CI receipt exists. — This execution verified macOS only; wiring Linux in CI is not evidence that the Linux job passed.
- [Phase 23]: Public file-byte CLI answers are pinned as authored fixture constants independent of compiler events. — This avoids deriving expected results from the same implementation events being checked.
- [Phase 23]: Shift-left and stale-verifier route: keep passed UAT; refresh stale reports from current automated evidence. If a roadmap-complete phase makes execute-phase no-op, run gsd-verifier directly, then re-query progress. Keep local container and hosted CI receipts distinct; do not route objective checks back to human UAT. — Phase 22 UAT was already complete and objective. Its verification fingerprint went stale after Phase 23 source changes, while the roadmap still marked Phase 22 complete. The canonical progress resolver exposed the mismatch; direct GSD verification refreshed the report to passed 5/5 without repeating UAT.
- [Phase 23]: External CI receipt gap: when source truths and local Linux-container tests pass but a required hosted Ubuntu receipt is missing, do not plan implementation fixes or ask for UAT. Keep Phase 23 open, run the existing evidence-aggregate job when a remote is available, then resume execute-phase at verifier gates. — The Phase 23 verifier found 5/5 roadmap truths and one hosted Ubuntu receipt gap; the current checkout has no Git remote. The canonical gaps_found router suggests plan-phase --gaps, but that would add no code or test value for this external evidence blocker.

**2026-09-30 Phase 23 closeout amendment:** Hosted run 36707529870 supplied
the required Ubuntu receipt (and passed the macOS checks and evidence
aggregate). The refreshed verifier passes 5/5 and Phase 23 is complete. The
earlier “in progress” and missing-receipt statements above preserve the
decision history; they no longer describe current status.

- [Phase 24]: Admit owner transfer only for the bounded file-byte helper/caller shape. — This retains the owner-free process-entry boundary and refuses unsupported owning aggregates, pointer families and nonlocal exits.
- [Phase 24]: Derive transfer obligations independently from acquisition operations, not from release events. — Each semantic peer must prove caller discharge from the originating acquire so fabricated, missing or mismatched release events cannot establish their own validity.
- [Phase 24]: Keep model release evidence separate from physical cleanup and host-I/O claims. — The interpreter proves deterministic semantic behavior; Plan 24-03 supplies the independent native observer for physical claims.
- [Phase 24]: Resource identity combines the static acquisition operation with the dynamic helper-call activation — Repeated calls to one helper must retain distinct obligations through owning returns.
- [Phase 24]: Phase 24 typed-error admission remains limited to the bounded PathToken helper and use shape — Fail closed on unsupported control transfers before native serialization.
- [Phase 24]: Core release-order validation derives owner returns from callee acquisition facts and caller result places — Independent cleanup proof must follow successful owning-call edges without trusting producer cleanup lists.
- [Phase 24]: Model and generated release events do not constitute physical cleanup proof — Plan 24-03 supplies the independent native observer.
- [Phase 25]: The existing checker already records shared family identity as OpBorrowShared with a loan ID, so Plan 25-01 adds a source witness without widening generic checker rules.
- [Phase 25]: Only the exact U64 shared-borrow-to-return shape receives the const uint64_t pointer ABI; unsupported chains remain refused.
- [Phase 25]: The C parameter, call-site address, scalar copy, and manifest entry derive from one checked ABI fact, with no unsupported optimizer or ownership promise.
- [Phase 25]: Origin validation independently derives linear borrow conflicts from loan owners, family, and last uses.
- [Phase 25]: Path replay rejects unknown source places before deriving loan endpoints.
- [Phase 25]: Explicit Foreign borrow/consume modes do not seed frame-owned acquisition tracking; missing or unknown contracts remain conservative.
- [Phase 25]: Owner transfer admits only the exact checked shared-copy then exclusive-copy U64 result chain after matching owner release, preserving the direct Phase 24 path.
- [Phase 25]: Pointer-body forms not expressible in current source remain tested at production serializer admission; source controls cover expressible ownership boundaries.
- [Phase 25]: Phase 25 shared U64 copy lowering admits only the exact borrow-copy-return ABI shape and derives all C-facing details from one checked fact.
- [Phase 25]: The Phase 24 direct-result route remains an explicit two-function/four-operation shape; Phase 25 adds only the exact shared-copy then exclusive-copy result chain.
- [Phase 25]: Malformed pointer-lowering candidates fail before serialization, while PublicOrigin borrowed views retain their additive path and Match callback candidates remain refusal-eligible.
- [Phase 25]: Run 36971855722 closes EVD-10 through paired native Linux/x86_64 and macOS/arm64 evidence aggregates at merge revision a90c27c5b432ef6fc59fbafaa68b50a1374ae138.
- [Phase 25]: Preserve SECURED / ASVS L1, 15/15 mitigations closed, and zero open threats; hosted evidence supplements rather than expands the security audit.
- [Phase 26]: Admit initialized U64/Bool scalar loops with three independent bounded fixed-point analyses; authority-bearing carries stay refused and the path oracle stays acyclic.
- [Phase 26]: Scalar immutable snapshots copy into fresh places; per-invocation/site occurrence zero is omitted to preserve legacy bytes, and the execution peer rejects forged sequences.
- [Phase 26]: Keep child outcome, ToolError, capture status, and independent verification separate; capture never self-claims verification. The dated 26-PLANNING-AMENDMENTS.md corrects Plan 05 wording.
- [Phase 26]: Checked-add terminal evidence requires fixed reason/source/type, final position and empty defect outcome; C size preflight includes the possible terminal record. Peer structural attribution does not prove operand arithmetic.
- [Phase 26]: Focused/full hosted runs 37118144404/37118315516 pass on Ubuntu/macOS at e9eeddb; no local tests/native runs. Independent goal verification passes 5/5, review is clean, and all 12 declared security mitigations are closed.
- [Phase 27]: Unit is an explicit scalar return mode recorded in the declared function signature; it is not inferred from write events. — This keeps the legacy U64-returning application behavior independent from explicitly-writing applications.
- [Phase 27]: Write operations produce no place: write_u64 consumes a typed U64 operand and write_newline consumes no operand. — Separate operation identities let later interpreter/native evidence distinguish output events without granting general formatting or string values.
- [Phase 27]: Keep application bytes separate from interpreter execution evidence; Unit returns add no line while U64 returns retain the automatic decimal line. — The Phase 27 tracer needs explicit output to share the existing app boundary without changing the execution-document schema, and the legacy sum control pins return-type-selected printing.
- [Phase 27]: U64 == and % use the existing binary AST; known-zero remainder divisors are rejected during scalar checking, while unknown divisors wait for runtime guarding in Plan 27-04.
- [Phase 27]: Keep each validation peer's arithmetic facts independent so checker-produced metadata is not treated as proof.
- [Phase 27]: Keep unknown divisors admissible for a runtime guard, while rejecting every divisor independently proven to be zero.
- [Phase 27]: Use separate failure channels for machine-readable conformance evidence and the public app's exact diagnostic/status contract.
- [Phase 27]: Keep text writes literal-only: preserve the raw quoted token and carry decoded bytes plus exact length, without a runtime String value.
- [Phase 27]: Decode quoted source once in the checker and independently re-derive the payload in both validators.
- [Phase 27]: Keep escape validity at write_text admission so malformed quoted tokens retain their full source span.
- [Phase 27]: Native output-limit failures stop further app writes, allow normal cleanup and requested evidence serialization, then return exit 65. — Plan 27-08 requires the child failure and evidence verdict to remain independently observable in one run. Immediate exit from the output writer prevented that evidence capture.
- [Phase 27]: Validate retained application captures under a private returned-application contract that permits a Unit empty result while preserving strict U64 conformance validation. — FizzBuzz has a Unit entry and writes bytes on the application output channel. The previous native capture decoder reused a U64-only non-empty result contract, which incorrectly marked valid Unit evidence incomplete.
- [Phase 27]: 27-09: receipt gate recomputes expected hashes from its checkout and requires tree=clean; local dirty-tree runs are development receipts only
- [Phase 27]: 27-10: EVD-12 claimed only from hosted run 38052601527 at a9d6af8; earlier failing run at 525fd12 superseded
- [Phase 27.1]: Application routes (build, app verify, interpreter application) share admitPublishedApplication; internal lanes stay ungated
- [Phase 27.1]: 27.1-02: receipt gate hint is stderr-only; guide documents fresh-artifact and pinned re-check uses, pinned command executed by test
- [Phase 27.2]: 27.2-01: accepted-corpus golden pinned at 91cba8a (92 sources, 83 EmitApplication refusals recorded verbatim); sum_to_n main pinned at 7 blocks/7 edges
- [Phase 27.2]: 27.2-02: return-block split fires only when no if/while ran; cgen structural scalar clause plus conditional (void)param keep accepted corpus byte-identical
- [Phase 27.3]: 27.3-01: corpus floor set to observed 93; run-native loop proof split between real-C runner test and RunNativeCommandFile surfacing test (D-27.3-10 amendment)
- [Phase 27.3]: 27.3-02: capacity contract is exit 69 plus exact stderr line, adjudicated only on wait-status Exited; app verify recovers per-case via failure-path per-input re-run (Run signature unchanged)
- [Phase 27.3]: 27.3-03: guide outputs routed under ignored .schway/phase27; executed temp-repo guide run declined
- [Phase 28]: 28-01: Phase 28 class manifest sweep uses a missing-clang runner; allow-list maps start empty
- [Phase 28]: 28-02: exitcode leaf table; schway-repair keeps pinned literal mirror verified by test (D-22); 65/69 unchanged
- [Phase 28]: 28-03: app verify schema bumped to lang.app-verification/2; exhausted cases carry fixed-size outcome_digest (D-13/D-15)
- [Phase 28]: 28-04: main precedence (D-01); Phase4CheckedProgram returns the unpruned checked program; entry ambiguity refused after admission as core.entry_ambiguous
- [Phase 28]: 28-05: goldens stay frozen; pin flips live in dated allow-list maps (identity, manifest)
- [Phase 28]: 28-06: admission wired only in command-file layer; exported RunInterpreter/RunNative/runNativeChecked run no origin admission (D-19)
- [Phase 28]: 28-07: app verify source refusals return SourceRefusalError and exit 2; admitPublishedApplication deleted
- [Phase 29]: 29-00: ByteView type fact at :type:0 only for ByteView-parameter functions; U64-parameter functions keep their order so frozen goldens stay byte-identical
- [Phase 29]: Wave-0 gate verdict PROCEED (plan 29-01): Stage-A lane maxima far under 4x D-13 budget
- [Phase 29]: 29-06: fixture-owner shape is a new closed matcher per peer keyed by schway_fixture_bytes_*; ByteView call resolved through the callee-contract table, callee name not pinned
- [Phase 29]: 29-07: fixture owner lowered only by the application shell; conformance shell refuses with cgen.fixture_owner_shell_unsupported
- [Phase 29]: 29-08: fixture route reports live resources across the whole stack; D-20 exception keyed to OpBytesAt defect only
- [Phase 29]: 29-09: release-while-view-live law scoped to ByteView-typed foreign-borrow targets; fixture owner moves are refused by generic/closed-shape laws since foreign borrows carry no loan; D-24 not triggered
- [Phase 29]: 29-10: ASan lane uses -fno-sanitize-ignorelist; detect_leaks=0 on darwin (LSan unsupported)
- [Phase 29]: 29-11: all seeds retained dormant; z1s superseded wording after byte-read syntax settled
- [Phase 29]: Spike 008 VALIDATED: byte view cap kept at 65,536 (hosted run 38186068052, both hosts, plain and -race)
- [Phase 30]: 30-00 gate verdict PROCEED: flags a-f passed with armed controls; golden pinned at 3d8643d with 160 entries
- [Phase 30]: 30-01: stray tokens in an import item list are refused with syntax.expected_import_name (no new code); late imports stay in Program.Imports for recovery; duplicate-import delete repair is subset-only against the first declaration.
- [Phase 30]: 30-02: Unit is the dotted module name on Diagnostic/Cause/Repair (omitempty); spans stay file-local; repair driver declines cross-unit repairs
- [Phase 30]: 30-03: resolver read() validates D-18 grammar then calls readSegments; any listing over 65,536 entries is module.directory_limit
- [Phase 30]: 30-05: IDs derive from idModule (defining module or entry header); libraries see an empty foreign table and isEntryMain requires Module == empty; Callable flips are signature changes while pre-body contracts stay body-blind
- [Phase 30]: 30-04: module depth is breadth-first shortest depth from the entry; cycle attribution comes from the DFS closing edge with a rotation-normalized message
- [Phase 30]: 30-04: merge owns the canonical module sort and receives modules in first-import order; failed modules are reported but not merged
- [Phase 30]: 30-06: corevalidate visibility law is written from core facts only (visibilityAllows at both OpCall replay sites); a coordinated Exported+Imports lie is the documented frontend trust boundary
- [Phase 30]: 30-06: EntryFunction, interp.findFunction and debugmap.Build are keyed on the entry module / (module, name); TestNoCoreProgramEntryField admits only the omitempty Exported visibility fact
- [Phase 30]: 30-07: entry functions allocate C names first (ordinal = position among entry functions); imported functions allocate second in canonical (Module, Name) order via moduleCName
- [Phase 30]: 30-08: buildApplicationChecked takes ENTRY bytes so the receipt SourceDigest stays the entry digest; module hashing is Phase 31
- [Phase 30]: 30-08: env:symlink, env:mkfifo, env:case-insensitive-fs added to the closed environmental witness set (host capabilities, not debt)
- [Phase 30]: 30-09: examples/phase30 .schway files committed verbatim from the Phase 29 fixture because schway format mangles the trailing r expression (pre-existing defect)
- [Phase 31]: D-01: Adler-32 library and CLI moved to examples/checksum/ with bytes unchanged
- [Phase 31]: 31-01: trailing-call core layout uses an unread place:4 placeholder because call targets must be place:<op index+1> and places contiguous
- [Phase 31]: 31-02: interpreter refuses reader alternatives outside the Fails type (D-09) instead of taking Alternatives[0]
- [Phase 31]: corevalidate and cgen seeded-fault rows call the peer own matcher directly because generic laws refuse first
- [Phase 31]: 31-05: Modules added alongside SourceDigest; import-order control uses InputID when host clang is non-reproducible
- [Phase 31]: 31-04: adapter hooks applied only to TempDir copies; ASan double-release lane built without observer hooks
- [Phase 31]: 31-06: 4097-byte argv refusal pinned as fixed host line (length only, never the argument); empty argument is silent exit 65
- [Phase 31]: 31-07: dual-flip asserts receipt Modules rows, BuildID inequality and evidence Modules, never cross-build ExecutableDigest equality
- [Phase 31]: 31-08: off-by-one mutant is n = n + 1 (no <= operator); interp file route exempts byte-index defect
- [Phase 31]: 31-09: exit-65 row names FileTooLarge, FileUnavailable, AllocFailed with no constant change; Phase 31 validation finalized, hosted CI deferred to the phase gate
- [Phase 32]: 32-01: var-body formatter guard excludes match context; 3 frozen Phase 30 format hashes carried by dated phase30FormatChanges allow-list (golden stays frozen)
- [Phase 32]: Phase 32-03: archived 20-VALIDATION rows reconciled via PHASE-14 register D-14-145/146; hosted corpus receipt refresh deferred
- [Phase 32]: 32-08: receipt gate reads case table and phase32_programs from verify-phase32.sh; log_digest_differs is checked before per-log digest_mismatch
- [Phase 32.1]: Reopen M006 receipt markers before first digest-moving 32.1 commit (D-21)
- [Phase 32.1]: 32.1-02: run refuses an unbindable entry as usage (64) tool.run_input_required via ErrRunInputRequired; no new exit constant
- [Phase 32.1]: ByteView entry gate keys on entry-module main (Module empty), before Body.Linear fork; no new diagnostic code
- [Phase 32.1]: Abort-like defect predicate is a closed set of four op kinds plus :event:defected suffix, shared by fixture and file routes
- [Phase 32.1]: 32.1-05: peer resolveEntry re-derives main precedence and Module=="" filter independently (no callgraph/session import)
- [Phase 32.1]: 32.1-06: retired-test citation reconciled per citing doc+line; codedigest.sh cwd-independent (scripts/ edits move digest at 32.1-09 freeze)
- [Phase 32.1]: 32.1-07: module-aware route set lives in check.ModuleAwareRoutes(); explain/query report refusal as pass (exit 0)
- [Phase 32.1]: 32.1-08: Phase 29 WR-01 skipped (FFI trust class), WR-04/IN-02/IN-03 deferred; Phase 32 findings all fixed
- [Phase 32.1]: Phase 32.1 code frozen at aaad59fe (codedigest b9253457705a224a0580d74896e8e5bd3821446a1d467626b7d611ca0d1c4b5c)
- [Phase 33]: Keep the archived receipt prose byte-for-byte and append dated amendments while changing only the two checked marker lines.
- [Phase 33]: Read the capture through the opened handle with LimitReader(limit+1), avoiding a path-based Stat race.
- [Phase 33]: Copy the accepted coverage-kind enum into the Go test without adding a dependency.
- [Phase 33]: Keep abort-like acceptance limited to the exact acquired owner, the event function operation, and that operation kind exact reason.
- [Phase 33]: Centralize fixed defect reasons in execution while preserving emitted C bytes.
- [Phase 33]: Keep each generic gate POSIX-only with its own manifest reader.
- [Phase 33]: Honor EXPECTED_CODEDIGEST when provided and report whether it was env-supplied or computed.
- [Phase 33]: Derive digest width from the active hasher output for empty input.
- [Phase 33]: Keep M006 program and case data in the manifest shared by the producer and consumer tests.
- [Phase 33]: Normalize generated fixture commit IDs as @SHA@ in pass-line goldens, alongside temporary paths as @TMP@.
- [Phase 33]: Keep the receipt checker M006-compatible by default and pass an explicit milestone spec for M007 controls.
- [Phase 33]: Treat Phase 28 validation and security as retroactive records; make no claim of a new test suite or hosted run.
- [Phase 33]: PROJECT.md Key Decisions row near line 787 is a standing design rule, not a debt claim, so it remains unchanged.
- [Phase 34]: The pre-change source-to-C corpus stores full literal C and explicit per-emitter outcomes for all 162 tracked inputs; refusal diagnostics remain historical facts.
- [Phase 34]: The twenty parser fixtures are labeled reconstructed-2026-10-13; CRC32 and word-counter sources are representative reconstructions, not recovered originals.
- [Phase 34]: The Bool-name baseline records the imported true route distinction and unbound true-tail name.unknown before-state; legacy diagnostic and result identity remain a separate literal baseline.
- [Phase 34]: Half-open byte offsets remain authoritative for identity and edits; coordinates derive only from captured, bounds-checked source.
- [Phase 34]: A zero-width primary needs explicit source-origin provenance; synthetic operational zero spans stay unlocated.
- [Phase 34]: Text rendering uses bounded printable ASCII while JSON carries coordinates without source bodies.
- [Phase 34]: Keep presentation invocation-local and reuse the loader snapshots without another read or parse.
- [Phase 34]: Choose source bytes independently for primary, cause, and repair EffectiveUnit while preserving byte authority and IDs.
- [Phase 34]: Task 2 required no additional production code because the Task 1 sidecar and Phase 34-02 projector already satisfied its behavior contract.
- [Phase 34]: Recovery owns exact parser spans and caller boundaries; unrelated lexer diagnostics and independent missing closers remain visible.
- [Phase 34]: Keep the immutable before-state unchanged and record only measured current outputs in the separate after-state.
- [Phase 34]: Keep true and false available as ordinary parameter, local, and imported function names; classify only an unbound final result name in a known result-type context.
- [Phase 34]: Keep final-result byte spans in the syntax AST for contextual diagnostics without adding a core field or changing stable semantic IDs.
- [Phase 34]: Keep refusal hints as independently tested prose and avoid bitwise, hex, or dynamic-shift promises owned by later work.
- [Phase 34]: Publish only the two exact surface JSON argument placements; validate the complete raw vector before global flag extraction.
- [Phase 34]: Describe only checked contexts; keep ability derivation and scalar-expression calls distinct from complete-program admission.
- [Phase 34]: Expose finite limits with scoped category, route, unit, meaning, and configuration-dependent FileBytes bounds.
- [Phase 34]: Classify both surface placements as no-entry-source without widening the module-aware route set.
- [Phase 34]: Publish only surface-manifest contexts backed by successful complete CheckCommandFile witnesses; ability derivation alone is not admission.
- [Phase 34]: Keep the source census bounded to its seven named files and use copied-artifact drift controls with target-specific outcomes.
- [Phase 34]: Keep BuildApplicationFile public signature and add command-result snapshot presentation for callers that need diagnostics.
- [Phase 34]: Use captured source bytes for locatable presentation; preserve byte-only summary identity spans and byte-authorized repairs.
- [Phase 34]: Keep z1g, trz, and z1s dormant until their named consumer triggers occur.
- [Phase 35]: Keep legacy and scalar numeric conversion results route-local, including their existing disagreement and refusals.
- [Phase 35]: Preserve nested-index results as immutable historical evidence; measure any future depth refusal separately.
- [Phase 35]: Scalar recursion uses one 64-entry bound across grouping and byte_at index paths.
- [Phase 35]: Malformed numeric ownership suppresses only parser expectations at the exact full lexer token span.
- [Phase 35]: Historical compatibility fixtures remain unchanged; source-bound literal amendments state current projections independently.
- [Phase 35]: Keep shifts immediate-only: grouped number leaves become canonical decimal ConstU64 values and never produce RHS places.
- [Phase 35]: Admit Byte only for the new structured U64-returning bridge after a full-body no-use prepass; preserve statement-free legacy Byte routing and existing U64/ByteView type-fact order.
- [Phase 35]: Keep checker value transfers independent from the producer; transfer tests use checker-owned facts and a static safety sink, without execution-result replay.
- [Phase 35]: Keep corevalidation and origin validation as separate proof authorities; neither relies on source-token provenance or the other peer.
- [Phase 35]: Admit only canonical decimal shift counts from 0 through 63 with empty RightID, and permit Byte solely as an unused formal in the narrow U64 bridge.
- [Phase 35]: Use reached static safety sinks for validator transfer faults; do not add execution-result replay or runtime events.
- [Phase 35]: Keep executionpeer limited to event-free causal admission and fabricated-event refusal; do not replay numeric results.
- [Phase 35]: Preserve the Byte formal as Byte and unused; leave the U64 entry input contract unchanged.
- [Phase 35]: Pin interpreter values to independently authored decimal literals and retain the vector fixture for Plan 35-07.
- [Phase 35]: Native literal shifts use unsigned widened operands and final U64 casts, verified through the installed C17 runner at -O0.
- [Phase 35]: The generated-C shift scan requires exactly two user-operation sites and rejects dynamic, count-64, signed-operand, and removed-site controls.
- [Phase 35]: BIT-01 and BIT-02 remain pending because requirements.ready-ids reports no ready requirement IDs.
- [Phase 35]: Keep the unused-Byte public conformance witness separate from the U64 application stdout seam.
- [Phase 35]: Use independent literal answers for numeric correctness; execution-event controls establish causal admission only.
- [Phase 35]: Preserve Phase 34 witness and census bytes; Phase 35 composes additive evidence with no superseded prior facts.
- [Phase 35]: Keep BIT-01, BIT-02, and BIT-03 pending until shared phase verification closes readiness.
- [Phase 35]: Use bounded b << 16 for Adler while preserving final addition and every expected answer.
- [Phase 35]: Separate fresh local checks, source inspection, historical receipts, and incomplete lanes; causal evidence does not prove numeric answers.
- [Phase 35]: Keep descriptor-less prohibitions pending independent verification without inventing descriptors or human approval.
- [Phase 35]: BIT-01..04 complete: defined U64 bitwise/literal shifts/hex and equivalent Adler rewrite; next feature is Phase 36 Scalar Helper Calls. — Canonical verification passes 38 unique truths; 33/34 report refreshes preserve completed plans and UAT.
- [Phase 35]: Keep source literal authority, raw immediate laws, value transfer proof and causal event admission separate. — Fresh 15 transfer mutants and 26 refusal controls catch implementation defects without new runtime events.
- [Phase 35]: Successor refresh resolved: canonical verification for 33, 34 and 35 is passed; progress has three complete phases and no work in progress. — Next is $gsd-discuss-phase 36. All earlier in-progress/next-phase-35 handoffs are historical; do not replay completed plans or UAT.
- [Phase 36]: Represent calls with existing Expr fields and core.OpCall; add no AST or core schema field.
- [Phase 36]: Treat helper-call results as initialized but value-unknown, preserving local constant and zero-divisor analysis.
- [Phase 36]: Each validation peer resolves declared scalar call signatures and authority from its own program facts; no checker verdict or numeric callee summary is trusted.
- [Phase 36]: Scalar helper results are initialized but value-unknown; static freshness applies to producer targets, not repeated execution or ordinary mutable stores.
- [Phase 36]: Scalar-call results add no loan ancestry while the argument source use remains live at the call; generic OpCall authority stays closed.
- [Phase 36]: Dynamic scalar-call ordinals increment per parent frame and static call site, resetting with each new parent.
- [Phase 36]: The execution peer independently validates causal call structure and does not replay scalar arithmetic.
- [Phase 36]: Evidence exhaustion marks capture incomplete while preserving actual interpreter results and application output.
- [Phase 36]: Admit checked scalar call-only wrappers while keeping legacy, ownership, and foreign-call refusals in place.
- [Phase 36]: Use retained bounded path storage so nested call identities survive callee return.
- [Phase 36]: Keep optional capture exhaustion separate from actual output, exit status, and later defect attribution.
- [Phase 36]: Independent expected CRC values come from Python integer arithmetic, never from Schway engine output.
- [Phase 36]: Checker source intent, raw core/origin contracts, causal attribution, and actual numeric engine outcomes remain separate proof owners.
- [Phase 36]: Native ByteView caller composition changes only checked scalar-call applicability and borrowed-view caller admission; the scalar call signature remains U64/Bool.
- [Phase 36]: Publish only exact arity-one U64/Bool scalar calls and preserve all unrelated refusal boundaries.
- [Phase 36]: Supersede only exact obsolete no-call witness and branch claims; keep owner/path proof on complete session routes.
- [Phase 36]: Bind final owner evidence to source HEAD a9cbc1961f42f6ad59b328b1ae017e96c9742e8f; later commits changed planning documents only.
- [Phase 36]: Keep CALL-01 and CALL-02 pending until the orchestrator-owned Phase 36 verification and audit gates pass.
- [Phase 37]: Use reflected ISO-HDLC CRC-32 with polynomial 0xEDB88320, all-ones seed/final XOR, and one private crc_byte call per byte.
- [Phase 37]: Keep the existing FileBytes ABI and copy its local adapter triple byte-for-byte for the second consumer.
- [Phase 37]: Treat causal acceptance as structural evidence; only the native literal-vector test establishes the CRC numeric result.
- [Phase 37]: Keep the interpreter production API bound to a fixed reader; reader injection remains a private test seam.
- [Phase 37]: Capture exhaustion is optional evidence status; preserve real output, terminal outcome, and cleanup semantics independently.
- [Phase 37]: Leave APP-13 and APP-14 metadata pending parent phase acceptance.
- [Phase 37]: Keep the established no-tail command route unchanged and dispatch separator-marked source runs before global option extraction.
- [Phase 37]: Keep interpreter IO on the checked fixed reader; native execution alone accepts an explicit build manifest.
- [Phase 37]: Leave APP-14, APP-13, and MOD-07 pending parent phase acceptance.
- [Phase 37]: A zero-byte, nil-error descriptor read is FileUnavailable rather than EOF.
- [Phase 37]: Allocate exactly cap+1 bytes before the first descriptor read.
- [Phase 37]: Keep physical native close/free receipts separate from semantic interpreter owner-release counts.
- [Phase 37]: Use a returning C caller to sanitize the adapter cap+1 error path because generated FileError exits with code 65.
- [Phase 37]: Pin Python zlib literals and SHA256 digests; use Go hash/crc32.ChecksumIEEE only as a recurring independent cross-check.
- [Phase 37]: Check both public engines against their own expected tuple before comparing parity.
- [Phase 37]: Test embedded NUL through explicitly labeled public dispatch because host process argv cannot transport it.
- [Phase 37]: Use InputID and module rows for no-edit source/closure stability while retaining BuildID as exact executable-bound identity.
- [Phase 37]: Keep all semantic mutations in private copies and require public admission plus numeric output on both engines.
- [Phase 37]: Plan evidence for APP-13, MOD-07, and APP-14 remains pending parent phase acceptance.
- [Phase 37]: Keep the source-file PATH ceiling separate from the fixed interpreter FileBytes read cap.
- [Phase 37]: Preserve native binding-selected FileBytes maxima and the ten-field surface schema.
- [Phase 37]: Preserve the immutable Phase 34 witness receipt and compose Phase 37 facts additively.
- [Phase 37]: Keep Phase37 requirements pending until the parent verifier, security, and review gates accept them.
- [Phase 37]: Treat native executable digest and BuildID variance under the existing incomplete/non-cacheable receipt contract; make no deterministic-binary claim.
- [Phase 37]: Keep Phase38 hosted binding after milestone audit and gap closure.
- [Phase 37]: Keep helper activation counts structural and separate from independent CRC numeric truth.
- [Phase 37]: Mutation overlays must reach the named semantic assertion, while standalone target roots retain clean baseline checks.
- [Phase 37.1]: Legacy and dynamic call identities share one invocation lifecycle, so accepted defects close the active stack mode-independently.
- [Phase 37.1]: The supported producer supplied machine evidence only; prohibition resolution remains for the normal execution lifecycle.
- [Phase 37.1]: Admit only indexed foreign.failed events whose checked contract and TypeFact/error-route facts converge on the exact OpFail.
- [Phase 37.1]: A child typed failure closes one activation; parent error handling continues on its own checked route and its terminal sets the root outcome.
- [Phase 37.1]: Causal acceptance establishes represented operation and error-link membership, not payload-value authenticity or executed CFG-path evidence.
- [Phase 37.1]: Keep Plan01 and Plan02 prohibition projections unresolved pending canonical lifecycle promotion.
- [Phase 37.1]: Reject malformed UTF-8 only inside defect reasons, preserve valid UTF-8/control/NUL bytes, and keep textual backslash spellings literal.
- [Phase 37.1]: Check raw OpDefect reasons before core JSON cloning, which replaces malformed UTF-8 with U+FFFD.
- [Phase 37.1]: Freeze every measured legacy route before Plan04 changes cgen; later output changes require explicit byte deltas bound to source, core, old C, and prior projection.
- [Phase 37.1]: Keep the Phase35 Adler projection explicit and verify its frozen and projected C hashes independently.
- [Phase 37.1-close-gap-legacy-terminal-outcomes]: Native scalar defects use structured conformance; only the application shell selects application failure handling.
- [Phase 37.1-close-gap-legacy-terminal-outcomes]: Counted reason-byte emission preserves admitted valid UTF-8 while ordinary ASCII retains its existing path.
- [Phase 37.1-close-gap-legacy-terminal-outcomes]: Compatibility amendments are limited to five exact source/core/old-C-bound path and route rows.
- [Phase 39]: Keep longest_line counting in ordinary Schway source over the existing bounded unary file route.
- [Phase 39]: Complete APP-15 in Plan 01; leave APP-16 to Plan 02 cap, error, and physical-cleanup evidence.
- [Phase 39]: Keep longest_line byte counting in ordinary Schway source through the existing bounded FileBytes adapter.
- [Phase 39]: Keep Phase34 and Phase36 fixture-ledger validators independent while admitting the exact hash-pinned Phase39 paths.
- [Phase 40]: Local products use additive optional lang.core/1 facts so legacy /0 and /1 JSON remains stable.
- [Phase 40]: Products are immutable nominal U64 slot values; C17 structs are internal and carry no external ABI promise.
- [Phase 40]: Product imports, parameters, and owner routes remain refused until their assigned plans.
- [Phase 40]: Type imports remain separate from function imports, use defining-module nominal identity, and cannot be re-exported.
- [Phase 40]: A product result requires an explicit import of its defining type; function-only and same-name cross-module imports fail with distinct diagnostics.
- [Phase 40]: Merged product sources use an aggregate 65,536-cell budget in addition to the per-module 16,384-cell cap.
- [Phase 40]: Keep the file-owner product route limited to checked U64 field projection, release after the last view read, and a U64 tail call.
- [Phase 40]: Keep owner/product route predicates and direct negative controls independent at each compiler peer.
- [Phase 40]: Allow only the exact compiler-reported Clang ASan ignorelist resource in native binding dependency classification.
- [Phase 40]: Keep scan state scalar and construct the complete product only after the loop; do not add product carries, parameters, resources, or general expression scheduling.
- [Phase 40]: Keep lib.longest_line as a delegating compatibility helper while the executable entry imports lib.scan and projects the product itself.
- [Phase 40]: Admit only three exact current-source successors and retain the previous Phase39 ledger and M007 evidence bytes unchanged.
- [Phase 40]: Retain z1g, trz, and z1s as dormant until a named consumer demonstrates their recorded trigger.
- [Phase 41]: Keep explicit Unit output as a separately checked finite route; preserve the legacy implicit U64 serializer and Phase27 outcomes.
- [Phase 41]: Require independent bounded helper-effect/provenance checks and generated owner release before writes.
- [Phase 41]: Admit wc as one additive current source while preserving historical ledgers and receipts.
- [Phase 41]: Give detected transport failure flushing accepted output precedence over output-cap diagnosis.
- [Phase 41]: Each Unit route consumer independently validates raw ownership, projection, and closure effects.
- [Phase 41]: Closure function, block, edge, and reached-operation cells are charged within consumer-local preflight budgets.
- [Phase 41]: Pre-release checked defects remain terminal; evidence does not claim native unwinding or output-failure cleanup.
- [Phase 41]: D-07 approved 2026-10-20: direct ignored native reaches EPIPE/status 3; Go 1.24 public startup resets inherited ignored SIGPIPE, so both public cases return 141 without production signal preservation.
- [Phase 41]: Phase 42 owns final-source macOS/Linux confirmation; local Phase 41 receipts do not claim hosted or universal host evidence.
- [Phase 41]: Installed discovery describes the finite Unit route and keeps adjacent refusals explicit.
- [Phase 41]: Locatable diagnostics pair the offending form or field with a minimal correction accepted by the checker.
- [Phase 41]: The clean-checkout guide uses the shared bindings manifest, ignored .schway outputs, and independent tuples for both utilities on both engines.
- [Phase 41]: Preserve the approved D-07 signal observations without changing production signal policy.
- [Phase 41]: [41-05] File-route consumers need an imported record type, not an imported consumer function; diagnostics and surface text now say so
- [Phase 42]: The M008 binder profile is selected by freeze schema; cross-profile inputs are refused and inherited M007 manifest rows must stay byte-identical.
- [Phase 42]: 42-VALIDATION.md stays in-progress rather than draft until the 42-02 freeze, because the lifecycle guard refuses draft validation records.
- [Phase 43]: Shard checker refuses by named reason; empty events suppress derived checks so one reason is reported
- [Phase 43]: Session shard count 2 with TestPhase36EngineCallMutationControls pinned to shard 1 (halves 177.6 s and 248.6 s unpinned)
- [Phase 43]: 43-04: workflow exceptions are named in code: phase26-focused and validation-corpus-receipt dispatch-only, shard-completeness runs no go test
- [Phase 43]: Shard pins are NAME:SHARD words in scripts/shard-go-tests.sh applied before modulo assignment; unknown pins refused
- [Phase 43]: 20-minute CI goal reported missed (32.9 and 32.5 min wall vs 42.6 baseline); no tuning or re-dispatch without approval
- [Phase 43]: D2 stays a failed verification as a human-judgment checkpoint; not deleted or flipped
- [Phase 43]: Shard dealing is greedy by measured weight; packages weigh package_factor (0.6) times their seconds
- [Phase 43]: 43-11: race 3 shards and ordinary 2 per host; count stated as one expression in name and env plus spec test=2,race=3, compared by a meta-test

### Pending Todos

Cleared at the M002 close. All three M002 pre-phase spikes (S-006 interprocedural
liveness cost-scaling, S-007 recursive stress corpus, S-008 Nyquist fold-in cost)
are answered and their gates released; the `Result` payload / interprocedural-
origin interaction probe was answered before Phase 12 planning. Archived detail:
`.planning/spikes/` and `.planning/milestones/M002-ROADMAP.md`.

Carried into M003 as cheap, unowned cleanup:

- `/gsd-validate-phase 07`, `08`, `11`, `12`, `13` — each has a VALIDATION.md
  that `validate-phase` never reconciled. Phase 13's `nyquist_compliant: true`
  was genuinely earned (plan 13-07 re-ran every Per-Task Verification Map row
  and fixed two ungrounded `-run` patterns); only the lifecycle marker is stale.

- `/gsd-secure-phase 10` — Phase 10 ran with `workflow.security_enforcement=true`
  but produced no `10-SECURITY.md`.

- D-13-34 — M001's `testdata/phase6` move and borrow held-out/derivation pairs
  are alpha-renames of each other, not structurally distinct programs. A hole in
  *shipped M001* evidence, found only because Phase 13 took the stricter
  retro-strengthening branch and reported what it found.

- 2026-10-10 (D-27.1-11): after Phase 27.1 lands and before milestone completion, run `/gsd-secure-phase 27`, then `/gsd-validate-phase 27`, then re-run the milestone audit (`/gsd-audit-milestone`). Running them before 27.1 would be stale.

### Blockers/Concerns

**Current — Phase 37.2 completion (2026-10-17):** Independent goal verification passes 26/26, all four roadmap criteria and the actual closure ledger gate. All seven implemented phase verifications pass. The 27 failed-host roots have source-bound dispositions; four parent scopes and expensive native/mutation/full/race/producer checks remain hosted Phase38 obligations. EVD-17 is the sole pending requirement. Resume the existing Phase38 preparation, refresh its source-bound review/security/audit, then present a new exact-freeze remote checkpoint. The consumed24cfc634 approval cannot authorize a different source.

**Historical — M007 pre-receipt audit (2026-10-16):** The audit is `gaps_found`:
18/19 requirements satisfied, all five implemented phase verifications fresh,
three carried critical terminal flows reproduced. CR-03/04 belong to the
execution-peer owner; CR-06 belongs to the emitter owner and requires an
explicit dated compatibility amendment if the repair changes frozen no-call
C. Propose one closure phase after 37, then rerun the audit before planning
38. EVD-17 remains expected pending under 38; WR-02 is separate comment debt.

The three summary-metadata partials were manually resolved without rewriting
history. See [M007-MILESTONE-AUDIT.md](M007-MILESTONE-AUDIT.md).

**Historical — Phase 33 dynamic scalar defect refresh (2026-10-15):** Phase33
passes60/60 with232covered inputs; CR-05 is independently closed in its
dynamic caller scope. Phases33/34 pass;35/36/37stale. Next
`$gsd-execute-phase 35`, then re-query. CR-03/04 remain deferred BLOCKER peer
propagation debt; CR-06 is deferred BLOCKER legacy no-call native defect
transport. Peer/emitter maintainers and M007 audit must explicitly resolve
allthree before38freeze, with scoped gap work/compatibility amendment when
needed. No accepted risk or fix is implied. Phase36WR-02 stays comment debt.
Preserve completed plans/UAT, unplanned38 and expected advisoryS004.

**Historical — Phase 34 refresh closeout (2026-10-15):** Phases 33/34 pass
60/60 and 38/38 with zero open review findings. Phase 34 retains all four
requirement mappings and 19 closed L1 threats. Phases 35-37 have completed
plans but stale reports; next is `$gsd-execute-phase 35` for gates/verifier
only. Preserve UAT and implementation, re-query progress after each refresh,
then audit M007 and close gaps before Phase 38. Generic completion projects
38 as the next unimplemented phase; it cannot bypass earlier freshness.
The shortened-summary-path warning and expected uncreated-Phase-38 S004
warning are explained in `phases/34-agent-diagnostics-floor-and-surface-manifest/34-REFRESH-CLOSEOUT.md`.
Historical entries below retain their dated debt owners.

**Current — Phase 30 closeout (2026-10-12):** No Phase 30 blocker or human UAT
remains (verifier 4/4, UAT 6/6 automated, threats 36/36 closed). Open carries:
- the formatter merges a trailing result line into the preceding `var`
  assignment (`r = r + a` / `r` → `r = r + ar`); a major todo, and the
  phase30 Adler-32 sources are committed unformatted because of it;
- hosted CI run 38283564836 passed at 709b9d2e (ubuntu and macOS checks and
  evidence aggregate; final M006 receipts remain EVD-15, Phase 32);
- review findings IN-01 and IN-02 are deferred;
- `debug-map` already panicked on 5 sources before this phase; those panics
  are pinned, not fixed;
- `explain` and `query` cannot look up unknown IDs on import-bearing sources.

**Current — Phase 26 closeout (2026-10-03):** No Phase 26 blocker or human UAT
remains. Phase 27 owns equality/remainder, fixed text, shared output limits,
and the complete cross-program evidence/documentation contract. Resource/loan
loop carries remain refused. Cold/warm Phase 26 latency distributions were not
measured; app host dependency closure remains incomplete/non-cacheable.

**Phase 22 closeout (2026-09-27; historical snapshot):** The implementation and automated checks are
complete, and the refreshed verifier confirms 17/17 automated truths. Phase
advancement waits on the README clarity judgment explicitly reserved in Plan
22-03; `.planning/phases/22-native-application-build-and-single-execution/22-UAT.md`
records the single pending check. Phase 23's live allocation/cleanup witness,
Phase 24's transfer/error cleanup, and Phase 25's bounded pointer families
remain the next M004 capabilities. Phase 22 provides no Linux host result;
later M004 evidence must keep that lane open. Local app receipts remain
`dependency_closure: incomplete` and `cacheable: false`.

**Phase 22–24 verification refresh — 2026-10-01 (historical; superseded by the current handoff below):** Phase 22's
objective README contract UAT is `complete` with 1/1 passed and must be
preserved. Phase 22 and 23 verification fingerprints, and Phase 24's
fingerprint after final ROADMAP/summary reconciliation, currently report
`stale`. All plans have summaries. Hosted run 36856048690 passed full/race
suites and the current evidence aggregates on Linux and macOS, including the
Phase 23/24 focused scripts. Refresh only the verifier reports through the
execute-phase gates; do not replay plans or UAT.

The entries below are historical M002/M003 debt and blocker records; retain their
original owners and evidence rather than treating them as new Phase 23 findings.

M002's only `blocker`-severity item ever filed (D-12-44,
CR-01's duplicate payload-type ambiguity) closed in plans 12-06 and 12-07.

**Closed at the M002 boundary** — do not re-derive these as open: D-03-02 (closed
in Phase 09, both admission layers), D-04-30 (`Result` payloads, closed in
Phase 12), "M001 ships without Lang-to-Lang calls" (closed in Phases 07-11), and
plan 09-09's architectural halt (resolved; `computeLoanLastUses` deleted under
D-09-08 authorization).

**10 open, unowned debt items carry into M003.** Full table and cluster analysis:
`.planning/milestones/M002-MILESTONE-AUDIT.md` §4. Three clusters, not ten
independent problems:

1. **Single-function emitter deletion** (D-11-02 → D-12-36, plus D-11-27).
   Deferred in Phase 11, re-deferred in Phase 12 with the reversal stated openly.
   **A third deferral would violate D-10-60, a no-third-deferral rule this
   milestone wrote for itself.** M003 must either land the deletion or retire
   D-10-60 explicitly.

2. **Event identity** (D-11-51 → D-12-21). Shared-leaf diamond call graphs
   collide on event identity; D-12-21 cannot close until D-11-51 does. A real
   dependency chain sitting unowned across a milestone boundary.

3. **The single-type-per-function invariant** (D-13-02b, D-13-10a, plus Phase
   13's twin-pair sub-finding). One root cause:
   `sameType(ReturnType, Parameter.Type)` is enforced at every function's
   admission, so a callee cannot contradict its own contract and the real fix
   always lands in the caller. These close together, automatically, the moment
   return type may differ from parameter type. The blame resolver and its
   exhaustiveness guard are already built and waiting.

Plus D-10-C04 / D-12-43, and the three acknowledged Phase 10 deferred items
recorded under `## Deferred Items` below.

**Residual Phase 10 trust gaps still open** (authoritative detail now in
`.planning/milestones/M002-phases/10-trusted-interprocedural-oracle/`):

- `corevalidate.peerDeriveOriginFacts` has no `core.OpCall` case — fail-closed
  (conservative, not unsound), but it constrained which fixtures Phases 10-11
  could express. Acknowledged deferred item.

- 10-REVIEW.md WR-01 — `corevalidate.peerCalleeFrameDrained` walks FORWARD over
  `linear.Operations`, correct only under an unstated, unenforced
  declaration-order assumption; its own cited precedent walks BACKWARD.

- 10-REVIEW.md WR-02 / D-10-19 — the four peers' independence is enforced by
  hand-curated per-package import lists, and `originvalidate`'s permits
  `callgraph` while `corevalidate`'s forbids it. Defensible by review, not by
  mechanism — and NAT-06 leans on that independence.

- The D-09-51 negative-control verdict flip (`negative_control_fails.lang`,
  `negative_control_infallible.lang` moved from
  `check.interprocedural_loan_liveness` to `core.callee_not_callable`) was
  flagged for human review and **that review still has not happened** — this is
  D-10-C04, and D-11-27 records that no phase claims it.

- `interp.Run`'s `!function.HasClosedBody()` guard is provably unreachable —
  dead defensive code, harmless, recorded so a future reader does not mistake it
  for live protection.

**Standing process rules** adopted after three M001 gate failures that shared one
shape — a green test whose reachable input space omitted the hard case:
mutation-kill every differential, interrogate what inputs a property test
actually reaches, and drive the shipped binary on hand-written programs rather
than only the gate's own corpus. M002 added a fourth: **an integration checker
that grades requirements from wiring will convert an honest partial into a false
green**, because wiring is exactly what a structurally unreachable defect class
still has. Grade requirements against the tree, not the wiring diagram.

- The Phase 16 gate's earlier full-suite and Phase 18 pathoracle findings were
  resolved by later M003 work. Treat those old blocker notes as historical; the
  M003 phase artifacts and audit are the current record.
- Resolved 2026-10-10: 27.1 hosted run 38066884218 at 579acf3 failed on session meta-tests; fixed in ef50090 and run 38068888687 at ef50090 passed on both hosts (27.1-HOST-EVIDENCE.md).
- TestVerificationGroundednessThreeClassesAreEmpty still reports stale Phase 34 research/frontier ownership at 34-RESEARCH.md lines 265, 270, 271, and 272; parent follow-up owns reconciliation and rerun.

### Roadmap Evolution

- Phase 1 edited: removed generic web-app MVP mode; retained tracer-first
  vertical planning.

- `OpCall` and interprocedural equivalence deferred out of M001 (Phase 5,
  D-05-32) and promoted to M002's lead charter.

- **M002 roadmap (2026-09-08):** adopted `research/M005/SUMMARY.md`'s reconciled
  build order with **one documented departure** — SUMMARY's Phase 4 is split
  into Phases 10 and 11 at the ARCHITECTURE.md Stage 6 / Stage 7 boundary.
  Reason: as one phase it would carry 12 of 30 requirements and two brand-new
  subsystems (interpreter `Frame` stack; multi-function C emission) at M001's
  recorded 70-95 min/plan coordinated-change rate, and it would hold the
  milestone's central risk unadjudicated for its whole length. The "cgen must
  differential-test against a trusted interpreter" dependency SUMMARY itself
  names is a gate, so it is used as one.

- **Scope-cut order carried into the roadmap up front** (Phase 12 → QLT-07 →
  Phase 13 narrowing), with the explicit trigger: if Phase 08 or 09 exceeds
  ~2x its initial plan estimate, renegotiate Phase 12 out to M003 immediately
  rather than adding plans.

- **Two mandatory mid-phase gates** recorded, following M001 Phase 3's
  precedent: Phase 08 (interprocedural loan liveness) and Phase 11
  (multi-function C emission before alias-attribute call lowering).

- **M002 closed 2026-09-14.** The scope-cut trigger never fired: Phase 12 stayed
  in, QLT-07 closed for its loan-liveness subset, and Phase 13 shipped without
  narrowing — its two shortfalls (DX-06, DX-07) are structural limits of the
  current type system, ratified as terminal findings, not scope cuts. Both
  mandatory mid-phase gates ran and were ratified in writing. ROADMAP.md is now
  a milestone index; M002's full phase detail lives in
  `.planning/milestones/M002-ROADMAP.md`.
- Phase 27.1 inserted after Phase 27: Address tech debt: build-route origin validation and receipt-gate docs (URGENT)
- Phase 27.2 inserted after Phase 27.1: Address tech debt: straight-line scalar let admission (R1) (URGENT)
- Phase 27.3 inserted after Phase 27: Address tech debt: app verify capacity abort and guide clean-tree outputs (W1, W4) (URGENT)
- Phase 32.1 inserted after Phase 32: Address tech debt: CLI exit classes and module-aware routes (from M006 audit, 4a345940) (URGENT)
- M007 roadmap (2026-10-13): Phases 33–38 from research/M007/SUMMARY.md order; EVD-17 split into its own post-audit Phase 38.
- Phase 36 changed: Phase 36 discussion clarifies CALL-01/02 through 36-CONTEXT D-18 and dated REQUIREMENTS amendment: U64/Bool callee overflow/remainder, existing ByteView-callee bounds regression, peer-specific source/IR/value/causal evidence. Original roadmap wording preserved.
- Phase 37.1 inserted after Phase 37: Close gap: legacy terminal outcomes; owns M007 audit CR-03/04/06 closure before Phase 38; plan 37.1, then audit again (URGENT)
- Phase 37.2 inserted after Phase 37: Close gap: hosted M007 regression contracts; 27 failed full-suite roots block Phase38 receipt freeze (URGENT)

### Quick Tasks Completed

| # | Description | Date | Commit | Status | Directory |
|---|-------------|------|--------|--------|-----------|
| 260922-hfs | Correct Phase 17 Plan 07 traceability and reverify Phase 17 | 2026-09-22 | c7f3692 | passed | [260922-hfs-correct-phase-17-plan-07-traceability-so](./quick/260922-hfs-correct-phase-17-plan-07-traceability-so/) |
| 260923-nvq | Automate verification by default and record project preference | 2026-09-23 | dd257c5 | passed | [260923-nvq-default-to-automated-integration-end-to-](./quick/260923-nvq-default-to-automated-integration-end-to-/) |
| 260924-djg | Avoid groundedness false positives from Phase 18 preparatory commands | 2026-09-24 | c349f52 | passed | [260924-djg-avoid-groundedness-false-positives-from](./quick/260924-djg-avoid-groundedness-false-positives-from-/) |
| 260924-gee | Refresh derived language maturity guard and corpus counts | 2026-09-24 | f5bd7ae | passed | [260924-gee-refresh-language-maturity-derived-guard](./quick/260924-gee-refresh-language-maturity-derived-guard/) |
| 260924-k1v | Reconcile pathoracle loan endpoints for Phase 18 computed match | 2026-09-24 | bc71633 | passed | [260924-k1v-reconcile-pathoracle-loan-endpoints-for-](./quick/260924-k1v-reconcile-pathoracle-loan-endpoints-for-/) |
| 260924-kto | Restore historical core compatibility and Phase 18 liveness acceptance after full-suite regressions | 2026-09-24 | e91628c | passed | [260924-kto-restore-historical-core-compatibility-an](./quick/260924-kto-restore-historical-core-compatibility-an/) |
| 260924-tsl | Fix Phase 19 full-suite regressions | 2026-09-24 | ed237ab | passed | [260924-tsl-fix-phase-19-full-suite-regressions-refr](./quick/260924-tsl-fix-phase-19-full-suite-regressions-refr/) |
| 8 | Complete Phase 18 automated UAT with zero manual checks | 2026-09-25 | dfa5598 | passed | — |
| 9 | Record GSD no-loop rule: compare routed command inputs and state transitions before rerun; resolve unchanged blockers rather than repeating commands. | 2026-09-25 | 550bd0f | — | — |
| 10 | Refresh stale Phase 15 and 19 verification and route GSD to Phase 21 | 2026-09-25 | 0124de9 | passed | — |
| 260926-bkj | Refresh Phase 15 evidence, repair CI planning guards, and record shift-left/no-loop defaults | 2026-09-26 | 27cb078 | passed | [260926-bkj-close-the-ci-planning-integrity-findings](./quick/260926-bkj-close-the-ci-planning-integrity-findings/) |
| 260926-ewj | Fix Phase 18 regression gate failures: preserve schema-1 emitter bytes and refresh corpus snapshot | 2026-09-26 | 7be22ab | passed | [260926-ewj-fix-phase-18-regression-gate-failures-pr](./quick/260926-ewj-fix-phase-18-regression-gate-failures-pr/) |
| 260926-ffr | Ensure Phase 18 payload mutation seams restore after runner failure | 2026-09-26 | fe92bc3 | passed | [260926-ffr-ensure-phase-18-payload-mutation-seams-r](./quick/260926-ffr-ensure-phase-18-payload-mutation-seams-r/) |
| 260926-uzs | Archive completed Phase 21 under provisional M004 and refresh the verification/evidence handoff | 2026-09-27 | 397753f | Verified | [260926-uzs-prepare-the-completed-phase-21-for-the-m](./quick/260926-uzs-prepare-the-completed-phase-21-for-the-m/) |
| 15 | Preserve approved Phase 22 decisions and M004 research links for context-clear handoff | 2026-09-27 | — | — | — |
| 260927-ha3 | Refresh Phase 22 execution handoff in STATE.md after planning completion | 2026-09-27 | — | passed | [260927-ha3-refresh-phase-22-execution-handoff-in-st](./quick/260927-ha3-refresh-phase-22-execution-handoff-in-st/) |
| 260927-o7y | Add recurring Phase 22 README contract evidence and close objective UAT | 2026-09-27 | c51abc7 | passed | [260927-o7y-automate-phase-22-readme-uat-and-make-ve](./quick/260927-o7y-automate-phase-22-readme-uat-and-make-ve/) |
| 260927-j11 | Allow dotted GSD gate IDs and resume Phase 22 wave dispatch | 2026-09-27 | 961069f | — | [260927-j11-allow-dotted-gsd-gate-ids-in-the-secure-](./quick/260927-j11-allow-dotted-gsd-gate-ids-in-the-secure-/) |
| 260928-rta | Record Schway as the chosen public language name in active identity and planning docs; preserve archived history and record the deferred distribution-identifier migration boundary | 2026-09-28 | 0382c16 | passed | [260928-rta-record-schway-as-the-chosen-public-langu](./quick/260928-rta-record-schway-as-the-chosen-public-langu/) |
| 260928-sof | Record the empty public GitHub repository github.com/szTheory/schway and the no-PII, no-source-push boundary | 2026-09-28 | — | passed | [260928-sof-record-the-empty-public-github-repositor](./quick/260928-sof-record-the-empty-public-github-repositor/) |
| 261001-ikw | Archive the original checkout and restore the current source to the canonical schway folder | 2026-10-01 | — | passed | [261001-ikw-archive-the-original-checkout-and-restor](./quick/261001-ikw-archive-the-original-checkout-and-restor/) |
| 261001-wmx | Close Phase 25 security audit findings and repair integration regressions | 2026-10-02 | 95ce75b | passed | [261001-wmx-close-phase-25-security-audit-findings-a](./quick/261001-wmx-close-phase-25-security-audit-findings-a/) |
| 261002-8ry | Pin the two measured Phase 25 groundedness R2b validation commands and assign their existing P25 owners; preserve classifier behavior and verify the frontier and ownership gates. | 2026-10-02 | de039e0 | Verified | ./quick/261002-8ry-pin-the-two-measured-phase-25-groundne/ |
| 261002-4wy | Regenerate the validation corpus run record and manifest from the current consumer-derived pair list after Phase 25 validation became eligible; preserve the fail-closed test gate and verify the isolated test plus full Go suite. | 2026-10-02 | f4962f8 | Verified | ./quick/261002-4wy-regenerate-the-validation-corpus-run-rec/ |
| 261002-ahx | Record shift-left verification defaults and automate Phase 25 evidence-index link verification. | 2026-10-02 | fe1bc92 | Verified | [261002-ahx-record-shift-left-verification-as-the-de](./quick/261002-ahx-record-shift-left-verification-as-the-de/) |
| 261002-awt | Link Phase 24 physical-cleanup observer and hosted receipt in README, and pin them in the focused evidence contract. | 2026-10-02 | a01ae6f | Verified | [261002-awt-link-the-phase-24-native-physical-cleanu](./quick/261002-awt-link-the-phase-24-native-physical-cleanu/) |
| 261002-cqo | Record merged M004 closeout and live verifier handoff without replaying UAT. | 2026-10-02 | dc5688c | complete | [261002-cqo-record-the-merged-m004-closeout-and-repl](./quick/261002-cqo-record-the-merged-m004-closeout-and-repl/) |
| 261002-fab | Repair Phase 25 threat-ID collisions and finalize M004 handoff | 2026-10-02 | ca2bf77 | Verified | [261002-fab-repair-duplicate-phase-25-security-threa](./quick/261002-fab-repair-duplicate-phase-25-security-threa/) |
| 261002-gz6 | Repair Phase 25 verification commands flagged by groundedness audit | 2026-10-02 | 362bed7 | passed | [261002-gz6-repair-phase-25-verification-commands-fl](./quick/261002-gz6-repair-phase-25-verification-commands-fl/) |
| 261008-lfw | Critically assess Dashbit AI-era ideas and plant three dormant planning seeds | 2026-10-08 | a3df51b | passed | [261008-lfw-critically-assess-dashbit-ai-era-languag](./quick/261008-lfw-critically-assess-dashbit-ai-era-languag/) |
| 261013-hht | Switch OpenGSD to Codex with 6.1 Sol top tier and audit project model settings | 2026-10-13 | 23d1cff6 | passed | [261013-hht-switch-opengsd-runtime-from-claude-to-co](./quick/261013-hht-switch-opengsd-runtime-from-claude-to-co/) |

## Deferred Items

| Category | Item | Status | Deferred At | Milestone |
|----------|------|--------|-------------|-----------|
| debug_sessions | phase40-product-diagnostics | diagnosed (acknowledged) | 2026-12-14 | M008 |
| deferred_items | Phase 39/deferred-items.md: WINDOWS.md row 13 table and JSON mismatch | acknowledged | 2026-12-14 | M008 |
| deferred_items | Phase 40/deferred-items.md: WINDOWS.md append rejected on the same row 13 mismatch | acknowledged | 2026-12-14 | M008 |
| deferred_items | Phase 41/deferred-items.md: gofmt drift | acknowledged | 2026-12-14 | M008 |
| deferred_items | Phase 41/deferred-items.md: accepted Unit-route diagnostic limits | acknowledged | 2026-12-14 | M008 |
| deferred_items | Phase 41/deferred-items.md: accepted pre-freeze limits, including the unchecked native longest_line write | acknowledged | 2026-12-14 | M008 |
| quick_tasks | 260928-tzu-prepare-a-public-ready-schway-repository | missing (acknowledged) | 2026-10-10 | M005 |
| quick_tasks | 261002-4wy-regenerate-the-validation-corpus-run-rec | unknown (acknowledged) | 2026-10-10 | M005 |
| quick_tasks | 261002-8ry-pin-the-two-measured-phase-25-groundne | unknown (acknowledged) | 2026-10-10 | M005 |
| seeds | SEED-261008-trz | dormant | 2026-10-10 | M005 |
| seeds | SEED-261008-z1g | dormant | 2026-10-10 | M005 |
| seeds | SEED-261008-z1s | dormant | 2026-10-10 | M005 |
| deferred_items | Phase 10/deferred-items.md: originvalidate_test.go transitiveImportsViolation spawns `go list -deps` via bare exec.Command with unbounded .Output() — violates TestSourceNeverSpawnsUnboundedProcesses (D-02-01) | acknowledged | 2026-09-14 | M002 |
| deferred_items | Phase 10/deferred-items.md: corevalidate.peerDeriveOriginFacts has no core.OpCall case — borrow-returning PublicOrigin forwarded from a callee is always reported NOT Callable by the origin peer | acknowledged | 2026-09-14 | M002 |
| deferred_items | Phase 10/deferred-items.md: corevalidate.Result.LoanEndpoints() is incomplete for a branched function when Validate fail-fasts on an unrelated problem — three-way endpoint comparator scopes around it | acknowledged | 2026-09-14 | M002 |
| deferred_items | Phase 27.1: F3 app-run --evidence=events in-route peer validation (by design today; not implemented in 27.1) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: F4 unified fixed-point budget counting across checker/corevalidate/originvalidate (semantic admission change; not implemented) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: F5 reachable output-ceiling input (keep defensive guard, seam-tested; not implemented) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: IN-01 distinguish fwrite failure from output-limit exhaustion (changes emitted C/status; not implemented) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: IN-02 dedupe reason literals (five-package refactor; not implemented) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: Canonical formatting of examples/fizzbuzz.schway and examples/sum_to_n.schway (changes pinned hashes; bundle with a deliberate re-evidence run) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: Build corevalidate failure as a diagnostic (not implemented) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: RunInterpreterCommandFile re-read in publishedOriginProblemFile (not implemented) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| deferred_items | Phase 27.1: Gate ancestor-revision acceptance (rejected for now, D-27.1-06) | deferred (D-27.1-10) | 2026-10-10 | M005 |
| Runtime | Effects, async, actors, scheduling, managed heaps | Deferred | Initialization | Post-M001 |
| Ecosystem | Packages and first-party application kits | Deferred | Initialization | Post-M001 |

## Session Continuity

Last session: 2026-12-15T18:44:50.980Z
Stopped at: Completed 43-11-PLAN.md
Resume file: none
Next action: `/gsd-discuss-phase 43` (CI feedback).

Routing resolution — 2026-10-10 (historical; superseded by the M006 line above): the Phase 27 routing notes below describe M005 and are complete.
Routing resolution — 2026-10-03 (current): Phase 27 has eight of ten plans
complete; 27-09 is next. Plan 27-08's literal-answer matrix, reached mutations,
overflow/zero controls, occurrence-aware peer controls, separate capacity
verdicts, Unit capture, and public CLI selectors passed at the current source
revision. The focused 27-07 output-limit and Phase 26 event/overflow regressions
also passed. No full local suite was run.
`init.progress` continues to select Phase 26 because its five-plan verification
fingerprint is stale after Phase 27 changed compiler sources. Defer that
verifier-only refresh until Phase 27 source changes stabilize, then follow its
`$gsd-execute-phase 26` route without replaying implementation plans. Continue
Phase 27 now without replaying plans 27-01 through 27-08. Phase 26 hosted
receipts remain historical evidence at their recorded revision, not current
Phase 27 receipts.

Routing resolution — 2026-10-02 (historical; superseded above): Phase 25 plans 25-01 through 25-07
are complete and summarized. Goal-backward verification passes 6/6 must-have
truths and 5/5 roadmap criteria; `phase complete --phase 25` updated ROADMAP
and STATE. Hosted run 36971855722 passed the checks and current evidence
aggregate jobs on Linux/x86_64 and macOS/arm64. All 18 foreign/shared/exclusive
× host × lane rows passed at merge revision
`a90c27c5b432ef6fc59fbafaa68b50a1374ae138`; EVD-10 is closed. The independent
README cold-read and focused link checks are recorded separately from CI. The
older 2026-10-01 routing note below is historical and superseded by this
receipt; its local-only limitations were accurate at that earlier time.
PR #1 (`https://github.com/szTheory/schway/pull/1`) is merged by squash commit
`5dda7be06067ee19d57dc7efbde9ce9d03cf661b`. Final PR head
`68b820ba0f1e92dbadf89f386e548dfcdd09730e` was tested by hosted run
`37005701631` (`https://github.com/szTheory/schway/actions/runs/37005701631`),
whose overall conclusion and `checks` plus `current evidence aggregate` jobs
are successful on Ubuntu and macOS. Keep the final PR head, CI receipt, and
squash commit as distinct identifiers. `state.json` marks Phases 22–25
complete; `init.progress` confirms all four have current passing verification
and no work in progress. Phase 22's objective README contract UAT remains
complete 1/1; preserve it. Both Phase 23 and Phase 25 required only verifier
refreshes, with no plan or UAT replay. This routing snapshot is superseded by
the final closeout amendment at the end of this file. Do not route to
`$gsd-verify-work` or replay plans.
Routing resolution — 2026-10-01 (historical; superseded by 2026-10-02 closeout): Phase 25 plans 25-01 through 25-06
are complete and summarized. The local full and race suites, vet, build,
groundedness/census checks, README/evidence contracts, and macOS/arm64 baseline,
optimized, and ASan+UBSan family receipts pass. The evidence script marks Linux
rows incomplete. Phase 25 remains open until the hosted native macOS/Linux
family-by-lane receipts satisfy EVD-10; do not infer closure from local checks.
Routing reconciliation — 2026-10-01 (pre-closeout; superseded below): `init.progress` still reports Phase 22 as
the earliest phase because Phase 22 and 23 verification reports are stale at
this source revision. `init.execute-phase 22` and `23` confirm all 3 and 7 plans
are summarized; Phase 22's completed UAT remains present. `init.execute-phase
24` reports only Plan 24-03 runnable. Plan 24-03 changes shared compiler and CI
inputs again, so finish it before refreshing the stale verifier reports through
their execute-phase gates. Do not replay completed plans or UAT.
Routing note — 2026-09-29 (historical; superseded 2026-09-30): `init.progress` reported Phase 22 verification stale and Phase 23 `gaps_found`; `init.execute-phase 23` reported all 7 plans complete and none incomplete. The then-current Phase 23 report identified the missing hosted Ubuntu receipt.
Routing note — 2026-09-30 (pre-closeout; superseded below): Phase 22 verification passed 5/5 and Phase 22 is complete. Phase 23's seven plans were complete. Hosted run 36707529870 passed Ubuntu/macOS check suites and both evidence aggregates at public source SHA `f991298b29779838a2b1a5c3cd5ac90aafcb84fc`; its optional validation-corpus receipt was skipped by configuration. At that point the 2026-09-28 Phase 23 report still needed a verifier-only refresh; do not repeat its plans or UAT.
Routing resolution — 2026-09-30 (historical; superseded below): Phase 23's refreshed verification passes 5/5 and binds hosted run 36707529870; Phase 23 is complete. No local project suites or human UAT were rerun/required. Phase 24 is next, but its directory has no CONTEXT.md or PLAN.md, so discuss its scope before planning. Exact next command: `$gsd-discuss-phase 24`.
Routing note — 2026-09-27: Phase 22's objective README contract UAT passed,
the refreshed verifier is `passed` at 17/17 truths, and the old subjective
readability gate is historical only. Phase 22 is transitioned; continue with
Phase 23 discussion. Phase 21 remains archived prework; do not replay its UAT.

The notes below predate the close and are kept as durable context a
context-cleared planner would otherwise re-derive. Their phase-directory paths
now live under `.planning/milestones/M002-phases/`.

### Phase 11 discussion — 2026-09-11 (no code changed)

`11-CONTEXT.md` is the authority; these are the items a context-cleared planner
must not re-derive, restated here because at this project's 200k window the
planner does NOT auto-load prior-phase files.

1. **Critical path: `corevalidate.peerDeriveOriginFacts` has no `core.OpCall`
   case.** Entered as one of five Phase 10 carry-forwards; four independent
   researchers hit it from four directions (reducer blocker, gate second-knower
   risk, shape-register headline row, negative-control route). **Experiment Q-01
   in 11-CONTEXT.md decides whether QLT-05 is reducer work or Phase 10 debt
   work. Plan for both branches.**

2. **LIVE CACHE SOUNDNESS HOLE — `internal/compiler/cgen/*.go` is not a declared
   cache input.** Edit `cgen`, re-run with unchanged `.lang` fixtures, and
   `cache.Consult` (`session_phase6_verify.go:307`) can serve a binary built by
   the OLD cgen against the NEW interpreter. Not among D-06-13's four declared
   escapes (hole 3 is *nondeterministic* codegen, not *changed* codegen).
   **Phase 11 is the phase that rewrites cgen.** Claimed, not yet confirmed —
   experiment Q-02 settles it in an afternoon. Fix before any cache work.

3. **Three ROADMAP amendments to Phase 11 criterion 3, evidence-backed, NOT yet
   applied to ROADMAP.md** (deliberately left for human ratification at the
   planning checkpoint): the divergence signature `interpreter == -O0 != -O3` is
   factually wrong for the interprocedural sequel — measured on this host it is
   `interp == -O0 == -O3 != (-O3 -flto)`; "fails red before its fix" presupposes a
   constructible shipped defect that M002 cannot express; and a toolchain-pinned
   re-measurement clause is missing (exploitation is non-monotonic in inlining
   aggressiveness). See D-11-20/21/22.

4. **Phase 11 emits ZERO call-boundary alias attributes (D-11-09).** Two pointers
   to one object cannot exist across a Lang call boundary in M002 — one parameter
   per function, no globals, no callbacks, no address-escaping foreign contracts,
   and `check` already refuses passing one place to two calls. A call-boundary
   `restrict` would promise about a hazard that cannot exist. The mid-phase gate's
   zero-attribute state becomes terminal, not a waypoint. **Consequence: NAT-05 is
   satisfied by an explicit empty set — a requirement weakened by evidence
   (D-11-10), and `-flto` is inert by construction over the corpus (D-11-25).**
   Both must be stated in 11-VERIFICATION.md, not implied.

5. **QLT-06 splits a/b on the OWN-05 precedent (D-11-39).** 06a Complete at
   Phase 07 (`ClosureDigest`, mutation-killed by two independent knowers); 06b
   Complete-by-abstention at Phase 11 — nothing interprocedural is cached because
   `ArtifactSpec.FixtureSource` already hashes the whole program, which strictly
   dominates any closure key in a single-unit language. A closure key here would
   be a soundness-LOOSENING change. Do not wire `ClosureDigest` into `cache.Input`.

6. **S-006's eviction figures (100%/92%/43%) are an upper bound on a model, not a
   measurement** (D-11-40). `ClosureDigest` chains over signature summaries, never
   bodies, so a body-only edit does not move a caller's digest. Do not re-quote
   them as measured.

7. **Seven pre-planning experiments (Q-01..Q-07) are defined in 11-CONTEXT.md**,
   each under an hour, each able to invalidate a decision before a planner spends
   real time. Q-01 and Q-02 must run before any plan is written.

### Stock-taking pass — 2026-09-11 (no code changed)

An expressiveness/maturity review ran at the Phase 11 gate. Everything it found
is recorded in the two durable files above; the three non-derivative findings:

1. **32 single-function guards, not 2.** Phase 11's real scope. Recorded in
   ROADMAP.md § Phase 11 "Scope input verified at the planning gate".

2. **`reduce` is a Phase 11 subject, not a consumer.** `reduce.Reduce` hard-errors
   on multi-function seeds, so success criterion 4 is unreachable by widening
   `cgen` alone. Same ROADMAP anchor.

3. **`LANGUAGE-MATURITY.md` had gone stale by its own triggers** (reported 58
   programs/1,633 lines; actual 89/3,096) and is now refreshed. Its strategic
   read held up; only the snapshot was wrong.

Unchanged by this pass: arithmetic, iteration, and strings/arrays remain **on no
roadmap at all** — the maturity file's most important standing entry. M003 does
not exist yet (`MILESTONES.md` holds M001 only).

## Historical Operator Next Steps (undated; superseded 2026-10-02)

The following Phase 23 instruction is retained as historical context. It was
completed and is superseded by the current M004 closeout and live verifier
handoff above.

- Continue with `$gsd-discuss-phase 23 --auto` to lock the live allocation witness,
  bounded input contract, and physical cleanup evidence before planning.

### Gate override — Phase 08 decision coverage (2026-09-09)

`check.decision-coverage-plan` returned `passed: false` during `/gsd-plan-phase 08` with
`total: 32, covered: 0, uncovered: []` and the message "decisions could not be fully parsed".
This is a parser false-negative, not a dropped decision: 08-CONTEXT.md carries 40 `D-08-NN`
decisions and all 40 are cited across `08-01..08-06-PLAN.md` + `PHASE-08-DEBT.md` (verified by
direct set difference; zero uncovered). The parser rejects bullets whose `:` sits inside the bold
span, e.g. `- **D-08-01 (the falsification that decides the area):**`. Override accepted by the
user; verify-phase should re-surface it.

- Phase 10 decision-coverage gate: OVERRIDDEN at plan time (user: "Proceed anyway"). The gate could not parse `10-CONTEXT.md`'s `- **D-10-NN (title):**` bullets (reported 0/56). Direct check: 59/61 D-10-NN decisions are cited in `10-01..10-09-PLAN.md`; D-10-60 and D-10-61 are discharged by `PHASE-10-DEBT.md`. Re-surface at /gsd-verify-phase 10.

### Final M004 closeout amendment — 2026-10-02

Phases 22–25 are complete and their current verification reports pass. Phase 23
passes 11/11 goal truths; Phase 25 passes 6/6 must-have truths and 5/5 roadmap
criteria. The Phase 25 duplicate threat-ID gate is clear, its canonical security
register remains 15/15 closed at ASVS L1, and the hosted dual-host matrix remains
18/18 from run 36971855722. Final-head CI run 37005701631 passed on Ubuntu and
macOS. The uncached repository suite passed locally with
`GOCACHE=/tmp/schway-phase-handoff-gocache go test -count=1 ./...`.

No human UAT is pending: Phase 22's objective UAT remains complete 1/1, and the
current Phase 23 and Phase 25 reports require no human verification. Phase 25
was the last M004 implementation phase. After `/clear`, run the exact next GSD
command `$gsd-new-milestone` to shape the practical-computation milestone,
starting with `sum_to_n` and then FizzBuzz. Do not run `$gsd-next`, replay phase
plans, or reopen Phase 25 implementation.

## Historical Operator Next Steps — pre-audit freshness refresh

- Exact next command: `$gsd-execute-phase 33` for gates/verifier only. Phases 34/36 pass; 33/35/37 are stale after the native caller repair. Re-query after each. Explicitly disposition Phase 33 CR-03/04 through mandatory M007 audit before Phase 38 freeze; Phase 36 WR-02 stays separate comment debt. Preserve completed plans/UAT and user config edits.

### Phase 33 completion handoff — 2026-10-13

All five plans and four roadmap truths are complete; canonical `verification.status` is passed. QLT-13, QLT-14, QLT-15 and EVD-16 have current focused witnesses. Validation is compliant, the level-1 security register has zero blocking open threats, and the final standard review is clean. CR-01's malformed controls bypass is fixed with six regression cases; its ledger retains zero open findings. M006 receipts remain historical and Phase 38 owns current hosted receipt binding.

The next command is `$gsd-discuss-phase 34`: `init.progress` identifies Phase 34 as not started with no directory, plans or context. STATE's generic Ready to plan position is not evidence that discussion exists. The living documents and `33-TRANSITION-CHECK.md` record the next three capabilities and dormant seed dispositions.

Completion returned two summary-file warnings: the path scanner treated `sh -n scripts/check-freeze.sh scripts/check-receipts.sh scripts/codedigest.sh`, `git show f78802b1:scripts/verify-phase32.sh` (33-03), and `sh -n scripts/verify-phase32.sh` (33-04) as file names. These are recorded commands, not missing artifacts; all four current scripts exist, shell syntax passes, and the archived producer was inspected during execution. No real artifact gap or human verification remains.

### Phase 34 completion handoff — 2026-10-13

Phase 34 is complete at canonical passed verification: 38/38 truths, all 70 selected root test names freshly executed, zero behavior-unverified truths, all review findings fixed, L1 security register closed, and compliant validation. Dynamic-shift hint remains Phase 35/BIT-02. Completion's one summary warning is a shortened `protocol/presentation.go` reference; the full `internal/compiler/protocol/presentation.go` exists and was verified. No artifact or human-UAT gap follows from that scanner warning.

Routing reconciliation: the Phase 34 shared-file changes legitimately stale Phase 33's covered-input fingerprint. `init.execute-phase 33` returns zero incomplete plans; `init.progress` points to `$gsd-execute-phase 33` for verifier regeneration. This refresh is in progress; do not replay completed plans or claim a current Phase 33 verdict from its historical report. Phase 35 is the next feature phase, and no Phase 35 execution has begun. Preserve user configuration edits. M006 receipts remain historical; Phase 38 owns final hosted binding.

### Phase 33 successor refresh resolution — 2026-10-13

The earlier in-progress refresh note is superseded. Phase 33 now passes 60/60 must-haves, with 27 prohibitions checked and 47 distinct selected test names / 48 package-qualified executions passed. Its refreshed review is clean, prior CR-01 disposition remains fixed, validation is compliant, security has 17 authored closures, and CLI/UI applicability is recorded without a graphical claim. No implementation plan was replayed and no new source change was needed.

Both canonical verification statuses are passed. `init.progress` reports two complete phases, no current phase/work in progress, and Phase 35 as the next not-started phase. Phase 34's report correctly distinguishes 70 distinct selected names from 73 package-qualified executions. The exact next action is `$gsd-discuss-phase 35`, not a repeat verification or implementation command. The temporary auto-chain flag is false; the user's two xhigh routing-effort edits remain uncommitted. No push/hosted dispatch or Phase 35 execution has begun; Phase 38 remains final hosted-receipt owner.

### Phase 36 handoff — 2026-10-15

Eight plans complete; current independent verification passed 32/32.
Arguments are evaluated once in source order; per-parent/per-site dynamic
identity proves causal attribution only; optional capture preserves actual
application results and defects. All 24 L1 threats are closed and review has
no open findings. Proof-bridge details and source-bound local captures are in
`phases/36-scalar-helper-calls/36-TRANSITION-CHECK.md`.

Next command: `$gsd-discuss-phase 37`. Phase 37 has no context or plans yet.
This execution used `--no-transition`: do not start Phase 37 from this handoff.
No hosted M007 receipt is claimed. Preserve completed UAT and archived facts.

### Phase 37 completion handoff — 2026-10-15

Canonical completion ran once after the independent 14/14 passed verdict.
All nine plans/21 tasks and APP-13/MOD-07/APP-14/DX-24 are complete; security
has 31/31 closed dispositions, validation is compliant, and review has zero
open findings. Current repaired-source receipts and exact independent checks
are linked in `phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-CLOSEOUT.md`.
Earlier Phase 37 receipts and prior hosted receipts retain their historical
scope. No hosted M007 receipt, Linux run or human readability claim is made.

`init.progress` reports 33–36 stale, 37 passed and 38 not started;
`init.execute-phase` returns zero incomplete plans for 33–36. Refresh only
their gates/verifiers, beginning with `$gsd-execute-phase 33`, and re-query
progress after each. M007 audit/gap closure precedes Phase 38. Preserve
completed UAT and all archived decisions. The temporary chain flag is false;
user routing-effort edits remain uncommitted. No Phase 38 planning, push or
hosted dispatch began. The current three next capability recommendations and
all dormant-seed dispositions are in the linked closeout.

### Phase 33 refreshed completion handoff — 2026-10-15

The new independent report passes 60/60 and binds 59 files; canonical status
is passed. All five original plans and completed UAT were preserved. Final
parent evidence has 49 exact roots and seven metadata/ledger roots, without
missing/fail/skip. Four review warnings were repaired with reached controls;
the canonical ledger retains zero of five findings open. Security has 17
closed L1 dispositions; no dependency was added.

phase.complete 33 ran once and projected next unimplemented phase 38, while
fresh init.progress identifies Phase 34 as the earliest actual gate. Reports
34-37 are stale, plans complete. Follow `$gsd-execute-phase 34`, preserve UAT,
re-query after each refresh, then audit before Phase 38. Completion's command
strings were scanner warnings, not missing artifacts. 33-CLOSEOUT.md records
exact evidence boundaries, dormant seeds and the three next capabilities.

### Phase 34 refreshed completion handoff — 2026-10-15

Eight plans/seven waves remain complete; independent verification passes
38/38 with an 84-file fingerprint. The parent passed 45 mapped validation
roots and 110 regression roots; independent source/hash checks and seven
bounded command groups passed. No implementation/UAT replay or new dependency.
Review is clean with three historical fixed warnings; 19 L1 threats are closed.

phase.complete 34 ran once, projecting next unimplemented phase 38. Fresh
init.progress identifies Phase 35 as the earliest real gate: 33/34 passed,
35-37 stale, all their plans complete. Follow `$gsd-execute-phase 35`, preserve
UAT, re-query after each refresh, then audit M007 and close gaps before 38.
The generic state.json projection is preserved rather than manually rewritten.
The summary warning is a shortened presentation.go path; the complete file
exists and was verified. No placeholder Phase 38 directory is warranted.
[34-REFRESH-CLOSEOUT.md](phases/34-agent-diagnostics-floor-and-surface-manifest/34-REFRESH-CLOSEOUT.md)
records evidence limits, scoped dormant seeds and the three capability recommendations.

### Phase 35 refreshed completion handoff — 2026-10-15

Eight plans/seven waves remain complete. Independent verification is passed,
38/38, with a 114-file fingerprint; both formerly unwired prohibitions now
have canonical mechanical bad-RED/clean-GREEN/default-GREEN evidence. No
human item remains. Final focused regression passed 175 root executions,
including all 41 source mutants and focused optimization/UBSan lanes. The
66-path cumulative review is clean, and 24 L1 threats remain closed. The
coverage adapter and test-only acceptance wiring changed; production semantics,
dependencies, frozen fixtures, historical receipts and completed UAT did not.

phase.complete 35 ran once with zero warnings, projecting next unimplemented
phase 38. Fresh init.progress identifies Phase 36 as the earliest real gate:
33/34/35 passed, 36/37 stale, all their plans complete. Follow
`$gsd-execute-phase 36`, preserve UAT, re-query after each refresh, then audit
M007 and close gaps before 38. The canonical state.json projection is retained;
no placeholder 38 directory, hosted dispatch or receipt binding began.
User config bytes and false ephemeral chain flag are preserved. [35-REFRESH-CLOSEOUT.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH-CLOSEOUT.md)
records evidence boundaries, dormant seeds and the three next capabilities.

### Phase 36 refreshed completion handoff — 2026-10-15

Eight plans/seven waves remain complete. Independent verification passes 32/32,
with 62 bound inputs, 24 artifacts, 26/26 decisions and both mechanical prohibitions
green. Mapped 84 roots and regression 179 root executions passed, no missing/fail/skip.
The sole metadata gap was four completed-phase roadmap count placeholders;
all were independently closed. The 53-path review found one documentation warning
WR-02, deferred with an owner; historical WR-01 remains fixed. No source,
dependency, fixture, historical receipt or completed UAT changed.

phase.complete 36 ran exactly once with zero warnings. Fresh init.progress
reports 34/36 passed, 33/35/37 stale. The new review/disposition records are covered
by the old 33/35 reports. Exact next command is `$gsd-execute-phase 33`, then
re-query after each refresh; M007 audit/gap closure precedes 38. Canonical
state.json retains next-unimplemented 38. Config bytes, persistent settings and
false ephemeral chain flag are preserved. No Phase 38 planning, push or hosted
binding began. [36-REFRESH-CLOSEOUT.md](phases/36-scalar-helper-calls/36-REFRESH-CLOSEOUT.md)
records all evidence limits, seed dispositions and the three next capabilities.

## Phase 33 second refresh handoff — 2026-10-15

Source inspection and an actual pre-fix source overlay reproduced CR-02
terminal false accepts. The causal peer now binds ordinary terminal core
attribution, root outcome kind, explicit defect reason and activation
closure; it still does not replay numeric values. Independent verification
passes 60/60 with 65 covered inputs. Two pre-existing propagation false
rejections, CR-03/04, remain reviewer-classified BLOCKER findings deferred to
the execution-peer maintainer through the mandatory M007 audit before freeze.
The review is not clean; the verifier found no Phase 33 must-have gap.

New local checks passed 184 names /196 root executions /16 packages with
zero missing/fail/skip; the receipt binds 177 input hashes and16 raw logs.
The actual pre-fix overlay fails 30 test nodes; clean controls pass. The
verifier independently checked bindings and critical controls, corrected its
own stale fingerprint copy, and canonical status then passed. Historical
receipts remain at their revisions; no hosted/Linux result, new dependency,
language admission, human-readability result or latency distribution follows.

Fresh progress:33/34 passed,35/36/37 stale. Exact next gate is
`$gsd-execute-phase 35`, then re-query; M007 audit must explicitly resolve
CR-03/04 and other gaps before Phase 38. Three recommendations remain audited
same-source two-host CRC receipts, proposed M008 wc/longest_line, then bounded
fixed-schema key=value parsing. Their programs, blockers, complete slices,
checker obligations, evidence/debt, owners and reprioritization conditions,
plus source/consumer dispositions retaining z1g/trz/z1s dormant, are in
[33-REFRESH2-CLOSEOUT.md](phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-REFRESH2-CLOSEOUT.md).
Only EVD-17 is active milestone scope; no future consumer or seed was promoted.

## Phase 35 second refresh handoff — 2026-10-15

Phase 35 passes 38/38 with 87 covered inputs and canonical fresh status;
all 22 task selectors and combined 196-root regression passed, including
41 source mutants, feature optimization/sanitizer lanes and two mechanical
prohibitions. The verifier strengthened its own input coverage after closeout
review. No compiler source or dependency changed. Eight plans/22 tasks/seven
waves and completed UAT are preserved. phase.complete35 ran once, no warnings.

Fresh progress: 33/34/35 passed; 36/37 stale; 38 unplanned. Exact next command:
`$gsd-execute-phase 36`, then re-query, mandatory M007 audit and gap closure,
then Phase 38. Phase 33 CR-03/04 remain deferred critical propagation findings,
and Phase 36 WR-02 remains comment debt; no fix or risk acceptance is implied.
The user config is preserved. Current three capability recommendations and
scoped dormant-seed dispositions are in
phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH2-CLOSEOUT.md.

## Phase 36 second refresh handoff — 2026-10-15

Phase 36 passes 32/32 with 94 covered inputs, 24 artifacts, 19 links and all
26 decisions. Independent review found native caller-shape CR-01; the repair
and two new regressions plus registered emitter call are independently closed.
An initial inventory omission and future-phase plan-count metadata gap were
also corrected without rewriting old acceptance evidence or inventing Phase 38
plans. All 86mapped/repair roots and final239 names/251 roots/16 packages pass;
both mechanical prohibitions prove actual-source RED and clean/default GREEN.

Canonical completion ran once, 8/8 plans, no warnings. Current status is
34/36 passed and33/35/37 stale. Next `$gsd-execute-phase 33`, re-query, mandatory
M007 audit/gap work, then Phase 38. CR-03/04 remain deferred BLOCKER propagation
findings; WR-02 remains deferred comment debt. No risk acceptance, hosted result,
full local suite, dependency, backend, readability or latency claim follows.
See phases/36-scalar-helper-calls/36-REFRESH2-CLOSEOUT.md. Config bytes and
completed UAT are preserved. This invocation stops at Phase 36 closeout.

## Phase 33 third refresh handoff — 2026-10-15

Independent60/60 verification binds232inputs and honors22decisions; final
240names/252roots/16packages pass. CR-05 dynamic scalar defect emission is
repaired, with application outcomes and legacy no-call C bytes preserved.
The initial broad regression failure and final narrowing remain auditable.
CR-03/04/06 are deferred BLOCKER audit obligations; the latter legacy native
defect failure is reproduced on original/current source, not credited green.
OnlyEVD-17 is active. phase.complete33 ran once; summary-scanner warnings
were checked against real scripts/object, and S004 remains expected for38.

Fresh routing:33/34passed;35/36/37stale. Next `$gsd-execute-phase 35`, re-query,
mandatory M007audit/gap closure, then38. Preserve completed plans/UAT and user
config. Do not auto-start another phase. Source/guarantee changes justify
refreshes; status-only bookkeeping should not churn shared covered documents.
See phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-REFRESH3-CLOSEOUT.md.

## Phase 35 third refresh handoff — 2026-10-15

Independent 38/38 verification binds 88 inputs; all four BIT requirements,
48 artifacts, 24 links and 23 decisions pass. All 72 mapped roots and bounded
240 names/252 regression roots/16 packages pass, with 41 Phase 35 source mutants
and focused optimization/UBSan lanes. Report command-table formatting was fixed
by its owner after the final guard caught it; both grounding guards now pass.
No implementation or historical receipt changed. phase.complete35 ran once,
8/8 plans, zero warnings. User config and UAT history are preserved.

Fresh progress: 33/34/35 passed; 36/37 stale; 38 unplanned. Next
`$gsd-execute-phase 36`, then re-query; mandatory M007 audit/gap closure must
disposition Phase 33 CR-03/04/06 before Phase 38. CR-05 remains fixed; Phase 36
WR-02 is deferred comment debt. Canonical state.json retains its Phase 38
implementation projection. Do not auto-start another phase. The current
three capability recommendations, complete slices/owners and dormant-seed
source/consumer dispositions are in
[35-REFRESH3-GATES.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH3-GATES.md).
[35-REFRESH3-CLOSEOUT.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH3-CLOSEOUT.md)
records evidence limits and transition bookkeeping.

## Phase 36 third refresh handoff — 2026-10-16

Independent verification passes 32/32 with 102 covered inputs, 24 artifact
declarations, 19 links and all 26 decisions honored. All 86 acceptance roots
and 252 bounded regression executions across 16 packages pass, with zero
missing/fail/skip and freshly checked input/log hashes. Both prohibitions have
bad RED and clean/default GREEN controls; the independent verifier also reran
the dynamic native-defect root. Report coverage omissions and whitespace were
corrected by the report owner; both report-groundedness guards pass.

No implementation, frozen fixture, historical receipt or completed UAT changed.
Review has no new finding; WR-02 remains deferred comment debt. Phase 33
CR-03/04/06 remain deferred BLOCKER obligations for mandatory M007 audit/gap
closure before Phase 38; no fix or accepted risk is implied. No full local
suite, current hosted/Linux result, readability or latency claim follows.

Canonical completion ran once: 8/8 plans, no warnings. Fresh progress reports
33/34/35/36 passed, 37 stale, 38 unplanned. Exact next command is
`$gsd-execute-phase 37`, then re-query and audit. The state.json Phase 38
implementation projection cannot bypass that gate. User configuration is
preserved. Three ranked capabilities and scoped dormant-seed dispositions are
recorded in [36-REFRESH3-TRANSITION.md](phases/36-scalar-helper-calls/36-REFRESH3-TRANSITION.md);
[36-REFRESH3-CLOSEOUT.md](phases/36-scalar-helper-calls/36-REFRESH3-CLOSEOUT.md)
records the acceptance and completion evidence. This invocation stops here.

## Phase 37 freshness closeout handoff — 2026-10-16

All nine plans, 21 tasks and six waves remain complete; no implementation or
completed UAT replay. Independent verification passes 14/14 distinct truths,
27/27 artifacts, 23/23 manually traced links and 24/24 decisions. Its 96-input
fingerprint is v3:sha256:a54740a6c2f3d7f6f36f6fc2370f7cebe1ce9cff65f576283d4a5c78b5900ba8.
Fresh acceptance covers C01–C28 with 60 direct Go owner root executions,
3/3 Node TAP tests and all three bad RED/clean/default GREEN prohibitions.
The registry guard passes two roots and reaches 22 refusal controls. Bounded
regression passes 252 executions / 251 package-name selectors / 240 distinct
names / 16 groups, zero missing/fail/skip and 182 inputs with zero drift.
The verifier independently checks log/input hashes, scalar defect and causal
attribution roots, plus both report-groundedness guards. Security retains
31 closed dispositions, UI is N/A, and current review adds no finding.

Canonical phase.complete ran once. The two repeated summary scanner warnings
are include-label local/adapter.h and standard-library symbol
hash/crc32.ChecksumIEEE; their actual artifacts and owner tests passed.
Fresh init.progress reports 33/34/35/36/37 passed and 38 unplanned. Next
command: `$gsd-audit-milestone`, then scoped gap closure before Phase 38.
CR-03/04/06 remain deferred BLOCKER obligations; WR-02 remains separate
comment debt. Generic state.json projects next-unimplemented Phase 38,
which does not bypass the audit prerequisite. Strict state validation has
only expected S004 for the absent unplanned Phase 38 directory.

37-REFRESH-CLOSEOUT.md and 37-REFRESH-COMPLETION.json record acceptance and
completion. 37-REFRESH-TRANSITION.md records the unchanged ranked next three
capabilities and dormant seed dispositions. Shared living documents need no
status-only rewrite. No source/tests/fixtures, hosted receipts, dependency,
backend or language admission changed. No full local suite, Linux/hosted
result, human-readability or latency-distribution claim follows. Preserve
user config edits and persistent settings; ephemeral auto-chain is false.
This invocation stops at Phase 37 closeout.

## M007 pre-receipt audit handoff — 2026-10-16

The mandatory audit is complete with verdict `gaps_found`, not milestone
completion. All 38 plans/summaries are preserved and canonical verification
for 33–37 is fresh passed. Three-source coverage is 18/19 after manual
resolution of CALL-01/CALL-02/DX-24 summary metadata; EVD-17 remains pending in
unplanned Phase 38. No historical summary, verification, living-roadmap claim,
source/test/fixture or user config was changed.

Independent integration audit traced 26 finite connections: 22 wired, three
broken, one expected pending. Ten flows: six complete, three broken, one
pending. Twelve bounded positive commands passed 24 root executions; two
separate diagnostic overlays reproduce CR-03/04/06. Peer probes are synthetic
core/events paired with current source/review evidence, not source-admitted
interpreter runs. CR-06 reaches actual native.run_failed and preserves its app
control; its diagnostic is not a permanent red/green regression. Raw logs,
overlay snapshots, source hashes and all 38 summary extractions are retained
under audits/M007-2026-10-16. No full local suite or hosted result is claimed.

Exact next command: `$gsd-phase --insert 37 "Close gap: legacy terminal outcomes"`.
The proposed decimal phase groups peer legacy defect/failure attribution and
no-call native defect transport. It needs real interpreter/peer and native
regressions, reached negative controls, preserved app outcomes, and a dated
compatibility decision before changing frozen C. Then rerun the audit before
Phase 38 planning, freeze and hosted binding. This invocation does not insert
or execute another phase. Generic state.json still projects next-unimplemented
38; that projection cannot bypass these current audit blockers. S004 remains
expected until an actual next phase is created.

Phase 36 WR-02 stays nonblocking comment debt. Three ranked next capabilities
remain audited same-source two-host CRC/checksum receipts, proposed M008
wc/longest_line, then bounded fixed-schema key=value parsing. The report names
programs, blockers, complete slices, guarantee changes, evidence/debt, owners
and priority-changing observations. z1g/trz/z1s retain dormant dispositions on
current source/consumer witnesses; no seed or future requirement is promoted.

## Phase 37.1 completed handoff — 2026-10-16

Phase 37.1 passes 22/22 truths. Canonical completion ran once for four plans with zero warnings and no requirement updates. Phases 33–37 are fresh and passed. The scoped Phase 34 UAT records delegated wording acceptance, not a readability measurement. The fresh M007 audit closes CR-03/04/06 with no new blocking regression. EVD-17 is the sole unsatisfied requirement, still unchecked/Pending under Phase 38. WR-02's comment was corrected during the necessary core edit; older deferred notes remain historical.

Four green canonical proofs bind 37 finite inputs and 12 matching lane receipts; the 19-root/254-subtest union and bounded 250-selector/251-event regression pass with recorded reuse and explicit pressure-capture exclusion. Review, security and validation are closed. The closeout, completion receipt and transition table record evidence limits, next capabilities and dormant seeds.

Next: `$gsd-discuss-phase 38`. Preserve completed plans/UAT, original goldens/receipts and user config. Phase 38 planning, freeze, push and hosted dispatch have not started. A future dispatch checkpoint must name the actual freeze commit. SDK completion released its Phase 37.1 milestone lock normally.

Last session: 2026-10-16
Stopped at: Phase 37.1 complete; ready to discuss Phase 38
Resume file: None

## Current corrective-freeze checkpoint — 2026-10-19

Actual sourcebb42d9f8/digest860e92d4…f428b corrects the unused interp-test import and797-event M007inventory, including actual source NUL comparison; production/gate/workflow unchanged. Independent review/security/integration clear the correction;24freshbounded captures/198names/958events,46finite validator controls and currentledgergate pass. Fresh audit18/19leaves onlyEVD17. Allseven canonical verifications pass beforeactualFbinding; final37.2metadata refresh follows audit-marker/ledger-byte change. Actualfreeze93f80a43e57ce505209f5805d822ce40bdaad018/preflightpass, oldremotetipa8cba458,10newcommits/42paths, threefalseinputs. No replacementremoteapproval exists; waitforthatconcretecheckpoint. The priorhostrun failedvet/aggregate, full/racedidnotexecute, no retry. No Plan03ingest orEVD17completion. Protectedconfig/lock/cache/private siblingpreserved.

## Phase38 completion transition — 2026-10-19

Actual user yes resolves the sole claim-scope judgment in38-UAT.md. Canonical verify-work UAT predicate and verification status pass; phase.complete38 executed once with3/3plans and0warnings. Livingroadmap/maturity, seedtriggers and localDashbit appraisal were reread. Retain z1g dormant atQueryCommandFile/search forCRChelperreview withoutmeasuredgap; trz dormant atreadApplicationCapture/replay becausecurrentevidence explainsfailures; z1s dormant atsyntax.Format/checkedsource withoutcontestedform. Three complete capability/owner/priority rows remain in38-TRANSITION: CRC/checksum receipts satisfied (nextaudit), then proposedwc/longest_line, then boundedkey=value. No requirement/experiment/dependency/backend promoted. Graduation scan found no LEARNINGS files (belowfive-item guard), so no promotion candidate. Auto-chain is alreadyfalse and protectedconfig is unchanged; stop at milestone boundary without archive.

Fresh completion documentation evidence: the exact16registry/reconciliation/groundedness/summary-coverage roots passed144run/pass names/2135events in3348ms,0fail/skip/stderr, at unchangedcode1058d299/D096 and planningHEAD8b24b5b1. Raw825347bytes/SHA256bbcba6175f09389b40b67622f91ea5a59777b7d9ca963728f7d0a286c799a174. This newly executed finite check follows the actual human resolution and completion-document writes. Final source/retained-byte gate is repeated against the actual last committedHEAD; no anticipated finalSHA is recorded here.

## Historical Operator Next Steps — Phase39 completion

- Phase39 is complete. Next: $gsd-discuss-phase 40 for Shared ScanStats and
  product types. Preserve M007 paths and approved scope; do not replay Phase39.

## Phase 39 completion handoff — 2026-10-19

Both plans/six tasks are complete and locally committed. Canonical goal verification
passes10/10 truths,8artifact entries,7manually traced links and5/5decisions;
phase.complete39 ran once with2/2plans and0warnings. APP-15/16 are Complete.
Fresh bounded acceptance records139RUN/PASS test/subtest names, plus2Phase36
baseline roots and73documentation-guard executions,0fail/skip/stderr. Raw logs
and their hashes are committed under Phase39. Standard review14files clean,
ASVS1seven distinct threats closed, six-task validation compliant, UI N/A.
The coverage metadata comma-ref mistake was corrected and its groundedness
guard rerun successfully. No source/test changes followed the accepted runtime run.

Transition/PRODUCT-ROADMAP/LANGUAGE-MATURITY record current evidence, authoring
friction, all seven fields for the next three capabilities and z1g/trz/z1s dormant
dispositions. PROJECT records APP15/16 validation and decisions. No LEARNINGS
artifacts qualify for graduation, no Phase39 todo/handoff remains, and global
learnings is disabled. Unrelated Windows workflow row13 mismatch stays deferred.
No full/race, remote/hosted/Linux, latency or human-readability claim. M007
raw paths/bytes and the user's config/cache edits are preserved.

Next: $gsd-discuss-phase 40. This invocation stops at the requested Phase39
boundary; persistent workflow preferences remain unchanged, ephemeral chainfalse.

Final closeout: report-groundedness roots pass2/2 after report creation; canonical
Phase39 status remains passed. Strict state validation has only expected S004
for unplanned Phase40 (no directory yet); no scaffold or pointer workaround.

## Current Phase40 closeout handoff — 2026-10-20

Phase40 is complete. Next command: `$gsd-discuss-phase 41` for explicit file
output and wc. Both current phase gates pass; UAT Test2 records the actual
“okay cool so yeah lgtm then” after the constructor staging explanation.
The original Test1 failure remains resolved history. Direct literal
construction is future polish; do not treat the binding ceremony as a
permanent language goal. No Phase41 context/plan/source was created here.
The fifth Phase40 plan has a named actual UAT witness; review remaining
allocation before Unit widening. Phase42 retains final hosted evidence
ownership. Current three-capability/seed details and scanner-warning
dispositions are in40-CLOSEOUT.md. Preserve frozen evidence and user bytes.

## Operator Next Steps

- Discuss Phase 43 with /gsd-discuss-phase 43
