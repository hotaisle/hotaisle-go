// package hotaisle_test verifies email login client signing via exported SDK APIs.
package hotaisle_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
	"github.com/yaronf/httpsign"
)

func TestEmailLoginSigningCopiesKeyUsesCanonicalOriginAndFreshNonces(t *testing.T) {
	t.Parallel()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	config := httpsign.NewVerifyConfig().SetAllowedAlgs([]string{"ed25519"}).
		SetAllowedTags([]string{api.EmailLoginClientSignatureTag}).SetKeyID("partner")
	verifier, err := httpsign.NewEd25519Verifier(public, config,
		httpsign.Headers("@method", "@target-uri", "content-digest"))
	if err != nil {
		t.Fatal(err)
	}
	const origin = "https://public.example"
	canonicalURL, err := url.Parse(origin + api.EmailLoginClientPath)
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[string]bool)
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != api.EmailLoginClientPath {
			if r.Header.Get("Signature") != "" || r.Header.Get("Signature-Input") != "" ||
				r.Header.Get("Content-Digest") != "" {
				t.Error("signing identity escaped email initiation")
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		details, err := httpsign.RequestDetails(api.EmailLoginClientSignatureName, r)
		if err != nil || details.Nonce == nil || details.Created == nil || details.Expires == nil ||
			details.KeyID == nil || details.Tag == nil || details.Alg != "ed25519" {
			t.Errorf("missing signed identity metadata: %v", err)
			return
		}
		if seen[*details.Nonce] || details.Expires.Sub(*details.Created) != api.EmailLoginClientLifetime {
			t.Error("reused nonce or invalid signature lifetime")
		}
		seen[*details.Nonce] = true
		canonical := r.Clone(r.Context())
		canonical.URL = canonicalURL.Clone()
		canonical.Host = canonical.URL.Host
		canonical.RequestURI = ""
		if err := httpsign.VerifyRequest(api.EmailLoginClientSignatureName, *verifier, canonical); err != nil {
			t.Errorf("verify canonical-origin email signature: %v", err)
		}
		_, _ = w.Write(
			[]byte(`{"email":"user@example.com","claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`),
		)
	}))
	if err := client.SetEmailLoginIdentity("partner", private, origin); err != nil {
		t.Fatal(err)
	}
	clear(private)
	for range 2 {
		login, err := client.BeginEmailLogin(t.Context(), "user@example.com")
		if err != nil {
			t.Fatal(err)
		}
		if approved, err := login.Wait(t.Context()); err != nil || !approved {
			t.Fatalf("wait = %v, %v", approved, err)
		}
	}
	if len(seen) != 2 {
		t.Fatalf("fresh initiations = %d, want 2", len(seen))
	}
}

func TestEmailLoginIdentityConfigurationRejectsAmbiguousInput(t *testing.T) {
	t.Parallel()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("configuration sent an HTTP request")
	}))
	for _, origin := range []string{"", "http://public.example", "https://public.example/", "https://Public.example",
		"https://user@public.example", "https://public.example?x", "https://public.example:443", "https://public.example/#fragment"} {
		if err := client.SetEmailLoginIdentity("partner", key, origin); err == nil {
			t.Fatalf("accepted ambiguous origin %q", origin)
		}
	}
	for _, id := range []string{"", "bad id", "é", strings.Repeat("x", 65), "partner\nattacker"} {
		if err := client.SetEmailLoginIdentity(id, key, "https://public.example"); err == nil {
			t.Fatalf("accepted invalid client ID %q", id)
		}
	}
	for _, key := range []ed25519.PrivateKey{nil, make([]byte, 32), make([]byte, 64), make([]byte, 65)} {
		if err := client.SetEmailLoginIdentity("partner", key, "https://public.example"); err == nil {
			t.Fatal("accepted invalid private key")
		}
	}
}
