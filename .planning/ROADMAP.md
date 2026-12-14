# Roadmap: Schway

## M008 — Composable Byte Scans and File Utilities

**Status:** Active; user approved the complete proposal with “yes” on 2026-10-19.

**Date:** 2026-10-19

**Granularity:** standard; sequential phase IDs, continuing after 38.

**Requirements:** [14 active IDs](REQUIREMENTS.md), assigned exactly once.

**Research:** [Synthesis](research/M008/SUMMARY.md), [language boundary](research/M008/LANGUAGE.md), [quality/security/evidence](research/M008/QUALITY.md).

The milestone grows a runnable scalar `longest_line` into two file utilities using the same ordinary-source one-pass scan. Flat product/type semantics and file-backed Unit output are separate semantic capabilities; each feature phase ends with a running program. The final phase owns source-stable evidence, not an additional language feature.

## Milestones

- ✅ **M001 — Source-to-Native Semantic Spine** — Phases 1–6 (shipped 2026-09-07) — [archive](milestones/M001-ROADMAP.md)
- ✅ **M002 — Interprocedural Semantic Spine** — Phases 07–13 (shipped 2026-09-14) — [archive](milestones/M002-ROADMAP.md)
- ✅ **M003 — Computation and Honest Instruments** — Phases 14–20 (shipped 2026-09-26) — [archive](milestones/M003-ROADMAP.md)
- ✅ **M004 — Native Emission Ownership and Resource Discharge** — Phases 21–25 (completed 2026-10-02) — [archive](milestones/M004-ROADMAP.md)
- ✅ **M005 — Practical Computation** — Phases 26–27.3 (shipped 2026-10-10) — [archive](milestones/M005-ROADMAP.md)
- ✅ **M006 — Bounded Byte Utility and Local Modules** — Phases 28–32.1 (shipped 2026-10-12) — [archive](milestones/M006-ROADMAP.md)
- ✅ **M007 — Bitwise Checksum and Composable Scalar Helpers** — Phases 33–38, including 37.1/37.2 (shipped 2026-10-19) — [archive](milestones/vM007-ROADMAP.md)
- 🚧 **M008 — Composable Byte Scans and File Utilities** — Phases 39–42 (active)

## Phases

- [x] **Phase 39: Scalar longest_line** — Deliver exact byte-defined output through the current unary file/U64 route. (completed 2026-10-19)
- [x] **Phase 40: Shared ScanStats and product types** — Return and project flat U64 products across explicit local-module type boundaries; refactor the running utility. (completed 2026-10-20)
- [x] **Phase 41: Explicit file output and wc** — Admit bounded file-backed Unit output and run full byte-defined wc from the shared scan. (completed 2026-12-14)
- [ ] **Phase 42: Final-source evidence** — Bind accepted evidence after the implementation, metadata and audit stabilize.

Unchecked entries are accepted future work; no phase criterion or plan is complete at kickoff.

## Phase Details

### Phase 39: Scalar longest_line

**Goal:** A developer can run `longest_line PATH` and obtain the exact maximum byte length between LF delimiters on both public engines without introducing product or new output semantics.

**Depends on:** Shipped M007 unary helpers, ByteView and bounded file/U64 application route; the approved M008 scope.

**Requirements:** APP-15, APP-16.

**Success Criteria** (observable behaviors):

1. Public interpreter and native runs print the independently expected decimal plus LF for empty, LF-only, CRLF, NUL-containing and final-unterminated inputs; CR contributes one byte and LF contributes none to length. (APP-15, APP-16)
2. A 65,536-byte file runs; 65,537-byte, missing and unreadable files produce the existing exact file-error stdout/stderr/exit outcomes, with no acquisition-failure stdout and exactly-once acquired-owner discharge. (APP-16)
3. Independently authored expected answers and reached wrong-delimiter/final-suffix controls catch plausible wrong implementations on the interpreter/native routes. (APP-15)

**Plans:** 2/2 plans complete.

Plans:
**Wave 1**
- [x] 39-01-PLAN.md — Run the scalar source utility with independent literal/mutation controls and exact live census admission.

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 39-02-PLAN.md — Preserve exact file boundaries, observe physical cleanup, and admit the two additions through frozen-corpus gates.

**Owner / next action:** Language/checker and utility phase owner plans the ordinary-source algorithm, existing file adapter composition and focused byte/lifecycle controls.

**Runnable witness:** `longest_line PATH`, initially `ByteView -> U64` on the current acquire/view/unary-helper/release/U64-return route. No counting primitive is implemented in the host adapter.

**Launch gate:** Confirm existing byte/scalar operations express the algorithm and preserve the binding cap and exact file-error table. An unexpected language requirement returns to scope review before implementation expands.

### Phase 40: Shared ScanStats and product types

**Goal:** A developer can import one source scan returning complete immutable U64 metrics and run `longest_line` by projecting that result through the bounded file-owner route.

**Depends on:** Phase 39.

**Requirements:** REC-01, REC-02, MOD-08, APP-17, MOD-09, DX-25.

**Success Criteria** (observable behaviors):

1. A unary ordinary-source `scan(ByteView) -> ScanStats` computes independently expected lines, words, bytes and longest-line metrics in one pass, keeps scalar loop state and constructs the complete product only after the loop. Returned values and projections agree on both engines. (REC-01, MOD-09)
2. `longest_line PATH` still runs on both public engines after importing the explicitly exported type and scan function, receiving `ScanStats`, projecting `longest_line_bytes`, releasing its owner and returning U64. A scan implementation change reaches this consumer without copying the algorithm. (MOD-08, APP-17, MOD-09)
3. Missing/duplicate/unknown/wrongly typed fields, forged projections/type identities, hidden or mismatched imports, authority-bearing or nested fields and product loop carries are refused by the relevant independent peers; ordinary product returns never conceal a view or owner. (REC-02, MOD-08, APP-17)
4. Users receive locatable actionable product/type-import diagnostics and a truthful installed surface manifest; independent swapped-field/wrong-count and manifest-drift controls detect misleading results or capability claims. (REC-01, MOD-09, DX-25)

**Plans:** 5/5 complete, including the actual diagnostic UAT gap closure.
**Wave 1**
- [x] 40-01-PLAN.md

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 40-02-PLAN.md

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 40-03-PLAN.md

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 40-04-PLAN.md

**Wave 5 — reported diagnostic UAT gap**
- [x] 40-05-PLAN.md — Named fields, constructor guidance and short CLI/Glow examples.

**Owner / next action:** Language/checker owner chooses canonical product syntax and core representation; module owner derives explicit imported identity; execution/lifetime peers implement the narrow route with the running utility as acceptance witness. These are responsibilities for one implementer, not new teams.

**Required route widening:** The current `checkFileBytesOwnerPostAssembly` family admits acquire/view/one-ByteView-call/release/optional-U64-tail/U64-return. Phase 40 must explicitly allow that call to return `ScanStats`, a checked field projection to U64 and owner release in a valid order. Corresponding core/origin validators, path oracle, interpreter and native emitter must independently agree. Pure product returns alone cannot satisfy this phase. No Unit entry, product loop carry, borrowed escape or general owner/scalar interleaving is implied.

**Runnable witness:** The already-shipped-in-Phase-39 `longest_line PATH` now consumes `scan` and its returned product. The scan contains all four metrics for `wc`; its exact byte contract is the requirements document's contract. A second file consumer is delivered in Phase 41.

**Launch gate:** Before widening, enumerate construct/project/import/owner-route guarantees and independent forged-fact controls within the remaining plan ceiling. Choose syntax and deterministic type/field admission limits here, retaining flat immutable U64-only complete initialization. Check by-value construction/projection at the existing native optimization levels; use the existing sanitizer lane where the changed lowering introduces a memory-safety subject. Do not defer the running refactor to make this an enabling-only phase.

### Phase 41: Explicit file output and wc

**Goal:** A developer can run `wc PATH` with exact three-field byte semantics using the same scan as `longest_line`, through a file-backed Unit entry whose stdout consists solely of explicit writes.

**Depends on:** Phase 40, including product return/projection through the owner path.

**Requirements:** APP-18, APP-19, APP-20, DX-26, DX-27.

**Success Criteria** (observable behaviors):

1. `wc PATH` prints exactly `LINES WORDS BYTES\n`, no filename, using LF count, runs outside ASCII bytes 9–13 and 32, and total raw bytes. Both public engines match independently expected empty/whitespace/final-word/CRLF/NUL/non-ASCII/maximum-size cases, and reached wrong-whitespace/last-word/field-order controls fail. (APP-18, APP-19)
2. Both final utilities import the same `scan` implementation and consume its returned `ScanStats`; no separate counting loop or duplicated algorithm substitutes for the shared scan. (APP-19)
3. Unit execution emits only explicit writes, with no implicit Unit serialization or newline. File/write/output-limit cases match the resolved exact outcome table, retain the binding cap, perform effects once and discharge each acquired owner exactly once on success and admitted failures. (APP-18, APP-20)
4. The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors while U64 file behavior remains intact. A deterministic clean-checkout guide runs both utilities and their exact output/error examples without dirtying tracked files. (DX-26, DX-27)

**Plans:** 5/5 plans complete (4 complete, 1 gap closure for the DX-26 diagnostics finding).
**Wave 1**
- [x] 41-01-PLAN.md

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 41-02-PLAN.md

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 41-03-PLAN.md

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 41-04-PLAN.md

**Wave 5** *(gap closure)*
- [x] 41-05-PLAN.md — Accurate, located Unit-route diagnostics, Phase 40 W4 limit text and one UAT evidence correction.

**Owner / next action:** Application/output and independent execution/lifetime peer owner resolves stream contracts, then admits the narrow Unit route with the `wc` source consumer; utility/DX owner supplies the executable guide and discovery controls.

**Runnable witness:** `wc PATH`, `main(PathToken) -> Unit`, importing `scan(ByteView) -> ScanStats`; explicit decimal and separator writes format its three projected fields. `longest_line` remains a second consumer of that exact scan module.

**Launch gate:** Resolve existing interpreter/native write failures, output-bound failures and file cleanup contracts into a precise stdout/stderr/exit/partial-output table before widening. Cite source and pin independently expected outcomes; do not borrow the acquisition-failure empty-stdout rule to imply transactional writes. If those peers disagree, decide and review the scoped contract before admission. Do not silently introduce stream-error semantics or broaden file authority.

### Phase 42: Final-source evidence

**Goal:** A reviewer can trace the accepted utility behavior and inherited program coverage to one complete final-source macOS/Linux evidence set with explicit limits and retained raw receipts.

**Depends on:** Phases 39–41 complete, source/manifests/acceptance metadata stabilized, milestone audit and any blocking gaps resolved.

**Requirements:** EVD-18.

**Success Criteria** (observable behaviors):

1. Before an expensive run, a reviewer can verify the M008 producer inventory against independently enumerated exact subjects; missing/extra/duplicate controls reject bad inventories, and all claimed requirement completions resolve to owning summary/coverage and consumer evidence. (EVD-18)
2. One accepted final-source attempt has the required macOS and Ubuntu full/race and evidence aggregate successes for M008 and inherited pinned programs; retained receipt bytes and source/fixture identity validate through the existing freeze/receipt machinery. A failed or partial attempt cannot pass by mixing receipts. (EVD-18)
3. Closeout clearly distinguishes source inspection, actual executed results and historical M007 evidence, records residual limitations and reports no unmeasured readability or feedback-latency improvement. (EVD-18)

**Plans:** 1/2 plans executed

Plans:
**Wave 1**
- [x] 42-01-PLAN.md — M008 manifest, driver and binder profile, CI steps and timeout, independent inventory controls, two-platform rehearsal.

**Wave 2** *(blocked on Wave 1 completion)*
- [ ] 42-02-PLAN.md — Milestone audit and freeze, developer-only push and dispatch checkpoint, receipt ingest, binding and closeout.

**Owner / next action:** Existing evidence/receipt owner builds the M008 manifest using existing tooling, validates inventory cheaply, completes audit closure and prepares the concrete final-source remote checkpoint. Final remote actions still require their applicable exact authorization.

**Evidence witness:** Both running utilities plus inherited pinned programs; this is a final evidence closure phase, not an enabling feature phase or justification for extra language surface.

## Progress

| Phase | Requirements | Plan allocation | Status | Completed |
|-------|--------------|-----------------|--------|-----------|
| 39. Scalar longest_line | 2 | 2 plans / 2 waves | Complete    | 2026-10-19 |
| 40. Shared ScanStats and product types | 6 | 5/5 complete | Complete    | 2026-10-20 |
| 41. Explicit file output and wc | 5 | 4, provisional | Complete    | 2026-12-14 |
| 42. Final-source evidence | 1 | 2, provisional | In Progress | — |
| Total | 14 | 7 executed; remaining allocation under review | Active — next Phase 41 | — |

## Scope control and smaller cuts

Twelve plans is an unvalidated review ceiling. Four phases follow three runnable boundaries and final evidence: current scalar route, product/type/owner-route semantics, then distinct Unit-output semantics. This reconciles the quality lens's three-phase scalar-cut budget with the wider capability proposal. It does not waive controls or justify plan inflation. All feature phases must end runnable; a second consecutive enabling-only phase requires scope review. A split that moves all useful consumers to a later phase is not this proposal.

At phase planning, any predicted total above twelve requires a named runnable or safety obligation and explicit scope review before the wider slice. The default alternative for review is scalar `longest_line` plus applicable guide/final evidence, deferring products, type exports and `wc`. If the product slice is already accepted and complete, review retaining its running `longest_line` while deferring the Unit/wc slice. Update requirements and roadmap before either cut; neither satisfies the present full two-consumer contract. Do not reduce independent validation, call two rescans a shared scan, or call line-only output `wc`.

Focused controls stay with their owning feature phases. Existing anchors include `TestPhase36ScalarCallLoweringAndTypePairs`, `TestPhase36CallImportAndRefusalBoundaries`, `TestPhase37InterpreterFileApplication`, `TestPhase37FileReaderFaults`, `TestPhase37CRC32PhysicalCleanup`, and `TestPhase31FileErrorStderrTable`. They are source-inspected precedents, not newly executed M008 evidence. Phase 42 reuses `scripts/check-freeze.sh`, `scripts/check-receipts.sh`, digest tooling and existing full/race jobs; it does not build another evidence framework.

## Activation and retained M007 evidence

The user approved M008 as scoped with “yes”. The approved requirements and
roadmap are canonical; use explicit M008/Phase 39 routing. The SDK milestone
switch resets current state; no phase or requirement is complete at kickoff.
The [approved context](research/M008/APPROVED-CONTEXT.md) retains the decision.

Retain M007 raw phase directories, preparation audit, receipt bytes, four failed
histories and older quick-task provenance at their exact paths. Skip the
standard new-milestone phases.clear relocation narrowly; do not reset numbering
or restore retired root requirements. M007 archive/report lookups retain their
historical source scope. Only Phases 39–42 belong to this active roadmap; the
current phase-set projection must ignore physical retained history. Preserve
historical summaries and their two disclosed completion-array omissions.

## Rolling direction and conditional seeds

| Horizon | User-visible gain | Blocker and smallest complete slice | Guarantee / evidence / owner / reprioritization |
|---------|-------------------|-------------------------------------|------------------------------------------------|
| Immediate | `longest_line PATH` | Phase 39 planning; current unary file/U64 route on current unary file/U64 route | Byte/scalar laws and bounded lifecycle; APP-15/16, literal answers and delimiter/suffix controls; Phase 39 owner; reprioritize if existing operations cannot express it or a reproduced defect blocks it. |
| Near | Shared scan used by `longest_line` and full `wc` | Flat products, imported identity, product owner-route and Unit output; Phases 40–41 | Complete scalar fields, by-value identity, no borrowed escape, explicit effects; REC/MOD/APP/DX IDs and forged-field/lifetime/output controls; phase owners; reprioritize if complete controls exceed the ceiling. |
| Mid | Named fixed-schema key=value checker | No actual tool/schema yet; one bounded parser with exact outcomes | Only required byte/index/control-flow laws, malformed/truncated/limit controls; bounded-parser roadmap debt, future named consumer owner; direct JSON demand may change priority. |
| Long | Named-schema bounded JSON validator | No tool/schema/byte-depth/error contract; one fixed consumer slice first | Consumer-derived parser/data guarantees with independent positive/negative answers; B1/D-13-02b remain separately owned; promote for concrete friction, not ecosystem forecasts. |

Top three capability families remain byte utilities, named-schema key=value and bounded JSON; immediate/near split the first family's delivery. No additional backend, dependency, package ecosystem or general planning system is implied.

Transition read the living product/maturity documents, seed trigger metadata and local [Dashbit appraisal](sources/DASHBIT-AI-ERA.md). Dispositions:

| Seed | Current source witness and consumer | Disposition / next trigger |
|------|------------------------------------|----------------------------|
| z1g | `QueryCommandFile`/ordinary search, CRC helper and forthcoming scan navigation | Retain dormant; no measured reviewer/agent accuracy or cost gap. The selected phase owner must name and measure a gap before promotion. |
| trz | Bounded `readApplicationCapture`, replay and physical observers, retained M007 failures | Retain dormant; existing source/inventory/logs explain failures. Phase 33 bounded reading supersedes the old allocation concern. Require one unexplained named utility failure. |
| z1s | `syntax.Format` and checked-source review, forthcoming product syntax | Retain dormant; choosing product syntax alone is not a contested-form experiment. Require a real consumer/reviewer dispute with independent obligations. |

No M008 runtime checks, hosted execution or performance measurements are claimed by this proposal. The historical M007 success is 39305431405/1 at freeze 1058d299/D096; it proves its own source/program scope only.

## Phase40 completion and remaining allocation — 2026-10-20

Phase40 closes5/5 plans,37/37 verified truths and6 requirements after the
actual user diagnostic recheck. The fifth plan addressed the named G-40-1
reviewer witness; it added no new language feature. Keeping the provisional
Phase41/42 allocations unchanged would project13 plans against the original
12-plan review ceiling. Before Phase41 semantic widening, its planner must
review the remaining Unit/output/evidence obligations and allocation; the
ceiling triggers that review, not removal of independent controls or a
silent reduction of the two-consumer contract.

Direct literal record construction is future polish: the already-bound-local
restriction stages implementation and is not an enduring type/safety rule.
Revisit with the language/checker owner and a concrete authoring consumer.
No new phase, arbitrary constructor expressions or authority is admitted.
