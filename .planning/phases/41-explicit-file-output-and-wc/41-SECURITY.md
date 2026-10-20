---
phase: "41"
slug: "explicit-file-output-and-wc"
status: verified
threats_open: 0
asvs_level: 1
block_on: high
created: "2026-10-20"
---

# Phase 41 — Security

Independent read-only audit at `2095cd09`: 17 unique declared threats,
including one collapsed T-41-SC row repeated in the four plans. The auditor
found 14 mitigations present and three open items. The accepted-risk record
below resolves the supply-chain record gap. After repair63e9941f, the same
independent auditor rechecked T-41-11/T-41-15 and all five affected package
receipts:17/17 closed,16 mitigated and1 documented accepted risk. No blocking
or non-blocking threat remains open. T-41-11 was missing negative evidence,
not an observed runtime leak.

## Trust Boundaries

| Boundary | Data crossing |
| --- | --- |
| Source/checker to independent core consumers | Untrusted route, type, ownership, projection, closure and size facts |
| Acquired owner to explicit output | Actual release/free/order versus semantic events |
| Application output to OS and CLI capture | Whole accepted cap chunks, partial transport prefixes, child signals and normalized/tool statuses |
| Implementation to installed discovery/guide | Exact admission, refusal, cleanup and evidence claims |
| Source/test execution to receipts | Physical module identities, fixed subjects, source hashes and raw-log digests |

## Threat Register

Paths beginning with compiler package names are relative to `internal/compiler/`.

| Threat ID | Category | Severity | Disposition | Mitigation evidence | Status |
| --- | --- | --- | --- | --- | --- |
| T-41-01 | Elevation of privilege | high | mitigate | Six local finite guards: check/check.go:5702; corevalidate/corevalidate.go:2046; originvalidate/originvalidate.go:2320; pathoracle/pathoracle.go:2573; interp/interp.go:959; cgen/cgen_program.go:3747 | closed |
| T-41-02 | Tampering | high | mitigate | interp/interp.go:793,1762; cmd/schway/main.go:356; cgen/cgen.go:970 explicit output, cap and transport precedence | closed |
| T-41-03 | Information disclosure | medium | mitigate | cmd/schway/main_phase41_wc_test.go:208 and native/native_phase41_unit_test.go:403 exact path-free tuples | closed |
| T-41-04 | Repudiation | medium | mitigate | session/session_phase41_fixture_ledger_test.go:38; Phase34/36 independent census joins and preserved historical snapshots | closed |
| T-41-05 | Elevation of privilege | high | mitigate | Local helper-closure checks at check/check.go:5839, corevalidate/corevalidate.go:2132, originvalidate/originvalidate.go:2408, pathoracle/pathoracle.go:2659, interp/interp.go:1055, cgen/cgen_program.go:3802 and six reached mutation matrices | closed |
| T-41-06 | Tampering | high | mitigate | Consumer-local Phase41 Unit test matrices inject raw forged facts and assert local rejection | closed |
| T-41-07 | Denial of service | high | mitigate | Preflight reservations at corevalidate/corevalidate.go:237, originvalidate/originvalidate.go:2571, pathoracle/pathoracle.go:202, interp/interp.go:1611, cgen/cgen.go:241; local exact/over/malformed controls | closed |
| T-41-08 | Repudiation | medium | mitigate | session/session_phase41_unit_test.go:383 reaches the pre-release defect and explicitly retains the no-unwinder exception | closed |
| T-41-09 | Tampering | high | mitigate | cmd/schway/main_phase41_wc_test.go:285,386 independent literal byte answers and three admitted mutants on both engines | closed |
| T-41-10 | Tampering | high | mitigate | cgen/cgen_phase41_output_test.go:127,209 actual C short/write/flush faults; separate CLI writer controls at cmd/schway/main_phase41_wc_test.go:224 | closed |
| T-41-11 | Denial of service | high | mitigate | native/native_phase41_unit_test.go:225 mutates the actual paired release call; line315 shared physical predicate; lines467–508 compile/run faithful and corrupted success/cap paths, retaining logical output/status while detecting ACO/ACOF versus ACFO | closed |
| T-41-12 | Repudiation | medium | mitigate | native/native_phase41_unit_test.go:432,477 raw/direct/public/wrapper distinctions; strict source/inventory/raw-log validation and synthetic controls | closed |
| T-41-13 | Tampering | medium | mitigate | session/session_phase41_identity_test.go:61,324 one physical scan mutation changes both consumers' identities and interpreter/native outputs | closed |
| T-41-14 | Elevation of privilege | medium | mitigate | surfacemanifest/manifest.go:200; independent drift controls and installed executable witnesses | closed |
| T-41-15 | Repudiation | medium | mitigate | README:33–40 distinguishes native SIGPIPE from Go CLI normal exit141; cmd/schway/main_phase41_guide_test.go:216–220 requires that distinction and lines460–466 reject the former conflation; diagnostic corrections remain checked | closed |
| T-41-16 | Tampering | medium | mitigate | cmd/schway/main_phase41_guide_test.go:270,435,459,487 tracked copy, missing/wrong/artifact controls and unchanged source hashes | closed |
| T-41-SC | Tampering | high | accept | Existing standard-library/toolchain boundary only; unchanged go.mod/go.sum phase diff, no installation task or new dependency | closed — accepted record below |

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
| --- | --- | --- | --- | --- |
| AR-41-SC | T-41-SC | Retain the existing Go standard library, installed Clang/C17 and existing test tools. All four authored plans prohibit installation/new dependencies. No new dependency or package-install operation was introduced; go.mod contains only module and Go1.24 and its phase diff is empty. This records the existing plan disposition, not acceptance of an unexamined new package. | Phase41 D-12 and authored plan contract, adopted under the user's explicit recommendation delegation | 2026-10-20 |

## Security Audit Trail

| Audit date | Total | Closed | Open | Run by / scope |
| --- | --- | --- | --- | --- |
| 2026-10-20 | 17 | 14 | 3 | Independent gsd-security-auditor, read-only source audit at2095cd09; T11 evidence-control gap, T15 wording gap, SC missing acceptance record |
| 2026-10-20 | 17 | 15 | 2 | Orchestrator records pre-existing SC disposition; one high and one medium remain pending repair/re-audit |
| 2026-10-20 | 17 | 17 | 0 | Independent gsd-security-auditor re-audit after63e9941f: both actual release mutants, guide negative control and SC record verified;89 affected subject executions independently checked from current raw receipts |

Local validation before these fixes:12 task groups,23 package receipts,628
subject executions, historical at those source hashes. Current affected
groups have55 and34 subjects; all five receipts were independently checked
against current hashes, raw-log digests and terminal events. See
`41-SECURITY-REPAIR.md` for exact commands, receipts and retained failed attempt.
The later all-twelve-group closeout refresh passed 632 executions in 23
receipts, including the repaired physical controls and 35-subject guide group:
[final local controls](evidence/41-closeout-local-controls.json). This later
execution is orchestrator-run evidence, separate from the auditor re-audit. No new
runtime test was run by the security auditor.
Source inspection, current local receipts and final Phase42 host evidence
remain separate. Preserve three unverified concurrency backstops and two
descriptor-less prohibition flags; no wired proof, arbitrary-interruption
guarantee or readability study is claimed.

## Sign-Off

- [x] All17 threats have authored dispositions.
- [x] Existing accepted supply-chain boundary is recorded.
- [x] Unit physical observer negative controls independently verified.
- [x] Guide signal wording corrected and independently verified.
- [x] `threats_open: 0` and `status: verified` confirmed after re-audit.

**Approval:** verified2026-10-20 by independent gsd-security-auditor, ASVS L1.

## Security Audit 2026-10-20

| Metric | Count |
|---|---|
| Threats found | 17 |
| Closed | 17 |
| Open | 0 |
