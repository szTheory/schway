---
phase: 38-milestone-receipts
plan: "02"
status: failed_deterministic
run_id: 39177462726
attempt: 1
freeze_sha: cdd959fd77ce285c5770172c51e1530ead9968de
retry_used: 0
---

# Replacement hosted observation — deterministic failure

The actual user response “yes i approve” authorized the exact replacement proposal: 47 commits, 106 all-parent/net paths, non-force push from24cfc63461f9438a275e405c264688d7cb032dd8 to cdd959fd77ce285c5770172c51e1530ead9968de on refs/heads/phase26-validation, followed by ci.yml with record_validation_corpus=false, phase26_focused=false and spike008_strict=false. Approval recording time was2026-10-18T23:39:30.690894+00:00 (not an inferred message timestamp). The push succeeded. Immediately before dispatch git ls-remote independently identified the full freeze. The dispatch command succeeded at2026-10-18T23:39:55.866789+00:00 and returned [run39177462726](https://github.com/szTheory/schway/actions/runs/39177462726), attempt1.

The bounded pre-dispatch query for this workflow/event/branch on2026-10-18 returned zero runs. Exactly one new run matched repository, workflow369735719, workflow_dispatch, branch, source and creation time. Authenticated GET run metadata independently confirmed full head_sha equality. Attempt-specific jobs were retrieved with per_page=100/page1; total_count6 equals all6returned records. All four required jobs failed; the two optional jobs were properly skipped. Both checks failed at go vet ./... because internal/compiler/interp/interp_phase37_test.go:9 imports os/exec without use. Build/full/race did not execute. Both aggregates failed scripts/verify-phase32.sh M007 with unexpected test event TestPhase37PublicFileMatrix/empty/crc32 in crc-public, followed by control_inventory_failed. These are deterministic source/inventory failures, so no same-freeze retry or redispatch was used or permitted.

Exactly two attempt-named M007 archives were downloaded by authenticated artifact ID. The bounded artifact endpoint returned6/6records; only the two exact full-SHA/run/attempt names were accepted. Each archive's SHA256 and compressed length matched the API, and bounded ZIP inspection found exactly the expected regular log member. Raw bytes were read without path extraction and retained unmodified. ARTIFACTS.json records API/archive and independent log hashes/counts. OBSERVATION.json records terminal jobs/steps. FAILURE-INDEX.json retains relevant job error lines and hashes; complete job logs remain private under /tmp/schway-phase38-39177462726-1 because setup/environment data is irrelevant to durable evidence. dispatch-provenance.json records the bounded snapshot, exact command and independent authenticated run projection.

These failed raw logs, original freeze, consumed authorization, scope and observations are immutable history in38-FAILED-FREEZE-cdd959fd. They cannot satisfy EVD-17, bind final receipts or mix with future attempts. The earlier24cfc634 failure remains separately preserved. EVD-17 stays unchecked/Pending and Plan03 has not started. No successful run schema or final acceptance was manufactured.

Plan01 is reopened for the unused test import and exact intermediate-event inventory correction, with bounded regressions, actual source-bound review/security/freshness/audit and a new freeze-specific remote checkpoint. No compiler semantic change, new dependency or same-source deterministic retry is authorized.

API semantics were checked against official [attempt-specific jobs](https://docs.github.com/en/rest/actions/workflow-jobs#list-jobs-for-a-workflow-run-attempt), [workflow runs](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run), and [artifact downloads](https://docs.github.com/en/rest/actions/artifacts#download-an-artifact). Authentication comes from actual gh API observations; byte-consistency gates alone cannot establish hosted origin.
