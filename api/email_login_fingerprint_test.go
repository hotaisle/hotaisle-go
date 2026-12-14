package api_test

import (
	"testing"

	"github.com/hotaisle/hotaisle-go/api"
)

func TestEmailLoginFingerprintInteroperability(t *testing.T) {
	t.Parallel()
	// Fixed vectors calculated independently with SHA-256 and RFC 4648 Base32
	// translated to the Crockford alphabet. Input is opaque: no JWT parsing.
	for _, test := range []struct {
		ticket string
		want   string
	}{
		{"", "WERC-8GMR"},
		{"abc", "Q9W1-DFWF"},
		{"abc\n", "XQNA-ZWZH"},
		{"a.b.c", "GHF3-0H48"},
		{"a.b.d", "GWTV-5MH4"},
	} {
		if got := api.EmailLoginFingerprint(test.ticket); got != test.want {
			t.Errorf("fingerprint(%q) = %q, want %q", test.ticket, got, test.want)
		}
	}
}
