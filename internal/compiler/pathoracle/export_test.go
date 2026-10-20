package pathoracle

import "github.com/szTheory/schway/internal/compiler/core"

// This file is compiled ONLY into test binaries (Go excludes every
// "_test.go" file from a non-test build, so none of these symbols exist in
// the compiled pathoracle library at all). It exposes 10-03 Task 2's D-10-55
// seeded-fault seam (forceContractHopForTest, pathoracle_compose.go) to
// this package's OWN external test package (pathoracle_test, same
// directory) -- package foo_test can reach only foo's exported
// identifiers, exactly like any other importer, so this is the standard Go
// export_test.go pattern for letting black-box tests reach otherwise-
// unexported internals, mirroring originvalidate/export_test.go's own
// SetDisableOpCallOriginConsultForTest precedent exactly. Callers MUST
// defer the returned restore func immediately.

// SetForceContractHopForTest installs/lifts the D-10-55 stubbed
// contract-hop seam and returns a restore func.
func SetForceContractHopForTest(force func(calleeID string) bool) (restore func()) {
	previous := forceContractHopForTest
	forceContractHopForTest = force
	return func() { forceContractHopForTest = previous }
}

// SetDisableReleaseWhileViewLiveLawForTest installs Phase 29 plan 09's D-22
// seeded-fault seam (only the release-while-view-live law is skipped) and
// returns a restore func. Callers MUST defer the restore immediately.
func SetDisableReleaseWhileViewLiveLawForTest(disable bool) (restore func()) {
	previous := disableReleaseWhileViewLiveLawForTest
	disableReleaseWhileViewLiveLawForTest = disable
	return func() { disableReleaseWhileViewLiveLawForTest = previous }
}

// SetDisableFileBytesProductRoutePeerForTest installs the Phase 40 product
// owner path-peer fault and returns a restore func. Callers MUST defer the
// restore immediately.
func SetDisableFileBytesProductRoutePeerForTest(disable bool) (restore func()) {
	previous := disableFileBytesProductRoutePeerForTest
	disableFileBytesProductRoutePeerForTest = disable
	return func() { disableFileBytesProductRoutePeerForTest = previous }
}

// SetPhase40ProductWorkLimitForTest forces one path validation call to
// observe a lower product-work reservation; callers must restore it.
func SetPhase40ProductWorkLimitForTest(limit int) (restore func()) {
	previous := phase40ProductWorkLimitForTest
	phase40ProductWorkLimitForTest = limit
	return func() { phase40ProductWorkLimitForTest = previous }
}

// Phase40ProductWorkObservedForTest returns visits reserved by the most
// recent ValidateLocalOwnerPaths call.
func Phase40ProductWorkObservedForTest() int { return phase40ProductWorkObservedForTest }

// RawProductCellsForTest returns the production raw preflight count.
func RawProductCellsForTest(program core.Program) (int, string) {
	var cells int
	code := preflightProductFacts(program, &cells, nil)
	return cells, code
}
