---
phase: 42-final-source-evidence
run_id: 49445076540
attempt: 1
freeze_sha: edb5109e03e4a61802e1e977b91160425060897a
codedigest: 4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472
---

# Hosted observation

This records what authenticated `gh` reported. The byte checks are in
`42-RECEIPT.md` and are separate from it.

The developer ran the push of `phase26-validation` to the freeze commit and then
the workflow dispatch, with all three boolean inputs false. The dispatch printed
the run URL.

- Run: `49445076540`, attempt 1, `workflow_dispatch`,
  `.github/workflows/ci.yml`, branch `phase26-validation`, head equal to the
  freeze commit. Created 2026-12-15T02:14:30Z, completed with `success`.
- URL: https://github.com/szTheory/schway/actions/runs/49445076540/attempts/1

| Job | Id | Conclusion |
| --- | --- | --- |
| checks (ubuntu-latest) | 152204032901 | success |
| checks (macos-latest) | 152204033355 | success |
| current evidence aggregate (ubuntu-latest) | 152204033235 | success |
| current evidence aggregate (macos-latest) | 152204033401 | success |

In both `checks` jobs the full step and the race step succeeded. The two
optional jobs were skipped and are not success evidence. No job was re-run.

| Artifact | Id | Archive digest | Expires |
| --- | --- | --- | --- |
| phase42 receipt, ubuntu-latest | 16836735258 | sha256:f8f56ba8bda83e06905a7bb310a0c94fc6a736b1b0deab4ec24e478b909fdd39 | 2026-12-29 |
| phase42 receipt, macos-latest | 16837132340 | sha256:7c70403b25bd842b59f486f419f8a1bfc7bd82acc76f3f01caab925af4b427f8 | 2026-12-29 |

Each downloaded archive matched its digest and held exactly one regular member,
named for its host, run and attempt.

## Earlier attempt

Run `49430534707` at freeze `475c0095` failed and supplies no evidence. See
`42-FAILED-FREEZE-475c0095/RECORD.md`.
