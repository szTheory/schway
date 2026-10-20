# Phase 40 transition — 2026-10-20

This transition reflects Plan40-04's final local evidence and current source
inspection. Requirements remain subject to the Phase40 readiness gate. This is
not a final M008 receipt, a host matrix, a human-readability result or a
performance measurement.

## Delivered boundary

**Source inspection:** `examples/longest_line/lib/scan.schway` exports nominal
`ScanStats` and `scan(ByteView)`. Its one scalar `while` loop reads each byte
once and keeps the index, current line length, maximum, LF count, word count and
word-state as scalar locals. The complete four-field U64 product is constructed
from those bound counters after the loop. The actual entry imports both
`ScanStats` and `scan` from `lib.scan`, calls it and projects
`longest_line_bytes` before releasing the file owner. The retained
`lib.longest_line` path delegates and projects; it contains no scanner. The
three current sources and their exact predecessor/successor hashes are the only
rows in `testdata/phase40/new-fixture-ledger.json`.

The admitted product boundary remains flat and U64-only. Complete local
construction, explicit product type imports, unary product returns, local
projection and the specialized PathToken-to-U64 owner route are supported.
Unit file entries, product parameters, product loop carries, nested or
resource-bearing products, general owner/scalar interleaving, external ABI and
separate compilation remain outside this evidence.

## Newly executed local evidence

- `TestPhase40SharedScanPublicTracer` passed all four subjects on the actual
  tracked source: source-one-pass, direct-product-entry,
  interpreter-with-clang-unavailable and native-private-one-shot. Both public
  engines returned the independently expected `4\n`.
- The bounded Plan40 metric selector passed 120 independent literal field
  results (15 vectors × four fields × two engines), seven reached
  metric-specific mutants on both engines (14), 24 public matrix subjects,
  eight public mutation subjects, ten physical cleanup subjects and the actual
  shared source's four projections at O0, O3 and O3-LTO.
- `TestPhase40FixtureLedgerAdmissions` and `TestPhase40FixtureLedgerControls`
  passed in two independent packages/consumers. Each consumer rejected all 12
  named defects while its faithful baseline remained valid. The exact ledger
  admits two replaced longest_line sources and one new `lib.scan` source;
  Phase39 source rows and historical corpus/ledger byte snapshots remain intact.
- `TestPhase40SharedScanSourceIdentity` passed its three source-closure
  subjects. `TestPhase40InstalledProductSurface` ran the public
  `go run ./cmd/schway surface --json` route and passed ten manifest subjects,
  including stale, overclaimed-product and overclaimed-owner controls.
- The exact bounded Plan40-01/02/03 selectors passed, including independent
  product/import/owner peers, C17/native O0/O3/O3-LTO execution and the focused
  ASan/UBSan control. The five current-source Phase39 roots passed, as did the
  Phase28 entry-class and Phase30 frozen-golden roots and the live maturity
  census. No selected root was skipped.

These are newly executed local checks only. No broad package sweep, full race
matrix or remote job was run. No cold/warm loop distribution or human review
study was run.

## Historical evidence and preservation

The M007 hosted receipt at run `39305431405/1`, source `1058d299/D096`, remains
historical. Phase39 acceptance evidence and its original two-row
`testdata/phase39/new-fixture-ledger.json` remain historical inputs and were not
rewritten or recaptured. The independent Phase34/36 consumers snapshot their
prior source corpora and Phase36/37/39 ledgers around every mutation control.
The Plan40 change set does not modify M007 archive, raw-phase, golden or
receipt paths. EVD-18 still owns final same-source Ubuntu/macOS receipts after
the M008 inventory and source metadata stabilize.

## Authoring and maintenance signals

The actual scanner exposed a missing scalar-loop/product-tail composition:
the parser initially rejected the required post-loop record construction with
`syntax.expected_linear_result`. After the focused RED and the dated execution
amendment, a narrow parser/checker/core/origin/path/interpreter/C17 path admits
complete post-loop record construction and keeps product carries, parameters,
resources, scheduling and new source forms refused. The source witness then
passed its interpreter/native tracer. No packed-scalar workaround or duplicate
scanner was used.

Adding the source closure required exact successor maintenance in the Phase28,
Phase30, Phase34 and Phase36 live consumers. Their targeted tests passed after
the exact transformations and the new path were admitted; frozen historical
corpora and Phase39 ledger bytes were not regenerated. This is a concrete
maintenance surface. It does not yet justify consolidation: promote such work
only after a named consumer shows repeated additions materially obstructing
progress and independent validation can remain intact.

## Three next useful capabilities

| User-visible program | Current blocker | Smallest complete slice | Checker / guarantee change | Evidence / debt | Owner / next action | Observation that changes priority |
|---|---|---|---|---|---|---|
| `longest_line PATH` using shared `ScanStats` | Final same-source macOS/Ubuntu evidence remains Phase42; MOD-08's unclassified probe remains flagged | Phase40's local slice is complete; Phase42 binds final-source receipts without further scan semantics | One byte loop, four bound U64 counters, explicit imported type/function, one projection before owner release; Unit and general product contexts stay refused | `TestPhase40SharedScanPublicTracer`, 120 literal field results, reached metric mutants, native optimization lanes, physical controls and five current Phase39 roots; EVD-18 remains open | Phase42 evidence owner: stabilize source/fixture inventory and use the exact hosted receipt process | A host differs from literal bytes, the frozen digest changes, or the flagged probe gets a concrete predicate |
| `wc PATH` over the shared scan | Unit file entry and write-error/partial-output policy are not admitted | Phase41 reuses `lib.scan`, projects lines/words/bytes, releases, then writes exact `LINES WORDS BYTES\n` | Independently admit Unit owner output and pin success/file-error/write-error/output-limit stdout, stderr, exit and cleanup | APP-18/19/20, DX-26/27 and EVD-18; scan metrics and physical acquire/release checks exist, write-error and guide checks do not | Phase41 output-contract owner: settle the failure table before code widening | A write failure requires a different partial-output rule or the bounded route cannot cover all exits |
| One named-tool bounded `key=value` checker | No selected tool, schema, duplicate/unknown/missing-key policy or error contract | One real consumer and one fixed, byte-bounded schema with literal valid/invalid inputs | Add only that schema's byte/index/control/error and cleanup checks; do not claim general JSON parsing | Existing parser/ownership work is a foundation, not evidence for a checker; no consumer-specific evidence is owned | Future tool/schema owner through normal requirements planning | A concrete config consumer demonstrates a gap, or direct JSON demand eliminates the intermediate format |

## Seed review

- **SEED-261008-z1g stays dormant.** The named consumer is scan-helper source
  review against `internal/compiler/session/session_phase6_query.go` and
  ordinary search. No measured accuracy or navigation-cost gap appeared. Its
  trigger remains a concrete reviewer task that current query/search cannot
  answer efficiently and accurately.
- **SEED-261008-trz stays dormant.** `native_app.go` capture state, replay and
  physical observers explain the named M007/Phase40 outcomes; the new physical
  tests reached cleanup defects rather than exposing an unexplained failure.
  The old capture-read allocation issue was addressed in Phase33. No named
  failure justified a new diagnostic path.
- **SEED-261008-z1s stays dormant.** `syntax.Format` and checked source now
  witness the selected record form, but no actual reviewer contested it and no
  human-readability or defect-detection experiment occurred. Formatter and
  semantic tests do not stand in for human review.

The [Dashbit appraisal](../../sources/DASHBIT-AI-ERA.md) argues for conditional
consumer experiments and measured end-to-end cost; its broader language-era
opinions do not supply a seed trigger. No experiment, dependency, backend,
future requirement, inventory framework or scheduler was promoted.

## Remaining flags

MOD-08's deterministic `unclassified` probe has no inferred predicate and
remains visibly unresolved; the import/identity controls cover only named
cases. Phase42 still owns final dual-host receipts. Cold/warm latency and
human-readability claims remain unmeasured. These limits do not weaken the
local Plan40 source, field, mutation, owner or cleanup evidence described
above.

## Final parent verification update — 2026-10-20

Fresh current-source acceptance at9d73c4d9 passed106package/root pairs and908test/subtest names across13packages, no failures/skips, with currentPhase39regressions included. The final local receipt preserves the exact selector and raw hashes. Independent security audit closes17/17declared threats; code review's schema/namespace findings were fixed and re-review is clean. Earlier passing selectors did not prove all safety claims: the preserved audit/closure trail records the missing guards, malformed-before-clone accounting and actual traversal work, then their reached controls and repairs. The resulting limits remain4*C+16<=262160. This is local evidence only.

The immediate next runnable gain isPhase41 `wc` with an explicit Unit/output/failure table; Phase42 follows with final same-source hosted receipts for both utilities. The named-tool checker remains conditional. Phase39 historical scalar receipts retain their bytes; its mutable verification report needs a dated current-successor refresh becausePhase40 intentionally replaced the running source closure. This does not replayPhase39plans or reattribute products toPhase39. Seed dispositions remain scoped and dormant; no new navigation, unexplained failure, or actual human-form experiment trigger was observed during the closure.

## Diagnostic UAT follow-up — 2026-10-20

The actual reviewer identified unnamed-field guidance, ambiguous literal
constructor guidance and a Glow-wrapped source-marker mismatch. Plan40-05
now names fields/records, shows a checked local-binding example and retains
short multiline CLI/Glow80 evidence. Independent review also closed Unicode
escaped-width budgeting. Fresh bounded evidence is17 exact roots/160 passing
events/0 failures or skips; the earlier106-root/908-event receipt remains
historical at its pinned source. Test2 diagnostic wording recheck is pending;
Phase40 is not complete and Phase41 has not started.

The seven-field three-capability table above remains current: Phase41 wc
Unit/output contract, Phase42 final same-source utility receipts, then a
conditional named-tool key=value checker. No checker admission or source
guarantee was widened by this correction. Seed trigger review retains z1g
dormant (no measured query/navigation gap) and trz dormant (this compile-time
wording issue is explained without runtime capture). z1s remains dormant:
the user requested clear explanation of the existing constructor rule, not
a comparison or change of canonical source/contract forms. A concrete request
to admit direct literal construction would change that disposition through
normal requirements ownership. Dashbit's local appraisal supports preserving
source review and scoped feedback; it supplies no reason to expand this fix.

## Human acceptance and closeout handoff — 2026-10-20

The user approved the diagnostic recheck with “okay cool so yeah lgtm then”
after the literal-constructor restriction was explained. The approval closes
Test2; the original issue remains recorded and mechanically reconciled to
Plan40-05. SDK UAT-only completion now passes with no blockers. The two
focused CLI roots passed again during this closeout turn; the prior17-root
receipt is retained at its source/hash scope, not claimed rerun in full.
Canonical verification and phase completion are the remaining lifecycle
operations, not missing source implementation.

The bound-local constructor rule is temporary compiler debt. A polished
language should admit a directly checked U64 literal such as Count { value: 7 };
this does not approve arbitrary constructor expressions or widen Phase40.
The language/checker owner should revisit it with a named authoring consumer
and exact typing/order/refusal controls. The current three capabilities and
all seven columns in the table above remain current: Phase41 wc/output
contract, Phase42 same-source final evidence, then a conditional named-tool
key=value checker. A concrete consumer blocked by constructor ergonomics
would change the polish item's priority.

Seed review retains z1g dormant at QueryCommandFile/ordinary search without
a measured navigation gap; trz dormant at bounded capture/replay because the
reported compiler message and Glow behavior are explained; z1s dormant at
syntax.Format/checked source because the reviewer accepted the temporary
staging explanation and no comparative source-form experiment is needed.
The local Dashbit appraisal supports using this actual feedback without
adding a general experiment/framework. No backend, dependency or scheduler
is promoted, and no unassisted readability or latency study is inferred.
