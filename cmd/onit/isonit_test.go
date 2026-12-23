package main

import "testing"

func TestIsOnitImage(t *testing.T) {
	for name, want := range map[string]bool{
		"/Applications/onIT.app/Contents/MacOS/onit": true, // the packaged app
		"/Users/x/src/onIT/dist/onIT":                true, // a dev build
		"onIT.exe":                                   true,
		"/Applications/MonitorControl.app/Contents/MacOS/MonitorControl": false,
		"/Users/x/src/onIT/dist/onitctl":                                 false,
		"/Users/x/src/onIT/dist/esptool":                                 false,
		"":                                                               false,
	} {
		if got := isOnitImage(name); got != want {
			t.Errorf("isOnitImage(%q) = %v, want %v", name, got, want)
		}
	}
}
