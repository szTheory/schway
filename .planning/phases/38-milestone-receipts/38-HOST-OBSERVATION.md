---
phase: 38-milestone-receipts
plan: "02"
status: failed_deterministic
run_id: 38991888297
attempt: 1
freeze_sha: 24cfc63461f9438a275e405c264688d7cb032dd8
retry_used: 0
---

# Hosted observation — failed freeze

The user approved the exact scope with "yes". The non-force push succeeded from9f8f878fc5328f953eac6ed04a716478ae986fab to24cfc63461f9438a275e405c264688d7cb032dd8 on refs/heads/phase26-validation; no main/tag or other ref was written. Immediately before dispatch, git ls-remote confirmed that exact tip. The approved gh workflow run command used all three false inputs and returned [run38991888297](https://github.com/szTheory/schway/actions/runs/38991888297), attempt1. Its authenticated metadata independently matches workflow_dispatch, ci.yml, phase26-validation and the exact freeze SHA. Dispatch started at 2026-10-17T01:40:55.031373+00:00; run created at2026-10-17T01:40:56Z.

A bounded pre-dispatch list contained88 workflow-dispatch run IDs. Exactly one new run matched source/event/ref/time, so selection was unambiguous. Private staged projections are under/tmp/schway-phase38-38991888297-1. API field/key projection avoids actor/profile/environment data. Full/race and complete producer execute hosted only.

Observation is ongoing. No successful complete attempt, artifact verification, binding or EVD-17 completion is claimed. Retry budget remains unused. A deterministic source/gate failure ends this attempt; only a diagnosed transient infrastructure failure may consume the single approved same-freeze retry.

API semantics were checked against official [attempt jobs](https://docs.github.com/en/rest/actions/workflow-jobs#list-jobs-for-a-workflow-run-attempt), [attempt run](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run-attempt), and [artifact](https://docs.github.com/en/rest/actions/artifacts#download-an-artifact) documentation. Subsequent retrieval must use attempt-specific jobs, bounded pagination, by-ID archives and independently checked archive/raw byte identities.

## Deterministic aggregate failure

Both aggregate jobs failed at scripts/verify-phase32.sh M007. Each real job log reports unexpected test event TestPhase32PublicRouteAudit/programs-line-drift in route-audit, followed by control_inventory_failed. The manifest names only the route-audit parent while its unchanged source has nested children. This is a deterministic inventory omission, not infrastructure; no retry or redispatch is permitted for this freeze. The single infrastructure retry remains unused.

Both exact M007 failure artifacts were downloaded by authenticated ID, each archive SHA256 independently matched the API digest, and each contained exactly the expected one log member. Raw failed logs and bounded artifact/run/job projections are retained in38-FAILED-FREEZE-24cfc634. They are failure history and cannot satisfy EVD-17 or mix with future attempts. Other check-job outcomes remain labeled by the observation timestamp until terminal. No final run schema or final binding was manufactured.

Plan01 preparation is reopened for the finite event-inventory correction and a real legacy-root parser regression. Source changes invalidate this freeze for future use and require refreshed review/security/freshness/audit and a new actual-commit remote checkpoint. The user's approval remains valid only for the already executed24cfc634 scope. EVD-17 stays unchecked/Pending.

## Terminal full-suite result and closure routing

The attempt is completed/failure. Both checks jobs failed go test ./...; their race steps did not execute. There are27 distinct failing test roots (27Linux,25macOS). FAILURE-INDEX.json retains exact relevant failure blocks and raw-job-log hashes; OBSERVATION.json records terminal job/step outcomes. These failures span diagnostic/recovery expectations, core-call fixtures/work accounting, historical census/compatibility expectations, generated syntax properties, subprocess bounds, suppression witnesses and clean-checkout Phase38 fixtures. Their classification is not assumed to be test drift; production versus fixture causes require source-grounded triage.

The bounded Phase38 manifest repair is committed in292b592b/2e04ba8d: all17root inventories are accounted,693 exact events, with106process cases and39inherited rows preserved. The focused consumer/producer controls pass in17.5s. It does not resolve the27full-suite failures, and no new freeze is ready.

Phase37.2 is inserted for these prerequisite regression contracts. It owns diagnosis and bounded repairs; canonical requirement ownership and Phase38's locked three-plan receipt sequence remain unchanged. EVD-17 stays Pending, no retry has been used, and approval of24cfc634 cannot authorize a later source SHA.
