---
phase: "42"
slug: "final-source-evidence"
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-12-14"
---
<!-- phase42-preparation/1 kind=validation source_sha=475c009596afad085cf0998f39ab8934f4cbd276 codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f disposition=focused -->

# Phase 42 — Validation Strategy

## Local rehearsal (plan 42-01)

This section records a **local rehearsal, not hosted evidence**. No workflow was
dispatched or rerun and nothing was pushed. EVD-18 stays unchecked: it needs the
accepted hosted macOS and Ubuntu attempt that plan 42-02 owns.

This rehearsal replaces the earlier one. A history rewrite changed commit IDs and
the hashes pinned in code and test data, which changed the codedigest. The
earlier preparation marker in this file was removed because that freeze is void.

Both host families ran from one fresh clone at commit
`c39e65e3bbb2ef6448acb445d1ae69d7fbe519d4`, codedigest
`7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f`,
tree clean. A later commit, `a426fe7f`, changes only the Phase 40 and 41
verification reports; the codedigest computed at it is the same. Linux ran in a
throwaway `ubuntu:24.04` container as a non-root user with networking disabled.
The image was removed afterwards. Raw logs stay in temporary storage and are not
committed.

### Toolchains

| Host | Arch | Go | Clang |
| --- | --- | --- | --- |
| macOS 26.6.2 | arm64 | go1.24.0 | Apple clang 21.0.0 (clang-2100.1.1.101) |
| Ubuntu 24.04.5 container | aarch64 | go1.24.13 | Ubuntu clang 18.1.3 |

### Producer results

Each block is the final line of the unchanged driver on that host.

```text
M006 macOS
phase32 host result host=macOS codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f tree=clean cases=39 controls=4 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz status=pass
M006 Linux
phase32 host result host=Linux codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f tree=clean cases=39 controls=4 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz status=pass
M007 macOS
phase38 host result host=macOS codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f tree=clean cases=106 controls=17 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline status=pass
M007 Linux
phase38 host result host=Linux codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f tree=clean cases=106 controls=17 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline status=pass
M008 macOS
phase42 host result host=macOS codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f tree=clean cases=148 controls=30 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc status=pass
M008 Linux
phase42 host result host=Linux codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f tree=clean cases=148 controls=30 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc status=pass
```

| Run | macOS log bytes | macOS seconds | Linux log bytes | Linux seconds |
| --- | --- | --- | --- | --- |
| M006 | 5367 | 22 | 5360 | 29 |
| M007 | 1501030 | 127 | 1487327 | 105 |
| M008 | 3004966 | 177 | 2978741 | 181 |

All six driver runs exited 0. Times are single wall-clock measurements on one
machine, not latency claims; the Linux times include container start and the
source copy. Every M008 log is below the 16 MiB limit. The M008 manifest at
this commit declares 148 cases, 30 controls and 1529 event rows. The M007
manifest still has its pinned SHA-256, and each M008 log has 20 `wc` case rows.

### Two-host gate

Each gate exited 0.

```text
phase32 receipt gate: status=pass hosts=macOS,Linux codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz cases=39 digest_source=computed
phase38 receipt gate: status=pass hosts=macOS,Linux codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline cases=106 digest_source=computed
phase42 receipt gate: status=pass hosts=macOS,Linux codedigest=7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc cases=148 digest_source=computed
```

### Binder

Binder `run` mode exited 0 on the two real M008 logs and printed `phase42
binding: status=pass`. Its freeze record, run record and four preparation records
were synthetic, written only inside the rehearsal clone. This shows that the
binder parses the real logs and the real manifest. It says nothing about a hosted
run, a freeze or a review.

### Local guards

Run on macOS in the main working tree. The only uncommitted paths were planning
state and a research cache.

| Command | Result |
| --- | --- |
| `go test ./internal/compiler/session -run 'TestPhase42' -count=1 -v -timeout=20m` | pass, four roots, no skip |
| `go test ./internal/compiler/session -run '^TestPhase38' -count=1 -timeout=30m` | pass |
| `go test ./internal/compiler/session -run 'Inventory|Groundedness|Reconciliation|ValidationLifecycle|Census|LivingClaims|CIWorkflow|CIHostMatrix|HostedCIEnv|CodeDigest|NoSuppression' -count=1 -timeout=30m` | pass |

## Pre-freeze checks

Run by the orchestrating session on macOS arm64 at codedigest
`7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f`,
both exit 0:

| Command | Result |
| --- | --- |
| `go test ./internal/compiler/session -run 'Inventory|Groundedness|Reconciliation|ValidationLifecycle|Census|LivingClaims|CIWorkflow|CIHostMatrix|HostedCIEnv|CodeDigest|NoSuppression' -count=1 -timeout=30m` | pass |
| The second verify command of 42-02 Task 1: the Phase 39 to 42 tests in the CLI package and eleven compiler packages | pass with `SCHWAY_REQUIRE_NATIVE=1` |

Subagents did the integration check, the security check and two code reviews;
`42-PRE-FREEZE-REVIEW.md` and `42-PRE-FREEZE-SECURITY.md` record them. These
checks cover what has run. The hosted attempt and EVD-18 are not validated.

## Limits

- The full and race suites were not run locally.
- amd64 Linux and the current hosted runner images are unverified.
- The new CI steps and the 20 minute per-package timeout have not run on a hosted
  runner. `actionlint` accepted the workflow.
- Plan 42-02 still owns the accepted hosted attempt and EVD-18.
