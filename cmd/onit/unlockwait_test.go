package main

import (
	"testing"
	"time"
)

func TestWaitForUnlock(t *testing.T) {
	yes := func() bool { return true }
	no := func() bool { return false }
	lockedFor := func(n int) func() bool {
		return func() bool { n--; return n >= 0 }
	}
	if !waitForUnlock(no, yes, time.Hour, time.Hour) {
		t.Error("unlocked screen: want an immediate go-ahead")
	}
	if !waitForUnlock(lockedFor(3), yes, time.Millisecond, time.Millisecond) {
		t.Error("after unlock: want a go-ahead")
	}
	if waitForUnlock(yes, no, time.Millisecond, time.Millisecond) {
		t.Error("signed in by hand while locked: want no attempt")
	}
}
