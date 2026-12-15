# Roadmap: Schway

## M009 — Honest Outcomes and Faster Feedback

**Status:** Active; roadmap created 2026-12-14.

**Granularity:** standard; sequential phase IDs, continuing after 42.

**Requirements:** [12 active IDs](REQUIREMENTS.md), assigned exactly once.

**Research:** [Synthesis](research/M009/SUMMARY.md), [correctness and debt](research/M009/QUALITY.md), [CI and delivery](research/M009/DELIVERY.md).

A program that loses its output says so, a program that `check` accepts builds,
and the hosted loop gives an answer in about half the time. No new language
surface and no new dependency. The capability order and horizons are in
[PRODUCT-ROADMAP.md](PRODUCT-ROADMAP.md#horizons).

## Milestones

- ✅ **M001 — Source-to-Native Semantic Spine** — Phases 1–6 (shipped 2026-09-07) — [archive](milestones/M001-ROADMAP.md)
- ✅ **M002 — Interprocedural Semantic Spine** — Phases 07–13 (shipped 2026-09-14) — [archive](milestones/M002-ROADMAP.md)
- ✅ **M003 — Computation and Honest Instruments** — Phases 14–20 (shipped 2026-09-26) — [archive](milestones/M003-ROADMAP.md)
- ✅ **M004 — Native Emission Ownership and Resource Discharge** — Phases 21–25 (completed 2026-10-02) — [archive](milestones/M004-ROADMAP.md)
- ✅ **M005 — Practical Computation** — Phases 26–27.3 (shipped 2026-10-10) — [archive](milestones/M005-ROADMAP.md)
- ✅ **M006 — Bounded Byte Utility and Local Modules** — Phases 28–32.1 (shipped 2026-10-12) — [archive](milestones/M006-ROADMAP.md)
- ✅ **M007 — Bitwise Checksum and Composable Scalar Helpers** — Phases 33–38, including 37.1/37.2 (shipped 2026-10-19) — [archive](milestones/vM007-ROADMAP.md)
- ✅ **M008 — Composable Byte Scans and File Utilities** — Phases 39–42 (shipped 2026-12-14) — [archive](milestones/vM008-ROADMAP.md)
- 🚧 **M009 — Honest Outcomes and Faster Feedback** — Phases 43–46 (active)

## Phases

<details>
<summary>✅ M008 (Phases 39–42) — SHIPPED 2026-12-14</summary>

- [x] Phase 39: Scalar longest_line (2/2 plans) — completed 2026-10-19
- [x] Phase 40: Shared ScanStats and product types (5/5 plans) — completed 2026-10-20
- [x] Phase 41: Explicit file output and wc (5/5 plans) — completed 2026-12-14
- [x] Phase 42: Final-source evidence (2/2 plans) — completed 2026-12-14

</details>

- [ ] **Phase 43: CI feedback** - Separate race and ordinary jobs, sharded `session` with a completeness check, readable logs and no closed-receipt replay.
- [ ] **Phase 44: Honest output and exit status** - One regenerable emission golden, then lost output and hidden exit statuses are reported correctly.
- [ ] **Phase 45: Checked programs build** - Self-operand expressions build natively and the post-loop statement refusal is located.
- [ ] **Phase 46: Final evidence** - One hosted receipt for a single source revision on macOS and Ubuntu.

## Phase Details

### Phase 43: CI feedback

**Goal**: A contributor gets a hosted answer in about half the time, with no test lost on the way.

**Depends on**: Nothing

**Requirements**: CI-01, CI-02, CI-03, CI-04, CI-05

**Success Criteria** (what must be TRUE):

1. On macOS and on Ubuntu, a contributor gets race results and ordinary results from separate jobs, and a suite job that runs without the native toolchain requirement fails a check. (CI-01)
2. A contributor can read the aggregate step logs without the long control-events hex lines. CI-04 removes the only steps that print them; M007 and M008 are rechecked at their tags. (CI-02)
3. `session` results come from parallel shards, and a deliberately dropped test, doubled test, new skip or silent shard each fails the run. (CI-03)
4. No job replays a closed-milestone receipt, and every process case and control root those replays ran is shown running in a suite job. (CI-04)
5. The maintainer can compare wall time and queue time, reported separately, before (run 49445076540) and after (two green hosted runs of the new layout), against a goal of under 20 minutes wall. A miss is reported. (CI-05)

**Plans**: 11/12 plans executed

Plans:
**Wave 1**
- [x] 43-01-PLAN.md — Shard script and completeness check, proven to refuse on real events
- [x] 43-02-PLAN.md — Receipt case table in the suite and `session` profile

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 43-03-PLAN.md — Remove the four closed-milestone replays and the Go cache

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 43-04-PLAN.md — Parse jobs by name and split race from ordinary tests

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 43-05-PLAN.md — Shard the suite legs, completeness job and temporary reference job

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 43-06-PLAN.md — Approved reference dispatch, equivalence and skip allowlists

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 43-07-PLAN.md — Two measurement runs, hosted root check and timing record

**Gap closure** *(from 43-VERIFICATION.md)*

**Wave 1**
- [x] 43-08-PLAN.md — Record the missed goal in a shape the groundedness gate accepts

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 43-09-PLAN.md — Weighted shard dealing, per-mode counts, `weights` and `balance` subcommands

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 43-10-PLAN.md — Weights from hosted timing, real-repo deal proven total, recorded projection

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 43-11-PLAN.md — Three race shards and two ordinary shards in the workflow, pinned and rehearsed

**Wave 5** *(blocked on Wave 4 completion)*
- [ ] 43-12-PLAN.md — Decision (measure, hold or amend the goal), two hosted runs on approval, truthful verdict

**Notes**:

- Suggested order: quiet the logs and profile `session`, then split the race job, then shard using the profile.
- The completeness check discovers the test list instead of naming tests, and requires disjoint shards whose union equals it. Before the switch, pass and skip sets are compared once with an unsharded run at the same commit.
- Existing workflow meta-tests and the milestone binding script assume exactly four jobs. Parse jobs by name and assert the native-required environment on every suite job. Leave M007 and M008 validation behaviour as it is, and add no new binder.
- Keep the Go cache off, or run every suite command uncached, so a cached result is never reported as a run.
- This phase needs hosted dispatches. Pushing and dispatching need the user's approval at execution time.

### Phase 44: Honest output and exit status

**Goal**: A user or script can trust the exit status and message of a run: lost output is a failure, and it is reported with the right reason.

**Depends on**: Phase 43

**Requirements**: EMIT-01, OUT-01, OUT-02, OUT-03

**Success Criteria** (what must be TRUE):

1. A maintainer can change emitted C on purpose by regenerating one golden and reviewing its diff, an unintended change still fails, and each retired historical golden is listed with what it guarded and where that guard now lives. (EMIT-01)
2. A native program returning `U64` whose stdout refuses or loses the bytes exits 3 with `unable to write application output` through `app run`, `run --engine=native` and the built binary, including programs that take no path, on macOS and Linux. (OUT-01)
3. The output-limit message and exit 65 appear only when the output limit is exceeded; a failed or short write never produces them. (OUT-02)
4. A script running with `--evidence=events` receives the program's own nonzero exit status (a missing input gives 65, not 125), and an incomplete capture is still reported on stderr. (OUT-03)

**Plans**: TBD

**Notes**:

- EMIT-01 lands before any change to emitted C. The output fix changes emitted C for nearly every program.
- Do not limit the fix to path-taking entries; `sum_to_n` and `fizzbuzz` would stay wrong.
- The defect was reproduced on macOS only. Linux behaviour has to be observed here.
- A child ended by a signal is a different case from a child that exited nonzero, and keeps its current status.
- The emitter-call line inventory and the historical compatibility census can also turn red on these edits.

### Phase 45: Checked programs build

**Goal**: An author whose program `check` accepts gets a native build, and an author refused after a scan loop knows which statement to change.

**Depends on**: Phase 44

**Requirements**: BLD-01, BLD-02

**Success Criteria** (what must be TRUE):

1. Programs with identical operands, such as `y = y`, `y < y` and `y == y`, build natively for every scalar operator and for both `let` and `var`. (BLD-01)
2. Each of those native programs prints the same answer as the interpreter. (BLD-01)
3. An author who puts a statement between a scan loop and its record constructor is told the file, line and statement, in place of an internal code at `[0:0]`. (BLD-02)
4. The same message shows an accepted way to write it, and that rewrite checks and builds. (BLD-02)

**Plans**: TBD

**Notes**:

- The statement stays refused. Only the report improves; no language surface is added.
- Any emitted-C change goes through the single golden from Phase 44.
- Diagnostic edits can turn the saved diagnostic samples and the compatibility census red.

### Phase 46: Final evidence

**Goal**: A reviewer can confirm from one receipt that the finished M009 source passed on both hosts.

**Depends on**: Phase 43, Phase 44, Phase 45

**Requirements**: EVD-19

**Success Criteria** (what must be TRUE):

1. A reviewer can read one receipt naming the run id, commit and code digest of a single source revision. (EVD-19)
2. The receipt shows that macOS and Ubuntu each passed the ordinary, race and shard-completeness jobs at that revision. (EVD-19)
3. A failed or partial attempt is not accepted, and no result is carried over from another run or revision. (EVD-19)

**Plans**: TBD

**Notes**:

- Freeze only after code, workflow and script edits are done, the milestone audit has run and blocking gaps are closed. A later code change voids the receipt.
- Record the receipt in this phase's directory. No new milestone binder or evidence framework.
- M008 is rechecked only at tag `vM008`.
- Pushing and dispatching need the user's approval at execution time.

## Progress

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 43. CI feedback | 11/12 | In Progress | - |
| 44. Honest output and exit status | 0/TBD | Not started | - |
| 45. Checked programs build | 0/TBD | Not started | - |
| 46. Final evidence | 0/TBD | Not started | - |

## Sequencing and standing constraints

CI goes first because every later dispatch then runs on the faster layout, and
gate wiring stays separate from language fixes. The single golden precedes the
output fix, and the final receipt needs the settled job layout and source.

- No new language surface and no new dependency.
- Phase directories 33–42 stay where they are; tests and freeze records read some
  of them by path.
- Each phase runs the inventory, groundedness, reconciliation and
  validation-lifecycle checks locally before a hosted dispatch, and uses the race
  detector wherever a test starts goroutines.
