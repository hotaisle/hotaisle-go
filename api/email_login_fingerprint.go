package api

import (
	"crypto/sha256"
	"encoding/base32"
)

//nolint:gochecknoglobals // Immutable standard encoder shared by all fingerprint calculations.
var emailLoginFingerprintEncoding = base32.NewEncoding("0123456789ABCDEFGHJKMNPQRSTVWXYZ").
	WithPadding(base32.NoPadding)

// EmailLoginFingerprint returns a visual request-matching code for a claim ticket.
// It hashes the exact ticket string bytes with SHA-256, encodes the first five
// digest bytes in uppercase Crockford Base32, and groups the eight characters as
// XXXX-XXXX. It does not trim, parse, normalize, or validate the ticket.
//
// The fingerprint is not an authentication credential or proof that a terminal
// is trustworthy. Users must compare it against their original initiating client;
// waiting and completion still require the full private claim ticket.
func EmailLoginFingerprint(ticket string) string {
	digest := sha256.Sum256([]byte(ticket))
	var encoded [9]byte
	emailLoginFingerprintEncoding.Encode(encoded[:8], digest[:5])
	copy(encoded[5:], encoded[4:8])
	encoded[4] = '-'
	return string(encoded[:])
}
