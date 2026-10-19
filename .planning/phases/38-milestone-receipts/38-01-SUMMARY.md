---
phase: 38-milestone-receipts
plan: "01"
subsystem: milestone-evidence
tags: [go, c17, receipts, git-freeze, github-actions, fail-closed]
requires:
  - phase: 37.1
    provides: Verified terminal-outcome closure and all completed M007 programs
provides:
  - Opt-in complete M007 producer with exact manifest event accounting
  - Freeze/run/final source and evidence consistency gates
  - Independent reviewed and audited actual freeze for the explicit remote checkpoint
affects: [38-02-hosted-run, 38-03-planning-only-ingest, M007-audit]
actuals:
  tokens: 196189
  tasks: 3
  commits: 17
plan_head_before: d8cccd4a3aedae454ae53f5623314d5909bd9058
plan_head_after: a93610650d5c21ddfd4a40082bbbe6ee3720dee1
tech-stack:
  added: []
  patterns: [lossless Go JSON event inventory, all-parent Git path guards, source-equivalent preparation records]
key-files:
  created:
    - scripts/check-milestone-binding.sh
    - testdata/receipts/M007.manifest
    - internal/compiler/session/session_phase38_receipts_test.go
    - .planning/phases/38-milestone-receipts/38-FREEZE.json
  modified:
    - scripts/verify-phase32.sh
    - .github/workflows/ci.yml
    - .planning/M007-MILESTONE-AUDIT.md
    - .planning/phases/38-milestone-receipts/38-VALIDATION.md
key-decisions:
  - Preserve all 39 M006 rows and the no-argument producer; M007 is opt-in.
  - Require exact package and test event reachability; synthetic gates do not establish hosted provenance.
  - Capture the actual workspace config baseline in freeze data and protect its bytes, index and committed history.
  - Implement final candidate and all-parent history checks before the planning-only ingest plan.
  - Bind source-equivalent planning preparation to the actual freeze while crediting real review and execution revisions.
patterns-established:
  - Preparation JSON hashes actual bounded regular record bytes with one source/disposition marker after frontmatter.
  - Final mode resolves actual candidate HEAD and rejects non-planning ingest history and working-tree paths.
requirements-completed: []
coverage:
  - id: D1
    description: The bounded public CRC interpreter/native tracer exercises the producer and refuses incomplete evidence.
    verification:
      - kind: integration
        ref: "internal/compiler/session:TestPhase38ReceiptTracer"
        status: pass
    human_judgment: false
  - id: D2
    description: The finite M007 manifest preserves inherited cases and connects exact process and structured witnesses to required Go events.
    verification:
      - kind: integration
        ref: "internal/compiler/session:TestPhase38ManifestConsumerBindings,TestPhase38ProducerInventoryControls"
        status: pass
    human_judgment: false
  - id: D3
    description: Real binding, history/worktree and CI controls reject altered bytes, partial identities, config inclusion, merge-only changes and invalid final candidates.
    verification:
      - kind: integration
        ref: "internal/compiler/session:TestPhase38BindingControls,TestPhase38FreezeWorktreeControls,TestPhase38FinalCandidateControls,TestPhase38FreezeCommitConfigControls,TestPhase38WorkflowFailureControls"
        status: pass
    human_judgment: false
  - id: D4
    description: The actual independently reviewed and audited preparation freeze passes source/config/record consistency checks.
    verification:
      - kind: other
        ref: "sh scripts/check-milestone-binding.sh freeze .planning/phases/38-milestone-receipts/38-FREEZE.json"
        status: pass
    human_judgment: false
duration: 110min
completed: 2026-10-17
status: complete
---

# Phase38 Plan01 — reviewed receipt preparation and actual freeze

The complete M007 receipt path and its refusal controls are committed, independently reviewed and audited, and bound to actual freeze `24cfc63461f9438a275e405c264688d7cb032dd8` with codedigest `f21194d7244778ac073269734e0103a6e1e0f6c59335e84305176401b465aadf`. EVD-17 remains Pending; this plan does not claim a hosted run or final binding.

## Accomplishments

- The opt-in producer preserves the original M006 branch and all39 inherited case rows. M007 requires106 process rows (39 inherited,52CRC,15helper),17 control roots,480 exact events and119 reached bindings. Structured helper/bitwise witnesses remain structured. Full optimization matrices and scoped terminal controls are named, without expanding older programs into a new matrix.
- Go JSON package lifecycle and every named test event must run/pass exactly once; missing/skipped/partial/duplicate/wrong-package evidence refuses. Lossless event hex avoids false generic unavailable sentinels while retaining exact raw JSON bytes. CI pipefail, exact attempt artifact names, always-upload and missing-file error preserve failures.
- Strict bounded metadata, real preparation hashes/markers, exact source/run/attempt/job/artifact/log identities, explicit workspace-config data and all-parent Git path guards protect freeze/run/final. Actual final HEAD and valid ingest-base ancestry are required; source/nonplanning/config histories, even merge-only or restored, refuse.
- Independent code review is clear and security is SECURED7/7 at06e72dda. Phase33 freshness passes60/60; all six implemented phases remain canonically fresh. The new three-source milestone audit satisfies18/19 requirements with EVD-17 alone pending and no additional implementation blocker. A planning metadata commit with validated38documentation became the actual freeze; source-equivalence rebinding explicitly preserves the true review/test revisions.

## Task commits

1. Tracer RED3188cc46 and implementation916e85cc; finite inventoryc2da3cf1.
2. Review remediation6e827de2/02cfd716, wrong-package controls0d5d5144, explicit config/final mode47500361/88b11413/efff39f9, all-parent historyef935deb/991abac4, freeze-commit config87e1a6d9/06e72dda.
3. Reconciled preparation/audit24cfc634 (actual freeze); source-equivalent freeze/scope recorda9361065. Earlier blocked review/security bytes and phase-verifier snapshots remain in named history files.

## Verification and evidence limits

The bounded CRC tracer and inventory/CI/generic-gate unions passed at their recorded revisions. Latest executor freeze/final union passed in12.991s at06e72dda; independent code/security reviewers each ran only TestPhase38FreezeCommitConfigControls, security1.623s. Phase33's final refresh ran that root in2.277s with no fail/skip and canonical v3 fingerprint2a98572600537ac49b37a2d5ae4ab808859e3cc5484bb9f5c60797bf6d6b5310. Preceding51-event bounded union18.985s at991abac4 is historical. All old/current execution revisions are explicit in VALIDATION and33-38-REFRESH-RUN.json. Six documentation/groundedness guards passed in2.118s after reconciliation. Freeze preflight passed at the actual committed freeze and again at planning descendanta9361065.

No full local suite, full/race lane, complete producer, broad native matrix, capture-pressure test or hosted action was run for this preparation. The audit performed source inspection and joins only. Generic gates prove supplied-byte consistency; later authenticated GitHub observations establish provenance. Elapsed duration above is wall-clock plan work, not a measured generate/verify/run feedback distribution. actuals excludes this summary's own metadata commit.

## Deviations and findings

Review-driven correctness/portability repairs stayed in the same narrow checker/test slice. Reached red controls caught package lifecycle/inventory drift, count accounting, missing real preparation-byte checks, numeric/boolean identity aliases, missing attempt IDs, a nonportable config constant, an unfinished final gate, config commit/restore, merge-only history and config inclusion in the freeze commit. All are fixed without waived findings. Plan03 explicitly refreshes preparation-file SHA links when its planning-only validation metadata changes, retaining original committed bytes and fixed freeze/source/authority identity; no future source extension is needed.

## Next owner and blockers

Plan02 must present the actual freeze-specific blocking-human checkpoint. Live read-only inspection sees old tip `9f8f878fc5328f953eac6ed04a716478ae986fab`, 515 reachable commits and 1238 changed history paths for a non-force fast-forward of refs/heads/phase26-validation to the freeze. Full commit/path inventory is38-PUSH-SCOPE.json. No sibling private checkout or credential-file path is included; original workspace config bytes, local lock/cache and post-freeze planning descendants are excluded from the proposed push. No remote write has occurred. Plan03 alone may complete EVD-17 after one successful same-attempt two-host run and durable copied-byte/final-descendant gates.

The living documents and38CONTEXT retain the complete next-capability table and named z1g/trz/z1s dormant dispositions. No language/backend/dependency/next-milestone requirement was promoted.

## Replacement-freeze preparation — 2026-10-17

The original24cfc634 preparation, approval and subsequent failed run38991888297/1 above are historical; all four required jobs failed and race did not run. Their original records are retained in38-FAILED-FREEZE-24cfc634. They cannot authorize or bind the replacement.

Inventory correction2e04ba8d added213 omitted event names (693total,17roots,106processrows,39inheritedrowsunchanged). Phase37.2 completed its finite regression closure, independent26/26verification and fresh18/19audit. Additional pre-freeze review found the old missing-Go PATH assumption and a macOS-only expected producer label; ca5f78a40eb7640b016a8f0a040044f3c1377171 corrects only that test wrapper, retaining the private unavailable-Go refusal and exact supported-host check. Current codedigest is9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3.

The bounded producer/protocol selector passed9names/40events; all24fixed closure captures were freshly rerun with198run/pass observations and958events, no failures/skips/stderr. The finite Node gate passes46controls and its actual ledger join passes after independent source-bound review/security and a fresh incremental integration/milestone audit. Security clears7/7preparation and19/19closure threats. All seven implemented phase reports are canonically passed after same-set independent freshness reconciliation. Details and evidence limits are in current VALIDATION, reviews/security, M007audit and the ledger; no prior broad/hosted/native receipt is relabeled current.

The actual replacement freeze is the committed preparation revision selected after this reconciliation and recorded in38-FREEZE.json; planning-only descendants bind its preparation markers/hashes and complete scoped remote proposal. Live repository/ref/workflow identity and all-parent push inventory must be reobserved for that exact SHA. New actual-SHA approval is still required. Four partial parent scopes plus expensive native/mutation/full/race/complete-producer checks remain hosted Phase38 work. EVD-17 remains Pending and requirements-completed stays empty.

## Corrective hosted preparation — 2026-10-19

Approved cdd959fd77ce285c5770172c51e1530ead9968de/run39177462726/1 failed deterministically: both checks stopped at unused interp-test os/exec during vet (build/full/race did not execute), and both M007 aggregates rejected omitted CRC intermediate events. Exact authenticated artifact/archive/log identities are retained in38-FAILED-FREEZE-cdd959fd alongside the separate24cfc634history; no retry or mix-and-match evidence is accepted. Approval is consumed.

Current code source bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24, codedigest 860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b, removes the unused import and corrects the inventory to797events across17control roots, preserving106cases/119reached/39inherited/10structured. Independent review found12phantom direct-NUL prefixes in the initial809event attempt; commit51ca0bdd preserves that finding. A reached RED rejects invented ancestors and independently compares actual NUL GoJSON events; the corrected797manifest passes. All104new entries are real nested parents; compound names remain atomic. This is test/inventory correction, with no production semantic, producer/gate/workflow, fixture-answer or dependency change.

Current committed-source bounded selector combines ManifestConsumerBindings and only ProducerInventoryControls/go-unavailable,go-available,inventory-protocol-controls:10names/44events,19.015s,0fail/skip/stderr; raw /tmp/schway-phase38-final-manifest-protocol.jsonl SHA2567306f57b3fa09b48627ad7767e8902bd8740caefd6c2919673d0582305a6b623. Root8-name interp capture and5-name empty/crc32 paired-engine capture atdc3 retain unchanged target source; the earlier one-engine narrowing failed parent parity and is historical, superseded by the paired check. Reviewer additionally executed exact NUL row:10names/44events,0fail/skip/stderr. Parent24trusted fixed captures were freshly reexecuted atbb42:198selected run/pass pairs,958JSONevents,42,747ms summed child elapsed; raw bytes are embedded in the ledger. Node46/46passed,0failed/skipped,40,778.983959ms. These durations are observations, not cold/warm whole-loop distributions.

Independent corrective review is clear, security closes7/7preparation and19/19closure dispositions, and integration closes INT-02 while retaining7wiredseams/5productflows. New audit/report hash join, canonical metadata freshness and actual freeze must finish before a new concrete remote checkpoint. Full/race/fullproducer/nativeopt/mutationparents/capturepressure were not run locally; never transfer historical checks to this source. EVD-17 remains Pending and Plan03 has not started. Plan02's dated contained-path staging clarification supersedes its non-executable /tmp checker example without altering source path acceptance.

## Terminal hosted correction — 2026-10-19

Approved freeze93f80a43e57ce505209f5805d822ce40bdaad018/run39181251608/1 failed allfourrequired jobs. Both hosts passed vet/build; Linux full suite failed emitter inventory plus three reconciliation/groundedness roots, macOS failed only emitter inventory. Neither race ran. Both aggregates passed the first15of17controls then rejected missing TestPhase371NoCallScalarDefectNativeConformance/O0. Exact authenticated metadata/artifact/raw-log identities are sealed under38-FAILED-FREEZE-93f80a43 at545c96e8, separately from two older failures. Approval consumed; no deterministic retry.

Actual source 83dc33cfbe469e770b30f679b946409f32776b81, digest 0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3, adds exactlythree real no-call native lane events (O0/O3/O3-LTO), a bounded actual O0 source-GoJSON comparison with exact lane multiplicity, and eleven emitter registry line coordinates. Inventory800events/97phase371-cgen/361crc-public preserves17root declarations/106cases/119reached/39inherited/10structured. Registry127entries keeps identical identities/order/classifications/witnesses. Two active37.2documents correct nonexecutable command notation, preserving selected tests and historical claims. No production semantic, workflow, producer/binder/gate, classifier/debt/frontier/floor/golden/fixture-answer or dependency change.

Reached RED rejects old root-only O0 projection; intermediate GREEN1root/8events/7.632s. Registry/document guards against working bytes later committed83dc passed15roots/72run-pass names/1833events in2.717s. At actual committed83dc, manifest and only bounded producer protocol children passed10names/44events in11.708s; /tmp/schway-phase38-terminal-manifest-protocol.jsonl SHA2564fc4d29cfa05c7efd210022e65c5eb08419a8b4c629b2edd32ac38a7d169585b. All24fixed captures freshly executed at83dc,54inputs,198names/958events/27,621ms summed child elapsed, no fail/skip/stderr; current ledger retains raw bytes. Finite Node suite46passed/0failed/skipped,26,653.671125ms. Individual times are not distributions. Four partial parents and full/race/wholeproducer/nativeoptimization/mutation/pressure remain hosted, never run locally.

Independent current review PASS/0open; security SECURED7preparation/19closure; integration no new blocker/warning and7wiredseams/5flows. Audit/report hash/fingerprint/new actual freeze joins follow these independent results; EVD-17 remains Pending and Plan03unstarted. Prior receipts retain actual source and attribution. No current-source remote write is authorized.

## Complete C-generation tree correction — 2026-10-19

Run39195111181/1 at approved5e0cd0ee deterministically failed both M007 aggregates: phase371-cgen declared97names, source has94. The three extra CountedDefectReasonBytes/O0,O3,O3-LTO declarations were phantom direct children; actual lanes nest under witness/reason. Both hosted full suites passed and race jobs remain running at this preparation observation; complete terminal outcomes are recorded separately when available. Approval is consumed; no retry or changed-source remote action is authorized. EVD-17remainsPending and Plan03unstarted.

Current actual source7a5761040850e085c4a783396eb624db240f5bf9, codedigest096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a, removes only those3manifest rows and adds an independent closed94-name C-generation oracle, phantom/missing-subtree/duplicate controls, and a selected actual counted-reason witness/reason/O0 nesting comparison. Existing NUL/no-call source joins and final32-name session join remain. Inventory797events/94phase371-cgen/361crc-public;17control declarations/106cases/119reached/39inherited/10structured preserved. Independent source audit enumerates Counted77+NoCall4+ScalarExplicit13, no remaining extra/missing/duplicate names; first15hostedcontrols cover671exact names perhost and lastsession source contract32matches. No production semantics, producer/binder/gate/workflow, fixture/golden, registry/classifier/debt/frontier/floor or dependency changes.

Reached RED at entry6a7749ca2c5e72718ac3b279184e0274e17a9010 with test bytes subsequently committedcb052ae1 identifies exactlyall3phantoms:1root/9events,1806ms; retained /tmp/schway-phase38-phantom-tree-red.jsonl SHA2567da4225248944768938817dcf8971dfd647e03f6d0ec8fe7ffe3bdeead58841d. GREEN against bytes subsequently committed7a576104:1root/8events,10338ms; /tmp/schway-phase38-phantom-tree-green.jsonl SHA25633acb82d4adc91996bd5ada73bb5aac0559d9e77ffbe5f78e5eacc4292dea779. At committed7a576104, manifest plus bounded producer protocol passes10names/44events,15156ms; raw /tmp/schway-phase38-closed-tree-protocol.jsonl SHA256cf7a713e367a10baf0b87b134fe5c2bd1162200e39e35ea203647addcb880dfb. All24fixed captures freshly executed atthis committedsource,198run/pass names/958events/54inputs,32479ms summed child elapsed, no fail/skip/stderr. Finite Node controls46pass,0fail/skip,31086.48525ms. These times are observations, not distributions. Selected Counted projection also runs its unconditional sanitizer/application code; it does not execute the94-name matrix. Whole producer/nativeoptimization/full/race claims remain hosted and source-bound. New report/audit/hash/fingerprint/freeze joins follow independent review.
