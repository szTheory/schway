---
phase: "42"
slug: "final-source-evidence"
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-12-14"
---
<!-- phase42-preparation/1 kind=validation source_sha=edb5109e03e4a61802e1e977b91160425060897a codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 disposition=focused -->

# Phase 42 — Validation Strategy

## Local rehearsal (plan 42-01)

This section records a **local rehearsal, not hosted evidence**. No workflow was
dispatched or rerun for it and nothing was pushed. EVD-18 stays unchecked: it
needs the accepted hosted macOS and Ubuntu attempt that plan 42-02 owns.

This rehearsal replaces the earlier ones. The hosted attempt at freeze
`475c0095` failed (see `42-FAILED-FREEZE-475c0095/RECORD.md`). The correction
fixed a data race and changed the CI steps, which changed the codedigest, so
that freeze is void.

Both host families ran from one fresh clone at commit
`b9ff679de931848c1cf622728593501563b9b3d6`, codedigest
`4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472`,
tree clean. Linux ran in a throwaway `ubuntu:24.04` container as a non-root user
with networking disabled. The image was removed afterwards. Raw logs stay in
temporary storage and are not committed.

### Toolchains

| Host | Arch | Go | Clang |
| --- | --- | --- | --- |
| macOS 26.6.2 | arm64 | go1.24.0 | Apple clang 21.0.0 (clang-2100.1.1.101) |
| Ubuntu 24.04.5 container | aarch64 | go1.24.13 | Ubuntu clang 18.1.3 |

### Producer results

Each block is the final line of the unchanged driver on that host.

```text
M006 macOS
phase32 host result host=macOS codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 tree=clean cases=39 controls=4 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz status=pass
M006 Linux
phase32 host result host=Linux codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 tree=clean cases=39 controls=4 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz status=pass
M007 macOS
phase38 host result host=macOS codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 tree=clean cases=106 controls=17 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline status=pass
M007 Linux
phase38 host result host=Linux codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 tree=clean cases=106 controls=17 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline status=pass
M008 macOS
phase42 host result host=macOS codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 tree=clean cases=148 controls=30 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc status=pass
M008 Linux
phase42 host result host=Linux codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 tree=clean cases=148 controls=30 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc status=pass
```

| Run | macOS log bytes | macOS seconds | Linux log bytes | Linux seconds |
| --- | --- | --- | --- | --- |
| M006 | 5367 | 21 | 5360 | 27 |
| M007 | 1500844 | 124 | 1487377 | 93 |
| M008 | 3005410 | 274 | 2978881 | 203 |

All six driver runs exited 0. Times are single wall-clock measurements on one
machine, not latency claims; the Linux times include container start and the
source copy. Every M008 log is below the 16 MiB limit.

### Two-host gate

Each gate exited 0.

```text
phase32 receipt gate: status=pass hosts=macOS,Linux codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz cases=39 digest_source=computed
phase38 receipt gate: status=pass hosts=macOS,Linux codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline cases=106 digest_source=computed
phase42 receipt gate: status=pass hosts=macOS,Linux codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc cases=148 digest_source=computed
```

### Binder

Binder `run` mode exited 0 on the two real M008 logs and printed `phase42
binding: status=pass`. Its freeze record, run record and four preparation records
were synthetic, written only inside the rehearsal clone. This shows that the
binder parses the real logs and the real manifest. It says nothing about a hosted
run, a freeze or a review.

### Changed CI steps on Linux

The hosted attempt stopped before the steps after the race runs, so these ran
once in the same kind of container, outside the plan's record. The guard step,
the repeated race test and the two Phase 15 steps exited 0. The Phase 6 script,
with the suite skipped, exited 4 in the minimal container at the Phase 5 corpus,
in lanes that need the sanitizer runtime and link-time optimisation. In a
container with the full clang toolchain it exited 0, with the same output as at
the published `main` commit, whose hosted aggregate passed.

## Pre-freeze checks

Run by the orchestrating session on macOS arm64 at codedigest
`4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472`,
both exit 0:

| Command | Result |
| --- | --- |
| `go test ./internal/compiler/session -run 'Inventory|Groundedness|Reconciliation|ValidationLifecycle|Census|LivingClaims|CIWorkflow|CIHostMatrix|HostedCIEnv|CodeDigest|NoSuppression' -count=1 -timeout=30m` | pass |
| The second verify command of 42-02 Task 1: the Phase 39 to 42 tests in the CLI package and eleven compiler packages | pass with `SCHWAY_REQUIRE_NATIVE=1` |

Subagents did the integration check, the security check and three code reviews;
`42-PRE-FREEZE-REVIEW.md` and `42-PRE-FREEZE-SECURITY.md` record them. These
checks cover what has run. The next hosted attempt and EVD-18 are not validated.

## Limits

- The full and race suites were not run locally. The hosted attempt at
  `475c0095` ran them on the source before this correction.
- amd64 Linux and the current hosted runner images are unverified.
- The changed CI steps have not run on a hosted runner. `actionlint` accepted the
  workflow.
- The 30 minute race limit is an estimate from that attempt, not a measurement of
  a run that finished.
- Plan 42-02 still owns the accepted hosted attempt and EVD-18.
