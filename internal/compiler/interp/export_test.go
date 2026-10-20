package interp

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
