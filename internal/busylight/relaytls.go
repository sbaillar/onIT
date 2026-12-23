package busylight

import (
	"bytes"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math/big"
	"net/http"
	"time"
)

// The relay's TLS identity is derived from the shared token rather than
// issued by a CA: whoever holds the token can compute the server's public key
// and check it, so there is no certificate to distribute and nothing on the
// path can read the token or impersonate the receiver. The token is 128 random
// bits, so the public key on the wire gives nothing to guess from.
func relayKey(token string) (ed25519.PrivateKey, error) {
	if token == "" {
		return nil, errors.New("remote presence needs a token")
	}
	seed, err := hkdf.Key(sha256.New, []byte(token), nil, "onIT relay TLS v1", ed25519.SeedSize)
	if err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// relayCert is the self-signed certificate carrying relayKey. Its names and
// dates mean nothing; only the key is checked.
func relayCert(token string) (tls.Certificate, error) {
	key, err := relayKey(token)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Unix(0, 0),
		NotAfter:     time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// relayClient returns a client that only talks to a receiver holding token.
func relayClient(token string) (*http.Client, error) {
	key, err := relayKey(token)
	if err != nil {
		return nil, err
	}
	want := key.Public().(ed25519.PublicKey)
	return &http.Client{
		Timeout: httpClient.Timeout,
		// a redirect would carry the token header along with it
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
			// Replaces CA and hostname checks with the stricter pin below;
			// the handshake still proves the peer holds the private key.
			InsecureSkipVerify: true,
			VerifyConnection: func(cs tls.ConnectionState) error {
				got, ok := cs.PeerCertificates[0].PublicKey.(ed25519.PublicKey)
				if !ok || !bytes.Equal(got, want) {
					return errors.New("receiver does not hold this token (wrong token, or not onIT)")
				}
				return nil
			},
		}},
	}, nil
}
