// Package release signs and verifies onIT's downloadable artifacts, so an
// update is only installed if it was made by the holder of the release key,
// not merely by someone able to publish to the GitHub repository.
package release

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// PublicKey is the release key's public half (base64). The private half stays
// with the maintainer; see "Releasing" in the README.
const PublicKey = "wQMaN/K0z0jHDnlP7O+EO0GSZXtCZlj1FCXgc6Jm3Q4="

// SigSuffix is appended to an artifact's name to get its signature's.
const SigSuffix = ".sig"

// message is what gets signed. The file name is covered as well as the
// contents: it carries the version and platform, so a genuine but older
// artifact can't be served under a newer release's name.
func message(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "onIT release v1\n%s\n%x\n", filepath.Base(path), h.Sum(nil)), nil
}

// Sign returns the signature file contents for the artifact at path.
func Sign(key ed25519.PrivateKey, path string) (string, error) {
	msg, err := message(path)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(ed25519.Sign(key, msg)) + "\n", nil
}

// Verify checks the artifact at path, under its published name, against sig.
func Verify(path, sig string) error { return verify(PublicKey, path, sig) }

func verify(pub, path, sig string) error {
	key, err := base64.StdEncoding.DecodeString(pub)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("bad release public key")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sig))
	if err != nil {
		return errors.New("malformed release signature")
	}
	msg, err := message(path)
	if err != nil {
		return err
	}
	if !ed25519.Verify(key, msg, raw) {
		return fmt.Errorf("%s is not signed by the onIT release key; not installing it", filepath.Base(path))
	}
	return nil
}
