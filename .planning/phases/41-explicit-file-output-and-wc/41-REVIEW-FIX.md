# Phase 41 code review fix record

## Fixed Issues

### WR-01: [WARNING] Guide names a nonexistent scanner result type and field

The example guide now calls the scanner result `ScanStats`, names its fields
`lines`, `words`, `bytes`, and `longest_line_bytes`, says that `longest_line`
selects `longest_line_bytes`, and describes the repair projection as
`ScanStats.bytes`. These names match the tracked `record ScanStats` declaration,
the `wc` import and `stats.bytes` projection, and the
`longest_line` `stats.longest_line_bytes` projection.

`phase41WCScannerResultSourceFactsError` uses fixed, independently authored
literal expectations for the declaration, its fields, the imported type and
both entry projections, and verifies those expectations against the tracked
source files. `scanner-result-drift-control` changes the guide back to the
legacy `Stats`, `longest`, and `Stats.bytes` descriptions and requires the
validator to reject each variant. The existing signal wording and
`signal-status-conflation-control` remain in place.

**Commit:** `d0ac17f7` (`docs(41): correct scanner result names in guide`).

**Verification:** `bash scripts/verify-phase41.sh 41-04-03` passed 35/35 exact
subjects, including native clean-checkout execution. The runner's exact command
was:

```text
GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout 165s -run '^(TestPhase41WCCleanCheckoutGuide|TestPhase37GuideCleanCheckout)$' ./cmd/schway
```

Receipt: `/tmp/schway-phase41-41-04-03.ADcRK0/receipt.json` (`status: pass`,
`go_exit_code: 0`). Raw log:
`/tmp/schway-phase41-41-04-03.ADcRK0/__cmd_schway.jsonl`, SHA-256
`6c20b00c14f4be0506e386a0e74a2dd8b8b0a3d755583e81476b283ddd76471a`. The
receipt binds these current source hashes: README
`784c6401e8af6d30bcec4999b59a489f367a302d`; guide test
`f38b2a7f308fe184ce15c986a26c4371386a258c`; required-subject inventory
`cb9b4af2b34b0caea5d9285ff334ded3e2655f79`. Both the scanner-result drift
control and the preserved signal-status conflation control completed with
`pass` terminal events.

No separate pre-fix behavioral RED is claimed. This bounded local group does
not replace the independent review recheck, final dual-host confirmation,
full-suite verification, or any broader portability claim.
