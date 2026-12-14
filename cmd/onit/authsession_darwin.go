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
	"sync"
	"unsafe"

	"fyne.io/fyne/v2"
)

var (
	authMu       sync.Mutex
	authOnCancel func()
)

//export onitAuthSessionCancelled
func onitAuthSessionCancelled() {
	authMu.Lock()
	f := authOnCancel
	authOnCancel = nil
	authMu.Unlock()
	if f != nil {
		go f()
	}
}

// openAuth shows a Microsoft sign-in URL where the Enterprise SSO plug-in can
// answer it: an in-app ASWebAuthenticationSession sheet, or, with
// ONIT_AUTH_BROWSER=1 or if the sheet cannot be used, Edge/Safari. onCancel
// (may be nil) runs if the user closes the sheet before signing in. Pair
// every successful call with closeAuth once the sign-in has finished.
func openAuth(_ fyne.App, raw string, onCancel func()) error {
	c := C.CString(raw)
	defer C.free(unsafe.Pointer(c))
	if os.Getenv("ONIT_AUTH_BROWSER") != "1" {
		authMu.Lock()
		authOnCancel = onCancel
		authMu.Unlock()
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
func closeAuth() {
	authMu.Lock()
	authOnCancel = nil
	authMu.Unlock()
	C.onitCloseAuthSession()
}
