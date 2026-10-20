# Phase 41 transition — 2026-10-20

## Current capability and evidence

Both tracked utilities now import the same physical `lib/scan.schway`.
`wc.schway` projects `lines`, `words`, and `bytes` from `ScanStats`, releases
its bounded file owner, and explicitly writes the three decimal fields and LF.
`longest_line.schway` retains its U64 return route and projects
`longest_line_bytes`. This is a concrete second consumer of one ordinary-source
library, with no package system, new dependency or backend.

Newly executed after the last source repair: all 12 fixed Phase 41 task
groups passed, 23 package receipts / 632 test-subtest executions / 10 packages.
The [closeout aggregate](evidence/41-closeout-local-controls.json) embeds
receipts, exact subject inventories and source/raw-log hashes. Targeted
predecessor roots in those groups were re-executed; historical Phase 39/40
reports and older 628-execution receipts keep their recorded source scopes.
Independent security review closes 17 threats (16 mitigations, one existing
no-new-dependency acceptance). The initial 48-file code review found WR-01;
its fix is recorded and a three-file incremental re-review is clean.
Canonical Phase 41 verification remains the completion gate.

The D-07 amendment explicitly approved by the user preserves the observed
Go 1.24 launcher boundary: direct native default SIGPIPE differs from the
public CLI's normal exit 141; direct ignored native EPIPE remains its own
case. No production signal policy was introduced. Three concurrency backstops
and two descriptor-less prohibition flags remain unverified, visible to the
independent verifier. No arbitrary-interruption cleanup, transactional stdout,
POSIX/locale/Unicode compatibility, universal defect cleanup, human readability
study, timing distribution or final hosted result is claimed.

The finite Unit route, six independent guards, bounded helper-closure checks,
physical missing-release/order mutants, C write/final-flush faults and strict
receipt controls are source-inspected and have named reached checks in the
aggregate. SDK UI safety gate reports no frontend/UI files or UI spec, so the
frontend review hook is not applicable; the CLI surface and guide have their
own tested discovery/wording controls.

## Ranked next capabilities

| User-visible program | Current blocker | Smallest complete slice | Checker / guarantee changes | Evidence / debt | Owner / next action | Observation changing priority |
|---|---|---|---|---|---|---|
| `longest_line PATH` and `wc PATH` with final macOS/Linux receipts | Phase 41 canonical closeout, then final inventory/audit/freeze and separately authorized hosted actions | Phase 42: bind both utilities and inherited exact subjects to one accepted source/fixture set using existing full/race and aggregate lanes | No new language widening; retain exact host, source, subject, receipt-byte and signal classifications | EVD-18; current 632 local executions; older receipts remain historical; MOD-08 anonymous probe remains disclosed | Phase 42 evidence owner prepares final inventory, audit and concrete hosted flow after Phase 41 verification | Host disagreement, missing subject, changed frozen source, or a concrete predicate for the unresolved probe |
| A small record constructor such as `Count { value: 7 }` | Current complete products require U64 local operands; actual G-40-1 feedback showed this temporary restriction costs understanding | Future proposed polish: admit direct U64 literals in complete flat constructors while preserving bound-local forms and precise field diagnostics | Derive literal type/value consistently through checker, core/origin/path, interpreter and C emitter; preserve nominal identity and refusal of partial/resource/nested products | Actual accepted Phase 40 feedback; no new implementation or requirement ID. `7` is a valid U64, while the constructor staging rule causes refusal | Future language/checker owner scopes one complete constructor slice after M008 evidence; no promotion in Phase 41/42 | Repeated authoring/review friction increases priority; a concrete consumer needing a broader capability may outrank it |
| One named-tool bounded `key=value` checker | No named consumer, finite schema, duplicate/unknown/missing-key policy or exact error contract | One real tool and one bounded schema, with literal valid/invalid byte cases | Only the required byte/index/control/error-value facts and cleanup paths; no general parser framework | Existing byte/parser foundations are source-inspected; M008 does not establish this consumer | Future tool/schema owner names the consumer before requirements promotion | Concrete configuration demand names a schema, or direct JSON demand makes this intermediate format unnecessary |

Actual plans are 2+5+4, with Phase 42 still provisionally two: 13 after the
explicit D-12 allocation review. Keep safety controls and the runnable gain;
additional plan growth requires a named consumer or safety obligation.
Direct-literal polish is a future proposal grounded in actual user confusion,
not a newly assigned Phase 41/42 requirement. The named-tool checker remains
conditional rather than a commitment to a general parser.

## Seed and source-appraisal disposition

Both living roadmaps, seed trigger metadata and the relevant local Dashbit
appraisal were consulted at this transition; this is a scoped agent check,
not a background scheduler or renewed external source study.

| Seed | Current witness / consumer | Disposition and reopening condition |
|---|---|---|
| z1g bounded query | Current source/type/guide review located the named scan and callers with bounded query/ordinary search | Retain dormant; reopen for a measured accuracy or material navigation cost gap in a named task |
| trz failure observation | Unit sink, generated C stdio, physical-release and process/capture controls explain the named failures | Retain dormant; reopen for one failure these current observers cannot explain |
| z1s source-form comparison | G-40-1 constructor feedback has a known staging-rule explanation; the user accepted the clarification | Retain dormant; direct-literal polish can be scoped by its language owner, but no paired-form/human-review experiment is promoted without a contested concrete design and evaluation |

The appraisal's second-consumer and independent-guarantee recommendations now
have concrete `wc`/`longest_line` witnesses. They do not justify a program
database, tracing runtime, proof backend, package ecosystem or new dependency.
The MOD-08 anonymous unclassified probe and inherited evidence omissions stay
with their existing owners; no missing predicate or historical host receipt
gains invented acceptance credit.

Phase 42 is the next planned action after the canonical Phase 41 verdict.
This invocation stops before transition/execution (`--no-transition`); no
remote action is authorized by a local passing receipt.

## Local tracking reconciliation

The original requirement bullets bolded ID and title together, so the SDK
updated the traceability rows while leaving five checkboxes unchecked. Only
the five current IDs were normalized to the SDK's supported Markdown shape.
Because an already-Complete row prevents this SDK from writing its checkbox,
the five rows were temporarily returned to Pending and then reconciled by
`requirements.mark-complete` after all sibling summaries and fresh receipts
were confirmed. The canonical call reports all ten surfaces applied. No SDK
code, archived requirement or acceptance criterion was changed.

Focused regression gate: predecessor roots from 15 actual test files were
re-executed inside the 12 fixed task groups; current receipt validation passes.
The generic `go test ./...` fallback is excluded by the approved bounded
validation scope. This gate claims those exact roots only. Full/race and
final hosted acceptance remain Phase 42 work. The maturity census and inert-
guard control also passed after updating the current corpus to 173 programs
and 5,752 lines.
