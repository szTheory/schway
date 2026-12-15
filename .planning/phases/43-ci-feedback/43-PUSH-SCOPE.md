# Phase 43 push scope

Prepared in plan 43-06 Task 1. Nothing has been pushed, tagged or dispatched.

## Rehearsal

Local macOS arm64 run, SCHWAY_REQUIRE_NATIVE=1, both halves of 2 through `scripts/shard-go-tests.sh`, then the pair check with a scratch skip file built by the skips subcommand:

`shard check: status=pass os=macos mode=test shards=2 tests=695 packages=32 skips=59`

Half timings (sum of top-level session pass Elapsed): 200.77 s and 216.65 s, ratio 1.079. No pin change was needed. Recorded in 43-PROFILE.md.

The rehearsal found and fixed two real defects before any push:

- the shard script refused the listing because `TestPhase25EscapeDiagnosticFunctionIdentity` is defined in both package `session` and `session_test`; the listing is now deduplicated, and the checker keeps a fail final over a later pass of the same name;
- `TestSourceNeverSpawnsUnboundedProcesses` (native package, shard 2) failed on a bare `exec.Command` in the phase 43 workflow test; it now uses `exec.CommandContext`.

`actionlint .github/workflows/ci.yml` is clean, `go vet ./...` is clean, and the focused session meta-tests pass.

## Branch

Remote tip `7124238cf77559933b5d53fc52a475d109d49033` (fetched) is an ancestor of HEAD, so the push is a fast-forward of `phase26-validation`.

origin/phase26-validation..HEAD holds 28 commits (this record's own commit included) touching 44 paths: the phase 43 plans, summaries and research under `.planning/phases/43-ci-feedback/`, the shard and verifier scripts, the two empty skip allowlists, `.github/workflows/ci.yml`, and the session and command package tests. `git log --oneline origin/phase26-validation..HEAD` lists the commits.

## Personal-path scan

Scan: added lines of `git diff origin/phase26-validation..HEAD`, home paths of any account other than the hosted runner account. Result: 0 lines. Runner-path lines: 0 (the added lines name no runner home path at all). One earlier hit, a container user's home directory named in the 43-02 plan text for the Docker rehearsal, belongs to a throwaway image account, not a person; it was reworded to "the container user's home" so the scan is exactly zero. No other account path appears.

## Tags

Origin holds vM003 and vM008 only (plus M001, M002). The three local tags are annotated, all targets are commits already on the remote branch, and the tagger line is the public noreply address in each.

| Tag | Type | Target commit | Target on remote branch | Message private? |
| --- | --- | --- | --- | --- |
| vM005 | annotated | `e72018506d4e21ee2bde76a9e2764b7bd437c8cb` | yes | no: milestone summary text |
| vM006 | annotated | `3fe093ec4ba07ee3b05ad60d768d5b1911982227` | yes | no: milestone summary text, a run id and a code digest prefix |
| vM007 | annotated | `3c961ab2fae0375e4b20efaac6e28cafeaa88af2` | yes | no: milestone summary text; it says "Local annotated tag only; no remote push." |

Tagger line for each: `szTheory <28652+szTheory@users.noreply.github.com>`.

## Approval

Selected option id: `push-branch-and-tags`.

The user's words, verbatim: "Push branch and tags".

Authorized exactly: one fast-forward (no force) push of `phase26-validation` to origin; the push of the three tags vM005, vM006 and vM007; and one dispatch of ci.yml on that ref with shard_reference=true. Any further push, tag push or dispatch needs a new approval.

## Second approval (plan 43-07 Task 1)

Selected option id: `approve`.

The user's words, verbatim: "Approve".

Authorized exactly: one fast-forward (no force) push of `phase26-validation` to origin (commits 295c152f and 5b351602 plus this record's commit); two sequential ci.yml dispatches with no inputs, the second only after the first completes. No tag push. Any further push or dispatch, or a re-run of a failed job, needs a new approval.

## Third decision (plan 43-12 Task 1)

Selected option id: `approve`.

The user's words, verbatim: "Approve".

Authorized exactly: one fast-forward (no force) push of `phase26-validation` to origin using `git push --no-follow-tags origin HEAD:phase26-validation` (the 16 local commits that were ahead of origin plus this record's commit); two sequential ci.yml dispatches with no inputs, the second only after the first completes. No tag push. A failed run, a re-run of any job, or any further push or dispatch needs a new approval.

Pre-push checks: origin/phase26-validation is an ancestor of HEAD (fast-forward); personal-path scan of the added lines: 0; gh auth status succeeds; the 48-name fast-fail guard list derived from ci.yml passes through scripts/assert-go-tests.sh; scripts/check-milestone-binding.sh unchanged from 4576f7b4. The only tracked modification left unstaged is `.planning/state.json`.
