# M009 quality lens: correctness, security, systems/C

**Researched:** 2026-12-14
**Method:** source reading, plus running binaries built into a scratch directory
outside the repository. No test suite was run. Every "turns red" claim below is
read from the test source, not observed.
**Confidence:** HIGH for the output defect (reproduced on macOS; Linux not run)
and for the path and line bindings. MEDIUM for completeness of the list of
pinned surfaces.

## Question 2: what an M009 change will turn red

### The frozen code digest: nothing

- `scripts/codedigest.sh` output is always recomputed. `verify-phase32.sh` (the
  M007 and M008 CI steps) stamps the current digest and does not compare it with
  the frozen one.
- `TestPhase32ReceiptLivingClaims` fails only on a `bound to codedigest` marker.
  The living markers say `reopened`
  (`.planning/LANGUAGE-MATURITY.md:430`, `.planning/PRODUCT-ROADMAP.md:274`).
- `scripts/check-milestone-binding.sh` is not in CI. It refuses expired
  artifacts (`:447-454`), but the tests use synthetic expiry of now plus 24h
  (`session_phase42_receipts_test.go:162`), so 2026-12-29 breaks no test.

### Other bindings that do bite ordinary changes

Paths are under `internal/compiler/session/` unless shown.

| Binding | Red when | Evidence |
|---|---|---|
| Line numbers of every `cgen.Emit`/`EmitNative` call | Any line shift above a call, in `session.go`, `session_phase5*.go`, `session_phase6_verify.go`, `session_phase7.go`, `evidence/evidence.go`, or in listed tests | `session_phase16_emitter_inventory_test.go:100-145`; `testdata/phase16/public-emitter-consumers.json` |
| Frozen emitted C and hashes | Any byte change in application or conformance emission | `session_phase272_identity_test.go:220-232`; `session_phase28_prune_test.go:257-279`; `session_phase30_prechange_test.go:715-740`; `session_phase34_prechange_test.go:913-918`; phase35/36 prechange tests |
| Phase 371 census | Current C, core bytes or refusal text differ for phase34/36 corpus rows; amendment count is hard-coded | `session_phase371_compatibility_test.go:962-996`, `:1029` (325 rows, exactly 5 amendments) |
| Validation corpus pair digest | A cited test is renamed or removed, a new test matches a cited `-run` regex, or a new eligible `*-VALIDATION.md` appears | `evidence_grade_test.go:332-352`, `:1769-1793`; regenerate by the `record_validation_corpus` dispatch |
| M008 inventory | A new or renamed `TestPhase39/40/41*` function | `session_phase42_inventory_test.go:799`, `:809` |
| CI event inventory | A subtest added under a root listed in M007/M008 manifests ("unexpected test event") | `scripts/verify-phase32.sh` heredoc; `testdata/receipts/M008.manifest` (1529 `# event` rows) |
| M007 manifest bytes | Any edit | `session_phase42_inventory_test.go:29`, `:781` |
| `ci.yml` step text | Editing the M007/M008 steps or full-suite steps | `session_phase42_receipts_test.go:548-590`; `session_phase38_receipts_test.go:1110` |
| New tracked `.schway` file | No ledger row; corpus counts stale | `session_phase34_prechange_test.go:~160`; `session_phase272_identity_test.go:~235`; `self_describing_docs_test.go:350` |
| Planning-table commands | A `grep` or test selector cited in any `.planning` table stops resolving against the current tree | `verification_groundedness_test.go:1430`, `:1895-1928` |
| Saved diagnostic samples | Those five diagnostics change | `cmd/schway/main_phase40_diagnostics_test.go:173-260` |

### Archiving `.planning/phases/*`

`phases.clear` moves every non-999 directory to
`milestones/<version>-phases/`. Tests that use `phaseArtifactGlob`
(`session_test.go:2579`) search both places and are safe.

**Three directories are read by literal path. Do not move them until the readers
are changed.**

| Directory | Readers |
|---|---|
| `35-bitwise-operators-literal-shifts-and-hex-literals` | `session_phase35_closeout_test.go:327`, `:366`; `session_phase34_prechange_test.go:166`, `:956` (the second returns false when missing, so Adler rows fail) |
| `37-crc-32-consumer-interpreter-file-route-and-guide` | `session_phase37_validation_test.go:14`, `:263`. `:191`, `:318-319` also pin the historical `node` command text: move the read path, keep that string, since `37-VALIDATION.md` contains it |
| `40-shared-scanstats-and-product-types` | `cmd/schway/main_phase40_diagnostics_test.go:174-177` (three files in `evidence/`) |

**Safe for tests to move:** 33, 34, 36, 37.1, 37.2, 39, 41.

**38 and 42 are safe for tests but not for hand re-verification.** Tests build
synthetic copies of these paths in temporary repositories
(`session_phase38_receipts_test.go:1368-1456`,
`session_phase42_receipts_test.go:25`, `:188-191`).
`scripts/check-milestone-binding.sh:34-36`, `:51-53` names the real paths and
reads them from the worktree (`:186`). If anyone wants to re-run the M008 binder,
do it before moving and before 2026-12-29.

**Other effects of a move:**

- Corpus pair digest: unchanged, provided one archive directory is used (or
  33-38 sorts before 39-42) and its name sorts after `M006-phases`.
  Pair order follows full document path (`evidence_grade_test.go:1771-1776`,
  `:1883-1899`). `vM008-phases` and `M008-phases` both qualify.
- Groundedness: no table-row `grep` targets `.planning/phases/`, so no new R3.
- `PROJECT.md` and `PRODUCT-ROADMAP.md` links into `phases/` go stale. I found
  no test that checks them.
- `scripts/phase20-closure-timing.go:25` names a phase 20 directory that is
  already archived; unaffected.

**Recommendation:** before the archive step, a small commit that resolves the
three readers through `phaseArtifactGlob` (the `cmd/schway` test needs its own
two-location lookup), then archive. The directories are still in place today.

## Question 1: carried debt

### Fix 1 (critical): native `U64` applications report success when output is lost

This is not specific to `longest_line`. Every native program whose entry returns
`U64` shares it, because they share one `main` tail
(`cgen/cgen_program.go:1203`, returning at `:1229`) that writes through buffered
`fwrite` (`cgen/cgen.go:981`) and never flushes or calls `ferror`.

Observed with stdout on a read-only descriptor:

| Route | Exit | stderr |
|---|---|---|
| native `longest_line`, `crc32`, `checksum`, `sum_to_n`, `fizzbuzz` 15 and 1000 | 0 | empty |
| `run --engine=native longest_line` | 0 | empty |
| interpreter `run`: `longest_line`, `crc32`, `wc` | 3 | write failure |
| native `wc` | 3 | write failure |

- A closed descriptor gives the same silent 0 for `longest_line` and `sum_to_n`.
- `fizzbuzz 1000` with SIGPIPE ignored and the reader gone: exit 0, no message.
- `--evidence=events` with refused stdout: `sum_to_n` still exits 0.
- The phase 24 shell uses `printf` with no flush (`cgen_program.go:1357`), so it
  has the same pattern (read, not run).

### Fix 2 (same change): a write failure is reported as the output limit

`schway_write_bytes` returns 0 both for the cap and for a short `fwrite`, and the
caller always says `application output limit exceeded`, exit 65
(`cgen.go:981-982`). Observed: `fizzbuzz 1000` with stdout closed, or with a
512-byte file-size limit, exits 65 with that message. The limit was not reached.
This is deferred item 27.1 IN-01, and it is a behaviour bug, not wording.

**Shape of the fix:** give the writer a distinct I/O-failure result; after the
entry call, require `fflush(stdout) == 0 && !ferror(stdout)`; print
`unable to write application output` and exit 3, as the Unit route already does
(`cgen.go:964-968`). Keep exit 65 for the real cap. Test with a read-only stdout
on both hosts and `/dev/full` on Linux, for every `U64` program.

**The cost, which should size the phase.** This changes emitted C for nearly
every accepted application, including `sum_to_n` and `fizzbuzz`. It hits the
phase272, 28, 30, 34, 35, 36 and 371 goldens above.

- **Recommended:** first collapse those historical byte goldens into one
  regenerable golden with a reviewed diff (their migration claims are long
  settled), then fix in `cgen`. Retiring them is an owner decision.
- **Cheaper alternative, needs a spike:** have the native build layer append an
  exit-time stdout check, leaving `EmitApplication` bytes unchanged. It adds
  hidden control flow, must be covered by the build identity, and misses anyone
  compiling the emitted C directly. I do not prefer it.
- **Do not** gate the fix to `PathToken` entries to dodge the goldens. It leaves
  `sum_to_n` and `fizzbuzz` wrong.

### Fix 3 (small, recommended): evidence mode hides the program's exit code

A missing input exits 125 under `--evidence=events`, not 65 (observed).
`appRunExitCode` (`cmd/schway/main.go`) returns 125 for any tool error, although
`outcome.ExitCode` holds 65. Scripts cannot tell a refused input from a launch
failure. Return the child's nonzero status when the child exited and only the
capture is incomplete; keep the stderr message.
`native/native_phase41_unit_test.go:608` asserts 125 for a signalled child
(closed pipe), which this change should leave alone.

### Fix if the file is touched anyway

| Item | Note |
|---|---|
| `reduce` keeps `entryFunctionID` in a package variable (`reduce/reduce.go:146`, `:217`) | Latent wrong-result race, no concurrent caller today. Pass it as a parameter |
| M008 case rows print `actual_exit` copied from the manifest (`verify-phase32.sh`, last loop of the heredoc) | Evidence honesty. Do not carry into any M009 producer: measure, or label `expected`. Do not rewrite M008 |
| `WINDOWS.md` row 13 table/JSON mismatch | Blocks the ledger tool; minutes |
| gofmt drift (8 files) | Cheap; re-check the line-number inventory after, then add a CI check |

### Stay accepted

| Item | Why |
|---|---|
| Mislocated or weak diagnostics on refused file-route programs; missing scan import reported as route restriction; differing write-failure text | All refuse correctly. Wording only, and diagnostic changes hit the census and samples |
| `app verify` refuses file and Unit entries with a `U64` message (`session_app_verify.go:370-372`) | Fail-closed, a scope limit. Fix only if M009 extends `app verify` |
| Unit capture validator accepts some forged documents | The capture comes from a digest-checked binary into a private directory. Forging it needs control already past that boundary. Revisit if captures ever cross a trust boundary |
| Unsynchronized test witnesses in `check`, `originvalidate`, `pathoracle`, `cgen` | No concurrent compile exists. Fix before one does |
| `format --check` flags the `longest_line`, `wc`, `scan` sources | Reformatting moves source hashes for no behaviour gain |
| Guide not linked from README; `lib/longest_line.schway` has no program consumer | Docs and library tidy-up, not correctness |
| Binder run by hand; artifacts expire | Accepted design. Download raw artifacts before 2026-12-29 if they matter |
| 27.1 F3, F4, F5, IN-02 and Phase 10 peer gaps | Fail-closed or refactors. IN-01 is the exception (Fix 2) |

## Suggested order

1. Repoint the three path readers, then archive phases.
2. Collapse the historical emission goldens (and, ideally, derive the line-number
   inventory without lines).
3. Fix the output check and failure classification, with refused-stdout controls.
4. Evidence exit code and the small items.

## Gaps

- Linux behaviour of the output defect was not run.
- No sanitizer or race run.
- Phase 10 residual items were not re-checked against source.
- Whether `phases.clear` can skip individual directories was not checked.
