# Project Research Summary

**Milestone:** M009 Honest Outcomes and Faster Feedback
**Researched:** 2026-12-14
**Method:** three lenses ([product and language](PRODUCT.md), [correctness and
debt](QUALITY.md), [CI and delivery](DELIVERY.md)), synthesized by the
orchestrating session. Recommendations below were auto-followed.

## Key Findings

1. **Lost output is reported as success.** Every native program that returns a
   `U64` exits 0 when stdout refuses its bytes (`longest_line`, `crc32`,
   `checksum`, `sum_to_n`, `fizzbuzz`). The interpreter and native `wc` exit 3.
   Reproduced on macOS; Linux not run.
2. **A write failure is reported as the output limit** (exit 65) on the same
   route.
3. **`--evidence=events` hides the exit status:** a missing input exits 125, not
   65.
4. **`check` accepts programs that fail to build:** `y = y`, `y < y` and
   `y == y` become clang `-Werror` errors in generated C.
5. **One statement between a scan loop and its record constructor** is refused
   with an internal code at `[0:0]`.
6. **Hosted run 49445076540 took 42.6 minutes.** The macOS `checks` job was 41.5
   (race 1509 s, test 883 s); `session` is most of both and runs serially.
   Aggregate jobs spend minutes printing very long hex lines to the step log.
7. **The frozen M008 code digest turns no test red.** Other bindings do: emitted-C
   goldens, emitter-call line numbers, literal phase paths, test inventories and
   `ci.yml` step text.

## Recommended Scope and Order

| Order | Work | Why here |
|---|---|---|
| 1 | CI: race job, quiet hex lines, sharded `session`, no closed-receipt replay | Every later dispatch is faster; gate wiring is not mixed with language fixes |
| 2 | One regenerable emission golden, then the output and exit-status fixes | The fix changes emitted C for nearly every program |
| 3 | Self-operand build failures and the post-loop diagnostic | Independent of output; small |
| 4 | One same-source hosted receipt | Needs the final job layout and source |

No stack additions. Standard library only.

## Implications for Roadmap

- Four phases, continuing at Phase 43.
- Shard only with a completeness check: discover tests with `go test -list`,
  require disjoint shards whose union equals the list, compare pass and skip sets
  with one unsharded run, and arm drop, duplicate, omit and skip controls.
- Profile `session` before sizing shards; only about 43 s of its 767 s has
  per-test timing.
- Workflow-parsing meta-tests and `check-milestone-binding.sh` assume exactly
  four jobs. Parse jobs by name and assert the native-required environment on
  every suite job.
- Before removing a closed-receipt step, show that its process cases and control
  roots run elsewhere.
- Run the Inventory, Groundedness, Reconciliation and ValidationLifecycle
  selections in the owning phase, and `-race` wherever a test starts goroutines.
- CI work needs hosted dispatches. Pushing and dispatching need the user's
  approval when the phase executes.

## Watch Out For

- A new job placed between `checks:` and `evidence-aggregate:` without
  `SCHWAY_REQUIRE_NATIVE` would pass an existing meta-test while native tests
  skip.
- Enabling the Go cache restores cached test results unless `-count=1` is set.
- Do not gate the output fix to path-taking entries; `sum_to_n` and `fizzbuzz`
  would stay wrong.

## Deferred

`text_check` and its exit statement; `key=value` and JSON parsing; literal record
fields; diagnostic wording debt; `app verify` for file and Unit entries; forged
Unit capture documents; unsynchronized test witnesses; phase-directory archival;
gofmt drift.

## Sources

The three lens reports list their sources and confidence. Primary external
references are Go and GitHub Actions documentation.
