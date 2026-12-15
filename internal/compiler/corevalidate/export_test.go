package corevalidate

import "github.com/szTheory/schway/internal/compiler/core"

// This file is compiled ONLY into test binaries (Go excludes every
// "_test.go" file from a non-test build, so none of these symbols exist in
// the compiled corevalidate library at all -- stronger than D-07-42's
// unexported-at-runtime seams, since production code cannot even reference
// them). It exposes 07-02 Task 3's unexported fault-injection seams
// (forcePeerCallableAlwaysTrue, disableSummaryPeerAtReplayBlocksForTest) to
// the cross-package fault tests in package corevalidate_test, which need
// this package's own peer seams flipped alongside originvalidate's producer
// seams (export_test.go there) in the same bilateral-fault test. Every
// setter returns a restore func; callers MUST defer it immediately.

// SetPeerCallableForceOverrideForTest installs faults 3/5's peer-side
// Callable-always-true seam and returns a restore func.
func SetPeerCallableForceOverrideForTest(force bool) (restore func()) {
	previous := forcePeerCallableAlwaysTrue
	forcePeerCallableAlwaysTrue = force
	return func() { forcePeerCallableAlwaysTrue = previous }
}

// SetDisableSummaryPeerAtReplayBlocksForTest installs fault 2's
// replayBlocks-only peer-wiring-disable seam and returns a restore func.
func SetDisableSummaryPeerAtReplayBlocksForTest(disable bool) (restore func()) {
	previous := disableSummaryPeerAtReplayBlocksForTest
	disableSummaryPeerAtReplayBlocksForTest = disable
	return func() { disableSummaryPeerAtReplayBlocksForTest = previous }
}

// SetDisableCalleeResolutionCheckForTest installs Task 2's (07-03)
// resolves-to-a-declared-function seam and returns a restore func. Callers
// MUST defer the restore immediately -- see the seam's own doc comment.
func SetDisableCalleeResolutionCheckForTest(disable bool) (restore func()) {
	previous := disableCalleeResolutionCheckForTest
	disableCalleeResolutionCheckForTest = disable
	return func() { disableCalleeResolutionCheckForTest = previous }
}

// SetClosureDigestEmptyCalleesForTest installs 07-08 Task 2's own
// empty-callee-pairs fault-injection seam on THIS package's independent
// chained-digest re-derivation and returns a restore func.
func SetClosureDigestEmptyCalleesForTest(force bool) (restore func()) {
	previous := closureDigestEmptyCalleesForTest
	closureDigestEmptyCalleesForTest = force
	return func() { closureDigestEmptyCalleesForTest = previous }
}

// SetClosureDigestDiscoveryOrderForTest installs 07-08 Task 2's own
// discovery-order (non-postorder) fault-injection seam on THIS package's
// independent chained-digest re-derivation and returns a restore func.
func SetClosureDigestDiscoveryOrderForTest(force bool) (restore func()) {
	previous := closureDigestDiscoveryOrderForTest
	closureDigestDiscoveryOrderForTest = force
	return func() { closureDigestDiscoveryOrderForTest = previous }
}

// SetDisableCallArgumentTypePeerForTest installs 07-09 Task 2's independent
// argument-type peer-disable seam and returns a restore func. Callers MUST
// defer the restore immediately.
func SetDisableCallArgumentTypePeerForTest(disable bool) (restore func()) {
	previous := disableCallArgumentTypePeerForTest
	disableCallArgumentTypePeerForTest = disable
	return func() { disableCallArgumentTypePeerForTest = previous }
}

// SetDisableCallReturnTypePeerForTest installs 07-09 Task 2's independent
// return-type peer-disable seam and returns a restore func. Callers MUST
// defer the restore immediately.
func SetDisableCallReturnTypePeerForTest(disable bool) (restore func()) {
	previous := disableCallReturnTypePeerForTest
	disableCallReturnTypePeerForTest = disable
	return func() { disableCallReturnTypePeerForTest = previous }
}

// SetDisableCallArgumentConsumePeerForTest installs 07-11's independent
// call-argument-consume peer-disable seam (PVG-01/CR-01) and returns a
// restore func. Callers MUST defer the restore immediately.
func SetDisableCallArgumentConsumePeerForTest(disable bool) (restore func()) {
	previous := disableCallArgumentConsumePeerForTest
	disableCallArgumentConsumePeerForTest = disable
	return func() { disableCallArgumentConsumePeerForTest = previous }
}

// SetForceCallArgumentConsumePeerForTest installs 07-11's over-refusal
// fault-injection seam (a copyable argument consumed regardless of its copy
// ability) and returns a restore func. Callers MUST defer the restore
// immediately.
func SetForceCallArgumentConsumePeerForTest(force bool) (restore func()) {
	previous := forceCallArgumentConsumePeerForTest
	forceCallArgumentConsumePeerForTest = force
	return func() { forceCallArgumentConsumePeerForTest = previous }
}

// SetDisableForeignClosureJoinPeerForTest installs 07-12's independent
// Foreign-closure-join peer-disable seam
// (control:summary.foreign_reach_closure_derived, peer side) and returns a
// restore func. Callers MUST defer the restore immediately.
func SetDisableForeignClosureJoinPeerForTest(disable bool) (restore func()) {
	previous := disableForeignClosureJoinPeerForTest
	disableForeignClosureJoinPeerForTest = disable
	return func() { disableForeignClosureJoinPeerForTest = previous }
}

// SetDisableFailsClosureJoinPeerForTest installs 07-12's independent
// Fails-closure-join peer-disable seam
// (control:summary.fails_closure_derived, peer side) and returns a restore
// func. Callers MUST defer the restore immediately.
func SetDisableFailsClosureJoinPeerForTest(disable bool) (restore func()) {
	previous := disableFailsClosureJoinPeerForTest
	disableFailsClosureJoinPeerForTest = disable
	return func() { disableFailsClosureJoinPeerForTest = previous }
}

// SetPhase40ProductWorkLimitForTest installs a per-call product-work ceiling
// for the real Validate traversal and returns a restore func.
func SetPhase40ProductWorkLimitForTest(limit int) (restore func()) {
	previous := phase40ProductWorkLimitForTest
	phase40ProductWorkLimitForTest = limit
	return func() { phase40ProductWorkLimitForTest = previous }
}

// Phase40ProductWorkObservedForTest reports visits charged by the real
// Validate traversal, including its raw preflight pass.
func Phase40ProductWorkObservedForTest(result Result) int { return result.productWorkObserved }

// Phase41FileBytesUnitHelperClosureForTest reaches the core peer's own
// transitive helper walk directly with raw facts, bypassing upstream
// admission and the global cycle gate so its effect and recursion controls
// prove this consumer's decision.
func Phase41FileBytesUnitHelperClosureForTest(program core.Program, root string) bool {
	v := validator{program: program, productWork: core.NewProductWorkMeter(core.MaxProductChargedWork)}
	return v.fileBytesUnitHelperClosureValid(root)
}

// SetDisablePeerOriginContainmentForTest installs Task 1's D-09-19
// origin-containment-disable seam and returns a restore func. Callers MUST
// defer the restore immediately.
func SetDisablePeerOriginContainmentForTest(disable bool) (restore func()) {
	previous := disablePeerOriginContainmentForTest
	disablePeerOriginContainmentForTest = disable
	return func() { disablePeerOriginContainmentForTest = previous }
}

// SetDisableForeignOriginPeerForTest installs Task 2's D-09-20
// foreign-origin-omitted-disable seam and returns a restore func. Callers
// MUST defer the restore immediately.
func SetDisableForeignOriginPeerForTest(disable bool) (restore func()) {
	previous := disablePeerForeignOriginPeerForTest
	disablePeerForeignOriginPeerForTest = disable
	return func() { disablePeerForeignOriginPeerForTest = previous }
}

// SetPeerClosureUnmemoizedSeamForTest installs Phase 09 Plan 06's own
// QLT-08 mutation-kill seam (peerClosureUnmemoizedSeamForTest,
// corevalidate.go, beside foldChain) and returns a restore func. Callers
// MUST defer the restore immediately.
func SetPeerClosureUnmemoizedSeamForTest(force bool) (restore func()) {
	previous := peerClosureUnmemoizedSeamForTest
	peerClosureUnmemoizedSeamForTest = force
	return func() { peerClosureUnmemoizedSeamForTest = previous }
}

// SetPeerConsultObservedForTest installs Phase 09 Plan 06's own D-09-30
// per-call-site disclosure observation hook (peerConsultObserved,
// corevalidate.go, beside recordPeerConsult) and returns a restore func.
// Mirrors check.go's own interproceduralConsultObserved test-installation
// shape. Callers MUST defer the restore immediately. Note this is NOT the
// mechanism check.check_disclosure_peer_test.go actually needs for the
// cross-peer identity assertion -- that test reads the flat set via the
// exported, always-available Result.PeerConsultedFields() instead, since
// (unlike check's own seam) this fact must be readable from an ordinary
// Validate call. This setter exists for symmetry and for any future
// same-package test wanting per-call-site granularity.
func SetPeerConsultObservedForTest(observer func(calleeID, field string)) (restore func()) {
	previous := peerConsultObserved
	peerConsultObserved = observer
	return func() { peerConsultObserved = previous }
}

// SetParameterContractModeOverrideForTest installs plan 10-08 Task 3's own
// D-10-41 seeded-fault seam (parameterContractModeOverrideForTest,
// corevalidate.go, beside derivePeerSignature) and returns a restore func.
// Callers MUST defer the restore immediately. Reachable from package
// session_test (this plan's own criterion-4 differential lives there),
// not only corevalidate_test, mirroring pathoracle's own
// SetForceContractHopForTest cross-package bridge shape.
func SetParameterContractModeOverrideForTest(force func() string) (restore func()) {
	previous := parameterContractModeOverrideForTest
	parameterContractModeOverrideForTest = force
	return func() { parameterContractModeOverrideForTest = previous }
}

// SetDisableByteOpLawForTest installs Phase 29's structural bytes_len /
// bytes_at law-disable seam and returns a restore func. Callers MUST defer
// the restore immediately.
func SetDisableByteOpLawForTest(disable bool) (restore func()) {
	previous := disableByteOpLawForTest
	disableByteOpLawForTest = disable
	return func() { disableByteOpLawForTest = previous }
}

// SetDisableBackEdgeAuthorityLawForTest installs Phase 29's
// core.scalar_backedge_authority law-disable seam and returns a restore func.
func SetDisableBackEdgeAuthorityLawForTest(disable bool) (restore func()) {
	previous := disableBackEdgeAuthorityLawForTest
	disableBackEdgeAuthorityLawForTest = disable
	return func() { disableBackEdgeAuthorityLawForTest = previous }
}

// SetDisableReturnValueLawForTest installs Phase 29's
// core.return_type_mismatch matching-return law-disable seam and returns a
// restore func.
func SetDisableReturnValueLawForTest(disable bool) (restore func()) {
	previous := disableReturnValueLawForTest
	disableReturnValueLawForTest = disable
	return func() { disableReturnValueLawForTest = previous }
}

// SetDisableReleaseWhileViewLiveLawForTest installs Phase 29 plan 09's D-22
// seeded-fault seam (only the release-while-view-live law is skipped) and
// returns a restore func. Callers MUST defer the restore immediately.
func SetDisableReleaseWhileViewLiveLawForTest(disable bool) (restore func()) {
	previous := disableReleaseWhileViewLiveLawForTest
	disableReleaseWhileViewLiveLawForTest = disable
	return func() { disableReleaseWhileViewLiveLawForTest = previous }
}

// Phase40ProductCloneReachedForTest reports whether the latest Validate call
// crossed the independent product preflight and began cloning its input.
func Phase40ProductCloneReachedForTest() bool { return phase40ProductCloneReachedForTest.Load() }

// RawProductCellsForTest returns the production raw preflight count and code.
func RawProductCellsForTest(program core.Program) (int, string) {
	var cells, closureCells int
	code := preflightProductFacts(program, &cells, &closureCells)
	return cells, code
}
