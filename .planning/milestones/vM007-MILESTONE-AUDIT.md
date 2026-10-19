---
milestone: M007
milestone_name: Bitwise Checksum and Composable Scalar Helpers
audit_stage: final-post-receipt
audited: "2026-10-19T21:25:15.852667+00:00"
audited_head: 242e8cd98c8cc431ffa9c34a5911de1c690a9fec
freeze_sha: 1058d299827867b21f7ef0edeeda9f47fa7e5e76
codedigest: 096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a
status: tech_debt
scores:
  requirements: 19/19
  phases: 8/8
  integration: 15/15
  flows: 10/10
gaps:
  requirements: []
  integration: []
  flows: []
orphaned_requirements: []
manual_joins_resolved: [CALL-01, CALL-02, DX-24]
tech_debt:
  - phase: "36-scalar-helper-calls"
    items:
      - "CALL-01/02 completion IDs are absent from summary frontmatter; explicit owner/summary-coverage/consumer joins establish completion. Preserve the source-bound summaries; carry the metadata limitation into archival."
  - phase: "37-crc-32-consumer-interpreter-file-route-and-guide"
    items:
      - "DX-24 completion ID is absent from 37-08 summary frontmatter; its coverage entries, executable guide and passed owner verification establish completion. Preserve the source-bound summary; carry the metadata limitation into archival."
nyquist:
  compliant_phases: ["33", "34", "35", "36", "37", "37.1", "37.2", "38"]
  partial_phases: []
  not_validated_phases: []
  missing_phases: []
  overall: compliant
preparation_audit:
  path: .planning/M007-MILESTONE-AUDIT.md
  sha256: 2c018a2f323ceef8d044620df33c1b2e5a3c5e078a086d961bdc7afee708548e
  disposition: preserved-frozen-preparation
evidence_directory: .planning/audits/M007-final
---

# M007 final milestone audit

All 19 requirements are satisfied, all eight phase verification gates pass,
and the independent integration checker found no broken connection or scoped
flow. The verdict is **tech_debt** for two non-blocking summary metadata items
across two phases. No implementation, evidence, security, or Nyquist blocker
remains. Recommendation: complete M007 with these metadata limitations recorded;
no additional implementation phase is warranted by this audit.

This is the final audit after Phase38 completion. The separately frozen
[preparation audit](../M007-MILESTONE-AUDIT.md) remains byte-identical: its 18/19
and EVD-17-pending verdict accurately describes the earlier preparation point.
It is an input to the freeze/37.2 ledger, not the current final verdict. The
workflow's `v{version}-MILESTONE-AUDIT.md` destination is used here to preserve
that authority. Milestone completion must retain both audits and explicitly
use this final report for its debt decision; a legacy archive resolver selecting
only `M007-MILESTONE-AUDIT.md` must not mistake preparation for the final audit.

## Scope and evidence

M007's definition of done is ordinary-source CRC-32/ISO-HDLC and a second
shared-module consumer, supported by locatable diagnostics, bitwise operations,
literal shifts, hex literals, scalar helper calls, bounded input and evidence,
and one final-source Ubuntu/macOS receipt binding. The active requirements and
dated BIT/CALL acceptance clarifications are preserved. Phases37.1 and37.2
close audit/regression obligations without acquiring new requirement IDs.

The audit entry is actual HEAD `242e8cd98c8cc431ffa9c34a5911de1c690a9fec`.
Its code is equivalent to freeze `1058d299827867b21f7ef0edeeda9f47fa7e5e76`
at the digest above. New audit files and the state handoff are planning-only.
The final binder is checked again after the actual audit commit.

- **Newly executed:** 50 canonical SDK summary extractions, eight current
  verification-status queries, traceability/orphan/coverage scans, active-hook
  Nyquist discovery, independent source integration tracing, and the two bounded
  retained-evidence gates. Exact projections and byte identities are in
  [INPUTS.json](../audits/M007-final/INPUTS.json) and
  [REQUIREMENT-JOINS.json](../audits/M007-final/REQUIREMENT-JOINS.json).
- **Historical execution, freshly checked for consistency:** authenticated
  [run39305431405/attempt1](https://github.com/szTheory/schway/actions/runs/39305431405/attempts/1)
  at the freeze. Both check jobs passed full/race steps; both evidence
  aggregates passed. Each retained M007 host log contains106 process cases,
  17 control roots and797 required Go event names. Four failed attempts remain
  separate immutable history. The new audit does not rerun those suites.
- **Source inspection:** implementation-to-consumer/error/refusal links and
  named tests. The independent checker reports15/15 finite seams and10/10
  scoped flows; these are enumerated inventories, not language completeness
  percentages. See [INTEGRATION.md](../audits/M007-final/INTEGRATION.md).

No local full/race, whole-package, full producer, broad native matrix,
mutation-parent or capture-pressure lane was run. The claim remains limited
to named programs/checks/consumers. C/Clang/SDK/runtime and authenticated GitHub
are trusted boundaries; hermeticity, signed provenance, universal correctness,
general physical cleanup, readability and latency distributions are unproved.

The saved-document check selected exactly16 registry/reconciliation/groundedness/
summary-coverage roots:144 run/pass names,2137 JSON events,3491ms, with no
failure, skip, missing root, duplicate name or stderr. This is one bounded
observation, not a latency distribution. The current final binder reports
`status=pass` for both hosts/106 cases; the37.2 gate reports
`{"valid":true,"problems":[]}`. All eight canonical verification gates still
pass and all50 saved summary/eight verification hashes match. Exact argv,
capture size/hash and check scope are in [CHECKS.json](../audits/M007-final/CHECKS.json).

## Requirement cross-reference

The traceability table contains exactly19 IDs, all checked and Complete.
Every ID appears in its assigned owner's verification requirements table;
there are no orphaned requirements. The fresh50-summary extraction directly
lists16 unique completion IDs. The other three initially classify partial
under the audit matrix and are manually reconciled below, rather than silently
being accepted from checkboxes. The structured join record preserves the empty
completion arrays and the evidence supporting each resolution.

| Requirement | Owner | Verification | Summary completion metadata | Final disposition / consumer |
|---|---|---|---|---|
| QLT-13 |33|passed|direct|Satisfied; opened-handle limit+1 capture read and capacity outcome |
| QLT-14 |33|passed|direct|Satisfied; exact owner/reason predicate and carried review dispositions |
| QLT-15 |33|passed|direct|Satisfied; distinct Phase29 witnesses and retroactive Phase28 records |
| EVD-16 |33|passed|direct|Satisfied; generic gates consumed by final M007 binding |
| DX-20 |34|passed|direct|Satisfied; captured-source coordinates, caret and public JSON/text routes |
| DX-21 |34|passed|direct|Satisfied; pinned recovery corpus and independent-cause controls |
| DX-22 |34|passed|direct|Satisfied; refusal catalog plus Phase35 dynamic-shift refusal |
| DX-23 |34|passed|direct|Satisfied; deterministic manifest and two-way admission/refusal witnesses |
| BIT-01 |35|passed|direct|Satisfied; independent value derivation, engine answers and separate causal checks |
| BIT-02 |35|passed|direct|Satisfied; literal0..63 shifts, unsigned C and named invalid/dynamic refusals |
| BIT-03 |35|passed|direct|Satisfied; hex admission/spelling/refusals and ordinary CRC polynomial |
| BIT-04 |35|passed|direct|Satisfied; Adler shift and unchanged pinned consumer answers |
| CALL-01 |36|passed|missing; manual join resolved|Satisfied; local/imported helpers, all four scalar type pairs and callee defects |
| CALL-02 |36|passed|missing; manual join resolved|Satisfied; independent call derivation, argument/result/defect controls and compatibility |
| APP-13 |37|passed|direct|Satisfied; shared ordinary-source CRC and bounded file program |
| MOD-07 |37|passed|direct|Satisfied; crc_low imports the same CRC module |
| APP-14 |37|passed|direct|Satisfied; public interpreter/native file-input streams and status |
| DX-24 |37|passed|missing; manual join resolved|Satisfied; executable clean-checkout guide and tuple/drift controls |
| EVD-17 |38|passed|38-03 only|Satisfied; same-freeze two-host retained bytes and actual final descendant |

CALL-01/02 are explicitly covered in36-06-SUMMARY coverage entries and its
accomplishments, with36-08's parent evidence/transition and the current36
verification table. Named consumers include `TestPhase36HelperAnswersAndDefects`,
`TestPhase36PublicHelperConformance`, the independent core/origin call checks,
and argument/result/callee-defect controls. The independent checker re-traced
the live checker/import → validators → interpreter/native links. This accepts
the dated CALL clarification, not scalar-value replay by executionpeer.

DX-24 appears in37-08-SUMMARY's explicit coverage entries, executable README,
`TestPhase37GuideCleanCheckout`, `TestPhase37GuideMatchesExpectedJSON` and
`TestPhase37GuideParserNegativeControls`, and the current37 owner requirements
table. The checker traced README commands through the tracked-checkout runner
to expected process tuples. These are real owner/consumer joins despite absent
`requirements-completed` IDs; the metadata omissions remain tracked debt.

## Phase and Nyquist aggregation

| Phase | Plans/summaries | Canonical verification | Report score | Nyquist |
|---|---:|---|---:|---|
|33|5/5|passed|60/60|COMPLIANT|
|34|8/8|passed|38/38|COMPLIANT|
|35|8/8|passed|38/38|COMPLIANT|
|36|8/8|passed|32/32|COMPLIANT|
|37|9/9|passed|14/14|COMPLIANT|
|37.1|4/4|passed|22/22|COMPLIANT|
|37.2|5/5|passed|26/26|COMPLIANT|
|38|3/3|passed|19/19|COMPLIANT|

All eight VALIDATION records are `status: validated`,
`nyquist_compliant: true`, `wave_0_complete: true`, with final task evidence
green. Older planning/hook-pending prose is historical; current reports and
closure evidence resolve it. Active `verify:post` includes validate-phase;
this invocation discovers compliance and does not replay validate-phase.

Phase38's original verifier body retains `human_needed` and one scope flag.
The completed38-UAT records the actual user “yes”; the canonical verification
status and UAT-with-verification predicate pass. That resolves the wording
judgment without inventing mechanical enforcement or a new human measurement.

## Integration and debt disposition

The independent checker enumerates15 WIRED seams and10 source-traced complete
flows, including happy/error/refusal paths. No expected seam is BROKEN. Its
requirements map includes all19 IDs; self-contained owner-phase hardening and
diagnostic contracts are distinguished from absent downstream consumers.
HTTP routes and web authentication are inapplicable to this CLI/compiler scope.

**Dated final disposition, 2026-10-19:** CR-03, CR-04 and CR-06 are closed by
the verified37.1 terminal paths and current two-host evidence. CR-04 uses the
checked `foreign.failed → OpFail` path under the dated acceptance correction;
the old synthetic `OpReturn` criterion is not retroactively claimed. INT-02
and INT-03 are closed by actual event-name/source inventories and independent
controls, with strict producers/validators and original goldens preserved.
The real37.2 ledger gate returns `valid:true`, zero problems.

The checker's second warning, Phase36 WR-02, is **closed by this dated audit
disposition**: `consumeCallArgument` now states sourceTypeID ownership and
separate parameter/result checks, as observed in the37.1 dated amendment and
independent current source review. The old Phase36 deferred ledger stays
historical. This is comment bookkeeping, not a new implementation fix or test
execution. The separate32.1 WR-02 abort-predicate finding was already closed
and is not conflated with it.

The remaining two audit debt items are summary metadata for CALL-01/02 and
DX-24. Owner: milestone archival/next planning handoff. Preserve the original
source-bound summaries and carry the explicit joins; any later summary-schema
repair must use normal verification ownership, rather than rewriting a receipt
or hand-editing a fingerprint. No missing behavior follows from these items.

Inherited accepted/out-of-scope debt remains visible without being reaccepted
or erased: Phase28 AR-28-01's structural-registry follow-up, Phase29 WR-04 /
Phase30 IN-01 test-seam refactoring, historical unreachable-path notes, and
B1/D-13-02b separate compilation. Human readability/cold-warm latency remain
unmeasured scope limits. These are not new unsatisfied M007 requirements.

## Next capabilities and conditional seeds

The CRC/checksum/helper receipt obligation is now satisfied. The next three
existing future landings are recommendations for normal milestone scoping,
not newly promoted requirements or an implementation authorization.

| User-visible program | Current blocker | Smallest complete slice | Checker/guarantee changes triggered | Evidence/debt | Owner / next action | Observation changing priority |
|---|---|---|---|---|---|---|
| wc and longest_line sharing local code | Exact next-milestone input/output, arity/record and module contracts need ownership | Two real bounded byte utilities sharing a helper, with complete success/error/cleanup cases | Admit only the scalar-record, arity or exported-type laws required by the selected programs; independently validate each new guarantee | REQUIREMENTS future M008; B1/D-13-02b; current byte/module frontier | Next-milestone language/checker planning selects executable witnesses and conformance cases | A missing byte operation prevents the chosen program, or stronger concrete demand appears |
| Bounded named-schema key=value checker | Consumer/schema, duplicate-key and line-error contract need definition | One finite schema with size/refusal/error answers and independent malformed-input controls | Byte/view/index and error-record laws only as required by that parser | REQUIREMENTS after-M008 landing; bounded-parser and ownership frontier | Named consumer/schema owner defines the complete contract before promotion | A real configuration consumer needs it, or the small parser exposes an earlier prerequisite |
| Bounded JSON configuration validator | Records, arity, bounded parser stack and a named schema/consumer precede it | One bounded validator with explicit accepted/refused subset and independent y_/n_ conformance cases | Required record/view/error/control-flow and bounded parser obligations, independently checked | Existing future JSON landing; no JSON admission in M007 | Future schema/parser phase after the smaller utilities and config checker | Concrete JSON demand and demonstrated prerequisites justify changing the order |

Both living roadmaps, seed triggers and the local Dashbit appraisal were read.
Retain z1g dormant: QueryCommandFile/ordinary search serves CRC/helper review
without a measured navigation gap. Retain trz dormant: current capture/replay
and exact source/log identities explain the named failures; Phase33 bounded
reading supersedes the old allocation concern. Retain z1s dormant:
syntax.Format/checked source has no concrete contested-form consumer. No seed
experiment, dependency, backend, scheduler or general framework is introduced.

## Routing

Recommended next command: `$gsd-complete-milestone M007`, carrying the two
metadata items and this final report into archival. The milestone remains
unarchived and untagged by this audit. Preserve preparation and failed-history
bytes. The legacy state.json all-phases-complete projection may suggest
new-milestone; it does not discharge this explicit audit/debt/archive boundary.
