package main

import "time"

// waitForUnlock returns once the screen is unlocked, false if needed stops
// being true first (the user signed in by hand). It returns at once when the
// screen isn't locked. After an unlock it waits settle, for the network and
// the SSO plug-in to come back.
func waitForUnlock(locked, needed func() bool, poll, settle time.Duration) bool {
	if !locked() {
		return needed()
	}
	for locked() {
		if !needed() {
			return false
		}
		time.Sleep(poll)
	}
	time.Sleep(settle)
	return needed()
}
