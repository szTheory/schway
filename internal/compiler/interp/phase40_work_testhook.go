package interp

// These narrow controls are read by Run only while enforcing the Phase40
// per-consumer work reservation. Zero selects the production-derived limit.
var (
	phase40ProductWorkLimitForTest    int
	phase40ProductWorkObservedForTest int
)
