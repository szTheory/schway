---
phase: 42-final-source-evidence
verified: 2026-12-15T03:14:55Z
status: passed
score: 14/14 must-haves verified
covered_files: [".github/workflows/ci.yml", ".planning/phases/42-final-source-evidence/42-01-PLAN.md", ".planning/phases/42-final-source-evidence/42-01-SUMMARY.md", ".planning/phases/42-final-source-evidence/42-02-PLAN.md", ".planning/phases/42-final-source-evidence/42-02-SUMMARY.md", ".planning/phases/42-final-source-evidence/42-FREEZE.json", ".planning/phases/42-final-source-evidence/42-HOST-MACOS.log", ".planning/phases/42-final-source-evidence/42-HOST-OBSERVATION.md", ".planning/phases/42-final-source-evidence/42-HOST-RUN.json", ".planning/phases/42-final-source-evidence/42-HOST-UBUNTU.log", ".planning/phases/42-final-source-evidence/42-RECEIPT.md", "internal/compiler/corevalidate/corevalidate.go", "internal/compiler/interp/interp.go", "internal/compiler/session/session_phase42_inventory_test.go", "internal/compiler/session/session_phase42_receipts_test.go", "scripts/check-milestone-binding.sh", "scripts/check-receipts.sh", "scripts/verify-phase32.sh", "scripts/verify-phase6.sh", "testdata/phase42/wc-adjacent-whitespace-09-10-11-12-13-32.out", "testdata/phase42/wc-ascii-separator-09.out", "testdata/phase42/wc-ascii-separator-10.out", "testdata/phase42/wc-ascii-separator-11.out", "testdata/phase42/wc-ascii-separator-12.out", "testdata/phase42/wc-ascii-separator-13.out", "testdata/phase42/wc-ascii-separator-32.out", "testdata/phase42/wc-crlf-lines.out", "testdata/phase42/wc-empty.out", "testdata/phase42/wc-final-unterminated-word.out", "testdata/phase42/wc-lf-only.out", "testdata/phase42/wc-maximum-adjacent-pairs.out", "testdata/phase42/wc-maximum-lf-bytes.out", "testdata/phase42/wc-maximum-minus-one.out", "testdata/phase42/wc-maximum-non-whitespace-bytes.out", "testdata/phase42/wc-non-ascii-bytes.out", "testdata/phase42/wc-nul-bytes.out", "testdata/phase42/wc-one-byte.out", "testdata/receipts/M008.manifest"]
covered_digest: "v4:sha256:a2f7a990cfff40db387d056659b99531855fd141cd991dbd43e86635c078a3cc"
behavior_unverified: 0
overrides_applied: 0
---

# Phase 42: Final-source evidence Verification Report

**Phase Goal:** A reviewer can trace the accepted utility behavior and inherited program coverage to one complete final-source macOS/Linux evidence set with explicit limits and retained raw receipts.

**Verified:** 2026-12-15T03:14:55Z (HEAD `2e2d6977`)
**Status:** passed
**Re-verification:** Yes. The receipt's residual limits changed after the first
report passed; that report had no gaps.

## Goal Achievement

The goal is achieved for requirement EVD-18. The two warnings below concern the
milestone close; neither blocks the phase.

### Observable Truths

| # | Truth | Status | Evidence |
| --- | --- | --- | --- |
| 1 | SC1: the M008 producer inventory is checked against independently enumerated subjects, bad inventories are refused, and requirement completions resolve to owners and consumers | VERIFIED | The comparator builds expected sets from test sources, fixture ledgers, required subjects and the pinned M007 manifest. Its test ran here and passed with all missing, extra and duplicate subtests. The thirteen completed M008 requirements are each checked and listed in `requirements-completed` of an owning Phase 39 to 41 summary; all three owner reports say passed; the audit names consumer evidence for each |
| 2 | SC2: one accepted final-source attempt succeeded on both hosts and its retained bytes validate; no mixing | VERIFIED | Checked directly with `gh`: run 49445076540, attempt 1, `workflow_dispatch`, head `edb5109e`, four required jobs successful, full and race steps successful on both `checks` jobs. Binder `final` passed here at HEAD `2e2d6977` |
| 3 | SC3: closeout separates inspection, executed results and M007 evidence, records limits, claims no unmeasured readability or latency gain | VERIFIED | `42-RECEIPT.md` has the three separate headings, a residual-limits list and the no-measurement statement |
| 4 | The M008 receipt path runs end to end | VERIFIED | Both hosted logs end with `cases=148 controls=30` and `status=pass`, and pass the two-host gate and binder |
| 5 | M008.manifest keeps every inherited M007 row byte-identically and in order | VERIFIED | M007 manifest hash unchanged; binder refuses changed inherited rows (tested for case, reached, event, root and structured rows) |
| 6 | Every Phase 41 required (package, root) pair is selected, none excluded | VERIFIED | Comparator passed, including the subtests for a missing and for an excluded required pair |
| 7 | M007 checks, literals, manifest bytes and CI steps are unchanged, and the M006 and M007 drivers still pass | VERIFIED | M006 and M007 manifests unchanged from `db8548b1`; M007 producer steps unchanged; the same hosted run uploaded phase32 and phase38 receipts. The Phase 6 step changed later, see Notes |
| 8 | The M008 producer passed on macOS and Linux before the freeze | VERIFIED | `42-VALIDATION.md`; the temporary rehearsal logs still exist, with the recorded sizes and the frozen codedigest in their final lines |
| 9 | The hosted full-suite step has a 20 minute per-package timeout | VERIFIED | `ci.yml` line 109; `actionlint` passed |
| 10 | The milestone audit preceded the freeze with no blocking gap, EVD-18 the only unfinished owner | VERIFIED | Freeze commit `edb5109e` contains the audit; the next commit added only its marker line |
| 11 | The freeze is one committed state with review, security and validation records, and freeze mode passes | VERIFIED | Binder `freeze` passed here; the four preparation hashes and markers validate |
| 12 | Only the developer pushed and dispatched the accepted attempt | VERIFIED | By record only (`42-HOST-OBSERVATION.md`); `gh` cannot show who typed the command. The failed attempt was run by the agent after developer approval, which its record discloses |
| 13 | The committed raw logs are the downloaded artifact bytes and pass `final` | VERIFIED | Both artifacts downloaded again here: archive digests match the API, and each single member compares equal to the committed log |
| 14 | EVD-18 was marked only after `final` passed, and `final` passes on the commit carrying the mark | VERIFIED | EVD-18 is unchecked at ingest commit `98e123f5` and checked at `863e413e`; `final` passes at the later HEAD `2e2d6977`. The earlier run at `98e123f5` is attested by the receipt |

**Score:** 14/14 truths verified (0 present, behavior-unverified)

### Required Artifacts

| Artifact | Status | Details |
| --- | --- | --- |
| `testdata/receipts/M008.manifest` | VERIFIED | Hash matches `42-FREEZE.json` |
| `internal/compiler/session/session_phase42_inventory_test.go` | VERIFIED | Substantive; runs in the `m008-inventory` control, which the binder requires |
| `internal/compiler/session/session_phase42_receipts_test.go` | VERIFIED | Binder, refusal and workflow controls pass |
| `scripts/check-milestone-binding.sh` | VERIFIED | Profile chosen by freeze schema |
| `.planning/M008-MILESTONE-AUDIT.md` | VERIFIED | Linked by the freeze record |
| `42-FREEZE.json`, `42-HOST-RUN.json`, `42-RECEIPT.md` | VERIFIED | Freeze SHA, digest, run and log identities agree |
| `42-HOST-UBUNTU.log`, `42-HOST-MACOS.log` | VERIFIED | 2978632 and 2941059 bytes; SHA-256 match the receipt and run record |

### Key Link Verification

| From | To | Status | Details |
| --- | --- | --- | --- |
| `scripts/verify-phase32.sh` | M008 manifest | WIRED | The tool reported not found; line 91 builds the path from the milestone name |
| `ci.yml` | `scripts/verify-phase32.sh` | WIRED | Producer and always-upload steps present |
| `scripts/check-milestone-binding.sh` | M008 manifest | WIRED | Freeze-schema profile |
| Inventory test | M008 manifest | WIRED | The tool reported not found; the path is built with `testsupport.ProjectPath` |
| `42-FREEZE.json` | M008 manifest | WIRED | Path and SHA-256 |
| `42-HOST-RUN.json` | Host logs | WIRED | Artifact ID, byte count, SHA-256 |

### Data-Flow Trace (Level 4)

| Artifact | Data | Produces Real Data | Status |
| --- | --- | --- | --- |
| Hosted logs, control events | Raw Go test events for 30 controls | Yes; the binder requires one run and one pass per declared event | FLOWING |
| Hosted logs, M008 case rows | Values printed from the manifest after linked tests pass | Indirect; the driver does not run the utilities itself | FLOWING, as disclosed in the receipt |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| --- | --- | --- | --- |
| Binding of retained evidence | `sh scripts/check-milestone-binding.sh final` with the freeze record, run record and two logs | `phase42 final: status=pass candidate=2e2d6977...`, gate `cases=148` | PASS |
| Freeze preflight | `sh scripts/check-milestone-binding.sh freeze` with the freeze record | `phase42 freeze-preflight: status=pass` | PASS |
| Inventory, binder and workflow controls | `go test ./internal/compiler/session` filtered to the four Phase 42 roots | All passed, no skips | PASS |
| Run identity | `gh run view 49445076540` and the attempt 1 jobs endpoint | Head, attempt and conclusions match the run record | PASS |
| Added receipt limit: missing input with event evidence | Built CLI and `wc`, then `app run` with `--report` and `--evidence=events` on a missing input; same input without them | Exit 125 with them, exit 65 without | PASS |

### Evidence Mixing Check

Neither hosted log, the freeze record, the run record nor the receipt contains
the failed attempt's SHA, digest or run ID. Both logs carry run 49445076540,
attempt 1, head `edb5109e`, codedigest `4de8a983...` and a clean tree.
`42-HOST-OBSERVATION.md` names the failed run only to exclude it.

A scan of both logs, including decoded event hex, found no home
directory path, no skip or fail event and no GitHub token.

### Probe Execution

No `probe-*.sh` is declared for this phase.

### Requirements Coverage

| Requirement | Source Plan | Status | Evidence |
| --- | --- | --- | --- |
| EVD-18 | 42-01, 42-02 | SATISFIED | Truths 1 to 3 |

No orphaned requirement maps to Phase 42.

### Anti-Patterns Found

No `TODO`, `FIXME`, `TBD`, `HACK` or placeholder marker was added by the phase
outside `.planning/`.

### Receipt Limit Additions

The added lines (`2e2d6977` and one later uncommitted edit) change no retained
log, run record, freeze record or hashed preparation file.

| Added statement | Result | Evidence |
| --- | --- | --- |
| A missing input under `--evidence=events` exits 125, not 65 | Confirmed | Reproduced here; also in Phase 41 `deferred-items.md` and the audit |
| The Unit capture validator accepts some forged documents, and the other items under "Disclosed, not fixed" in the audit stand | Matches the audit | The audit section holds those items; the forged-document behavior was not reproduced |
| Hosted artifacts expire on 2026-12-29; binder `final` then refuses with `artifact_expired` before comparing bytes or history; close the milestone before that date | Confirmed for log bytes and history | Run record expiry times; in `check-milestone-binding.sh` the expiry check precedes both. Manifest and preparation-record hashes are compared earlier |

### Warnings

1. **Close the milestone before 2026-12-29.** From that date binder `final`
   refuses on artifact expiry and is no longer a usable check.
2. **The audit is a hashed preparation file.** Its frontmatter still reads
   `gaps_found` with EVD-18 unsatisfied, which was right before the freeze. If the
   milestone close edits it, update its SHA-256 in `42-FREEZE.json` or `final`
   mode fails.

### Notes

- After the failed attempt, `ci.yml` and `verify-phase6.sh` changed: the Phase 6
  step no longer repeats the suite, race detector and vet. The `checks` jobs run
  the full and race suites at the same commit, and both succeeded in this run.
- Some later review rounds were not independent or did not cover the last
  change; the pre-freeze review and security records say so.
- `STATE.md` still has older "Stopped at" and "Last activity" lines.
- The full suite and race suite were not run by this verification.

### Human Verification Required

None.

### Gaps Summary

No gaps. The retained logs are the artifact members from one successful attempt
at the frozen source, the binder accepts them at the current HEAD, the inventory
controls pass, and the limits are recorded.

---

_Verified: 2026-12-15T03:14:55Z_
_Verifier: Claude (gsd-verifier)_
