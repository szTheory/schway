# Phase 42: Final-source evidence - Research

**Researched:** 2026-12-14, at HEAD `8f0d4262`
**Domain:** Repository evidence tooling (POSIX shell, embedded Python, Go tests, GitHub Actions)
**Confidence:** HIGH for the tooling and the local rehearsals; MEDIUM for hosted outcome (full and race suites were not run)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Claude's Discretion
How the M008 producer inventory and its missing, extra and duplicate controls
are built, using the existing freeze, receipt and digest tooling.

#### Fixed by earlier decisions
- Order: build and check the inventory cheaply, run the M008 milestone audit and
  resolve blocking gaps, then freeze the source, then run hosted evidence.
- Push and workflow dispatch are the developer's actions. The plan stops at a
  checkpoint with the exact commands; no agent performs them.
- Full and race suites run on hosted CI. The two local full runs approved on
  2026-12-14 are used up.
- A failed or partial attempt never passes by mixing receipts; a deterministic
  correction needs a new freeze.
- Accepted limit: the Unit-route diagnostics in Phase 41 `deferred-items.md`.
  It stays a disclosed limit and is not fixed here.
- Plan allocation target: 2.

### Deferred Ideas (OUT OF SCOPE)
- Direct U64 literals in flat record constructors.
- A bounded `key=value` checker, once a consumer is named.
- Fixing the accepted Unit-route diagnostic limits.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| EVD-18 | One accepted final-source evidence set covers the M008 utilities and inherited pinned programs on hosted macOS and Ubuntu through the existing full/race and aggregate jobs; M008 inventory with independent exact-subject enumeration and missing/extra/duplicate controls before expensive runs; actual same-attempt receipt bytes bound to source and fixtures; historical M007 success cannot substitute; a deterministic correction needs a new freeze; remote actions separately authorized. | Tooling map, superset-manifest design, enumeration sources, rehearsal results, step order |
</phase_requirements>

## Summary

`check-freeze.sh`, `check-receipts.sh` and `codedigest.sh` need no change: a synthetic M008 manifest (`label=phase42`) passed both gates when run this session. The M007-specific parts are the producer mode in `scripts/verify-phase32.sh`, the binder `scripts/check-milestone-binding.sh`, the manifest, and two steps in `ci.yml`.

The smallest change that keeps M007 intact is: add `testdata/receipts/M008.manifest` as a strict superset of the M007 manifest, add a `--milestone M008` selector to the existing driver, select the binder's literals from a per-milestone profile keyed on the freeze `schema`, and add an M008 producer and upload step beside the M007 ones. Do not edit any M007 step, literal or manifest byte.

The current source passed the M007 producer (17 controls, 106 cases), the other aggregate gates, and all `TestPhase39|40|41` tests on macOS and in an offline Ubuntu 24.04 container. The main hosted risk found is timeout headroom: the `go test ./...` step in the `checks` job has Go's default 10-minute per-package limit, and on the M007 run the session package already took 490 s (macOS) and 457 s (Ubuntu).

**Primary recommendation:** Rehearse the M008 producer on both platforms locally before the freeze (M007's took about 70 s on each), and give the full-suite step a 20-minute timeout through `GOFLAGS` in the same pre-freeze change.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary | Rationale |
|------------|--------------|-----------|-----------|
| Subject inventory | `testdata/receipts/M008.manifest` | session Go test | One declared list; an independent test checks it |
| Production of evidence | `scripts/verify-phase32.sh` on the hosted runner | `ci.yml` aggregate job | Existing producer |
| Source identity | `scripts/codedigest.sh` + freeze SHA | `check-freeze.sh` | Existing |
| Two-host consistency | `check-receipts.sh` | binder | Manifest-driven already |
| Hosted-origin identity | binder + authenticated `gh` reads | developer | Byte gates do not authenticate origin |

## Standard Stack

No new libraries and no external packages (`go.mod` is `go 1.24`, no requirements). Package Legitimacy Audit: not applicable.

## 1. What the tooling accepts today

| File | Bound to M007 / Phase 38? | Accepts M008 today | Change |
|------|---------------------------|--------------------|--------|
| `scripts/check-freeze.sh` | No. Uses only the manifest `label` | Yes (ran) | none |
| `scripts/check-receipts.sh` | No. Manifest-driven: `label`, `programs`, `controls`, `# case` rows | Yes (ran) | none |
| `scripts/codedigest.sh` | No. Paths: `cmd internal examples native scripts testdata go.mod .github/workflows/ci.yml`, minus `*.md` | Yes | none |
| `scripts/evidence-run-record.sh` | Validation-corpus recorder, used only by the opt-in `validation-corpus-receipt` job | n/a | none; not part of EVD-18 receipts |
| `scripts/verify-phase32.sh` | Yes: only `--milestone M007` | No | add M008 selector |
| `scripts/check-milestone-binding.sh` | Yes, throughout | No | per-milestone profile |
| `.github/workflows/ci.yml` | M007 producer and upload steps only | No M008 lane | add two steps |

All line numbers below were read this session.

**Driver (`verify-phase32.sh`).** Literal M007 bindings: the selector (31-41, 44-67), manifest path (78), process case table taken from `M006.manifest` (154-156), the `crc32` build (180-182), and the literal labels `phase38-control-events-hex`, `phase38 control`, `phase38 case` printed by the embedded Python (401-402, 421) and counted by `grep` (430-431). Required change: introduce `milestone_mode` with `receipt_label` in {`phase38`, `phase42`} and a manifest path per milestone; pass the label to the Python. With label `phase38` the M007 output stays identical.

**Binder literals to move into the profile.** `schway.m007-freeze/1` (102); manifest path (108); four preparation paths and `EVD-17-pending` (120-126); marker `phase38-preparation/1` (127, 147); inherited rows compared only against `M006.manifest` (202-211); two-engine programs `crc32`, `crc_low` need exactly two reached events, every other new case exactly one (234-240); log prefixes `phase38-control-events-hex`, `phase38 control`, `phase38 probe` (276, 284, 419); `schway.m007-hosted-run/1` (360); artifact prefix `phase38-receipt-` (400); identity row prefix (420); message prefix `phase38` (29, 558, 562, 567).

M008 profile values: schema `schway.m008-freeze/1` and `schway.m008-hosted-run/1`; manifest `testdata/receipts/M008.manifest`; preparation paths under `.planning/phases/42-final-source-evidence/` plus `.planning/M008-MILESTONE-AUDIT.md`; disposition `EVD-18-pending`; marker `phase42-preparation/1`; artifact prefix `phase42-receipt-`; two-engine programs `crc32, crc_low, longest_line, wc`; inherited source `M007.manifest`, checking `# case`, `# root`, `# event`, `# reached` and `# structured` lines as an ordered byte-identical subset.

Leave unchanged: the four required job names, full/race step success, two artifacts, two logs, same run and attempt, clean tree, expiry, config-history and planning-only final checks (363-442, 444-552).

The profile table is preferred over copying the 570-line binder because one copy of the checks cannot drift. `TestPhase38BindingControls`, `TestPhase38FreezeWorktreeControls`, `TestPhase38FinalCandidateControls`, `TestPhase38FreezeCommitConfigControls` and `TestPhase38WorkflowFailureControls` in `internal/compiler/session/session_phase38_receipts_test.go` are the regression guard. Add the M008 equivalents there or in a `phase42` sibling, including cross-profile refusals (an M007 freeze naming the M008 manifest, and the reverse).

**Manifest.** M007 has 106 case rows (39 inherited from M006), 17 controls and 119 `# reached` rows; its SHA-256 is `5a110d3c4c8fa64a7287da2398e685c1b6eb5cdef1080308be5117fdf8a14690`, matching `38-FREEZE.json`. M008 = those lines unchanged, `label=phase42`, extended `programs=` and `controls=`, and the new M008 rows. A superset gives one log per host that covers inherited and new subjects at the same source and attempt.

**CI.** Add after the M007 upload step in `evidence-aggregate`: a `scripts/verify-phase32.sh M008` step (`PHASE38_RUN_ID` / `PHASE38_RUN_ATTEMPT` or renamed equivalents, `set -o pipefail`, `tee`) and an `always()` upload named `phase42-receipt-<os>-<sha>-<run>-<attempt>`. This repeats the M007 controls inside M008 (236-278 s per host on the M007 run), which is acceptable and leaves M007 untouched.

## 2. Independent enumeration of M008 subjects

### Subject sets

| Set | Independent source (not the producer) |
|-----|---------------------------------------|
| Inherited programs, cases, controls, events | Frozen `M007.manifest` bytes (hash above). Its events are still exact: the M007 producer passed on current source |
| M008 programs | `testdata/phase39`, `phase40`, `phase41` `new-fixture-ledger.json`: `longest_line.schway`, `wc.schway`, `lib/scan.schway`, `lib/longest_line.schway`. The two runnable programs are `longest_line` and `wc` |
| Phase 41 test names | `testdata/phase41/required-subjects.json` (plan-authored exact roots and children) |
| Phase 39/40 test roots | `go/parser` (or the Go test list mode) over `*_test.go`, plus the literal child tables in the test source (for example `wantNames` in `TestPhase41WCIndependentByteAnswers`) |
| Byte answers | Literal vectors: `TestPhase39LongestLinePublicFileMatrix` (10 inputs, both engines), `TestPhase39FileRunOutcomes`, `TestPhase40LongestLineSharedScanPublicMatrix` (12 inputs), `TestPhase41WCIndependentByteAnswers` (19 inputs) |

Recommended M008 controls: the `cmd/schway` public matrices, outcomes, mutation controls and guide for `longest_line` and `wc`; native physical cleanup (`TestPhase39LongestLinePhysicalCleanup`, `TestPhase40SharedScanPhysicalCleanup`, `TestPhase41UnitFilePhysicalCleanup`, `TestPhase41UnitFileBrokenPipeOutcomes`); session source identity (`TestPhase41WCSharedScanIdentity`, `TestPhase40SharedScanSourceIdentity`); surface/diagnostic (`TestPhase41InstalledUnitSurface`); and the six peers' owner controls. Each new `# case` row needs one `# reached` event per engine.

Observed this session: `^TestPhase(39|40|41)` yields 1342 terminal test events, all pass, no skips, and the identical name set on macOS arm64 and Ubuntu 24.04 arm64. So one manifest serves both hosts for these tests.

### The controls

1. **Runtime, already present.** The driver refuses an unexpected, skipped, failed, missing or repeated event per control, and duplicate case identities (lines 280-398). `check-receipts.sh` refuses a changed case or control count.
2. **What the runtime cannot see.** A subject absent from both manifest and control patterns. Add one pure comparator test, for example `TestPhase42SubjectInventory`: build the expected set from the sources above, compare with the parsed manifest, and feed mutated copies to prove it rejects one missing, one extra and one duplicate for each of programs, case keys, roots and events. Any root deliberately left out of the manifest goes on an explicit exclusion list with a reason.
3. **Rehearsal.** Run the M008 producer locally on macOS and Linux before freezing. All four failed M007 freezes were defects of this kind or suite regressions that a local run would have shown.

Do not generate expected names or answers from producer output.

## 3. Will `ci.yml` run the required lanes, and what may fail

### Lanes
A dispatch with the three inputs false runs `checks` (ubuntu, macos: vet, build, `go test ./...`, race with `-timeout=20m`) and `evidence-aggregate` (ubuntu, macos). `phase26-focused` and `validation-corpus-receipt` are skipped. Those are exactly the four job names the binder requires. `actionlint` passed. No open PR exists for `phase26-validation` (`gh pr list`), and `push` triggers only on `main`, so pushing starts no run. `concurrency` cancels an in-progress run on the same ref: dispatch once and do not dispatch again while it runs.

### Verified by running (this session)

| Check | macOS arm64 (go 1.24.0, Apple clang 21) | Ubuntu 24.04 arm64 container, offline, non-root (go 1.24.13, clang 18.1.3) |
|-------|------------------|----------------|
| `go vet`, `go build` | pass (also `GOOS=linux GOARCH=amd64`) | pass |
| M007 producer | pass, 71 s, 17 controls, 106 cases | pass, 70 s |
| Phase 23, 24, 25, 27, 32 gates; Phase 15 seams | pass | pass |
| Phase 6 gate with its full and race lines removed | fails at the phase6 corpus, see below | pass |
| `^TestPhase(39|40|41)` | pass | pass |
| Session meta-tests (inventory, groundedness, reconciliation, lifecycle, census, CI text, code digest, suppression) | pass | pass |
| Drift-prone name filter (Corpus, Prechange, Compat, Conformance, FixtureLedger; `cmd/schway` guide and audit) | pass | not run |

Container notes: the first Linux run lacked `node` and `/usr/bin/time`; both are needed (Phase 41 validator, Phase 25 gate) and both passed once installed. The Phase 6 failure on this Mac also happens with a binary built from the M007 freeze `1058d299`, which passed hosted. Its expected output assumes an unratified QLT-02 machine; this Mac appears to be ratified (inferred from the script's expected diagnostics). It is not a current-source regression.

### Not verified
- The full suite and race suite (excluded by instruction). Unfiltered older tests could still fail.
- amd64 Linux execution. The hosted runner is `linux/amd64`; the probe was arm64.
- Current runner images. The M007 run (2026-10-19) used `ubuntu-24.04` and `macos-26-arm64`; `*-latest` may have moved since.

### Risks

| Risk | Evidence | Action |
|------|----------|--------|
| Full-suite step hits the 10 min per-package limit | M007 run job logs: session 490 s macOS, 457 s Ubuntu; race 813 s and 730 s against 20 min. M008 added 21 session tests that take about 9 s locally, so growth looks small, but corpus tests also see the new fixtures | Add `env: GOFLAGS: -timeout=20m` to the full step before the freeze. Keep the line `- run: go test ./...` byte-identical: `TestPhase27CIHostMatrix` pins it |
| Duplicate test names break a control | `TestPhase39FixtureLedger*` and `TestPhase40FixtureLedger*` each exist in both `package session` and `package session_test`, so each emits two events with one name | Do not select them in an M008 control, or rename one pair before the freeze |
| Receipt rejected for a word | `check-receipts.sh` refuses any line containing `unavailable` (ran: `failed_or_unavailable_row`) | Name case keys `missing`, `unreadable`; never `file-unavailable` |
| `wc` output has spaces | Case rows are whitespace-split; STDOUT is one token | Use `@testdata/phase42/<name>.out` expected files (inside the digest), and have the inventory test compare their bytes to the literals |
| Manifest event omissions | Three of the four failed M007 attempts involved inventory or guard drift | Rehearse on both platforms |
| Workflow actions on Node 20 | M007 logs warn they are forced onto Node 24 | Informational; no change |
| gofmt drift (8 files) | `gofmt -l` ran; `ci.yml` has no gofmt step | None for this phase |

## 4. Step order and who does each

| # | Step | Who |
|---|------|-----|
| 1 | Manifest, driver selector, binder profile, expected-output files, inventory controls, binder tests, `ci.yml` steps and timeout | agent |
| 2 | Rehearse the M008 producer on macOS and Linux; run session meta-tests | agent |
| 3 | `/gsd-audit-milestone` for M008; resolve blocking gaps (source changes return to step 2) | agent; developer accepts limits |
| 4 | Finalize `42-VALIDATION.md` (not `status: draft`), remove or locally exclude `.DS_Store`, commit everything: this commit is the freeze SHA | agent |
| 5 | Write the four preparation records and `42-FREEZE.json` (planning-only); run binder `freeze` mode; re-run groundedness tests | agent |
| 6 | Checkpoint: record push scope and get explicit approval | **developer** |
| 7 | Push the exact freeze SHA | **developer** |
| 8 | Dispatch the workflow | **developer** |
| 9 | Observe; download both `phase42-receipt-*` artifacts by ID; verify archive and log hashes; write `42-HOST-RUN.json`; run binder `run` mode | agent (read-only remote calls) |
| 10 | Commit durable logs and run record (only `.planning/` changes); run binder `final` mode; mark EVD-18 | agent |

Developer commands (replace `FREEZE_SHA`):

```bash
git push origin FREEZE_SHA:refs/heads/phase26-validation
git ls-remote origin refs/heads/phase26-validation
gh workflow run ci.yml --repo szTheory/schway --ref phase26-validation -f record_validation_corpus=false -f phase26_focused=false -f spike008_strict=false
```

Pushing by SHA keeps later planning commits local, so the dispatched head equals the freeze SHA. The remote tip is `1058d299` and is an ancestor of HEAD, so the push is a fast-forward of 193 commits plus Phase 42's.

**Push-scope note for step 6.** The push range adds 26 lines containing a local home-directory path (for example in Phase 40/41 red-evidence JSON). Tracked files already on the remote contain such paths too, so this is not new in kind, but the developer should decide before publishing. No new author or committer email appears in the range.

## Don't Hand-Roll

| Problem | Don't build | Use instead |
|---------|-------------|-------------|
| Source identity | a new hash list | `codedigest.sh` + freeze SHA |
| Two-host consistency | a second receipt gate | `check-receipts.sh` |
| Event accounting | a new JSON parser | the driver's and binder's existing inventory code |
| Hosted provenance | signatures or attestation | authenticated `gh` reads recorded in the run file |

## Common Pitfalls

1. **Untracked `.DS_Store`.** It is not ignored, and binder `final` mode rejects any non-`.planning/` status path.
2. **`.planning/config.json`.** The freeze commit must not touch it, and it must stay byte-identical afterwards.
3. **Planning docs are test inputs.** Hosted tests scan `.planning/**` at the freeze SHA. Re-run the groundedness and reconciliation tests after the audit and after every new planning document.
4. **Artifact retention is 14 days.** Download and bind promptly. The binder refuses expired artifacts.
5. **`.md` fixtures are outside the code digest** (for example the DX-27 guide `examples/longest_line/README.md`). They are bound only by `head_sha == freeze_sha`.
6. **Failure handling.** A deterministic failure ends the freeze. Keep the failed logs under a `42-FAILED-FREEZE-<sha8>` directory and never combine attempts.

## Project Constraints (from CLAUDE.md / AGENTS.md)

- Edits go through a GSD workflow; no direct repository edits outside it.
- Standard-library-only and shallow audited boundaries; no new dependency without cause.
- macOS and Linux are the initial hosts; do not encode the current Apple arm64 host.
- Deterministic fixtures and negative controls; independent validation stays tied to the capability.
- Distinguish source inspection, newly executed checks and historical receipts.
- At phase completion, update the living roadmap documents and seed dispositions.
- Spike findings skill applies to differential-harness and evidence work (`CLAUDE.md`).

## Runtime State Inventory

Not a rename or migration phase; omitted.

## Environment Availability

| Dependency | Required by | Available | Version |
|------------|-------------|-----------|---------|
| go | all gates | yes | 1.24.0 |
| clang | native lanes | yes | Apple 21.0.0 |
| python3, node | driver, Phase 41 validator | yes (scripts ran) | not recorded |
| gh | observation, developer dispatch | yes, authenticated | not recorded |
| docker | Linux rehearsal | yes | 29.5.2 |

No missing blocking dependency. The Linux probe image was `ubuntu:24.04` with `clang libc++-dev libc++abi-dev golang-1.24-go git python3 nodejs time`, run with `--network none` as a non-root user against a read-only clone source. It was removed afterwards.

## Validation Architecture

| Property | Value |
|----------|-------|
| Framework | Go `testing` plus the shell gates |
| Quick run | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run 'TestPhase38|TestPhase42' -count=1` |
| Producer rehearsal | `scripts/verify-phase32.sh --milestone M008` with dummy positive run identifiers |
| Phase gate | hosted full, race and aggregate on both hosts; binder `final` |

| Req ID | Behavior | Test type | Exists? |
|--------|----------|-----------|---------|
| EVD-18 | inventory equals independent enumeration; missing/extra/duplicate refused | unit | no, Wave 0 |
| EVD-18 | binder M008 profile accepts clean fixtures and refuses cross-milestone, stale, mixed-attempt inputs | integration | no, Wave 0 |
| EVD-18 | M007 refusals unchanged | integration | yes, `TestPhase38*` |
| EVD-18 | CI carries M008 producer and upload steps | unit | no, Wave 0 |

Per task: the focused tests above plus the meta-test filter `Inventory|Groundedness|Reconciliation|ValidationLifecycle|Census|LivingClaims|CIWorkflow|CodeDigest|NoSuppression` on the session package.

## Security Domain

| ASVS category | Applies | Control |
|---------------|---------|---------|
| V2/V3/V4 auth, session, access | only remote authority | developer performs push and dispatch; workflow permission stays `contents: read` |
| V5 input validation | yes | the binder's finite JSON schemas, safe-path and size limits; reuse, do not relax |
| V6 cryptography | yes | SHA-256 via existing tooling |

| Threat | STRIDE | Mitigation |
|--------|--------|------------|
| Receipt substitution or mixed attempts | Tampering | run/attempt/head/digest binding, per-artifact hashes |
| Treating byte consistency as origin proof | Spoofing | record authenticated `gh` observations separately |
| Publishing personal paths in logs or planning files | Information disclosure | scan push scope and downloaded logs before commit |

## Assumptions Log

| # | Claim | Risk if wrong |
|---|-------|---------------|
| A1 | arm64 Linux results carry over to the hosted amd64 runner | A hosted-only failure ends the freeze |
| A2 | Hosted images have not changed in a way that breaks clang or libc++ setup | Same |
| A3 | The Mac Phase 6 failure is caused by QLT-02 ratification | Low; the same outcome occurs at the M007 freeze |

## Open Questions

1. **Should `lib/longest_line.schway` count as its own M008 subject?** It is a compatibility projection of `lib.scan`. Recommendation: no program row; it is covered by the code digest and the `TestPhase40SharedScanSourceIdentity` control.
2. **M008 process rows.** The new M007 rows were printed from the manifest after their reached tests passed, not executed by `app run`. `schway build` + `app run` works for both `wc` and `longest_line` (ran), so the planner may also execute them as process rows. Recommendation: follow the reached-event precedent unless real process bytes per host are wanted in the log, in which case add them to the driver's build list and input setup.

## Sources

Primary, read this session: `scripts/check-freeze.sh`, `check-receipts.sh`, `codedigest.sh`, `check-milestone-binding.sh`, `evidence-run-record.sh`, `verify-phase32.sh`, `verify-phase41.sh`; `.github/workflows/ci.yml`; Phase 38 `38-FREEZE.json`, `38-HOST-RUN.json`, host and failed-freeze observations; `testdata/receipts/M007.manifest`; `.planning/research/M008/QUALITY.md`; `AGENTS.md`.

Remote, read-only: `gh run list`, `gh api` job metadata and logs for run 39305431405, `gh pr list`, `git ls-remote`.

No web research.

**Valid until:** the next source or workflow change, and at most 7 days for runner-image assumptions.
