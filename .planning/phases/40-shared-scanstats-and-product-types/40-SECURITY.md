---
phase: "40"
slug: "shared-scanstats-and-product-types"
status: verified
threats_open: 0
asvs_level: 1
created: "2026-10-20"
---

# Phase 40 — Security

## Audit — 2026-10-20

Independent typed security audit inspected `196cf0ad` read-only. It found 13/17 declared mitigations present and four blocking gaps. Passing runtime selectors do not establish the missing defenses. No risks are accepted. Parent is implementing the defenses before requesting re-audit.

| Threat ID | Category | Component | Severity | Disposition | Mitigation / evidence | Status |
|---|---|---|---|---|---|---|
| T-40-01 | Tampering | construct/project facts and nominal IDs | high | mitigate | Interpreter/C emitter still rely on upstream validation for nominal declarations, U64 field/ability facts and import visibility; local guard-mutant controls are not reached independently (initial finding; closed by the re-audit below). | closed |
| T-40-02 | Denial of service | parser/raw-core clone and product traversal | high | mitigate | Non-construct operations can carry uncounted ProductFields/ProductID/ProductField before clone; only preflight work is charged. | open |
| T-40-03 | Information disclosure | diagnostic spans/units and repair authority | medium | mitigate | 40-01-03 path-free multi-unit diagnostics, semantic identity invariance and no semantic repairs; independent auditor found the named implementation/control pattern | closed |
| T-40-04 | Tampering | C17 field mapping/schema compatibility | high | mitigate | real O0 literal tracer, arbitrary-order/var-snapshot tests, schema matrix and old-JSON assertions; independent auditor found the named implementation/control pattern | closed |
| T-40-SC | Tampering | package installs | high | mitigate | No package-manager install is planned; preserve standard-library-only boundary. Any newly proposed install returns to package-legitimacy protocol before execution.; independent auditor found the named implementation/control pattern | closed |
| T-40-05 | Spoofing | product defining-module/declaration identity | high | mitigate | 40-02-02 same-shape cross-module/mismatched-ID direct raw and origin controls; independent auditor found the named implementation/control pattern | closed |
| T-40-06 | Elevation of privilege | type exports/imports and inferred return visibility | high | mitigate | 40-02-02 fn-only, hidden/forged-export, missing-type and re-export controls; independent auditor found the named implementation/control pattern | closed |
| T-40-07 | Denial of service | merged product/import fan-out | high | mitigate | Subsequent semantic product traversals and repeated import/declaration scans have no observed work reservations. | open |
| T-40-08 | Tampering | stale source/type/evidence identity | high | mitigate | 40-02-02 actual library-body/field/declaration edits and source/core/evidence digest controls; independent auditor found the named implementation/control pattern | closed |
| T-40-09 | Elevation of privilege | specialized owner route | high | mitigate | 40-03-02 six independent direct-entry forged/lifetime matrices and armed guard controls; independent auditor found the named implementation/control pattern | closed |
| T-40-10 | Tampering | by-value C17 fields/initialization | high | mitigate | 40-03-03 O0/O3/O3-LTO literal field/snapshot tests plus focused ASan/UBSan initialized slot access; independent auditor found the named implementation/control pattern | closed |
| T-40-11 | Denial of service | owner release and fault precedence | high | mitigate | ten exact physical subjects, actual free/close observer and reached missing-free/short-read mutants; independent auditor found the named implementation/control pattern | closed |
| T-40-12 | Information disclosure | file failure stderr and invocation state | high | mitigate | exact path-free tuples, empty acquisition-failure stdout, per-invocation observers and concurrent interpreter isolation; independent auditor found the named implementation/control pattern | closed |
| T-40-13 | Tampering | source metric labels/predicates/counts | high | mitigate | 40-04-02 literal 120-field-result matrix and seven metric-specific reached mutants; words projection owns words defects; independent auditor found the named implementation/control pattern | closed |
| T-40-14 | Repudiation | historical ledger/source successor binding | high | mitigate | 40-04-03 exact predecessor/successor rows, two independent consumers and twelve defect controls each; independent auditor found the named implementation/control pattern | closed |
| T-40-15 | Tampering | running utility dataflow and capability claims | high | mitigate | Installed manifest promises four indexed product-cell passes plus 16 visits, but production only meters preflight. | open |
| T-40-16 | Information disclosure | public file errors/cleanup | high | mitigate | 40-04-02 actual-source public matrix and physical subjects plus unchanged Phase39 exact outcome tests; independent auditor found the named implementation/control pattern | closed |

## Blocking evidence

- T-40-01: `interp.go:1305,2710`; `cgen.go:115,128,142`; `cgen_program.go:2624`; the existing pure-product tests accept upstream refusals instead of exercising consumer-local guards. Owner-route guards are independently reached and remain closed under T-40-09.
- T-40-02: `corevalidate.go:329–350` only counts construction-kind fields before `cloneProgram` at line253; analogous preflights exist in origin/path/interpreter/C. Malformed product payload on an unrelated kind is excluded.
- T-40-07: production `ProductWorkWithin` calls occur only in preflight; later repeated import/declaration scans are uncharged. Existing work-N controls exercise arithmetic alone.
- T-40-15: `surfacemanifest/manifest.go:240` publishes the unimplemented semantic-work claim.

## Compiler-resource flag and dated registration

The auditor separately flagged Plan03's narrow ASan ignorelist allowance as unregistered. The dated Plan03 amendment now explicitly registers that exact compiler-resource input under T-40-SC. This is a new audit obligation, not a silently closed package-install check: prove its compiler-derived exact-path restriction and refusal of project/sibling/spoofed inputs with focused tests. Its closure remains subject to re-audit.

## Accepted Risks

None. The MOD-08 predicate-free probe remains flagged unresolved, with no security or test credit.

## Security re-audit — 2026-10-20, source `84bdf4b9`

Independent re-audit closes T-40-01: separate interpreter/C admission now derives nominal identity, fields, abilities, operands and visibility before upstream validation, with reached local guards. It also verifies the explicitly registered T-40-SC compiler-resource boundary; no unregistered flags remain. Four closure logs contain 62 top-level passes across ten packages and no fail/skip events. No tests were rerun by the auditor.

Three high threats remain open:

- T-40-02: five preflights count `operation.TypeID` by record-ID spelling, missing product-valued call references whose canonical ID is `functionID:type:N`. Resolve through the referenced type fact before clone/indexing; retain all-kind malformed-payload accounting.
- T-40-07: interpreter/C admission and origin/path build `wantedUnits` with an uncharged TypeImports pass. C emission also sizes product serialization in a preliminary uncharged header pass. Eliminate/merge these passes or charge them while preserving the actual 4*C+16 ceiling, including many unused one-field declarations.
- T-40-15: the published work claim remains unestablished until those omissions close.

Original audit evidence is retained above. No risks accepted; phase advancement remains blocked pending the narrow repairs and re-audit.

## Security re-audit — source `8d94d594`, 2026-10-20

Independent audit closes T-40-07: canonical call references are counted, all four wantedUnits passes reserve work, and C carries serialization totals instead of rescanning to size output. Actual measurements and exact/one-short controls substantiate the metered contract (42-product case:340 visits,356 limit). T-40-01 and the explicit T-40-SC registration remain closed.

T-40-02 and its linked raw-cell claim T-40-15 remain open for one malformed-fact edge: productCallResultRef returns false for noncanonical/reordered TypeFact IDs without preflight rejecting them. A product TypeFact ID `x` plus OpCall TypeID `x` therefore omits call references and reaches clone/index before later semantic rejection. Reject malformed product fact IDs/table positions in each of five owning preflights, or count them with a bounded independent lookup. Direct malformed/reordered controls must prove pre-clone/pre-index refusal. No other remaining metering defect or unregistered flag was found. No risks accepted.

## Security Audit — final closure, 2026-10-20

**Current verdict: SECURED,17/17 declared threats closed;0 blocking or nonblocking open threats;ASVS1;no accepted risks.** The independent auditor inspected `bd362f5c` (residual implementation `45154f76`, RED `176de4a9`) and verified supplied logs:56 top-level passes across five packages, no failures/skips. Source inspection and supplied-log verification were read-only; this is not a fresh auditor test execution or full-suite/host-matrix claim.

Each raw peer now rejects noncanonical, reordered or duplicate product TypeFact IDs before clone/index: corevalidate.go:345,cgen.go:303,interp.go:1492,originvalidate.go:2497,pathoracle.go:261. Canonical call references and all-kind malformed payload accounting remain present. Direct32-call malformed controls and clone/index sentinels close T-40-02 and the linked raw-cell claim T-40-15. Prior independent admission, real work reservations, exact/one-short controls and compiler-resource registration remain verified. T-40-01..16 and T-40-SC are all closed by mitigation; the earlier open tables above are historical audit provenance. The former compiler-resource flag is explicitly registered and closed. MOD-08's predicate-free probe remains unresolved and receives no security/test credit.

Approval: verified2026-10-20.

## Security Audit — final checker delta, 2026-10-20

Independent source inspection at `46dfd418` (docs `9d73c4d9`) confirms17/17closed after the schema and type-namespace fixes. Retaining products selectsSchema1; type collisions are refused before imports/contracts. T-40-03/04/05/06 are strengthened and all other declared defenses are unchanged. No accepted risks/unregistered flags; MOD-08 remains predicate-free/unresolved. Auditor did not rerun tests. Parent final current-source regression independently passed106package/root pairs and908test/subtest names across13packages, with zero failures/skips; raw receipt `evidence/40-FINAL-LOCAL-ACCEPTANCE.json`.

## Diagnostic UAT delta audit — 2026-10-20

Independent typed audit inspected bb32fd41..c8e75dfe for Plan40-05 only.
T-40-17 (named diagnostic data) and T-40-18 (refusal/review evidence) are
closed; the existing T-40-SC no-install obligation remains closed. The prior
17 closures remain historical; these two new IDs give 19/19 closed overall,
with threats_open:0 and no accepted risk or unregistered flag. The audit
inspected code/evidence and ran no test suite. Known names remain data under
the existing escaped/cropped presenter, codes/spans/repair authority and
parser recovery remain unchanged, and the bound-7 correction checks.
Original raw sample JSON SHA256 remains
fd23871fe2666dff2fd11955ae436b2e7393fd9f3c66c4f7c4e718860e8edf24.

Subsequent code review found a display-budget edge case for Unicode names.
Commit b101196b counts the presenter's escaped ASCII widths; independent
re-review confirmed that prefix, separators and omission marker fit the
48-column bound. This narrows the existing bounded-context mitigation.
Parent's final current-source receipt pins source SHA256s and records 17
exact package/root pairs,160 passing events,0 failures/skips in
`evidence/diagnostic-g40-1-final-checks.json`. This is bounded local evidence,
not a replay of the earlier17 security controls or the full908-event receipt.
Human diagnostic clarity Test2 remains pending; phase completion is not claimed.
