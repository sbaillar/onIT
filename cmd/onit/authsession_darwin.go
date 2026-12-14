//go:build darwin

package main

/*
#cgo CFLAGS: -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework AuthenticationServices
#include <stdlib.h>

// implemented in authsession_darwin.m
int onitOpenAuthSession(const char *raw);
void onitCloseAuthSession(void);
int onitOpenInSSOBrowser(const char *raw);
*/
import "C"

import (
	"errors"
	"log"
	"os"
	"unsafe"

	"fyne.io/fyne/v2"
)

// openAuth shows a Microsoft sign-in URL where the Enterprise SSO plug-in can
// answer it: an in-app ASWebAuthenticationSession sheet, or Edge/Safari when
// the sheet cannot be shown, the user closes it, or ONIT_AUTH_BROWSER=1.
// Call closeAuth once the sign-in has finished.
func openAuth(_ fyne.App, raw string) error {
	c := C.CString(raw)
	defer C.free(unsafe.Pointer(c))
	if os.Getenv("ONIT_AUTH_BROWSER") != "1" {
		if C.onitOpenAuthSession(c) != 0 {
			return nil
		}
		log.Print("auth: sign-in sheet unavailable; using the browser")
	}
	if C.onitOpenInSSOBrowser(c) == 0 {
		return errors.New("no browser to sign in with")
	}
	return nil
}

// closeAuth dismisses the sign-in sheet (no-op if none, or in the browser).
func closeAuth() { C.onitCloseAuthSession() }
