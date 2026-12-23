package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// An artifact without a signature from the release key never gets as far as
// the installer, whatever the release page serves.
func TestDownloadRefusesUnsigned(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	sig := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".sig") {
			w.Write([]byte("evil pkg"))
		} else if sig == "" {
			http.NotFound(w, r)
		} else {
			w.Write([]byte(sig))
		}
	}))
	defer srv.Close()
	old := releaseBase
	releaseBase = srv.URL
	defer func() { releaseBase = old }()

	for _, s := range []string{"", "garbage", strings.Repeat("A", 86) + "=="} {
		sig = s
		if p, err := download("v9.9.9", "onIT-9.9.9-macos-arm64.pkg"); err == nil || p != "" {
			t.Errorf("signature %q: download = %q, %v; want a refusal", s, p, err)
		}
	}
}
