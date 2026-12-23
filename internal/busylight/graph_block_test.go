package busylight

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// hangingLogin is a token endpoint that holds every request until release is
// closed, then grants it.
func hangingLogin(t *testing.T) (started, release chan struct{}) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	started, release = make(chan struct{}, 1), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		fmt.Fprint(w, `{"access_token":"at","refresh_token":"rt2","expires_in":3600}`)
	}))
	old := loginBase
	loginBase = srv.URL
	t.Cleanup(func() { loginBase = old; srv.Close() })
	return started, release
}

// The heartbeat reads the sign-in state on every beat, so a token request
// stuck on a dead network must not hold the lock it needs: the device blanks
// after 5s of silence.
func TestStatusNotBlockedByTokenRefresh(t *testing.T) {
	started, release := hangingLogin(t)
	g := &Graph{creds: graphCreds{ClientID: "c", Tenant: "t", RefreshToken: "rt"}}
	done := make(chan error, 1)
	go func() { _, err := g.token(); done <- err }()
	<-started

	read := make(chan struct{})
	go func() { g.SignInReason(); g.SignedIn(); close(read) }()
	select {
	case <-read:
	case <-time.After(time.Second):
		t.Error("sign-in state blocked behind an in-flight token refresh")
	}
	close(release)
	if err := <-done; err != nil {
		t.Errorf("token = %v", err)
	}
}

// Signing out while a refresh is in flight stays signed out.
func TestSignOutDuringTokenRefresh(t *testing.T) {
	started, release := hangingLogin(t)
	g := &Graph{creds: graphCreds{ClientID: "c", Tenant: "t", RefreshToken: "rt"}}
	done := make(chan error, 1)
	go func() { _, err := g.token(); done <- err }()
	<-started
	out := make(chan struct{})
	go func() { g.SignOut(); close(out) }()
	select {
	case <-out:
	case <-time.After(time.Second):
		t.Error("SignOut blocked behind an in-flight token refresh")
	}
	close(release)
	if err := <-done; err == nil {
		t.Error("token after sign-out = nil error")
	}
	<-out
	if g.SignedIn() {
		t.Error("the refresh signed the user back in")
	}
}
