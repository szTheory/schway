---
phase: 38-milestone-receipts
plan: "02"
checkpoint: blocking-human
authorization: pending
observed_at: "2026-10-17T08:11:59.227541+00:00"
freeze_sha: cdd959fd77ce285c5770172c51e1530ead9968de
codedigest: 9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3
repository: szTheory/schway
destination_ref: refs/heads/phase26-validation
---

# Replacement actual-freeze remote proposal

No approval or remote action exists for this replacement. The old user response “yes” authorized24cfc634 only; that push/dispatch was executed and run38991888297/1 failed. Its consumed approval and exact original records remain in38-FAILED-FREEZE-24cfc634. Discussion delegation and auto-advance do not authorize this new SHA.

| Field | Exact proposed value |
|---|---|
| Repository / remote | szTheory/schway / https://github.com/szTheory/schway.git |
| Live old remote tip | 24cfc63461f9438a275e405c264688d7cb032dd8 |
| New tip / actual freeze | cdd959fd77ce285c5770172c51e1530ead9968de |
| Codedigest | 9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3 |
| Destination | refs/heads/phase26-validation |
| Push scope | Non-force fast-forward;47 newly reachable commits;106 all-parent changed paths;106 net paths |
| Workflow | .github/workflows/ci.yml; active ID369735719 |
| Inputs | record_validation_corpus=false; phase26_focused=false; spike008_strict=false |
| Retry | At most one diagnosed transient infrastructure retry at this identical freeze; no deterministic-failure retry |

Complete ordered commit IDs, all-parent/net path lists, live read-only observation timestamp and source-equivalence proof are in [38-PUSH-SCOPE.json](38-PUSH-SCOPE.json). GitHub repository/workflow metadata was read through authenticated gh; the branch tip was read with git ls-remote. The committed protected config is unchanged throughout the new history and is byte-identical to the old remote tree. Current uncommitted config, lock/cache, private sibling and planning descendants after the freeze are excluded from the push. These are scoped path/source observations, not a new secret-scanner attestation.

The actual freeze contains validated preparation and current verification reports. Its code equals inspected/executed ca5f78a4; planning-only descendants bind exact preparation markers/hashes. The producer inventory is693events/17roots/106cases, preserving39M006rows. Current bounded closure and independent gates pass; four partial parent scopes and expensive/full/race/producer lanes remain hosted. EVD-17 stays Pending until one successful complete same-attempt two-host run and final copied-byte/actual-descendant binding.

## Proposed commands

```sh
git push origin cdd959fd77ce285c5770172c51e1530ead9968de:refs/heads/phase26-validation
gh workflow run ci.yml --repo szTheory/schway --ref phase26-validation -f record_validation_corpus=false -f phase26_focused=false -f spike008_strict=false
```

After explicit approval, recheck freeze preflight, protected config, live old tip and unchanged scope before pushing. Immediately before dispatch require the selected ref equals the full freeze SHA. Correlate one new authenticated workflow_dispatch run using workflow/ref/head/time and a prior run-ID snapshot; reject ambiguous selection. Observe all four required jobs, both full/race check steps and the two same-attempt artifact IDs/archive digests/log identities. A deterministic failure ends the attempt and source fixes require fresh audit/freeze/approval. One wholly complete successful attempt is required; never mix hosts/jobs across attempts.

## Authority boundary

38-02-PLAN.md declares gate="blocking-human" and says “This gate cannot be auto-approved.” The gsd-execute-phase SKILL.md requires “Preserve all workflow gates (wave execution, checkpoint handling, verification, state updates, routing).” The proposal is concrete and reviewable before approval. No subjective test or command execution is delegated to the user. Silence, readiness checks, prior discussion and consumed approval do not grant this replacement action.

## Approval record

Pending. No response or timestamp is inferred. Only an actual user response to this precise proposal may authorize the writes.
