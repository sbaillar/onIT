//go:build !darwin

package main

import (
	"net/url"

	"fyne.io/fyne/v2"
)

// openAuth opens a Microsoft sign-in URL in the default browser. The macOS
// build uses an in-app sheet instead (authsession_darwin.go).
func openAuth(a fyne.App, raw string, _ func()) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	return a.OpenURL(u)
}

func closeAuth() {}
