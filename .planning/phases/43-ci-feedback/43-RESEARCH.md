# Phase 43: CI feedback - Research

**Researched:** 2026-12-14
**Domain:** GitHub Actions job layout, Go test sharding, repository meta-tests
**Confidence:** HIGH for what the repository does today; MEDIUM for timing projections

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Closed-milestone replays
- Remove the M007 and M008 replay steps outright (user answered "You decide"). Both milestones are closed, their tags keep the receipts recheckable, and a manual-only path would add workflow and meta-test upkeep. CI-02 and roadmap criterion 2 were reworded to match.

#### Decided autonomously
- [Jobs] Q: "How are suite jobs laid out?" → Selected: "Ordinary and race separate on each OS; `session` sharded, count set from a per-test profile, macOS kept within 5 concurrent jobs" — workflow edit only
- [Shards] Q: "How is lost coverage ruled out?" → Selected: "A shared script discovers tests with go test -list; a fan-in job requires disjoint shards, union equal to the list and no new skips" — one script and one job
- [Cache] Q: "What happens to the setup-go cache?" → Selected: "Turn it off; it restores nothing without go.sum" — one line per job
- [Receipts] Q: "Which steps count as closed-receipt replays?" → Selected: "verify-phase27.sh (M005), verify-phase32.sh default (M006), M007 and M008; the verify-phase6, 23, 24, 25 gates and Phase 15 seams stay" — a revert restores any step
- [Order] Q: "What is the order inside the phase?" → Selected: "Quiet logs and profile first, then split race, then shard" — ordering only

### Claude's Discretion
The replay question above was delegated by the user.

### Deferred Ideas (OUT OF SCOPE)
None — discussion stayed within phase scope

### Specifics (CONTEXT.md `<specifics>`, also binding)
- Goal is under 20 minutes wall, queue time reported separately; a miss is reported.
- Before removing a replay step, show that each process case and control root it ran is running in a suite job. The case tables run through the built binary, so this may need a test that does not exist yet.
- Pushing and dispatching need the user's approval at execution time.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description (REQUIREMENTS.md) | Research Support |
|----|-------------------------------|------------------|
| CI-01 | Race and ordinary results from separate jobs on each host; a suite job without the native toolchain requirement fails a check | Pattern 1 (job matrix), Pattern 4 (parse jobs by name), meta-test inventory |
| CI-02 | Aggregate step logs without the long control-events hex lines; CI-04 removes the only steps that print them; M007/M008 rechecked at tags | Nothing beyond CI-04 plus a guard that no step passes `--milestone`; see Open Question 1 about the unpushed `vM007` tag |
| CI-03 | `session` results from parallel shards; dropped, doubled, newly skipped or silent-shard runs fail | Pattern 2 (shard script), Pattern 3 (fan-in verifier and armed controls), session safety findings |
| CI-04 | No closed-milestone replay; every process case and control root still runs in a suite job | Coverage map below; one new Go test is required |
| CI-05 | Compare wall and queue time of two green runs with run 49445076540; goal under 20 min | Baseline table and `gh api` recipe |
</phase_requirements>

## Summary

Three findings change the plan relative to `.planning/research/M009/DELIVERY.md`.

1. **CI-04 has a real, small coverage gap.** The four replay runs execute 39 distinct process cases (`verify-phase27.sh`'s 10 are a subset). `go test ./...` runs only 16 of them through a built `schway` binary. `sum_to_n` with inputs `1` and `15` has no `app run` test at all, and `adler32_fixture 10` does not assert empty stderr. All control roots are already ordinary tests. Add one table test that reads `testdata/receipts/M006.manifest`.
2. **DELIVERY.md's suggested layout would fail CI-01.** It put "all other packages, test then race" in one `rest` job. Ordinary and race must be separate jobs. Use a matrix of `{os} x {test, race} x {shard 1, shard 2}` (4 suite jobs per OS plus the aggregate = 5 macOS jobs), with the non-`session` packages split between the two shards.
3. **Do not delete or rename the old workflow meta-tests.** Their names are cited by many `.planning` documents (groundedness tests scan those) and by the fast-fail guard list. Rewrite their bodies.

**Primary recommendation:** One `checks` matrix job calling one POSIX shard script, one Python-in-sh fan-in verifier with a committed skip allowlist, one new case-table test in `cmd/schway`, then remove the replay steps. No new module dependency.

## Project Constraints (from CLAUDE.md)

`CLAUDE.md` delegates to `AGENTS.md`. Directives that bind this phase:

- Edit repository files only through a GSD workflow.
- Standard library only for Go; every dependency must earn its place (also REQUIREMENTS "Out of Scope": no new dependencies, no new milestone binder or evidence framework).
- Report cold and warm distributions rather than one flattering number (applies to CI-05 reporting).
- macOS and Linux are both first-class hosts.
- At phase planning, read `.planning/PRODUCT-ROADMAP.md`, `.planning/LANGUAGE-MATURITY.md` and matching seeds, and record a disposition. This phase is enabling work with no runnable gain; Phase 44 supplies one.
- `spike-findings-ai-lang` skill covers kernel semantics, not CI. It does not apply.

Auto-memory note that applies: before any push or dispatch, run the `session` meta-tests locally (command under Validation Architecture) and finalize any `*-VALIDATION.md`.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Job layout, env, caching | `.github/workflows/ci.yml` | meta-tests in `session` | Text is pinned by tests |
| Test discovery and partition | `scripts/` shell | — | Must be identical locally and in CI |
| Completeness check | `scripts/` verifier | fan-in job | Needs all shards' outputs |
| Process-case coverage | Go test in `cmd/schway` | manifest file | Runs inside `go test ./...`, so it cannot be silently skipped by workflow edits |
| Timing comparison | maintainer, `gh api` | planning record | One-off measurement |

## CI-04 coverage map (verified against code)

### What the four runs execute

`ci.yml:148` runs `verify-phase27.sh`; `ci.yml:162`, `:176`, `:193` run `verify-phase32.sh` default, `--milestone M007`, `--milestone M008`. Under `--milestone`, the script replays the M006 case table through the binary (`scripts/verify-phase32.sh:168-171`: `case_table=$(grep '^# case ' "$verify_root/testdata/receipts/M006.manifest" || true)`). Cases newer than M006 run no binary there; they are derived from the control tests' passing events (`verify-phase32.sh:12-17`). So the set of **binary** process cases is exactly the 39 M006 rows, and `verify-phase27.sh`'s 10 (`fizzbuzz` 0,1,15,1000,1001 and `sum_to_n` 0,1,15,1000,1001) are among them. [VERIFIED: codebase]

### Process cases

All tests below are in package `./cmd/schway`, run by `go test ./...` on both ubuntu and macOS. None has a GOOS gate; they skip only when clang is absent, and the job's `Require clang` step rules that out.

| Rows | Existing test | Through built `schway` binary? | Gap |
|------|---------------|-------------------------------|-----|
| `checksum` empty, zero, wikipedia, ff65536, ff65537, missing, directory (7) | `TestPhase32GuideCleanCheckout` | yes | none |
| `adler_low`, same 7 keys (7) | `TestPhase32GuideCleanCheckout` | yes | none |
| `adler32_cli` 3, 10 (2) | `TestPhase32GuideCleanCheckout` (also `TestPhase30AdlerModuleAppCLI`) | yes | none |
| `adler32_fixture` 0-9 (10) | `TestPhase29FixtureAppCLI` | no: `run()` in-process, native app as child | route only |
| `adler32_fixture` 10 (1) | `TestPhase29FixtureAppCLI/unknown-case` | no | **stderr not asserted** (`code, stdout, _`) |
| `byte_index_oob` 0, 2 (2) | `TestPhase29OOBControlAppCLI` | no | route only |
| `sum_to_n` 0, 1000, 1001 (3) | `TestPhase27PublicAppCLI`, `TestPhase26PublicAppCLI` | no | route only |
| `sum_to_n` 1, 15 (2) | **none** | — | **not run through `app run` by any test** (15 reaches native only via the `app verify`/replay route) |
| `fizzbuzz` 0, 1, 15, 1000, 1001 (5) | `TestPhase27PublicAppCLI`, `TestPhase27AppBoundary` | no | route only |

**New test required (one):** e.g. `TestPhase43ReceiptCaseTable` in `cmd/schway`. It reads every `# case` row of `testdata/receipts/M006.manifest`, builds `schway` once with `testsupport.BuildCLI` (`internal/compiler/testsupport/testsupport.go:108-115`), builds the seven programs with the same sources and binding manifests as `verify-phase32.sh:188-195`, creates the same inputs (`verify-phase32.sh:199-206`), runs `schway app run ARTIFACT -- ARG` and compares exit, stdout and stderr exactly. Require the row count to be 39 and fail on an unknown program. This closes all gaps and keeps one source of truth. Use `testsupport.RunCLI` for spawns (bounded output; a repository test rejects unbounded spawns). Clang policy: reuse `phase32NativePolicy` (fail under `CI`/`SCHWAY_REQUIRE_NATIVE`, else `t.Skip("env:clang ...")`; every skip needs an `env:` or `probe:` witness). Add an armed control: a deliberately altered expected row must be reported. Do not edit `M006.manifest`; its sha256 is pinned in `session_receipt_gate_test.go` (`manifest-sha256-pinned`).

Rows newer than M006 (CRC, helper, `longest_line`, `wc`) are covered by the control tests named in their `# reached` lines, which are in the roots below.

### Control roots

All 86 distinct root names below were confirmed present with `go test -list` in their packages (0 missing). [VERIFIED: tool run this session] They are ordinary tests in untagged files, so `go test ./...` and the race run execute them on both OSes. Hosted run 49445076540 executed the M007/M008 controls on both OSes with skip refusal and passed, and `git diff edb5109e HEAD` over `cmd internal examples native scripts testdata go.mod .github` is empty, so none skips on the hosted images today. **No control root needs a new test.**

| Source | Package | Roots |
|--------|---------|-------|
| phase27 `run_control` (`verify-phase27.sh:126-128`) | `session` | `TestPhase27DynamicZero` |
| | `cgen` | `TestPhase27OutputExactLimit`, `TestPhase27OutputCrossingWrite` |
| | `cmd/schway` | `TestPhase27OutputPublicStatus` |
| M006 (`verify-phase32.sh:456-459`) | `cmd/schway` | `TestPhase32GuideCleanCheckout`, `TestPhase32PublicRouteAudit` |
| | `session` | `TestPhase32CodeDigest`, `TestPhase32ReceiptLivingClaims` |
| M007 adds (`M007.manifest` `# root`) | `cmd/schway` | `TestPhase37PublicFileMatrix`, `TestPhase37PublicMatrixDriftControl`, `TestPhase36PublicHelperConformance`, `TestPhase35PublicConformanceWitness` |
| | `session` | `TestPhase36HelperAnswersAndDefects`, `TestPhase36HelperOptimizationMatrix`, `TestPhase35BitwiseOptimizationMatrix`, `TestPhase35EngineWrongAnswerControls`, `TestPhase371DefectReasonUTF8Admission`, `TestPhase371PreEmitterRouteCensus`, `TestPhase371CompatibilityAmendmentControls` |
| | `check`, `syntax`, `native` | `TestPhase35ShiftAdmission`; `TestPhase35GroupedNegativeShiftAmountRefusal`; `TestPhase37CRC32PhysicalCleanup` |
| | `executionpeer`, `cgen` | four `TestPhase371...` defect controls; `TestPhase371CountedDefectReasonBytes`, `TestPhase371NoCallScalarDefectNativeConformance`, `TestPhase33ScalarExplicitDefectShells` |
| M008 adds (`M008.manifest:1053-1760`) | `cmd/schway`, `native`, `session`, `check`, `corevalidate`, `originvalidate`, `pathoracle`, `interp`, `cgen`, `surfacemanifest` | the `m008-*` root patterns (Phase 39/40/41/42 tests and the Phase 27/31 output tests) |

One property the replays had that `go test ./...` without `-v` does not: they refused a **skip**. The fan-in skip allowlist (Pattern 3) restores it, provided it covers all packages, not only `session`.

## Standard Stack

| Tool | Version | Purpose |
|------|---------|---------|
| Go toolchain | `go.mod`: `go 1.24` (local go1.24.0) | test flags `-list`, `-run`, `-json`, `-count=1` |
| POSIX sh + `python3` heredoc | runner-provided | shard script and verifier, same style as existing `scripts/` |
| `actions/upload-artifact` | `@v4` (already used) | shard outputs |
| `actions/download-artifact` | `@v4` (new) | fan-in input; `pattern:` selects artifacts, `merge-multiple: false` gives one directory per artifact [CITED: github.com/actions/download-artifact/blob/v4/README.md] |
| `actionlint` | installed locally | local workflow syntax check |

Newer majors of all four actions exist (checkout v7, setup-go v7, upload-artifact v7, download-artifact v8), and the last run warned that the `@v4`/`@v5` actions target deprecated Node 20 and are forced onto Node 24. [VERIFIED: gh api] Upgrading is not in scope; the meta-tests pin `@v4` text.

**Alternatives considered:** third-party test splitters (`gotestsum` and similar) add a dependency the project rules disallow; `t.Parallel` in `session` is a larger, riskier change not needed to meet the goal.

## Package Legitimacy Audit

No package is installed from any registry. The only new third-party component is the GitHub-owned `actions/download-artifact@v4`. Packages removed: none. Packages flagged: none.

## Architecture Patterns

### System diagram

```text
dispatch / PR / push
   |
   +--> checks matrix (os x mode{test,race} x shard{1,2})  -- 8 jobs
   |       go test -list  --> sorted names --> my half --> go test -json
   |       my package group                             --> go test -json
   |       upload suite-<os>-<mode>-<shard> (meta, list, packages, events)
   |
   +--> evidence-aggregate (os)   phase24/25/23/6 gates + Phase 15 seams
   |
   +--> fan-in (ubuntu, needs: checks, if: always)
           download all suite-* --> verify per (os, mode) --> pass/fail
```

### Pattern 1: one matrix job named `checks`

Keeping the job id `checks` and `evidence-aggregate` limits meta-test churn. One job-level `env:` block then covers all suite legs.

```yaml
checks:
  name: checks (${{ matrix.os }}, ${{ matrix.mode }} ${{ matrix.shard }}/2)
  env:
    SCHWAY_REQUIRE_NATIVE: "1"
  strategy:
    fail-fast: false
    matrix:
      os: [ubuntu-latest, macos-latest]
      mode: [test, race]
      shard: [1, 2]
```

Step placement:
- Every leg: checkout with `fetch-depth: 0` (tests read git history), `setup-go` with `cache: false`, `Require clang`, libc++ on Linux.
- `test` shard 1: `go vet ./...`, `go build ./...`, the fast-fail guard step, then the shard script.
- `race` shard 1: the `-count=20` repeat (`ci.yml:107`), the dispatch-only spike 008 step, then the shard script.
- Set `cache: false` on every job, including `phase26-focused` and `validation-corpus-receipt`.

`SCHWAY_PHASE6_SUITE: covered-by-checks` (`ci.yml:219`) stays true only if the matrix still runs vet, ordinary, race and the repeat.

**Package groups (non-`session`).** Make group 1 an explicit short list and group 2 the complement of `go list ./...`, so the partition is total by construction. Starting point from the baseline: group 1 = `cmd/schway`, `internal/compiler/syntax`, `internal/compiler/check`; group 2 = everything else (includes `native`, `corevalidate`, `./scripts`, `cmd/schway-repair`). Adjust from the profile.

**Projected macOS times** [ASSUMED, arithmetic on one run]: race leg about 13-15 min, test leg about 9-12 min, aggregate about 3-4 min. Three `session` shards are not needed to get under 20 min, and would push macOS past 5 concurrent jobs. The macOS limit on the Free plan is 5 concurrent jobs, 20 total [CITED: docs.github.com/en/actions/reference/limits].

### Pattern 2: shard script

`scripts/shard-go-tests.sh MODE INDEX COUNT OUTDIR` (CONTEXT: one script).

1. `go test -list . ./internal/compiler/session`, keep `^(Test|Fuzz|Example)`, `LC_ALL=C sort`. Refuse an empty list or duplicates. (`-list` shows top-level names only; 694 today.)
2. Assign by sorted position modulo COUNT. New tests land in a shard automatically.
3. Run `-run '^(A|B|...)$' -count=1 -json` and redirect to a file (do not pipe; POSIX `sh` has no `pipefail`, so keep the exit status from the command itself). Run the package group and the session shard even if the first fails, then exit nonzero.
4. Print a short human summary from the events (package results and the output of failing tests only), so step logs stay readable.
5. Write `meta.json` (os, mode, index, count), the full list, the assigned names and the expected package list.

**Timeouts and flags, unchanged from today:**

| Mode | Invocation | Why |
|------|------------|-----|
| test | environment `GOFLAGS=-timeout=20m`; flags `-count=1 -json` | today `ci.yml:108-109`; as `GOFLAGS`, nested test spawns without their own `-timeout` also inherit it |
| race | flags `-race -timeout=30m -count=1 -json` | today `ci.yml:110`; a command-line flag does not propagate to nested runs, matching today |
| phase6 step | keep `GOFLAGS: -timeout=20m` | asserted by `TestPhase32HostedCIEnv` |
| job `timeout-minutes` | about 45 for suite legs (today 75) | roughly 3x the projected leg |

Do not put `-count=1` or `-race` into `GOFLAGS`: it would change the nested runs.

### Pattern 3: fan-in verifier

One script (shell plus `python3`), one job with `needs: [checks]` and `if: ${{ always() && <same event filter as the other jobs> }}`. It must fail when `needs.checks.result` is not `success`, and also verify, for each of the 4 `(os, mode)` pairs, with COUNT passed by the workflow rather than inferred from artifacts:

- exactly COUNT shard directories exist, each with a non-empty events file;
- all shards report the same full list; assigned sets are pairwise disjoint and their union equals it;
- the set of top-level `run` events equals the assigned set per shard, and each ends in `pass` or `skip`;
- every package of `go list ./...` other than `session` has a package-level `pass` (or no-test-files) in exactly one shard;
- every `skip` (test or subtest, any package) is in a committed per-OS allowlist, e.g. `scripts/ci/expected-skips-linux.txt` and `-macos.txt` (lines of `package TestName/sub`);
- no `fail` action.

Armed controls, kept permanently as a `session` test that runs the verifier on synthetic directories: drop one name, double one name, remove one shard directory, empty one events file, turn a pass into an unlisted skip, omit one package. Each must be refused; the clean fixture must pass.

**Skip allowlist baseline.** It cannot be derived from the source: `session` has intentional skips (payload replay, Phase 5 rows, darwin-only native tests on Linux, the corpus export seam). Take it from the unsharded hosted reference run. Test and race sets should match because no file has a `race` build tag.

**One-time equivalence.** At one commit, run the unsharded `-json` suite and the sharded layout on both OSes, and compare the sets of `(package, test or subtest, final action)`. Archive the comparison in the phase directory. This needs a temporary reference job (or a temporary dispatch input), removed afterwards; schedule it so it does not inflate the CI-05 measurement runs.

### Pattern 4: meta-tests parse jobs by name

Go has no standard YAML parser. Split the text under `jobs:` on lines matching two-space-indented keys, giving `map[jobName]block`. Then assert: every job that runs tests on push/PR (`checks`, `evidence-aggregate`, any new one) has the job-level line `SCHWAY_REQUIRE_NATIVE: "1"` and no `continue-on-error`; `phase26-focused` and `validation-corpus-receipt` are dispatch-only and lack it today, so name them as explicit exceptions and fail on any other job without it. Armed controls: remove the env from each suite job; add a new test-running job without it.

### Suggested order (from CONTEXT)

1. `cache: false`; add the `CI-04` case-table test; capture profile and skip baseline (`-json`) on the current layout (hosted dispatch, needs approval; a local macOS `go test -json -count=1 ./internal/compiler/session` profile is enough for balance).
2. Remove the four replay steps and their uploads (this delivers CI-02); split race from test; rewrite meta-tests.
3. Shard script, fan-in, armed controls; equivalence run; two measurement dispatches.

All workflow and script edits change the code digest (`scripts/codedigest.sh:13`: `digest_paths="cmd internal examples native scripts testdata go.mod .github/workflows/ci.yml"`), which matters only for Phase 46's freeze.

## Meta-tests, scripts and documents that must be handled

Paths under `internal/compiler/session/` unless shown. "Keep name" means rewrite the body and do not rename.

| File:line | Check | Pins today | Needs |
|-----------|-------|-----------|-------|
| `session_phase6_test.go:218` | `TestCIWorkflowRunsCurrentAggregateGate` | literal `- run: go vet ./...`, `- run: go test ./...`, `- run: go test -race `, `-count=20` before `evidence-aggregate:`; Phase 23/6 and Phase 15 seam text | Keep name; assert the shard script per mode, vet, repeat |
| `session_phase6_test.go:270`, `:319` | ownership helper and its controls | synthetic strings | none |
| `session_phase32_ci_test.go:13,48` | `TestPhase32HostedCIEnv` | slices `checks:`/`evidence-aggregate:` up to `phase26-focused:`, `Contains` env; `GOFLAGS` on phase6 | Keep name; parse by name. Note the slice would silently include a fan-in job placed between |
| `session_phase32_ci_test.go:107,155` | `TestPhase32CIHostMatrix` | Phase 32 and Phase 27 upload steps, `sh scripts/verify-phase32.sh` | Keep name; now asserts the replay is absent, with an armed re-add |
| `session_phase27_host_test.go:173` | `TestPhase27CIHostMatrix` | `verify-phase27.sh` step and upload, `verify-phase25/6`, literal full/race commands | Keep name; same treatment |
| `session_phase24_model_test.go:83` | `TestPhase24ReadmeAndVerifierScriptContract` | one `verify-phase24.sh` in the slice `evidence-aggregate:` to `validation-corpus-receipt:` | Passes if job order is kept |
| `session_phase38_receipts_test.go:1110` | `TestPhase38WorkflowFailureControls` | M007 producer and upload steps | Keep name; assert no `--milestone M007` step |
| `session_phase42_receipts_test.go:442-601` | `phase42ChecksHeader`, `phase42FullSuiteSteps`, `phase42AggregateHeader`, `phase42ProducerStep`, `phase42UploadStep`, `phase42WorkflowProblems`, `TestPhase42WorkflowControls` | exact header and step blocks; M008 follows M007 | Keep test name; rewrite around the new exact blocks, keep the tolerated-failure controls (`continue-on-error`, `if: false`, timeout removal) |
| `session_phase38_receipts_test.go:52-75, 420-600` | run `verify-phase32.sh --milestone M007` (probe and bounded captures, never the full case loop) | the script, `python3`, a private `GOCACHE` | Keep scripts in the tree; no change |
| `session_phase27_docs_test.go:27-75` | `TestPhase27GuideContract` | README must contain `scripts/verify-phase27.sh`, `phase27-receipt-macos-latest-`, `14 days`, a pinned gate command | See next row |
| `examples/phase27/README.md:72-84` | prose | "CI runs the driver in both ... lanes and uploads" | Becomes false. Reword as history while keeping the required strings, or change test and README together |
| `examples/phase24/README.md:57-64` | prose | links `ci.yml` for Phase 25 receipts | stays true |
| `.github/workflows/ci.yml:83-103` | fast-fail guard list | names `TestPhase27CIHostMatrix`, `TestPhase32HostedCIEnv`, `TestPhase32CIHostMatrix`, `TestPhase42WorkflowControls`, `TestCIWorkflowRunsCurrentAggregateGate` and others | Add the new guards |
| `.github/workflows/ci.yml:1-18` | header comment | "Two jobs" description | update |
| `session_phase32_receipt_test.go:22` | `phase32DigestPaths` includes `ci.yml` | paths only | none |
| `session_receipt_gate_test.go`, `session_gate_differential_test.go`, `session_freeze_gate_test.go` | `M006.manifest`, `check-receipts.sh`, `check-freeze.sh` | not `ci.yml` | none |
| `session_phase42_inventory_test.go:54-60` | every `TestPhase39/40/41` root is selected or excluded | name prefixes | name new tests `TestPhase43...` |
| `session_phase23_contract_test.go:200-245`, `session_phase24_model_test.go:132` | focused scripts do not duplicate suite lanes | scripts only | none |
| `session_phase6_test.go` script tests, `session_phase6_escapes_test.go` | `verify-phase6.sh` text | unchanged script | none (its comment at `:19-20` mentions "checks job"; still true) |
| `scripts/check-milestone-binding.sh:424-429` | `"checks (ubuntu-latest)": {"full": "success", "race": "success"}`, `"checks (macos-latest)": ...`, two `current evidence aggregate` jobs; `len(jobs) != 4` | validates **recorded run JSON**, only checks `workflow_path` string against the live file | Leave unchanged; its tests use synthetic fixtures |
| `scripts/verify-phase23/24/25.sh`, `verify-phase6.sh`, `assert-go-tests.sh`, `check-phase27-receipts.sh` | do not read `ci.yml` | — | none |
| `.planning/**` | 3 to 30 files each cite the old test names | groundedness and reconciliation tests | keeping names avoids this |

No test under `cmd/` reads `ci.yml`. The validation-corpus record (`testdata/phase16`) cites none of these names. Branch protection is not enabled on `main` and there are no rulesets [VERIFIED: gh api], so renamed job contexts block nothing.

## `session` sharding safety

| Question | Finding [VERIFIED: codebase this session unless tagged] |
|----------|---------|
| Discovery | 694 top-level tests; no Fuzz/Example/Benchmark; one build-tagged file (`phase21_lto_evidence`, never built in CI) |
| `TestMain` / `init` | none |
| `t.Parallel` | only in `qlt03_shape_register_test.go` subtests |
| Nested test processes | `session_phase35_peer_mutation_test.go` and `session_phase36_peer_mutation_test.go` (`-overlay`, `-timeout=600s`); `session_phase38_receipts_test.go` (`GOCACHE=/tmp/ai-lang-verification-gocache`, `-timeout=75s`, plus script captures); `verification_groundedness_test.go:1582` (lists every package's tests, so compiles every package); `evidence_grade_test.go` runs `evidence-run-record.sh` on a small pair set. Each is self-contained; all work from a shard |
| Shared state | `sync.Once` caches in `evidence_grade_test.go`, `session_phase34_prechange_test.go`, `session_phase371_compatibility_test.go`, `verification_groundedness_test.go`; all lazy, so no order dependency, but each shard pays again |
| Environment mutation | `t.Setenv` only (auto-restored) |
| Production test seams | many `Set...ForTest` calls with restore functions; a leak would be an order dependency [ASSUMED absent] |
| Whole-package dependency | none found; corpus grading reads a checked-in record, not results of other tests |
| Order independence | **not proven.** The suite was not run here. Run `-shuffle=on` a few times locally (or in the reference dispatch) before switching |

**Per-test profile.** Needs `go test -json -count=1` for the package; sum `Elapsed` of top-level `pass` events (the package is effectively serial). Per OS. Hosted numbers exist only for control tests (about 43 s of 767 s), so about 94% is unprofiled. Check the two round-robin halves against the profile; add explicit weights only if they differ by more than about 20%.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead |
|---------|-------------|-------------|
| Test discovery | grep over `_test.go` | the Go tool's `-list` flag (as `assert-go-tests.sh` does) |
| Test result parsing | scraping `-v` text | the `-json` event stream |
| Case expectations | a second Go literal table | read `M006.manifest` rows |
| Artifact exchange | caches or job outputs | upload/download-artifact |
| Silent-shard detection | trusting `needs` status only | expected COUNT plus per-shard files |

## Common Pitfalls

1. **Deleting a cited test.** Removing `TestPhase42WorkflowControls` and similar turns groundedness tests red. Keep names.
2. **Writing outputs inside the repository.** `verify-phase32.sh` (run by Phase 38 tests) records `tree=` from `git status` on digest paths, and groundedness checks `git status` on `.planning`. Write shard output to `$RUNNER_TEMP`.
3. **`VALIDATION.md` traps.** `TestPhase20ValidationLifecycle` fails while any `*-VALIDATION.md` is `status: draft`. Once validated, a table under `## Per-Task Verification Map` with an `Automated Command` column is graded against the frozen Phase 16 run record (`evidence_grade_test.go:1035-1090, 1382-1392, 1438-1458`), whose pair digest will not include new tests. Phases 39-42 have no `Automated Command` column. For `43-VALIDATION.md`, use a different column header (for example `Command`), and finalize it before dispatch.
4. **Skips hidden by non-verbose output.** A green package can contain skips. Only the allowlist catches them.
5. **Unbalanced job.** If all non-`session` packages ride in one shard, the macOS race leg approaches 20 min. Split them.
6. **Artifact names.** v4 artifacts are immutable per run; "re-run failed jobs" re-uploading the same name needs `overwrite: true` [ASSUMED, check the v4 README when writing]. Do not put the attempt number in the name unless the fan-in picks the latest per shard.
7. **Fan-in skipped equals green.** Without `always()`, a failed matrix leg skips the fan-in. With `always()` it must also check `needs.checks.result`.
8. **Cache.** `-count=1` on every suite command plus `cache: false`.
9. **Queue contention in the measurement.** A push/PR run plus a dispatch, or two dispatches together, share 5 macOS slots. No PR is open today. Dispatch the two CI-05 runs one after the other. The last run's annotations also warn of macOS arm64 capacity queues.
10. **Commands written in `.planning` documents.** Groundedness and reconciliation tests parse inline and table commands in every `.planning` markdown file. The first draft of this file failed three of them: inline spans starting with the test command but naming no package, and commands naming tests that do not exist yet. In plans, give a package operand, write not-yet-existing tests in prose (or expect red until they exist), and run the quick run command before any push.

## Code Examples

Discovery and partition (pattern from `scripts/assert-go-tests.sh`):

```sh
go test ./internal/compiler/session -list . >"$out/raw.txt"
grep -E '^(Test|Fuzz|Example)' "$out/raw.txt" | LC_ALL=C sort >"$out/list.txt"
awk -v n="$count" -v i="$index" '(NR - 1) % n == i - 1' "$out/list.txt" >"$out/assigned.txt"
pattern="^($(paste -sd'|' - <"$out/assigned.txt"))\$"
```

CI-05 measurement (read-only):

```sh
gh api repos/{owner}/{repo}/actions/runs/RUN_ID --jq '{run_started_at, updated_at}'
gh api repos/{owner}/{repo}/actions/runs/RUN_ID/jobs --jq '.jobs[] | select(.conclusion != "skipped") | {name, created_at, started_at, completed_at}'
```

Wall = `updated_at - run_started_at`. Queue per job = `started_at - created_at` (for a job with `needs:`, `created_at` follows the dependency). Report the critical path and the queue separately.

**Baseline, run 49445076540** (`edb5109e`, dispatch, attempt 1) [VERIFIED: gh api]:

| Job | Start after run start | Duration |
|-----|----------------------|----------|
| checks (macos) | 1 min 6 s | 41.5 min |
| checks (ubuntu) | 3 s | 24.9 min |
| aggregate (macos) | **13 min 2 s** | 16.6 min |
| aggregate (ubuntu) | 3 s | 8.7 min |

Wall 02:14:30 to 02:57:08 = 42.6 min.

## State of the Art

| Old | New | Impact |
|-----|-----|--------|
| `setup-go` `cache: true` with no `go.sum` | `cache: false` | removes the "Restore cache failed" warning |
| Replay receipts every push | tags keep them recheckable | removes about 13 min of macOS aggregate time |

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Projected leg times (test 9-12, race 13-15 min macOS) | Pattern 1 | goal missed; rebalance or report the miss |
| A2 | No order dependency through production test seams | Safety table | shard-only failures; caught by `-shuffle=on` |
| A3 | `overwrite: true` is the right way to allow re-runs | Pitfall 6 | re-run of failed shard cannot upload |
| A4 | Test and race skip sets are identical per OS | Pattern 3 | allowlist needs a mode dimension |

## Open Questions (RESOLVED)

1. **`vM007` is not on the remote.** `git ls-remote --tags origin` lists only `vM003` and `vM008`; `vM005`, `vM006` and `vM007` exist locally only. The replay decision relies on tags keeping receipts recheckable.
   **RESOLVED:** the user is asked at the first push checkpoint (plan 43-06, Task 2) whether to push these three tags. No answer is recorded yet and no push is approved. If the user declines, the record says that rechecking depends on the local clone. The replay steps are removed in local commits before that question (plan 43-03); nothing is published until the answer, and a revert restores any step.
2. **Old receipt records about CI changes.** DELIVERY.md notes `PROJECT.md` says to change CI only once M008 evidence no longer needs re-checking.
   **RESOLVED:** REQUIREMENTS now states M008 is rechecked only at `vM008`, which settles it. No action.
3. **Guard step duplication.** The fast-fail step re-runs tests the shards also run (about 21 s).
   **RESOLVED:** keep the step in one test leg (plan 43-05: mode test, shard 1); the fan-in reads only shard events, so it does not count as a double run.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | tests, shard script | yes | 1.24.0 | — |
| clang | native tests | yes | Apple clang 21.0.0 | — |
| python3 | verifier | yes | 3.15.2 local (runner version differs; use stdlib only) | — |
| gh | timing, dispatch | yes | 2.106.1 | — |
| Docker | optional Linux rehearsal of the script and skip list | yes (daemon answers) | 29.5.2 | hosted run |
| actionlint | workflow check | yes | installed | — |
| GitHub push/dispatch | CI-03, CI-05 | needs user approval | — | none |

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go standard `testing` (go 1.24) |
| Config file | `go.mod` |
| Quick run command | `go test ./internal/compiler/session -run 'Inventory|Groundedness|Reconciliation|ValidationLifecycle|CIWorkflow|CIHostMatrix|HostedCIEnv|CodeDigest|NoSuppression|WorkflowControls|WorkflowFailure' -count=1 -timeout=30m` |
| Full suite command | hosted only: `go test ./...` and `go test -race -timeout=30m ./...` (sharded after this phase) |

A targeted run of the nine current workflow, lifecycle and corpus tests passed at `48bf75fa` this session. The quick run command also passes with this document in place.

### Phase Requirements to Test Map

| Req | Behavior | Test type | Command | Exists? |
|-----|----------|-----------|---------|---------|
| CI-01 | test and race are separate legs per OS; every suite job has the native env; removal is detected | unit (workflow text) | `go test ./internal/compiler/session -run 'HostedCIEnv|CIWorkflow|WorkflowControls' -count=1` | rewrite existing, Wave 0 |
| CI-02 | no workflow step passes `--milestone` or runs `verify-phase27/32`; hosted aggregate log has no `-control-events-hex` | unit, then one hosted log check | `go test ./internal/compiler/session -run 'CIHostMatrix|WorkflowFailure' -count=1` | rewrite existing |
| CI-03 | drop, double, unlisted skip, missing shard, empty shard, missing package are refused | unit on synthetic artifacts | `session` package, tests prefixed `TestPhase43Shard` | new, Wave 0 |
| CI-03 | sharded results equal unsharded at one commit | one-time hosted comparison | fan-in verifier in compare mode | new |
| CI-04 | 39 case rows through the built binary | integration | `cmd/schway` package, test `TestPhase43ReceiptCaseTable` | new, Wave 0 |
| CI-04 | every root has a `pass` on both OSes in the new layout | one-time hosted check | match the root list against downloaded shard events | manual, scripted |
| CI-05 | wall and queue for two green runs vs baseline | manual-only (needs hosted runs) | `gh api` recipe above | record in phase directory |

### Sampling Rate
- **Per task commit:** the focused test for the file touched, plus `actionlint` for `ci.yml`.
- **Per wave:** the quick run command.
- **Phase gate:** two green hosted dispatches, fan-in green, equivalence comparison archived, armed controls refusing.

### Wave 0 Gaps
- [ ] `cmd/schway/..._phase43_test.go`: case-table test (CI-04)
- [ ] `session` shard-verifier control test and synthetic fixtures (CI-03)
- [ ] job-parsing helper for workflow meta-tests (CI-01)
- [ ] `scripts/shard-go-tests.sh`, verifier script, per-OS skip allowlists

## Security Domain

| ASVS Category | Applies | Control |
|---------------|---------|---------|
| V2 Authentication / V3 Session | no | — |
| V4 Access Control | yes (CI token) | keep top-level `permissions: contents: read`; the fan-in needs nothing more for same-run artifacts |
| V5 Input Validation | yes | verifier treats artifacts as data: strict JSON decode, exact name match, fail closed on unknown or missing files; test names reaching `-run` come from the `-list` output |
| V6 Cryptography | no | — |

| Threat | STRIDE | Mitigation |
|--------|--------|------------|
| A check that passes because nothing ran | Tampering / Repudiation | expected shard count, non-empty events, package list, armed controls |
| `${{ }}` expansion inside `run:` | Elevation | pass matrix values through `env:` or use only fixed matrix values |
| Test output in public artifacts | Information disclosure | only runner paths are expected; keep retention short (14 days as today) |

## Sources

- Repository files read this session: `ci.yml`, `scripts/verify-phase27.sh`, `verify-phase32.sh`, `assert-go-tests.sh`, `codedigest.sh`, `check-milestone-binding.sh` (parts), `testdata/receipts/M00{6,7,8}.manifest`, the `cmd/schway` and `session` tests named above (HIGH)
- `gh` read-only: run 49445076540 jobs and annotations, branch protection, rulesets, action releases (HIGH)
- `go help testflag`, `go help test` (HIGH)
- https://docs.github.com/en/actions/reference/limits ; https://github.com/actions/download-artifact/blob/v4/README.md (MEDIUM)
- `.planning/research/M009/DELIVERY.md` (prior research; per-package timings reused)

## Metadata

**Confidence:** coverage map HIGH; meta-test inventory HIGH; layout MEDIUM; timing LOW-MEDIUM.
**Research date:** 2026-12-14
**Valid until:** until `ci.yml`, `cmd/` or `session` tests change.
