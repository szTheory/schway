package interp

import "github.com/szTheory/schway/internal/compiler/core"

// SetPhase40ProductGuardFaultsForTest disables only named admission peers for
// direct-boundary fault controls. Callers must restore immediately.
func SetPhase40ProductGuardFaultsForTest(bypassCore, disableLocal bool) (restore func()) {
	previousCore, previousLocal := bypassPhase40CoreValidationForTest, disablePhase40LocalProductAdmissionForTest
	bypassPhase40CoreValidationForTest = bypassCore
	disablePhase40LocalProductAdmissionForTest = disableLocal
	return func() {
		bypassPhase40CoreValidationForTest = previousCore
		disablePhase40LocalProductAdmissionForTest = previousLocal
	}
}

// ProductWorkAdmissionObservedForTest reports only the independent local
// admission pass, before Run's interpreter indexes and executes products.
func ProductWorkAdmissionObservedForTest(program core.Program) int {
	rawCells, closureCells := 0, 0
	if err := preflightProductFacts(program, &rawCells, &closureCells); err != nil {
		return 0
	}
	work, _ := validateLocalProductFactsWithLimit(program, rawCells, closureCells, 0)
	return work.Observed()
}

// RawProductCellsForTest returns the production preflight count at the raw
// admission boundary.
func RawProductCellsForTest(program core.Program) (int, error) {
	var cells int
	if err := preflightProductFacts(program, &cells, nil); err != nil {
		return cells, err
	}
	return cells, nil
}

// SetPhase40ProductWorkLimitForTest forces one Run call to use a smaller
// product-work reservation. Callers must restore it immediately.
func SetPhase40ProductWorkLimitForTest(limit int) (restore func()) {
	previous := phase40ProductWorkLimitForTest
	phase40ProductWorkLimitForTest = limit
	return func() { phase40ProductWorkLimitForTest = previous }
}

// RunFileApplicationWithEvidenceForTest retains function-call events for the
// bounded no-effect-replay control while leaving the public production route
// evidence-disabled.
func RunFileApplicationWithEvidenceForTest(program core.Program, functionName, path string) (ApplicationResult, error) {
	return runFileApplicationWithReader(program, functionName, path, ReadFileBytes, true)
}

// Phase40ProductWorkObservedForTest returns visits from the most recent Run.
func Phase40ProductWorkObservedForTest() int {
	return int(phase40ProductWorkObservedForTest.Load())
}
