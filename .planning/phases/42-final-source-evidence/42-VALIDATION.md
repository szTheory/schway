---
phase: "42"
slug: "final-source-evidence"
status: in-progress
nyquist_compliant: false
wave_0_complete: true
created: "2026-12-14"
---

# Phase 42 — Validation Strategy

## Local rehearsal (plan 42-01)

This section records a **local rehearsal, not hosted evidence**. No workflow was
dispatched or rerun and nothing was pushed. EVD-18 stays unchecked: it needs the
accepted hosted macOS and Ubuntu attempt that plan 42-02 owns.

Both host families ran from one clean clone at commit
`4201faa6fc6a646f053963162657ce69a474c01a`, codedigest
`f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d`,
tree clean. Linux ran in a throwaway `ubuntu:24.04` container as a non-root user
with networking disabled. Raw logs stay in temporary storage and are not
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
phase32 host result host=macOS codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d tree=clean cases=39 controls=4 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz status=pass
M006 Linux
phase32 host result host=Linux codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d tree=clean cases=39 controls=4 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz status=pass
M007 macOS
phase38 host result host=macOS codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d tree=clean cases=106 controls=17 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline status=pass
M007 Linux
phase38 host result host=Linux codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d tree=clean cases=106 controls=17 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline status=pass
M008 macOS
phase42 host result host=macOS codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d tree=clean cases=148 controls=30 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc status=pass
M008 Linux
phase42 host result host=Linux codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d tree=clean cases=148 controls=30 programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc status=pass
```

| Run | macOS log bytes | macOS seconds | Linux log bytes | Linux seconds |
| --- | --- | --- | --- | --- |
| M006 | 5367 | 15 | 5360 | 15 |
| M007 | 1500766 | 85 | 1487123 | 66 |
| M008 | 2980086 | 156 | 2953769 | 115 |

Times are single measurements on one machine, not latency claims. Every M008 log
is below the 16 MiB limit.

### Two-host gate

```text
phase32 receipt gate: status=pass hosts=macOS,Linux codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz cases=39 digest_source=computed
phase38 receipt gate: status=pass hosts=macOS,Linux codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline cases=106 digest_source=computed
phase42 receipt gate: status=pass hosts=macOS,Linux codedigest=f11dcbef710bddcd701ff560aef801fe618669f7b8d6993997a219b1aecf3a8d programs=checksum,adler_low,adler32_cli,adler32_fixture,byte_index_oob,sum_to_n,fizzbuzz,crc32,crc_low,helper_crc_step,helper_importer,helper_inline,longest_line,wc cases=148 digest_source=computed
```

### Binder

Binder `run` mode accepted the two real M008 logs with `phase42 binding:
status=pass`. Its freeze record, run record and four preparation records were
synthetic, written only inside the rehearsal clone. This shows that the binder
parses the real logs and the real manifest. It says nothing about a hosted run,
a freeze or a review.

### Local guards

| Command | Result |
| --- | --- |
| `go test ./internal/compiler/session -run 'TestPhase42' -count=1 -v -timeout=20m` | pass, four roots, no skip |
| `go test ./internal/compiler/session -run '^TestPhase38' -count=1 -timeout=30m` | pass |
| `go test ./internal/compiler/session -run 'Inventory|Groundedness|Reconciliation|ValidationLifecycle|Census|LivingClaims|CIWorkflow|CIHostMatrix|HostedCIEnv|CodeDigest|NoSuppression' -count=1 -timeout=30m` | pass |

## Limits

- The full and race suites were not run locally.
- amd64 Linux and the current hosted runner images are unverified.
- The new CI steps and the 20 minute per-package timeout have not run on a hosted
  runner. `actionlint` accepted the workflow.
- Plan 42-02 still owns the accepted hosted attempt and EVD-18.
