---
phase: 38-milestone-receipts
plan: "03"
status: copied-evidence-checked
freeze_sha: 1058d299827867b21f7ef0edeeda9f47fa7e5e76
codedigest: 096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a
ingest_base_sha: 9381028a6089adf3ddada05bed0da9e217af1ac4
observed_at: "2026-10-19T19:34:58.392471+00:00"
---

# M007 retained hosted receipt

This receipt retains exact raw M007 bytes from authenticated [GitHub run39305431405, attempt1](https://github.com/szTheory/schway/actions/runs/39305431405/attempts/1). Repository `szTheory/schway`, workflow `.github/workflows/ci.yml` (ID369735719), event `workflow_dispatch`, destination `refs/heads/phase26-validation`, full head `1058d299827867b21f7ef0edeeda9f47fa7e5e76`. Actual human approval, exact9commit/41path non-force push, threefalse dispatch inputs and unique new-run correlation are in38-REMOTE-AUTHORIZATION.md and38-HOST-OBSERVATION.md. No retry was used.

Freeze `1058d299827867b21f7ef0edeeda9f47fa7e5e76`; computed canonical code digest `096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a`; manifest `testdata/receipts/M007.manifest` SHA256 `5a110d3c4c8fa64a7287da2398e685c1b6eb5cdef1080308be5117fdf8a14690`. Ingest entry was actual committed HEAD `9381028a6089adf3ddada05bed0da9e217af1ac4` before any durable-copy edits. Final mode resolves the real candidate HEAD, without a self-referential anticipated final SHA.

## Required hosted conclusions

| Required job | Actual ID | Conclusion | Full / race |
|---|---:|---|---|
| checks (macos-latest) | 118241133425 | success | success / success |
| checks (ubuntu-latest) | 118241133481 | success | success / success |
| current evidence aggregate (macos-latest) | 118241133448 | success | M007 producer and complete aggregate success |
| current evidence aggregate (ubuntu-latest) | 118241133041 | success | M007 producer and complete aggregate success |

Two optional false-input jobs were skipped and are excluded. All required results come from this single run/attempt/full source; none is borrowed from earlier failures. Authenticated API projections establish the observed origin; the local checker separately establishes metadata/byte/source consistency.

## Retained bytes and authenticated artifact identity

### Linux

- Versioned raw path: `.planning/phases/38-milestone-receipts/38-HOST-UBUNTU.log`; 1487714bytes; SHA256 `6a2788122acc64d2f7e56d71498eb76242db5bee53ba5ddfa17e7cb076301ea4`.
- Artifact ID12213746516: `phase38-receipt-ubuntu-latest-1058d299827867b21f7ef0edeeda9f47fa7e5e76-39305431405-1`; authenticated archive 58885bytes, `sha256:b70c33782c93e991bab8da3861a1de704c1d8e5dffb63cf2f8150face4fe93dc`; expiry `2026-11-02T18:52:07Z`.
- Independently downloaded archive hash/size matched the API. Exactlyone bounded unencrypted regular ZIP member `receipt-ubuntu-latest-39305431405-1.log` was read without general extraction. Copied bytes match the private download and temporary stage exactly.
- Actual raw identity: `phase38 host identity host=Linux run_id=39305431405 attempt=1 arch=x86_64 go=linux/amd64 clang_target=x86_64-pc-linux-gnu headsha=1058d299827867b21f7ef0edeeda9f47fa7e5e76 codedigest=096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a tree=clean`.

### macOS

- Versioned raw path: `.planning/phases/38-milestone-receipts/38-HOST-MACOS.log`; 1468211bytes; SHA256 `06c365f249cf1197c58522cdf34d5ec57614103e7d6c7c09d1bbc680b4d4e262`.
- Artifact ID12213811600: `phase38-receipt-macos-latest-1058d299827867b21f7ef0edeeda9f47fa7e5e76-39305431405-1`; authenticated archive 51726bytes, `sha256:36d0b45dab2a2b95db35f1c8cb2e09348948d30cc48503676a5e5d0491fdfd95`; expiry `2026-11-02T18:52:53Z`.
- Independently downloaded archive hash/size matched the API. Exactlyone bounded unencrypted regular ZIP member `receipt-macos-latest-39305431405-1.log` was read without general extraction. Copied bytes match the private download and temporary stage exactly.
- Actual raw identity: `phase38 host identity host=macOS run_id=39305431405 attempt=1 arch=arm64 go=darwin/arm64 clang_target=arm64-apple-darwin25.6.0 headsha=1058d299827867b21f7ef0edeeda9f47fa7e5e76 codedigest=096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a tree=clean`.

## Executed scope and current gates

Each host passed106 process-case rows,119 reached bindings,17 control roots and all797 required Go event names. The exact17 control/package/selectors and case/optimization evidence are retained in the manifest and logs. Named consumers include checksum/adler/fizzbuzz/sum, CRC32 file routes, crc_low, helper_crc_step/helper_importer/helper_inline, public bitwise/helpers, CRC physical-cleanup controls, execution-peer terminal outcomes, the94-name C-generation tree and32-name session tree. Optimization rows cover the named O0/O3/O3-LTO and sanitizer/application consumers only; structured helper/bitwise evidence stays structured.39 inherited case rows remain unchanged.

Run mode passed against hash-equal repository-relative temporary copies. Final mode is run against the exact durable paths after copying, after transition/lifecycle edits, after the actual ingest commit, and after each later report/completion commit. It checks current source digest/worktree, committed all-parent history, freeze/config preservation, ingest-base ancestry/planning-only paths and the retained byte identities. Its emitted full candidate SHA is the actual inspected HEAD at each invocation. EVD-17 remains Pending until the copied-byte/final-drift checks and transition are complete.

## Claim limits and historical evidence

Four failed-freeze archives remain immutable and historical. Their approvals were consumed; their full/race or partial control results do not establish this receipt. Earlier summaries keep requirements-completed: []. Current metadata does not sign GitHub provenance or independently attest a hermetic build, universal language correctness, general physical cleanup, human readability or latency distributions. C/Clang/SDK/runtime and authenticated GitHub remain trusted boundaries. Named physical-cleanup controls support their named consumers only.

The Plan03 descriptor-less scope-transparency prohibition remains **flagged-unverified** for independent final claim review. No mechanical pass or automatic dismissal is invented. No compiler, fixture, test, workflow, script, dependency or protected config is changed during ingest. Only bounded relevant run metadata and the two raw M007 logs are retained; job setup/environment logs stay private.
