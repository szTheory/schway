# M007 Integration Audit — Phase 37.2 closure input

## Scope and evidence boundary

This report traces requirement-facing connections across Phases 33–38 and the
Phase 37.1 compatibility boundary. The audited checkout is HEAD
`ef04cae707ca6bda8f23f650ebb3cafad2b190bd`; the executable source identity
bound by the current Phase 37.2 evidence is `bcfc6c69db4f1bd9f47d37c80b4c2a5a80f7d094`,
with code digest
`1d58d24bc7ca388d1be73c0661f59fdfdbc273834ab1499d95308aa92eb36e41`.
The current planning refreshes are treated as audit inputs and do not change
that declared executable-source identity.

The check used the active M007 requirements and roadmap, the provided audit
snapshots and 47-summary extraction, phase summaries/plans/verification records,
Phase 37.2 context/research/triage/review/security/validation/closure ledger/
handoff, and targeted source tracing. No tests, gates, producers, full suites,
native optimization matrices, or hosted actions were run for this report. Source
links below establish wiring; prior phase verification and the current bounded
captures remain separately labeled evidence.

## Integration result

**Product source flows:** no broken cross-phase source connection found in the
traced M007 paths. The command-line application routes connect checked Schway
source through module loading and independent admission to interpreter or native
execution, and CRC/helper operations reach both execution engines.

**Audit lifecycle:** one required closure connection is currently **BROKEN**:
the Phase 37.2 evidence gate cannot yet join its captured evidence to the fresh
milestone audit. Its only recorded refusal is
`acceptance_record_mismatch`: `.planning/M007-MILESTONE-AUDIT.md` must contain
exactly one `phase372-acceptance` block. The checked-in audit is still the
historical pre-closure audit and has no such block. This is a blocker for
finishing the Phase 37.2 audit/ledger/goal-verification sequence, not evidence of
an unrepaired compiler or user-program defect. The parent-owned fresh audit,
ledger rebind, gate, and goal verification remain outstanding.

**M007 requirement state:** the 18 non-hosted requirements have owner-verified
source/consumer joins; EVD-17 remains **PARTIAL/PENDING** until current-source
hosted Ubuntu and macOS receipts are bound to the final M007 digest after the
milestone audit. No current successful hosted freeze or authorization was
found. The old `24cfc634…` attempt is historical failed evidence (four required
jobs failed; race did not run) and is not reused as approval or completion.

**Connection counts in this scope:** six product phase seams are WIRED; no
required consumer of the traced phase exports is orphaned; one audit-closure
acceptance seam is BROKEN; and the Phase 38 hosted delivery seam is pending.
Eighteen source-facing requirements are WIRED and one requirement (EVD-17) is
PARTIAL. This is a scoped audit of M007's declared seams, not an exhaustive
repository-wide export census.

### Wiring summary

| Expected seam | Status | Evidence and boundary |
|---|---|---|
| Phase 33 generic freeze/receipt interfaces → later milestone consumer | WIRED | The generic scripts take a milestone program manifest and codedigest; Phase 38's driver and receipt-plan consume them. EVD-17's actual hosted receipt production/binding is still pending. |
| Phase 34 diagnostics/recovery/surface refusal → CLI and Phase 35 shift refusal | WIRED | Parser diagnostics and named unsupported-surface codes reach command results; the dynamic-shift refusal is registered in the versioned surface manifest and exercised by the Phase 35 owner evidence. |
| Phase 35 bitwise/shift/hex operations → checker, core, validators, interpreter, C emitter | WIRED | Parser/checker lower operations to core; independent core/origin validation and both execution paths handle them. Static shift bounds are checked before emission. |
| Phase 36 scalar-call lowering → imported helper and both execution engines | WIRED | Checked `OpCall` flows through core/origin validation, interpreter, C emission, and execution-peer causal validation. Imported-helper examples and Phase 37 consumers use this path. |
| Phase 37 CRC module → two source consumers | WIRED | `examples/crc32/crc32.schway` and `crc_low.schway` both import `lib.crc32`; the implementation contains the CRC loop and uses Phase 35 bitwise operations plus Phase 36 helper calls. |
| Phase 37 file application → CLI interpreter/native routes | WIRED | CLI dispatch reaches source/module check and admission, then interpreter host reading or native build/run. Native file-owner programs require their explicit binding manifest. Phase 37 tests/verification own parity, missing/unreadable, empty, limit, and oversize cases; they were not rerun here. |
| Phase 37.1 legacy terminal defect closure → Phase 37.2 compatibility evidence | WIRED | Checked foreign-failure attribution reaches the caller's `OpFail`/error outcome and active-frame drain; Phase 37.2 retains this as a compatibility root. Current local evidence is bounded to the named root, not a full-suite rerun. |
| Phase 37.2 captured evidence → fresh audit acceptance/ledger/goal verification | BROKEN (closure lifecycle only) | Current gate accepts the source/digest, 54 fixed inputs, raw capture/event lifecycle, 27 roots/control/scope rows, and current review/security; it refuses only the missing single `phase372-acceptance` block in the current milestone audit. |
| Phase 38 hosted producer/freeze → EVD-17 final receipts | BROKEN / PENDING | No current successful hosted run, freeze, or final receipt bind exists. This is the explicitly pending requirement, not an unexpected orphan. |

There are no HTTP/API routes or authentication-protected web pages in this
compiler milestone. CLI command entrypoints are the relevant user-facing
routes; web API coverage and web auth checks are therefore not applicable.

### End-to-end program flows

1. **Interpret a CRC file application.** `schway run --engine=interpreter
   examples/crc32/crc32.schway -- PATH` parses the CLI contract, calls
   `CheckCommandFile`, loads the source's imported module closure, and performs
   the independent `corevalidate` → `originvalidate` → `pathoracle` admission
   sequence before entry resolution. `RunInterpreterFileApplication`
   rechecks/admit the closure, validates the `PathToken` owner path, resolves
   the entry, and runs it through the interpreter's `FileBytes` host adapter.
   The adapter opens a regular file and reads at most 65,537 bytes for the
   65,536-byte capability limit. The source acquires/views/releases the file
   owner, calls imported `crc32`, and returns the decimal result. Typed
   `FileTooLarge`/`FileUnavailable` failures remain visible as a refusal with
   the CLI's failure status. Empty and fixed-vector expectations are owned by
   Phase 37; this audit did not rerun them.

2. **Run the same source natively.** `--engine=native` routes the same source
   through `BuildApplicationFile`, the same independent admission and entry
   checks, binding-manifest validation, `cgen.EmitApplication`, native build,
   and `native.RunApplication`. The CLI propagates process output and exit
   outcome. Phase 37's parity checks join stdout/stderr/exit status for pinned
   file-input cases. The full optimization/host matrix remains outside the
   current local evidence scope.

3. **Compose scalar helpers and bitwise operations.** CRC's imported
   `crc32`/`crc_byte` helpers exercise the Phase 36 `OpCall` path, while the
   loop uses Phase 35 shifts, AND, XOR, and hexadecimal constants. The second
   `crc_low` consumer imports the same module rather than copying it.
   `adler32.schway` provides the separate `b << 16` checksum witness. The
   checker, core/origin peers, interpreter, and C emitter all contain handling
   for the relevant operations. Executionpeer establishes causal structure,
   not scalar numeric replay; pinned literal answers and independently
   authored expected values are the numeric controls.

4. **Refuse unsupported shift inputs.** Dynamic, negative, or out-of-range
   shifts are rejected with the named surface refusal before engine
   execution; the refusal is represented in the surface manifest. The Phase
   35 acceptance evidence covers check/core/origin refusal and guards against
   unguarded generated C. This connection is why DX-22 remains Phase 34-owned
   while BIT-02 supplies the later dynamic-shift case.

5. **Preserve legacy terminal failure semantics.** The checked foreign
   failure is attributed to the checked call, lowered as the caller's failure
   edge, and closes active frames on the abrupt exit. Phase 37.1's named
   positive and controls are retained as Phase 37.2 compatibility evidence;
   their status is not inferred from unrelated CRC success.

6. **Close the milestone evidence flow.** Phase 37.2 currently has 24 fresh,
   sequential bounded Go JSON captures: all 24 exited zero, with 198 named
   test events and 958 total JSON events, over 54 fixed inputs. The fixed 27
   root ledger records 23 `local_pass` roots and four
   `bounded_partial_host_pending` roots. Its current review is clean (zero
   findings), and its security record closes 19/19 threats. The four partial
   roots retain Phase 38-owned hosted residuals. The validator joins these
   bytes and records correctly but still refuses the missing audit acceptance
   block described above. Phase 37.2 validation remains draft; there is not yet
   a final Phase 37.2 verification/summary or completed final gate join.

### Findings

#### BLOCKER — INT-01: Phase 37.2 closure cannot join to the fresh milestone audit

The current closure gate requires exactly one machine-readable
`phase372-acceptance` block in `.planning/M007-MILESTONE-AUDIT.md`; the current
historical audit has none, so validation returns
`acceptance_record_mismatch`. The captured source/evidence joins are accepted,
but audit acceptance, ledger rebind, final gate, and phase-goal verification
are not complete. This blocks the audit lifecycle only. Keep Phase 37.2 and
Phase 38 in progress until the parent-owned fresh audit and final joins exist.

Affected requirement: EVD-17's final evidence lifecycle is downstream and
remains pending; INT-01 itself is not a new M007 source requirement.

#### WARNING — INT-W-01: three summary requirement joins need manual owner evidence

The archived summaries omit `CALL-01`, `CALL-02`, and `DX-24` from their
historical requirement metadata. Their consumer/source connections and owner
verification exist and are mapped below manually. Preserve these joins in the
audit; do not rewrite the archived summaries or infer completion from metadata
alone. No program-flow break was found for these requirements.

### Requirements Integration Map

| Requirement | Integration path | Status | Issue / scope |
|---|---|---|---|
| QLT-13 | Phase 33 bounded capture reader → native app capture-file boundary and seeded unbounded-read control | WIRED | Self-contained safety boundary; no separate later-phase consumer. |
| QLT-14 | Phase 33 shared abort-like reason predicate and generic freeze-gate corrections → interpreter/execution-peer and Phase 38 gate consumers | WIRED | Owner evidence covers changed seams; no source gap found. |
| QLT-15 | Phase 33 Phase 29 debt dispositions and Phase 28 validation/security records | WIRED | Self-contained planning/evidence requirement, with no runtime cross-phase consumer. |
| EVD-16 | Phase 33 milestone-agnostic freeze/receipt scripts → Phase 38 M007 manifest/producer | WIRED | Interface consumer exists; current hosted production is EVD-17. |
| DX-20 | Phase 34 span presentation → checker/command diagnostic output | WIRED | Text and JSON presentation retain source offsets plus line/column. |
| DX-21 | Phase 34 parser recovery → command/module diagnostics and later source consumers | WIRED | Single-recovery diagnostics remain on the common parser route. |
| DX-22 | Phase 34 refusal catalog/manifest ← Phase 35 dynamic-shift refusal | WIRED | Intentionally split ownership; shift rejection is consumed by the manifest. |
| DX-23 | Phase 34 surface manifest → `schway surface --json` and manifest completeness tests | WIRED | CLI is the consumer; no HTTP API surface. |
| BIT-01 | Phase 35 bitwise parser/check/core/origin ops → interpreter and C emitter | WIRED | Numeric expected answers belong to engines; executionpeer checks event-free causal admission only. |
| BIT-02 | Phase 35 literal-shift parser/check/core/origin rules → interpreter/C generation and surface refusal catalog | WIRED | Dynamic/nonliteral and out-of-range shifts refuse before execution. |
| BIT-03 | Phase 35 hex literal parser/checker/formatter → checksum source and both engines | WIRED | CRC and checksum fixtures consume hex constants; malformed/overflow controls remain owner evidence. |
| BIT-04 | Phase 35 `adler32` `b << 16` → checksum and `adler_low` outputs on both engines | WIRED | Source witness and expected outputs are connected. |
| CALL-01 | Phase 36 scalar `OpCall` → imported Phase 37 CRC helper → interpreter/native results and typed callee failures | WIRED | Manual owner/consumer join; see INT-W-01. |
| CALL-02 | Phase 36 checker/core/origin call checks and executionpeer causal checks → imported helper and defect controls | WIRED | Manual owner/consumer join. Executionpeer does not establish the scalar numeric answer; engine answers do. |
| APP-13 | Phase 37 CRC source → `FileBytes` input boundary → imported CRC module → decimal output/failure outcome | WIRED | Phase 37 owns pinned cases and zlib comparison; not rerun here. |
| MOD-07 | Phase 37 `crc_low` → the same `lib.crc32` module as the primary consumer | WIRED | No copied CRC implementation in the second consumer. |
| APP-14 | Phase 37 `run --engine=interpreter` and native manifest route → matching file-app outputs and exit outcomes | WIRED | CLI integration is present; Phase 37 owns parity cases. |
| DX-24 | Phase 37 clean-checkout README commands → CLI programs and guide test | WIRED | Manual owner/consumer join; see INT-W-01. |
| EVD-17 | Phase 38 manifest/producer → hosted Ubuntu/macOS receipts bound after audit to final digest | PARTIAL | No current successful hosted freeze or receipt binding; sole expected milestone requirement gap. Old failed attempt is history only. |

**Requirements with no cross-phase wiring:** QLT-13 is a bounded local input
boundary/control, and QLT-15 is a planning-debt/validation-record requirement.
Both are intentionally self-contained owner requirements. Their lack of a
separate phase consumer is not an orphaned interface.

### API coverage and auth

M007's user-facing surface is a compiler CLI and native/interpreted program
runner; it defines no HTTP API routes, browser pages, accounts, or auth-gated
areas. API-consumer counts and web auth-protection counts are therefore not
applicable. The relevant CLI consumers and interpreter/native route branches
are traced above.

### Suggested canonical audit disposition

Record 18/19 milestone requirements as owner-verified and EVD-17 as the only
pending requirement, subject to completing INT-01's current audit acceptance,
ledger rebind, final gate, and Phase 37.2 goal-verification sequence. Then keep
the milestone open until Phase 38 produces and binds successful current-digest
Ubuntu and macOS receipts for every required pinned program. Do not use the old
failed freeze as authority. The integration report does not mark Phase 37.2 or
Phase 38 complete.

## Incremental integration review — 2026-10-17, source ca5f78a

### Delta inspected

The current source identity is `ca5f78a40eb7640b016a8f0a040044f3c1377171`,
code digest
`9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3`.
Inspection of the source diff from the previously audited `bcfc6c69` found one
changed file: `internal/compiler/session/session_phase38_receipts_test.go`.
That test-only change removes a duplicate Go-unavailable probe whose
`/usr/bin:/bin` PATH assumption could still find Go on some runners, retains
the isolated unavailable-Go control, and derives the exact expected receipt
label from `runtime.GOOS` (`darwin` → `macOS`, `linux` → `Linux`), refusing
unsupported hosts. It does not alter the producer, manifest, CLI, checker,
interpreter, C emitter, CRC/helper implementation, or earlier source-facing
requirements. The prior seven wired source connections and five product flows
therefore carry forward unchanged. The six-versus-seven count sentence in the
earlier summary paragraph was a counting typo; the table and canonical audit
trace seven WIRED source connections.

### Current evidence and attribution

The current Phase 37.2 closure ledger names source `ca5f78a` and the digest
above, contains 24 captures over 54 evidence inputs, and keeps the 27-root
partition at 23 `local_pass` and four `bounded_partial_host_pending`. Its
validation amendment attributes 24 fresh captures to the parent: 198 selected
run/pass observations, 958 Go JSON events, zero capture failures/skips/stderr,
and 25,474 ms summed child elapsed. The Phase 37.2 review is clean across 39
files, the Phase 37.2 security record closes 19/19 threats, the Phase 38
pre-freeze review is clean across five files, and Phase 38 security reports
7/7 threats closed. These are inspection of owner records; this integration
review did not execute Go, Node, the closure gate, or any producer.

The review/security records also attribute the 46-test closure suite and the
focused Phase 38 producer selector (9 names, 40 JSON events) to parent
execution. I did not rerun them. Phase 37.2's 26/26 goal verification and the
recorded `phase.complete` lifecycle predate this last narrow test-wrapper
change, so they are historical at their recorded source. The parent reports
that the six predecessor and Phase 37.2 freshness fingerprints will be
reconciled after the final audit and Phase 38 preparation-marker bytes settle.

### Finding and requirement status

The earlier `INT-01` acceptance-block refusal is now historical: the fresh
M007 audit supplied its acceptance block at the prior `bcfc6c69` source, and
the Phase 37.2 verification records a successful ledger gate at that identity.
It was a closure-lifecycle issue, never a compiler-flow defect. At the current
`ca5f78a` identity, the final audit/report binding is still in progress. The
ledger's audit record hash matches the current audit bytes, but that audit
still declares `bcfc6c69`/`1d58d24…`; the ledger's recorded review and security
hashes also differ from the current on-disk report bytes. No current-source
final gate pass is claimed. These metadata joins must be refreshed together;
they do not create a new implementation or user-flow blocker.

The 19-row requirement map remains valid for the inspected code delta: 18
source-facing requirements remain satisfied, including the manually joined
`CALL-01`, `CALL-02`, and `DX-24`; EVD-17 remains the only pending M007
requirement. Phase 38's validation and independent review/security support
preparation, while the replacement freeze, exact-source remote authorization,
successful hosted receipts, and final retained-byte/descendant binding remain
pending. No freeze or remote action is authorized or claimed by this review.

**Incremental disposition:** ready for Phase 38 preparation after the current
source-bound audit/report hashes and affected freshness fingerprints are
reconciled. There is no new source-flow blocker or orphan. EVD-17 is the
expected remaining requirement gap; do not treat this disposition as a
replacement freeze, hosted success, or current closure-gate pass.

## Incremental integration review — 2026-10-18, source dc3cb1b8

### Source and evidence boundary

This independent assessment binds to source
`dc3cb1b86e8ac8de2e657b99f96695d2485cf26f` and freshly recomputed code digest
`e21e5f9527481a47c2636a8e169c3fea017502f1791c84ab5af0570305c52da3`.
It is an incremental source/hash inspection in the active Phase 38 preparation
workflow. No Go/Node tests, broad producer, full/race/native optimization lanes,
hosted actions, or network writes were executed by this integration reviewer.
Existing report sections and both failed freezes remain historical, unchanged
records. Current audit/report-hash joins, affected freshness fingerprints, a
replacement freeze and its exact remote checkpoint are parent-owned pending
work, not additional product integration defects.

The executable delta from failed freeze
`cdd959fd77ce285c5770172c51e1530ead9968de` has exactly three paths: removal
of unused `os/exec` from `interp_phase37_test.go`, 116 added CRC control-event
names in `M007.manifest`, and the manifest-ancestry guard in
`session_phase38_receipts_test.go`. Inspection confirms that all 106 process
case rows, 119 reached rows, 17 control roots, source programs and production
gate behavior are unchanged. The 39 inherited case rows remain protected by
the existing manifest consumer test. No production compiler/CLI/engine source
changed, so the previously traced seven product phase seams and five product
flows carry forward. The derivative event inventory, however, has the blocker
below.

### Wiring and flow summary

| Expected connection | Status | Current assessment |
|---|---|---|
| Phase 33 generic evidence interfaces → Phase 38 producer/binding consumers | WIRED | Existing driver and binding checker still call the generic manifest/freeze/receipt interfaces. |
| Phase 34 diagnostics/surface catalog → CLI and Phase 35 shift refusals | WIRED | Shared command route and registered `surface.unsupported_shift_amount` are unchanged. |
| Phase 35 bitwise/hex/shift lowering → core/origin validation and both engines | WIRED | Existing operation handling and consumers are unchanged. |
| Phase 36 scalar calls → imported helpers and interpreter/C execution | WIRED | CRC helper calls and both execution arms remain connected. |
| Phase 37 CRC module → `crc32` and `crc_low` consumers | WIRED | Both programs still import and call the shared module; neither copies its implementation. |
| Phase 37 file application → public interpreter/native CLI routes | WIRED | `main.go:289–365` still checks source then calls `RunInterpreterFileApplication` or `BuildApplicationFile` → `native.RunApplication`. |
| Phase 37.1 terminal failure closure → Phase 37.2 compatibility roots | WIRED | The terminal semantics and named compatibility consumers are unchanged. |
| Phase 37 real JSON test events → Phase 38 derivative control inventory | BROKEN (BLOCKER INT-02) | Twelve added direct-NUL intermediate event names cannot be emitted by their single compound `t.Run`. |
| Phase 38 authenticated observation → contained staging → final retention | WIRED as planned protocol | The dated Plan02 clarification makes run-mode paths executable without weakening the checker; real successful hosted input and final binding remain pending. |

Five product flows remain source-connected: interpreting a CRC file,
running that source natively, composing imported scalar/bitwise helpers,
refusing unsupported shifts, and preserving legacy terminal failures. No
new orphaned required export, missing product consumer, or product-flow break
was found in this delta. One evidence flow is broken at the control-event
inventory, preventing complete host receipt production/acceptance. API routes
and web authentication are not applicable to this compiler CLI milestone.

### BLOCKER — INT-02: direct-NUL compound test names have twelve phantom ancestors

Affected requirement: **EVD-17**. This blocks its hosted evidence delivery
connection; it does not establish a CRC, ownership or CLI semantic failure.

`cmd/schway/main_phase37_matrix_test.go:76–79` passes the row's actual
`testing.T` directly to `phase37RunDirectNULControls`. At lines 234–237 that
helper calls one `t.Run` using
`consumer.ID + "/" + engine + "/direct-public-dispatch"`. Unlike the normal
row path's separately nested consumer and engine calls, these slash-separated
segments do not create intermediate `testing.T` instances. The real names are
the eight complete direct-public-dispatch leaves below the existing row.

`testdata/receipts/M007.manifest:721–732` nevertheless adds all twelve absent
prefixes: one consumer prefix plus two engine prefixes for each of `crc32`,
`crc_low`, `checksum` and `adler_low`. The other 104 added names correspond to
real separately nested consumer tests in the normal 26 rows. The new guard
at `session_phase38_receipts_test.go:180–232` documents compound-name semantics
and exempts five older compound prefixes, but omits these twelve CRC prefixes.
It therefore treats their fabricated inventory entries as required ancestry.

`scripts/verify-phase32.sh:395–398` requires exactly one run and one pass for
every manifest event and rejects any missing/partial event. Consequently a
complete `crc-public` capture cannot satisfy the current 809-name inventory;
it will refuse even when all actual direct-NUL controls pass. The binding
checker independently consumes the same inventory. Preserve the existing
source/control leaves and reached rows; remove the twelve non-events and
make the guard represent these compound names atomically. Any correction
requires a new source/digest and a narrowly scoped follow-up assessment.

### Captures inspected, with limits

Fresh decoding/hash inspection of the current closure ledger confirmed 24
zero-exit captures, 198 unique selected test names and 958 JSON events over
54 matching evidence-input hashes, with no failed/skipped events or stderr.
The summary at `/tmp/schway-phase372-second-refreeze/refreeze-summary.json`
matches those totals. Its 27 roots retain 23 `local_pass` and four
`bounded_partial_host_pending` statuses. These are inspected parent-produced
captures, not newly executed tests or hosted success by this reviewer.

The supplied `/tmp/schway-phase38-crc-empty-paired.jsonl` has five run/pass
names and 24 total events, proving the real empty-row → crc32 → paired-engine
hierarchy. `/tmp/schway-phase38-interp-import-fix.jsonl` has eight run/pass
names and 36 total events. Neither selects the direct-NUL row, so neither
resolves INT-02. The parent-reported 46 green Node checks are separate evidence;
they were not rerun here and do not establish full producer inventory coverage.

Run `39177462726/1` remains immutable deterministic failed evidence under
`38-FAILED-FREEZE-cdd959fd`: both checks failed on the unused import before
build/full/race, and both aggregates failed on the first missing real
empty/crc32 intermediate event. Those observations explain the reopened
preparation; they do not prove that all 116 replacement names are real.
Both failed-freeze directories had clean scoped Git status during this check.
The protected unstaged config hash remains
`148ccc4c56db8516788c264216ae277d9860d43e00b92de299d8ccff2fd59521`.

### Run → staging → retention contract

The 2026-10-18 Plan02 clarification coherently replaces only its earlier
non-executable absolute `/tmp` checker arguments. Private downloads stay in
the bounded run/attempt directory. Three relevant files are copied to a
unique temporary directory under the phase's `.planning` path, independently
hash-compared with those originals, and the run projection and explicit log
arguments both name those real repository-relative copies. This matches
`safe_path` and `validate_run` (`check-milestone-binding.sh:32–40,405–418`),
which reject absolute/escaping paths and require projection/argument path
equality. The checker is unchanged; no arbitrary path acceptance is added.

Plan03 then records actual `ingest_base_sha`, copies the same raw log bytes to
its exact durable names, rewrites only projection paths, and runs final mode.
The existing final checker requires the freeze/base/candidate ancestry and
planning-only ingest history/worktree. Removing only the plan's own temporary
planning directory after retention does not weaken those conditions. This
protocol is connected in source/plans; no successful actual run, staged
acceptance, retained receipt or final descendant acceptance is claimed.

### Requirements Integration Map — current delta disposition

| Requirements | Integration path | Status | Issue |
|---|---|---|---|
| QLT-13, QLT-14, QLT-15, EVD-16 | Phase 33 boundaries/interfaces → existing CLI/evidence consumers | WIRED | Prior individual map retained; no executable change to these paths. |
| DX-20, DX-21, DX-22, DX-23 | Phase 34 parser/diagnostic/surface interfaces → common command route and Phase 35 refusal | WIRED | Prior individual map retained. |
| BIT-01, BIT-02, BIT-03, BIT-04 | Phase 35 source/core operations → validators, checksum/CRC helpers and both engines | WIRED | Prior individual map retained. |
| CALL-01, CALL-02 | Phase 36 scalar-call contract → imported Phase 37 helper execution | WIRED | Prior manual owner joins retained; no numeric-replay claim added. |
| APP-13, MOD-07, APP-14, DX-24 | Phase 37 module/file/guide interfaces → two consumers and public CLI engines | WIRED | Prior individual map retained; product semantics unchanged. |
| EVD-17 | Real control-event capture → Phase 38 host producer → two-host binding/final retention | BROKEN / PENDING | INT-02 prevents complete inventory acceptance; successful current-source hosted receipts and final binding remain absent. |

Requirements without a separate cross-phase consumer remain QLT-13 and
QLT-15, intentionally self-contained as explained in the individual map.
The earlier manual-summary warning for CALL-01/CALL-02/DX-24 remains historical
metadata debt, with their source/consumer joins preserved.

**Source-bound disposition:** seven product seams and five product flows
remain WIRED; one new evidence-integration BLOCKER (INT-02), no new WARNING.
EVD-17 remains the sole pending milestone requirement. This source is not
ready for another hosted freeze until the twelve phantom event requirements
and the corresponding guard omission are corrected and reassessed. Fresh
audit/hash/freshness/freeze/checkpoint work remains separate and pending.

## INT-02 closure recheck — 2026-10-18, source bb42d9f8

This narrow follow-up binds to committed source
`bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24` and freshly recomputed digest
`860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b`.
It supersedes only INT-02's open disposition at `dc3cb1b8`; that assessment,
its source identity and both failed-freeze histories remain preserved.

**INT-02 is CLOSED at this source.** The two-file executable delta contains
28 added test lines and exactly twelve deleted manifest lines. The manifest
no longer requires the consumer/engine prefixes of the compound direct-NUL
dispatch names. `TestPhase38ManifestConsumerBindings` now derives those
twelve atomic prefixes from `testsupport.CRC32Consumers`, refuses inventory
entries for the non-events, and still requires real descendants below each
prefix. It additionally runs the exact bounded
`^TestPhase37PublicFileMatrix$/^nul-direct-dispatch$` selector through
`phase38CaptureGoJSON` and compares the sorted actual source names with the
manifest's complete NUL branch. This connects the guard to real source event
emission rather than accepting manifest self-consistency as its oracle.

Fresh row comparison confirms 797 total event names, including 361
`crc-public` names: 104 real additions to the failed freeze's 693-event
inventory. The 106 process cases, 119 reached rows, 17 control roots and ten
structured witnesses are byte-for-byte unchanged by the correction. The
existing 39 inherited case rows and actual eight direct-NUL leaves remain.
The unchanged producer's exact run/pass inventory contract can now consume
these names without requiring the twelve non-events. Its refusal behavior
was not weakened or edited.

The supplied parent-produced captures were decoded and inspected, not
re-executed by this reviewer:

- `/tmp/schway-phase38-nul-manifest-red.jsonl` records the intended failure:
  all twelve phantom ancestors are rejected and the NUL manifest/source
  inventory comparison differs before the manifest correction.
- `/tmp/schway-phase38-nul-manifest-green.jsonl` records the corrected
  manifest consumer root passing (one name, eight total events).
- `/tmp/schway-phase38-final-manifest-protocol.jsonl` records ten run/pass
  names and 44 total events, with no failed/skipped events, covering the
  manifest source comparison and bounded producer protocol controls.
- The source-bound closure ledger and
  `/tmp/schway-phase372-final-refreeze/refreeze-summary.json` agree on 24
  zero-exit captures, 198 selected names and 958 JSON events. Fresh decoding
  verified their hashes, run/pass pairs, absence of failed/skipped events and
  stderr, and all 54 evidence-input hashes. The summary records 42,747 ms.
- `/tmp/schway-phase372-final-node.tap` records 46 passes, zero failures,
  cancellations or skips, and 40,778.983959 ms. This is inspected owner
  evidence, not a Node run performed by this reviewer.

| Rechecked connection | Status | Disposition |
|---|---|---|
| Actual direct-NUL Go JSON events → manifest inventory → producer/binding contract | WIRED | INT-02 closed by exact non-event removal, consumer-derived atomic prefixes and the real-source comparison. |
| Seven product phase seams and five product flows | WIRED | Prior source traces carry forward; neither changed file modifies product implementation. |
| EVD-17 successful current-source hosted run → final retained receipts | BROKEN / PENDING | Expected unfinished milestone delivery; no current successful hosted run or final binding is claimed. |

No new BLOCKER or WARNING was found in this narrowly scoped correction.
The 18 source-facing requirement joins and prior self-contained QLT-13/
QLT-15 dispositions remain valid; EVD-17 is the sole pending requirement.
The contained run → temporary planning staging → durable retention protocol
was not changed by this delta. New audit/ledger report-hash joins, affected
freshness records, actual replacement freeze and exact human remote
checkpoint remain parent-owned work. This assessment supplies no hosted
success, full/race/broad-producer result, freeze approval or EVD-17 completion.
No tests, source edits, commits or network writes were performed by this
reviewer. The protected config hash was independently rechecked as
`148ccc4c56db8516788c264216ae277d9860d43e00b92de299d8ccff2fd59521`.


## Incremental terminal integration review — 2026-10-19 UTC, source 83dc33cf

### Scope and source boundary

This incremental assessment binds to committed source
`83dc33cfbe469e770b30f679b946409f32776b81`, code digest
`0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3`.
The source commit is dated 2026-10-18 in America/New_York; this review is
2026-10-19 UTC. It covers the new delta since the INT-02-cleared `bb42d9f8`
source, rather than repeating unchanged implementation traces.

The implementation/data delta has exactly three paths:
`session_phase38_receipts_test.go`, the current Phase 16 public-emitter
registry, and `M007.manifest`. The two active document corrections are the
Phase 37.2 harness triage and verification report. No production compiler,
CLI, engine, gate, workflow, expected answer or dependency changed. The
previous seven WIRED product seams and five source-connected product flows
carry forward; their runtime behavior was not re-executed by this reviewer.

### New connections checked

| Expected connection | Status | Source witness and consumer |
|---|---|---|
| Phase 37.1 no-call scalar-defect test lanes → Phase 38 event manifest → producer and binding checker | WIRED | `cgen_phase371_legacy_defect_test.go:82–105` creates the real O0, O3 and O3-LTO children from one three-lane table. The manifest adds exactly those three events at lines 406–408. `session_phase38_receipts_test.go:264–283` calls the bounded actual-source Go JSON helper for O0, compares the root/O0 projection exactly, and requires each declared lane exactly once. The unchanged producer rejects unexpected, duplicate, missing, failed or skipped events (`verify-phase32.sh:355–398`); the independent binding checker consumes the same inventory (`check-milestone-binding.sh:267–309`). |
| Current emitter call sites → Phase 16 registry → AST inventory and armed controls | WIRED | Eleven line coordinates now point to the named emitter calls. Independent row comparison found the same 127 entries in the same order, with classification, witness and all other fields unchanged. `session_phase16_emitter_inventory_test.go:38–115` derives actual calls through Go AST/import resolution and invokes the registry law at lines 120–161; lines 164–235 retain duplicate/stale/missing/classification/witness controls and scanner sentinels. `witness_registry_test.go:69,144` retains resolving-witness and provenance-fault consumers. |
| Active Phase 37.2 document commands → groundedness/reconciliation guards → retained evidence | WIRED | The harness table preserves all named test occurrences and all nine Go command occurrences while expressing four grouped alternatives as independently anchored branches and replacing the Git placeholder with a concrete illustrative repository-root shape. The verification table's single concrete 02-r1b example equals that capture's actual ledger argv. Both documents retain dated notation-only amendments. `37.2-CONTEXT.md:18,37` consumes the triage; `verification_groundedness_test.go:396–418,1430–1459,1482–1508,2311–2335` still enforces runnability, pinned-frontier equality, corpus floors and closed debt ownership. |
| Prior direct-NUL source events → manifest → receipt inventory | WIRED | The existing consumer-derived atomic prefixes and actual NUL Go JSON comparison remain intact at `session_phase38_receipts_test.go:180–263`. INT-02 stays CLOSED; no phantom NUL ancestors were reintroduced. |
| Successful current-source hosted attempt → final retained two-host receipts | BROKEN / PENDING | This is EVD-17's expected unfinished delivery connection. No successful current-source hosted run or final receipt binding exists. |

The manifest now contains 800 event names: 97 for `phase371-cgen` and 361
for `crc-public`. Its 106 cases, 119 reached bindings, 17 control roots,
ten structured declarations and 39 inherited case rows remain unchanged.
The new O0 comparison verifies the formerly omitted child subtree without
running the counted-reason parent or a broad native optimization matrix.
The O3/O3-LTO source lanes and manifest bindings exist; this scoped local
comparison does not establish their successful hosted execution.

The classifier, reconciliation/debt data, pinned frontier, corpus floors,
frozen originals, 325-row Phase 37.1 census and five compatibility amendments
are unchanged. Correcting the current line-coordinate registry does not
replace that frozen census. No guard relaxation or archive rewrite supplies
the green result.

### Parent execution inspected, not rerun

Fresh decoding and hash inspection of supplied parent-produced records found:

- `/tmp/schway-phase38-cgen-lanes-red.jsonl` records the intended root/O0
  manifest/source
  mismatch before the three event additions. The companion
  `/tmp/schway-phase38-cgen-lanes-green.jsonl` records
  the manifest-consumer root passing: one name, eight JSON events, 7.632 s.
- `/tmp/schway-phase38-hosted-guards-green.jsonl` records 15 roots,
  72 run/pass names and
  1,833 JSON events in 2.717 s, with no failure or skip. It includes the
  current AST inventory, inventory mutations, witness/provenance controls,
  groundedness branches/frontier/floors and reconciliation controls.
- `/tmp/schway-phase38-terminal-manifest-protocol.jsonl` records ten
  run/pass names and
  44 JSON events in 11.708 s, with no failure or skip. It includes the real
  O0 and preserved NUL comparisons and the bounded producer controls.
- The current ledger and
  `/tmp/schway-phase372-terminal-refreeze/refreeze-summary.json` agree on
  24 zero-exit
  captures, 198 selected run/pass observations, 958 JSON events and
  27,621 ms summed child elapsed. All embedded stdout/stderr hashes and
  all 54 current evidence-input hashes matched; no capture had failed or
  skipped events or stderr. The 27 roots remain 23 `local_pass` plus four
  `bounded_partial_host_pending`.
- `/tmp/schway-phase372-terminal-node.tap` reports 46 passes, zero failures,
  cancellations or skips, and 26,653.671125 ms.

These are inspected executor records at the stated scope. This reviewer ran
no Go or Node test, gate, producer, full/race suite, native optimization
matrix, mutation parent or capture-pressure lane. Individual elapsed values
are observations, not cold/warm latency distributions.

### Failed hosted evidence and requirement disposition

Failed approved freeze `93f80a43`, run `39181251608/1`, is preserved under
`38-FAILED-FREEZE-93f80a43` (sealed by `545c96e8`). All four required jobs
failed: Linux checks named four guard roots, macOS checks named only the
emitter inventory, and both aggregates passed 15 controls before rejecting
the unlisted real no-call O0 event. Race did not execute. Partial historical
host successes are not promoted into current complete receipts. Both prior
failed-freeze archives and the latest archive have clean scoped Git status;
no retry or new-source remote approval follows from these records.

| Requirements | Integration disposition | Status | Issue |
|---|---|---|---|
| QLT-13, QLT-14, QLT-15, EVD-16; DX-20–DX-23; BIT-01–BIT-04; CALL-01, CALL-02; APP-13, MOD-07, APP-14, DX-24 | Previous individual requirement paths and seven product seams carry forward; the current registry and documentation consumers are repaired without altering their laws. | WIRED | No new orphaned export, missing product consumer or broken product flow found in this delta. |
| EVD-17 | Actual source events → exact manifest inventory → two-host producer/binding → final retained receipts | BROKEN / PENDING | The inspected source/guard connections are WIRED; successful current-source hosted delivery and final binding remain absent. |

Requirements without a separate cross-phase consumer remain the intentionally
self-contained QLT-13 and QLT-15. The existing manual summary joins for
CALL-01/CALL-02/DX-24 remain unchanged. HTTP API and web authentication checks
are not applicable to this compiler CLI milestone.

**Incremental disposition:** no new integration BLOCKER or WARNING. INT-02
remains closed; seven product seams and five product flows remain WIRED.
EVD-17 is the sole pending milestone requirement. Current independent
review/security, audit and report-hash joins, affected freshness records,
actual replacement freeze and the exact-F remote checkpoint are parent-owned
pending work, not newly discovered product defects. This report supplies no
hosted success, remote authorization or milestone-completion claim.

Only this report was appended by the reviewer. The protected workspace
config hash remained
`148ccc4c56db8516788c264216ae277d9860d43e00b92de299d8ccff2fd59521`.


## INT-03 closed-tree inventory recheck — 2026-10-19 UTC, source 7a576104

This follow-up runs within the active Phase 38 Plan01 preparation workflow
and binds to committed source
`7a5761040850e085c4a783396eb624db240f5bf9`, freshly recomputed codedigest
`096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a`.
The earlier source-bound assessments and failed-freeze history above are
preserved. This dated amendment corrects the prior assessment's incomplete
coverage of the C-generation event tree; its bounded no-call O0 source join
did not establish that the other 95 declarations were real events.

**INT-03 is CLOSED at this source.** The distinct gap was three phantom
root-level Counted lane requirements, rather than INT-02's compound direct-NUL
ancestor requirements or the earlier omitted real no-call native children:

```text
TestPhase371CountedDefectReasonBytes/O0
TestPhase371CountedDefectReasonBytes/O3
TestPhase371CountedDefectReasonBytes/O3-LTO
```

Commit `7a576104` deletes exactly these three rows. Independent enumeration
of all three producer roots finds the following complete current contract:

| Producer root | Source event names | Current manifest names |
|---|---:|---:|
| TestPhase371CountedDefectReasonBytes | 77 | 77 |
| TestPhase371NoCallScalarDefectNativeConformance | 4 | 4 |
| TestPhase33ScalarExplicitDefectShells | 13 | 13 |
| Total | 94 | 94 |

Counted emits its root and static-storage child, then three witness parents
(`no_call`, `dynamic_entry`, `dynamic_helper`), eight reason parents under
each witness and sixteen lane children under those reasons. Its first four
reasons emit O0/O3/O3-LTO; the final four emit O0 only. Thus
`2 + 3 * (1 + 8 + 16) = 77`. The actual nesting and late-reason lane guard
remain at `cgen_phase371_legacy_defect_test.go:175–248`. NoCall emits its root
and three lane children at lines 82–105. ScalarExplicit emits its root plus
six children for each entry/helper location: location, native, three native
lanes and application (`cgen_phase33_scalar_defect_test.go:17–101`).
The exhaustive comparison has no extra, missing or duplicate declaration.

Commit `cb052ae1` adds a separate finite oracle at
`session_phase38_receipts_test.go:1548–1609`. Its constants and expansion
match the independently inspected producer source, rather than deriving
expected names from the manifest or producer helpers. It checks 94 distinct
expected names, counts every canonical manifest event row and rejects every
omission, extra or multiplicity other than one. The consumer invokes that
oracle at lines 250–253 and arms three inline refusal controls: a phantom
direct lane, removal of the whole NoCall subtree and a duplicate actual leaf.
These inline controls create no additional Go JSON subtest names.

The new exact selected source capture at lines 308–317 requires four real
names: Counted root, no_call witness, ascii reason and O0 lane. The existing
NUL and NoCall O0 actual-source joins remain intact, and the complete
phase371-session source comparison remains at lines 318–330. Independent
source inspection still finds exactly 32 session names: UTF8Admission 15,
CompatibilityAmendmentControls 16 and PreEmitterRouteCensus 1. Its source/
valid compound names correctly have no synthetic intermediate parents.

### Inventory preservation and unchanged consumers

Comparison with approved failed freeze `5e0cd0ee897914650e4ecb232f19bb6670bc72a5`
finds only the receipt-test addition and three-row manifest correction among
digest inputs. All sixteen other control event inventories are byte-for-byte
unchanged. The current inventory totals 797 names, including 94 C-generation
and 361 crc-public names. The 17 root declarations, 106 cases, 119 reached
bindings, ten structured declarations and 39 inherited M006 case rows retain
their earlier contracts. INT-02 remains CLOSED; no phantom NUL ancestors were
reintroduced, and the three real NoCall native lane declarations remain.

The producer and binding checker are unchanged. The producer still requires
each exact expected run/pass pair once and refuses unexpected, missing,
duplicate, failed or skipped test events
(`verify-phase32.sh:345–398`). No production compiler, CLI, interpreter,
native implementation, workflow, gate, fixture answer, frozen census,
classification/debt/frontier/floor rule or dependency changes in this delta.

### Retained owner evidence inspected, not rerun

Fresh byte/hash inspection of the supplied owner records establishes:

- The RED capture `/tmp/schway-phase38-phantom-tree-red.jsonl` has one run
  name, nine JSON events and the exact three unexpected names above, with
  no missing names. Its SHA256 is
  `7da4225248944768938817dcf8971dfd647e03f6d0ec8fe7ffe3bdeead58841d`;
  the supplied observation is 1,806 ms.
- GREEN against working bytes subsequently committed as `7a576104` has
  one run/pass name, eight events, no failed/skipped event and SHA256
  `33acb82d4adc91996bd5ada73bb5aac0559d9e77ffbe5f78e5eacc4292dea779`.
  Its recorded HEAD was `cb052ae1`; the supplied observation is 10,338 ms.
- The committed-source protocol capture has ten run/pass names, 44 events,
  no failed/skipped event and SHA256
  `cf7a713e367a10baf0b87b134fe5c2bd1162200e39e35ea203647addcb880dfb`.
  Its supplied observation is 15,156 ms.
- The current closure ledger's 24 embedded captures match the private raw
  copies under `/tmp/schway-phase372-closed-tree-refreeze`, their hashes and
  current source/digest. All have zero recorded exit, exact run/pass pairs,
  no failed/skipped events and empty stderr. Counts are 198 selected names,
  958 events and 32,479 ms summed child elapsed. All 54 current evidence-input
  hashes match. The 27 root dispositions remain 23 local_pass and four
  bounded_partial_host_pending.
- `/tmp/schway-phase38-closed-tree-node.tap` records 46 passes, zero failures,
  cancellations or skips and 31,086.48525 ms; its companion stderr is empty.

These records agree with `/tmp/schway-phase38-closed-tree-input.json`.
The selected Counted leaf also executes its parent's unconditional sanitizer
path and the selected reason's application checks. It does not execute the
whole 94-name matrix. The source-capture helper compares run names; the
unchanged full producer supplies exact pass/lifecycle enforcement. The
finite constant oracle and selected source projections establish event
contracts, independently of hosted identity/authentication. Individual times
are observations, not cold/warm distributions. This reviewer ran no test,
producer, gate, native optimization matrix, full/race suite, mutation parent
or capture-pressure lane.

### Hosted boundary and requirement disposition

Approved freeze `5e0cd0ee`, digest
`0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3`,
was dispatched as run `39195111181/1`. Both retained aggregate logs fail at
the same missing/partial phase371-cgen inventory check. Fresh decoding of
each private host log confirms that its preceding fifteen controls contain
671 exact current-manifest run/pass names without differences. These partial
passes do not supply a complete receipt.

The parent's status observation at 03:44:45 UTC was both aggregate jobs
failed, both full suites passed and race checks still in progress. This
append makes no terminal/all-jobs conclusion; the parent owns continued
observation and durable failed-attempt archival. The consumed approval
provides no retry or new-source remote authority.

| Rechecked connection | Status | Disposition |
|---|---|---|
| Full C-generation source tree → independent 94-name oracle → manifest → unchanged strict producer/binder | WIRED | INT-03 closed by removal of all three non-events, whole-tree equality, armed refusal controls and the selected actual Counted nesting witness. |
| Prior NUL and NoCall source joins; all sixteen other control inventories | WIRED | Prior connections and INT-02 closure are preserved; final session inventory has a complete 32-name source join. |
| Seven product seams and five product flows | WIRED | Prior source traces carry forward; this delta changes no product implementation. |
| EVD-17 successful current-source hosted delivery → final two-host binding/retention | BROKEN / PENDING | No successful hosted attempt for this corrected source or final receipt binding is supplied. |

No new open BLOCKER or WARNING is found in this bounded correction. The prior
18 source-facing requirement joins, intentionally self-contained QLT-13/
QLT-15 dispositions and manual CALL-01/CALL-02/DX-24 owner joins carry forward.
EVD-17 remains the sole pending milestone requirement. HTTP APIs and web
authentication are not applicable. Review/security records, audit/report-hash
joins, freshness fingerprints, an actual replacement freeze and its exact
remote checkpoint remain parent-owned work; this append supplies none of
those joins or approvals.

Only INTEGRATION.md was appended by this reviewer, within the existing
Phase 38 workflow. All earlier report bytes are preserved. The protected
config SHA256 remains
`148ccc4c56db8516788c264216ae277d9860d43e00b92de299d8ccff2fd59521`.
