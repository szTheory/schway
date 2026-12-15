---
run_id: 49581917407
commit: 1ca4f01edf3f7eb784471d0f2237e1da0906e179
---

# Phase 43 shard equivalence

Run: https://github.com/szTheory/schway/actions/runs/49581917407 (workflow_dispatch of ci.yml on phase26-validation with shard_reference=true). The run head sha equals the pushed commit above.

Jobs: all 8 checks legs, both current evidence aggregates and all 4 unsharded reference jobs succeeded. Shard completeness failed, as required, with only `unlisted_skip` reasons: 63 on linux (test and race each) and 59 on macos (test and race each), because the allowlists were still empty. No other reason appeared.

Comparison of the unsharded reference events with the sharded events, rerun locally on the downloaded artifacts with the committed allowlists:

| Pair | Entries | Skips | Compare verdict |
| --- | --- | --- | --- |
| linux test | 8654 | 63 | `shard compare: status=pass` |
| linux race | 8654 | 63 | `shard compare: status=pass` |
| macos test | 8654 | 59 | `shard compare: status=pass` |
| macos race | 8654 | 59 | `shard compare: status=pass` |

`check-go-shards.sh all` with the committed allowlists at this commit: status=pass for all four pairs (tests=695, packages=32).

Allowlists: `scripts/ci/expected-skips-linux.txt` has 63 entries in 6 reason groups; `scripts/ci/expected-skips-macos.txt` has 59 entries in 7 reason groups. Test and race skip sets are identical on each host, so no entry carries a mode word.

The temporary reference job and the shard_reference input were then removed from ci.yml.
