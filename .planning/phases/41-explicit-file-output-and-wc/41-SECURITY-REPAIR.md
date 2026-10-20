# Phase 41 security repair record

Date: 2026-10-20. Scope: close T-41-11's missing Unit physical-release
negative controls and T-41-15's native-signal/public-exit wording gap. This
record supplements the security draft; it does not claim the independent
security re-audit or change the canonical register.

## T-41-11 — physical cleanup mutants

`TestPhase41UnitFilePhysicalCleanup` now uses one pure
`phase41PhysicalAcceptance` predicate for faithful observations and both
corrupted generated-C observations. The predicate checks the logical result
and the independent adapter receipt/order. Each mutant is compiled from the
admitted Unit application, run before a faithful baseline is repeated, and
must preserve the semantic output/exit tuple while failing physical
acceptance. The generated semantic event calls remain unchanged.

Both controls run successful acquisition with `a b LF` for the normal
`1 2 4 LF` output and for the admitted output-cap failure. The faithful
baseline in both cases is exit 0 / `1 2 4 LF` / empty stderr, or exit 65 /
`1 2 ` / `schway: application output limit exceeded LF`; both show order
`ACFO` and receipt allocations=1, frees=1, bytes_read=4, opens=1, closes=1.

The compiled `physical-missing-free-mutant-reached` removes the actual paired
`schway_file_bytes_release(owner)` call. On success and cap failure it retains
the same respective logical tuple but observes order `ACO` and receipt
allocations=1, frees=0, bytes_read=4, opens=1, closes=1. The compiled
`physical-release-after-output-mutant-reached` moves that actual release after
the output operations. Its successful run retains the normal tuple and has
order `ACOF` with one free; on cap failure the output exit occurs first and
the actual observation is `ACO` with zero frees. The shared acceptance
predicate rejects each corrupted physical observation. These controls assert
only the admitted success and output-cap failure paths; they do not promise a
general unwinder or cleanup for arbitrary abort-like defects.

## T-41-15 — signal boundary wording

The guide now states that the direct native child terminates by SIGPIPE under
the default disposition, while the tested Go 1.24 public CLI resets inherited
ignored SIGPIPE and exits normally with status 141 and no new application
diagnostic. The existing direct ignored-disposition EPIPE/status-3 diagnostic
and capture-wrapper 125 distinction remain. The added
`signal-status-conflation-control` replaces the correct public-exit statement
with the former “terminate by signal 13 (status 141)” wording and requires the
guide validator to reject it. No production signal handling changed. Phase 42
still owns confirmation on both hosts.

## Current verification

The exact fixed groups were rerun after the final source edit. All receipts
below report `status: pass`, `go_exit_code: 0`, and exact expected/completed
test inventories. Their source hashes bind the modified tests, README and
inventory to these runs.

`bash scripts/verify-phase41.sh 41-03-02` — 55 exact completed subjects in
four package receipts:

| Receipt | Exact package command | Subjects | Raw-log SHA-256 |
| --- | --- | ---: | --- |
| `/tmp/schway-phase41-41-03-02.zliYfd/receipt-1.json` | `GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout 55s -run '^(TestPhase41UnitFileSinkTransportControls)$' ./internal/compiler/interp` | 6/6 | `8d6c99bc383db72c7849b767ad7b33c7da018ddcbad6610161f1852ca7af28c3` |
| `/tmp/schway-phase41-41-03-02.zliYfd/receipt-2.json` | `GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout 165s -run '^(TestPhase41GeneratedCWriteAndFlushFailures)$' ./internal/compiler/cgen` | 7/7 | `b3401d26ad80460e6473b89c4750b0971af0a3c845241871b92686cf96cf048f` |
| `/tmp/schway-phase41-41-03-02.zliYfd/receipt-3.json` | `GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout 165s -run '^(TestPhase41UnitFilePhysicalCleanup|TestPhase41UnitFileBrokenPipeOutcomes|TestPhase40SharedScanPhysicalCleanup)$' ./internal/compiler/native` | 29/29 | `5f9c6befa9fe7fc66bb9b8bb4ce6587fb9c4e8787c172fe331103faff8c02274` |
| `/tmp/schway-phase41-41-03-02.zliYfd/receipt-4.json` | `GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout 55s -run '^(TestPhase41UnitFilePublicOutcomes)$' ./cmd/schway` | 13/13 | `b93ec803c6002d0cd055367a83e281f2394225d84478020f1fdf573f67a34671` |

`bash scripts/verify-phase41.sh 41-04-03` — 34/34 exact completed subjects;
receipt `/tmp/schway-phase41-41-04-03.DzQI2j/receipt.json`, command
`GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout 165s -run '^(TestPhase41WCCleanCheckoutGuide|TestPhase37GuideCleanCheckout)$' ./cmd/schway`, raw-log SHA-256
`4a07ccd86e35debad468430fd57afed451b9ae9dfcb43b2d28e807279d7b1a74`.

The guide group had one earlier retained failed attempt at
`/tmp/schway-phase41-41-04-03.lLNkEh/receipt.json` (raw log SHA-256
`e8373b549515b68dafd6faf9f009e17fa118639196ffd2afde5e5a39f7ad07e7`). The
new control initially mutated a raw phrase that crossed a README line wrap,
so it did not alter the validator input. The control now mutates the same
whitespace-normalized text that the validator checks; the final fixed-group
receipt above passes it. The failed attempt remains unchanged for audit.

Source identities from the final receipts: native test
`b8166e6fc446d0e75c5ee62134e01919e17085db`; guide test
`a3ceaddceed62d384355da3286436212c49fbe50`; README
`521e3b4c1b2eb60a2844621cd338ee5f2d6de930`; required-subject inventory
`89c284b14928f55aefd58b89ba51e039afb4424b`.

## Evidence limits

These are the current bounded local fixed-group runs only. They are not final
macOS/Linux host confirmation, full-suite evidence, an arbitrary interruption
cleanup guarantee, or a change to the pre-release defect exception. The
historical 41-03/41-04 receipts and the failed guide attempt were not rewritten.
