package interp

import "sync/atomic"

// These narrow controls are read by Run only while enforcing the Phase40
// per-consumer work reservation. Zero selects the production-derived limit.
// The observed count is atomic because independent file runs may execute
// concurrently; its value is meaningful only to a single-caller test.
var (
	phase40ProductWorkLimitForTest    int
	phase40ProductWorkObservedForTest atomic.Int64
)
