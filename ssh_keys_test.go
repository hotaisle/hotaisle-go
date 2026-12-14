package hotaisle_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json/v2"
	"encoding/pem"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/hiddeco/sshsig"
	hotaisle "github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
	"golang.org/x/crypto/ssh"
)

func testSSHSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func TestAuthenticateSSHProvesOnlyTheUserKey(t *testing.T) {
	t.Parallel()
	signer := testSSHSigner(t)
	const challenge = "opaque-server-challenge-v1.signature-tag"
	pair := sdkTokenPair()
	var challenges, exchanges int
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "" {
			t.Errorf("SSH proof carried another credential: %s %s", r.Method, r.URL.Path)
		}
		switch r.URL.Path {
		case "/api/auth/ssh/challenges/":
			challenges++
			var request map[string]string
			if err := json.UnmarshalRead(r.Body, &request); err != nil || len(request) != 1 ||
				request["public_key"] != strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))) {
				t.Errorf("SSH challenge request changed subject or sent private fields: %v, %v", request, err)
			}
			_ = json.MarshalWrite(w, api.SSHChallengeResponse{Challenge: challenge})
		case "/api/auth/ssh/sessions/":
			exchanges++
			var proof api.SSHProofRequest
			if err := json.UnmarshalRead(r.Body, &proof); err != nil {
				t.Error(err)
				return
			}
			block, rest := pem.Decode([]byte(proof.Signature))
			if block == nil || len(rest) != 0 || proof.Challenge != challenge {
				t.Error("invalid armored proof or changed challenge")
				return
			}
			signature, err := sshsig.ParseSignature(block.Bytes)
			if err != nil {
				t.Error(err)
				return
			}
			err = sshsig.Verify(
				strings.NewReader(challenge), signature, signer.PublicKey(), sshsig.HashSHA512, "hotaisle-api-login",
			)
			if err != nil {
				t.Error(err)
			}
			_ = json.MarshalWrite(w, pair)
		default:
			t.Errorf("unexpected SSH route %s", r.URL.Path)
		}
	}))
	session, err := client.AuthenticateSSH(t.Context(), signer)
	if err != nil || session.AccessToken() != pair.AccessToken || challenges != 1 || exchanges != 1 {
		t.Fatalf("SSH authentication = %v, %v; challenges=%d exchanges=%d", session, err, challenges, exchanges)
	}
}

func TestSignSSHChallengeTreatsChallengeAsOpaqueAndRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	signer := testSSHSigner(t)
	for _, valid := range []string{
		"opaque-server-challenge",
		"v2.arbitrary-future-challenge.payload",
		strings.Repeat("a", 32<<10),
	} {
		armored, err := hotaisle.SignSSHChallenge(valid, signer)
		if err != nil {
			t.Fatalf("SignSSHChallenge(%d bytes) failed: %v", len(valid), err)
		}
		block, rest := pem.Decode([]byte(armored))
		if block == nil || len(rest) != 0 {
			t.Fatalf("invalid armored SSHSIG for %d-byte challenge", len(valid))
		}
		signature, err := sshsig.ParseSignature(block.Bytes)
		if err != nil {
			t.Fatal(err)
		}
		if err := sshsig.Verify(
			strings.NewReader(valid), signature, signer.PublicKey(), sshsig.HashSHA512, "hotaisle-api-login",
		); err != nil {
			t.Fatalf("verify opaque challenge signature: %v", err)
		}
	}

	for _, invalid := range []string{
		"",
		" leading-space",
		"trailing-space ",
		"embedded space",
		"line\nbreak",
		"null\x00byte",
		"invalid\xffutf8",
		strings.Repeat("a", (32<<10)+1),
	} {
		if _, err := hotaisle.SignSSHChallenge(invalid, signer); !errors.Is(err, hotaisle.ErrInvalidSSHChallenge) {
			t.Fatalf("invalid challenge %q accepted: %v", invalid, err)
		}
	}

	if _, err := hotaisle.SignSSHChallenge("opaque-challenge", nil); !errors.Is(err, hotaisle.ErrInvalidSSHChallenge) {
		t.Fatalf("nil signer = %v", err)
	}
	weakKey, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	weakSigner, err := ssh.NewSignerFromKey(weakKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hotaisle.SignSSHChallenge("opaque-challenge", weakSigner); !errors.Is(
		err, hotaisle.ErrInvalidSSHChallenge,
	) {
		t.Fatalf("weak RSA signer = %v", err)
	}

	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("missing signer sent a request")
	}))
	if _, err := client.AuthenticateSSH(t.Context(), nil); err == nil {
		t.Fatal("missing signer accepted")
	}
}

func TestSupportedSSHKey(t *testing.T) {
	t.Parallel()

	if hotaisle.SupportedSSHKey(nil) {
		t.Fatal("nil key accepted")
	}
	edSigner := testSSHSigner(t)
	if !hotaisle.SupportedSSHKey(edSigner.PublicKey()) {
		t.Fatal("ed25519 key rejected")
	}
	rsa2048, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	rsa2048Pub, err := ssh.NewPublicKey(&rsa2048.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if !hotaisle.SupportedSSHKey(rsa2048Pub) {
		t.Fatal("2048-bit RSA key rejected")
	}
	rsa1024, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	rsa1024Pub, err := ssh.NewPublicKey(&rsa1024.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if hotaisle.SupportedSSHKey(rsa1024Pub) {
		t.Fatal("1024-bit RSA key accepted")
	}
}
