# Failed hosted evidence run for freeze 475c0095

- Freeze SHA: `475c009596afad085cf0998f39ab8934f4cbd276`
- Codedigest: `7f224776531b89eaba53015bd3e5108238616385a7f98e522ee9de83c9f4726f`
- Run `49430534707`, attempt 1, `workflow_dispatch` on `phase26-validation`: failure.
- EVD-18 stays pending. No job was re-run. No artifact from this run is evidence.

The push and the dispatch were run by the agent after the developer approved
both ("go for it"). Plan 42-02 reserves those actions for the developer.

## Job results

| Job | Id | Result |
| --- | --- | --- |
| checks (ubuntu-latest) | 152154214798 | success |
| checks (macos-latest) | 152154214900 | failure |
| current evidence aggregate (ubuntu-latest) | 152154214746 | failure |
| current evidence aggregate (macos-latest) | 152154214431 | failure |

The `main` run `49430515853` from the same push passed.

## Diagnosis

1. Data race, reported by the race detector in three jobs. It depends on
   scheduling: `checks (ubuntu-latest)` ran the same race suite and passed. The
   Phase 40 subtest `concurrent-independent-file-runs` runs two file
   applications at once, and `corevalidate.Validate` wrote a package-level test
   witness on every call. It was introduced in Phase 40. The message of commit
   085b4a8b also says the interpreter's file entry check raced. It did not: that
   function has only test callers, and the failed logs show only the
   `corevalidate` writes. Making its counter atomic is harmless. Phase 40 verification ran the subtest without
   the race detector, and the full race suite had not been run on this source.
2. Timeout, in `checks (macos-latest)`. The `session` package exceeded the
   20 minute per-package limit under the race detector. The same package took
   1195 seconds in the macOS aggregate, which is 5 seconds under the limit.

## Correction

Both are source defects, not infrastructure faults, so no transient re-run
applies. The correction needs a source change, a new plan 01 rehearsal, a new freeze and a new developer
checkpoint.

`failed-steps.log` is the output of the failed steps as returned by `gh`.
