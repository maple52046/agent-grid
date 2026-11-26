// Package secret generates identifiers, bearer secrets, and human-readable
// pairing codes from crypto/rand.
package secret

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"strings"
)

// Source implements accounts.Random.
type Source struct{}

var idEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// ID returns a random 16-character lowercase identifier (80 bits).
func (Source) ID() string {
	b := make([]byte, 10)
	// crypto/rand.Read never returns an error; it aborts the program if the
	// system's random source fails.
	_, _ = rand.Read(b)
	return strings.ToLower(idEncoding.EncodeToString(b))
}

// NewID is ID as a function value, for services that take func() string.
func NewID() string { return Source{}.ID() }

// Secret returns 256 random bits, base64url-encoded.
func (Source) Secret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random secret: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// codeAlphabet omits characters that are easy to misread (0/O, 1/I/L).
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// UserCode returns a code such as "KQ7M-2XWD".
func (Source) UserCode() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("read random code: %w", err)
	}
	out := make([]byte, 0, 9)
	for i, v := range b {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, codeAlphabet[int(v)%len(codeAlphabet)])
	}
	return string(out), nil
}
