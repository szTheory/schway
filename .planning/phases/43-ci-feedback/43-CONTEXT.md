# Phase 43: CI feedback - Context

**Gathered:** 2026-12-14
**Status:** Ready for planning

<domain>
## Phase Boundary

Shorten the hosted loop without losing a test: ordinary and race results come
from separate jobs on macOS and Ubuntu, `session` runs in shards with a
completeness check, closed-milestone receipt replays leave CI, and wall and
queue time are compared with run 49445076540. No language change.

</domain>

<decisions>
## Implementation Decisions

### Closed-milestone replays
- Remove the M007 and M008 replay steps outright (user answered "You decide"). Both milestones are closed, their tags keep the receipts recheckable, and a manual-only path would add workflow and meta-test upkeep. CI-02 and roadmap criterion 2 were reworded to match.

### Decided autonomously
- [Jobs] Q: "How are suite jobs laid out?" → Selected: "Ordinary and race separate on each OS; `session` sharded, count set from a per-test profile, macOS kept within 5 concurrent jobs" — workflow edit only
- [Jobs, revised by gap closure 43-08 to 43-12, 2026-12-15] Supersedes the answer "Ordinary and race separate on each OS; `session` sharded, count set from a per-test profile, macOS kept within 5 concurrent jobs". Race legs now run as three shards and ordinary legs as two per host. The superseded bound of five macOS jobs allowed two shards only; macOS now has six jobs (three race, two ordinary, one aggregate), one more than that bound. The measured hosted pool ran three or four macOS jobs at once (queue 0.1 to 8.9 minutes) in runs 49588451698 and 49595747140. The user chose gap closure with three to four shards per host, which supersedes the bound. The earlier text is superseded, not deleted.
- [Shards] Q: "How is lost coverage ruled out?" → Selected: "A shared script discovers tests with go test -list; a fan-in job requires disjoint shards, union equal to the list and no new skips" — one script and one job
- [Cache] Q: "What happens to the setup-go cache?" → Selected: "Turn it off; it restores nothing without go.sum" — one line per job
- [Receipts] Q: "Which steps count as closed-receipt replays?" → Selected: "verify-phase27.sh (M005), verify-phase32.sh default (M006), M007 and M008; the verify-phase6, 23, 24, 25 gates and Phase 15 seams stay" — a revert restores any step
- [Order] Q: "What is the order inside the phase?" → Selected: "Quiet logs and profile first, then split race, then shard" — ordering only

### Claude's Discretion
The replay question above was delegated by the user.

</decisions>

<code_context>
## Existing Code Insights

### Reusable Assets
- `scripts/assert-go-tests.sh` already discovers tests and runs exact names; copy the pattern for shard assignment.
- `.planning/research/M009/DELIVERY.md` section 4 gives the completeness check, section 5 the meta-tests and gates that pin `ci.yml`.

### Established Patterns
- Workflow text is pinned by meta-tests in `internal/compiler/session/` (`session_phase6_test.go`, `session_phase24_model_test.go`, `session_phase27_host_test.go`, `session_phase32_ci_test.go`, `session_phase38_receipts_test.go`, `session_phase42_receipts_test.go`). Parse jobs by name and assert `SCHWAY_REQUIRE_NATIVE` on every suite job.
- The `ci.yml` fast-fail guard step runs most of them; add any new guard to that list.

### Integration Points
- `.github/workflows/ci.yml` jobs `checks` and `evidence-aggregate`.
- `scripts/check-milestone-binding.sh` requires exactly four jobs for M007 and M008; leave that validation as it is and add no new binder.
- `SCHWAY_PHASE6_SUITE: covered-by-checks` stays true only if the suite jobs still run vet, test, race and the repeat.

</code_context>

<specifics>
## Specific Ideas

- Goal is under 20 minutes wall, queue time reported separately; a miss is reported.
- Before removing a replay step, show that each process case and control root it ran is running in a suite job. The case tables run through the built binary, so this may need a test that does not exist yet.
- Pushing and dispatching need the user's approval at execution time.

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>
