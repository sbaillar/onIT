package busylight

import (
	"errors"
	"time"
)

// serialWriteStall is how long a write may make no progress before the port
// is given up on. Under the firmware's 5s watchdog, and far longer than a
// healthy board ever leaves its USB endpoint undrained. Overridable in tests.
var serialWriteStall = 3 * time.Second

var errWriteStalled = errors.New("device stopped reading (write stalled)")
