package originvalidate

import "github.com/szTheory/schway/internal/compiler/core"

// This file is compiled ONLY into test binaries (Go excludes every
// "_test.go" file from a non-test build, so none of these symbols exist in
// the compiled originvalidate library at all -- stronger than D-07-42's
// unexported-at-runtime seams, since production code cannot even reference
// them). It exposes 07-02 Task 3's unexported fault-injection seams
// (typeFactExactIDMatchOverride, forceCallableAlwaysTrue) to this package's
// OWN external test package (originvalidate_test, same directory) --
// package foo_test can reach only foo's exported identifiers, exactly like
// any other importer, so this is the standard Go export_test.go pattern for
// letting black-box tests reach otherwise-unexported internals. Every
// setter returns a restore func; callers MUST defer it immediately (the
// same discipline pathoracle_test.go's TestTerminatorWalkMutationKilled
// established for its own override seam).

// SetTypeFactExactIDMatchOverrideForTest installs fault 1's seam and
// returns a restore func.
func SetTypeFactExactIDMatchOverrideForTest(override func(factID, wantID string) bool) (restore func()) {
	previous := typeFactExactIDMatchOverride
	typeFactExactIDMatchOverride = override
	return func() { typeFactExactIDMatchOverride = previous }
}

// SetCallableForceOverrideForTest installs faults 3/4's producer-side
// Callable-always-true seam and returns a restore func.
func SetCallableForceOverrideForTest(force bool) (restore func()) {
	previous := forceCallableAlwaysTrue
	forceCallableAlwaysTrue = force
	return func() { forceCallableAlwaysTrue = previous }
}

// SetClosureDigestEmptyCalleesOverrideForTest installs 07-08 Task 2's
// empty-callee-pairs fault-injection seam and returns a restore func.
func SetClosureDigestEmptyCalleesOverrideForTest(force bool) (restore func()) {
	previous := closureDigestEmptyCalleesOverride
	closureDigestEmptyCalleesOverride = force
	return func() { closureDigestEmptyCalleesOverride = previous }
}

// SetClosureDigestDiscoveryOrderOverrideForTest installs 07-08 Task 2's
// discovery-order (non-reverse-postorder) fault-injection seam and returns
// a restore func.
func SetClosureDigestDiscoveryOrderOverrideForTest(force bool) (restore func()) {
	previous := closureDigestDiscoveryOrderOverride
	closureDigestDiscoveryOrderOverride = force
	return func() { closureDigestDiscoveryOrderOverride = previous }
}

// SetClosureDigestComputationOrderObservedForTest installs 07-08 Task 1's
// ordering-instrumentation seam and returns a restore func.
func SetClosureDigestComputationOrderObservedForTest(observer func(functionID string)) (restore func()) {
	previous := closureDigestComputationOrderObserved
	closureDigestComputationOrderObserved = observer
	return func() { closureDigestComputationOrderObserved = previous }
}

// SetDisableOpCallOriginConsultForTest installs/lifts 10-02 Task 2's
// D-10-08 OpCall-origin-consult gate seam and returns a restore func.
// Callers MUST defer the restore immediately.
func SetDisableOpCallOriginConsultForTest(disable bool) (restore func()) {
	previous := disableOpCallOriginConsultForTest
	disableOpCallOriginConsultForTest = disable
	return func() { disableOpCallOriginConsultForTest = previous }
}

// SetDisableByteOpLawForTest installs Phase 29's bytes_len / bytes_at law
// disable seam and returns a restore func. Callers MUST defer the restore
// immediately.
func SetDisableByteOpLawForTest(disable bool) (restore func()) {
	previous := disableByteOpLawForTest
	disableByteOpLawForTest = disable
	return func() { disableByteOpLawForTest = previous }
}

// SetDisableScalarAnalysisLawForTest installs Phase 29's
// core.scalar_analysis_invalid law-disable seam and returns a restore func.
func SetDisableScalarAnalysisLawForTest(disable bool) (restore func()) {
	previous := disableScalarAnalysisLawForTest
	disableScalarAnalysisLawForTest = disable
	return func() { disableScalarAnalysisLawForTest = previous }
}

// SetDisableFileBytesProductOriginRouteForTest installs the Phase 40
// product-owner route peer fault and returns a restore func. Callers MUST
// defer the restore immediately.
func SetDisableFileBytesProductOriginRouteForTest(disable bool) (restore func()) {
	previous := disableFileBytesProductOriginRouteForTest
	disableFileBytesProductOriginRouteForTest = disable
	return func() { disableFileBytesProductOriginRouteForTest = previous }
}

// SetPhase40ProductWorkLimitForTest forces one validator call to observe a
// lower product-work reservation; callers must restore the previous value.
func SetPhase40ProductWorkLimitForTest(limit int) (restore func()) {
	previous := phase40ProductWorkLimitForTest
	phase40ProductWorkLimitForTest = limit
	return func() { phase40ProductWorkLimitForTest = previous }
}

// Phase40ProductWorkObservedForTest returns visits reserved by the most
// recent ValidatePublished call.
func Phase40ProductWorkObservedForTest() int { return phase40ProductWorkObservedForTest }

// Phase41FileBytesUnitHelperClosureForTest calls originvalidate's own
// transitive Unit helper walk directly, without relying on another peer's
// admission or its whole-program owner-transfer gate.
func Phase41FileBytesUnitHelperClosureForTest(program core.Program, root string) bool {
	work := core.NewProductWorkMeter(core.MaxProductChargedWork)
	return originFileBytesUnitHelperClosureValid(program, root, &work)
}

// RawProductCellsForTest returns the production raw preflight count.
func RawProductCellsForTest(program core.Program) (int, string) {
	var cells, closureCells int
	code := preflightProductFacts(program, &cells, &closureCells)
	return cells, code
}
