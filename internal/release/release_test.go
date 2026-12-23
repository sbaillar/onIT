package release

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestSignVerify(t *testing.T) {
	pubKey, priv, _ := ed25519.GenerateKey(nil)
	pub := base64.StdEncoding.EncodeToString(pubKey)
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := write("onIT-3.3.0-macos-arm64.pkg", "payload")
	sig, err := Sign(priv, good)
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(pub, good, sig); err != nil {
		t.Errorf("genuine artifact rejected: %v", err)
	}
	if verify(pub, write("onIT-9.9.9-macos-arm64.pkg", "payload"), sig) == nil {
		t.Error("an old artifact renamed to a newer version was accepted")
	}
	if verify(pub, good, "") == nil || verify(pub, good, "not base64!") == nil {
		t.Error("a missing or malformed signature was accepted")
	}
	if Verify(good, sig) == nil {
		t.Error("a signature from another key was accepted")
	}
	write("onIT-3.3.0-macos-arm64.pkg", "tampered")
	if verify(pub, good, sig) == nil {
		t.Error("tampered contents were accepted")
	}
}

func TestPublicKeyIsValid(t *testing.T) {
	b, err := base64.StdEncoding.DecodeString(PublicKey)
	if err != nil || len(b) != ed25519.PublicKeySize {
		t.Fatalf("PublicKey: %d bytes, %v", len(b), err)
	}
}
