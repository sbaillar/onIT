// onitsign — maintainer tool that signs release artifacts (see internal/release).
//
//	onitsign -genkey          create the release key and print its public half
//	onitsign <artifact>...    write <artifact>.sig next to each
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"

	"onit/internal/release"
)

func keyPath() string {
	if p := os.Getenv("ONIT_RELEASE_KEY"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "onit", "release.key")
}

func genKey(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// O_EXCL: replacing the key would strand every installed copy
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; not replacing it", path)
	} else if err != nil {
		return err
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(f, base64.StdEncoding.EncodeToString(priv.Seed())); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
	return nil
}

func loadKey(path string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%s is not a release key", path)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func main() {
	log.SetFlags(0)
	gen := flag.Bool("genkey", false, "create the release key and print its public half")
	flag.Parse()
	if *gen {
		if err := genKey(keyPath()); err != nil {
			log.Fatal(err)
		}
		return
	}
	if flag.NArg() == 0 {
		log.Fatal("usage: onitsign -genkey | onitsign <artifact>...")
	}
	key, err := loadKey(keyPath())
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range flag.Args() {
		sig, err := release.Sign(key, p)
		if err != nil {
			log.Fatal(err)
		}
		// catches signing with a key the app doesn't trust, before release
		if err := release.Verify(p, sig); err != nil {
			log.Fatal(err)
		}
		if err := os.WriteFile(p+release.SigSuffix, []byte(sig), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Println("signed", p+release.SigSuffix)
	}
}
