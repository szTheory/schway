---
phase: 42-final-source-evidence
run_id: 49445076540
attempt: 1
freeze_sha: edb5109e03e4a61802e1e977b91160425060897a
codedigest: 4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472
---

# M008 final-source receipt

EVD-18 is complete. Binder `final` mode passed on
`98e123f51286191f5dc155c4326d061ebb197920`, the commit that retained these
bytes, before the requirement was marked. It is run again after each later
commit; a failure reopens EVD-18.

## Identity

- Freeze: `edb5109e03e4a61802e1e977b91160425060897a`
- Codedigest: `4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472`
- Manifest: `testdata/receipts/M008.manifest`, hash in `42-FREEZE.json`
- Run: `49445076540`, attempt 1; record in `42-HOST-RUN.json`

| Retained log | Bytes | SHA-256 |
| --- | --- | --- |
| 42-HOST-UBUNTU.log | 2978632 | d406be8872d42a695d316beaaeec5f3acefd2cb55479117fe7d37d293a69808e |
| 42-HOST-MACOS.log | 2941059 | e926992a54723a4a2b59c6a1e5155a17afbfd8a4fb8f430afae96ad07bfeecfa |

The logs are the unmodified members of the two artifacts. A scan of the raw
bytes and of the decoded event hex, and a gitleaks pass, found no home path and
no token.

## Source inspection

Read, not executed: the Phase 39 to 41 verification reports, the integration
check, three code reviews and the security check named in the pre-freeze
records.

## Executed results

### Local rehearsal

Recorded in `42-VALIDATION.md`: M006, M007 and M008 passed on macOS arm64 and in
an aarch64 Ubuntu container, with all three two-host gates and binder `run`
mode. It is not hosted evidence.

### Hosted

- All four required jobs succeeded in one attempt, including the full and race
  steps on both hosts. Job ids are in `42-HOST-OBSERVATION.md`.
- Each M008 log reports `cases=148 controls=30` with `status=pass` and a clean
  tree: Linux on x86_64, macOS on arm64, both with Go for their own platform.
- The two-host gate and binder `run` mode passed on the retained bytes.

## Historical M007 evidence

The M007 receipts from run `39305431405` at its own freeze stay as they are.
This run also replayed the M006 and M007 producers, but M008 acceptance rests on
the M008 logs above.

## Residual limits

- Several refused file-route programs get a mislocated or weak message (accepted
  by the developer; the DX-26 override).
- Native `longest_line` does not check its implicit output write.
- Pre-existing gofmt drift.
- On this Mac the Phase 6 gate fails a QLT-02 lane that passes on hosted runners.
- The local Linux rehearsal covers arm64 only.
- Matching bytes show consistency. They are not cryptographic proof of origin.
- M008 case rows are printed from manifest values after their linked tests pass.
  The driver does not observe `longest_line` or `wc` itself.
- Forged identity, loader type-import and syntax refusals run only in the hosted
  test and race steps.
- Test witnesses in four compiler packages, and one `reduce` variable, are not
  synchronized. Nothing calls them concurrently.
- The race fixed for this freeze depends on scheduling. One clean attempt, plus
  20 repeats of the concurrency test, is not a proof of absence.
- A missing input under `--evidence=events` exits 125, not 65.
- The Unit capture validator accepts some forged documents, and the other items
  listed under "Disclosed, not fixed" in `.planning/M008-MILESTONE-AUDIT.md`
  also stand.
- The hosted artifacts expire on 2026-12-29. From then binder `final` refuses
  with `artifact_expired` before it compares any bytes or history, so it stops
  being a usable check. Close the milestone before that date.

No readability or developer feedback-latency improvement in the language or its
tools was measured.
