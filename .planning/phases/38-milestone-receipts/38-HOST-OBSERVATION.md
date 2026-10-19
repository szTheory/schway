---
phase: 38-milestone-receipts
plan: "02"
status: observing
run_id: 39181251608
attempt: 1
freeze_sha: 93f80a43e57ce505209f5805d822ce40bdaad018
retry_used: 0
---

# Hosted observation — approved corrective freeze

Actual user response “yes” approved precisely10commits/42paths fromcdd959fd77ce285c5770172c51e1530ead9968de to93f80a43e57ce505209f5805d822ce40bdaad018 onrefs/heads/phase26-validation, non-force. Approval was recorded at2026-10-19T00:32:13.731066+00:00, an executor recording time, not an inferred message timestamp. The exact push succeeded. A live git ls-remote immediately before dispatch required full freeze equality. The ci.yml dispatch succeeded with record_validation_corpus=false,phase26_focused=false,spike008_strict=false and returned [run39181251608](https://github.com/szTheory/schway/actions/runs/39181251608), attempt1. Dispatch started2026-10-19T00:32:43.926892+00:00 and finished2026-10-19T00:32:45.251349+00:00; run created2026-10-19T00:32:45Z.

The bounded pre-dispatch run query for this exact workflow/event/branch on2026-10-19 returned zero IDs. Exactly one new run matched source/ref/workflow/time, so selection was unambiguous. An independent authenticated run GET confirmed repositoryszTheory/schway,workflow369735719,path.github/workflows/ci.yml,eventworkflow_dispatch,head_branchphase26-validation,fullhead_sha93f80a43e57ce505209f5805d822ce40bdaad018 andattempt1. Private staging is/tmp/schway-phase38-39181251608-1. dispatch-provenance.json retains the minimal snapshot/command/run projection; OBSERVATION.json retains bounded run and attempt-job projections. No actor/profile/environment fields are retained.

Observation is ongoing. Four required jobs are checked independently; optional false-input jobs may properly skip. Full/race/fullproducer run hosted only. No successful complete attempt or final binding is claimed. A deterministic failure forbids redispatch at this freeze. At most one diagnosed transient infrastructure retry is authorized; none used. Both older deterministic failures remain immutable in38-FAILED-FREEZE-24cfc634 and38-FAILED-FREEZE-cdd959fd. EVD-17 stays Pending; Plan03 has not started.

Artifact retrieval requires exactly the two full-SHA/run/attempt-named M007 artifacts by ID, authenticated archive digest/size verification, bounded single-member inspection without path extraction and unchanged raw byte hashes. After success, bounded repository-contained temporary copies are hash-compared to private originals before the unchanged runchecker; the dated38-02pathclarification preserves its strict path contract. Plan03 alone owns durable filenames and actual ingest_base_sha/current-final binding.

API semantics follow official [attempt-specific jobs](https://docs.github.com/en/rest/actions/workflow-jobs#list-jobs-for-a-workflow-run-attempt), [workflow runs](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run), and [artifact downloads](https://docs.github.com/en/rest/actions/artifacts#download-an-artifact). Actual authenticated API observations establish origin; byte-consistency gates alone do not.
