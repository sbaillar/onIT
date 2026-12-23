package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>

// 1 when the login session's screen is locked, or it isn't the one on the
// console (fast user switching).
static int onitScreenLocked(void) {
	CFDictionaryRef d = CGSessionCopyCurrentDictionary();
	if (d == NULL) return 0; // no window server session: nothing to wait for
	CFBooleanRef locked = CFDictionaryGetValue(d, CFSTR("CGSSessionScreenIsLocked"));
	CFBooleanRef console = CFDictionaryGetValue(d, kCGSessionOnConsoleKey);
	int r = (locked != NULL && CFBooleanGetValue(locked)) ||
	        (console != NULL && !CFBooleanGetValue(console));
	CFRelease(d);
	return r;
}
*/
import "C"

func screenLocked() bool { return C.onitScreenLocked() != 0 }
