package hotaisle_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	hotaisle "github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
	"golang.org/x/crypto/ssh"
)

func testSSHHostKeyRecord(pub ssh.PublicKey) api.SSHHostKey {
	return api.SSHHostKey{
		Type:        pub.Type(),
		PublicKey:   base64.StdEncoding.EncodeToString(pub.Marshal()),
		Fingerprint: ssh.FingerprintSHA256(pub),
	}
}

func mustGenerateTestEd25519Signer(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func mustGenerateTestECDSASigner(t *testing.T) ssh.Signer {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func TestParseSSHHostKey(t *testing.T) {
	t.Parallel()

	edSigner := mustGenerateTestEd25519Signer(t)
	ecdsaSigner := mustGenerateTestECDSASigner(t)
	validEd := testSSHHostKeyRecord(edSigner.PublicKey())

	parsed, err := hotaisle.ParseSSHHostKey(validEd)
	if err != nil {
		t.Fatalf("ParseSSHHostKey(valid) error = %v", err)
	}
	if !bytes.Equal(parsed.Marshal(), edSigner.PublicKey().Marshal()) {
		t.Fatalf("parsed key bytes do not match original key")
	}

	cert := &ssh.Certificate{
		Key:             edSigner.PublicKey(),
		CertType:        ssh.HostCert,
		KeyId:           "host-cert",
		ValidPrincipals: []string{"server.example"},
		ValidBefore:     ssh.CertTimeInfinity,
	}
	if err := cert.SignCert(rand.Reader, edSigner); err != nil {
		t.Fatal(err)
	}
	certRecord := testSSHHostKeyRecord(cert)

	trailingWire := append(edSigner.PublicKey().Marshal(), 0x00)
	invalidCases := []struct {
		name string
		key  api.SSHHostKey
	}{
		{
			name: "missing fields",
			key:  api.SSHHostKey{Type: validEd.Type, PublicKey: validEd.PublicKey},
		},
		{
			name: "embedded newline in base64",
			key: api.SSHHostKey{
				Type:        validEd.Type,
				PublicKey:   validEd.PublicKey[:10] + "\n" + validEd.PublicKey[10:],
				Fingerprint: validEd.Fingerprint,
			},
		},
		{
			name: "invalid base64",
			key: api.SSHHostKey{
				Type:        validEd.Type,
				PublicKey:   "not-valid-base64!!!",
				Fingerprint: validEd.Fingerprint,
			},
		},
		{
			name: "oversized payload",
			key: api.SSHHostKey{
				Type:        validEd.Type,
				PublicKey:   strings.Repeat("A", 32<<10),
				Fingerprint: validEd.Fingerprint,
			},
		},
		{
			name: "trailing wire bytes",
			key: api.SSHHostKey{
				Type:        validEd.Type,
				PublicKey:   base64.StdEncoding.EncodeToString(trailingWire),
				Fingerprint: validEd.Fingerprint,
			},
		},
		{
			name: "certificate rejected",
			key:  certRecord,
		},
		{
			name: "mismatched algorithm type",
			key: api.SSHHostKey{
				Type:        ecdsaSigner.PublicKey().Type(),
				PublicKey:   validEd.PublicKey,
				Fingerprint: validEd.Fingerprint,
			},
		},
		{
			name: "mismatched fingerprint",
			key: api.SSHHostKey{
				Type:        validEd.Type,
				PublicKey:   validEd.PublicKey,
				Fingerprint: ssh.FingerprintSHA256(ecdsaSigner.PublicKey()),
			},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if pub, err := hotaisle.ParseSSHHostKey(tc.key); err == nil || pub != nil {
				t.Fatalf("ParseSSHHostKey(%s) = (%v, %v), want error", tc.name, pub, err)
			}
		})
	}
}

func TestSSHHostKeyCallback(t *testing.T) {
	t.Parallel()

	edSigner := mustGenerateTestEd25519Signer(t)
	ecdsaSigner := mustGenerateTestECDSASigner(t)
	otherSigner := mustGenerateTestEd25519Signer(t)

	if cb, err := hotaisle.SSHHostKeyCallback(nil); err == nil || cb != nil {
		t.Fatalf("SSHHostKeyCallback(nil) = (%v, %v), want error", cb, err)
	}
	if cb, err := hotaisle.SSHHostKeyCallback(&api.SSHHostKeys{}); err == nil || cb != nil {
		t.Fatalf("SSHHostKeyCallback(empty) = (%v, %v), want error", cb, err)
	}
	badKeys := &api.SSHHostKeys{
		HostKeys: []api.SSHHostKey{
			testSSHHostKeyRecord(edSigner.PublicKey()),
			{Type: "ssh-ed25519", PublicKey: "bad", Fingerprint: "SHA256:bad"},
		},
		ObservedAt: time.Now().UTC(),
	}
	if cb, err := hotaisle.SSHHostKeyCallback(badKeys); err == nil || cb != nil {
		t.Fatalf("SSHHostKeyCallback(corrupt entry) = (%v, %v), want error", cb, err)
	}

	observed := &api.SSHHostKeys{
		HostKeys: []api.SSHHostKey{
			testSSHHostKeyRecord(edSigner.PublicKey()),
			testSSHHostKeyRecord(ecdsaSigner.PublicKey()),
		},
		ObservedAt: time.Now().UTC(),
	}
	cb, err := hotaisle.SSHHostKeyCallback(observed)
	if err != nil {
		t.Fatalf("SSHHostKeyCallback(valid) error = %v", err)
	}

	cert := &ssh.Certificate{
		Key:             edSigner.PublicKey(),
		CertType:        ssh.HostCert,
		KeyId:           "host-cert",
		ValidPrincipals: []string{"server.example"},
		ValidBefore:     ssh.CertTimeInfinity,
	}
	if err := cert.SignCert(rand.Reader, edSigner); err != nil {
		t.Fatal(err)
	}

	if err := cb("server.example:22", nil, edSigner.PublicKey()); err != nil {
		t.Fatalf("callback rejected observed ed25519 key: %v", err)
	}
	if err := cb("server.example:22", nil, ecdsaSigner.PublicKey()); err != nil {
		t.Fatalf("callback rejected observed ecdsa key: %v", err)
	}
	if err := cb("server.example:22", nil, nil); !errors.Is(err, hotaisle.ErrSSHHostKeyMismatch) {
		t.Fatalf("callback(nil) error = %v, want ErrSSHHostKeyMismatch", err)
	}
	if err := cb("server.example:22", nil, cert); !errors.Is(err, hotaisle.ErrSSHHostKeyMismatch) {
		t.Fatalf("callback(cert) error = %v, want ErrSSHHostKeyMismatch", err)
	}
	if err := cb("server.example:22", nil, otherSigner.PublicKey()); !errors.Is(err, hotaisle.ErrSSHHostKeyMismatch) {
		t.Fatalf("callback(other) error = %v, want ErrSSHHostKeyMismatch", err)
	}

	t.Run("verifies live SSH handshake for matching and mismatched servers", func(t *testing.T) {
		t.Parallel()

		dialWithSigner := func(serverSigner ssh.Signer) error {
			ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
			if err != nil {
				return err
			}
			defer ln.Close()

			serverCfg := &ssh.ServerConfig{NoClientAuth: true}
			serverCfg.AddHostKey(serverSigner)
			go func() {
				srvConn, acceptErr := ln.Accept()
				if acceptErr != nil {
					return
				}
				defer srvConn.Close()
				conn, chans, reqs, srvErr := ssh.NewServerConn(srvConn, serverCfg)
				if srvErr != nil {
					return
				}
				go ssh.DiscardRequests(reqs)
				go func() {
					for ch := range chans {
						_ = ch.Reject(ssh.Prohibited, "test")
					}
				}()
				_ = conn.Close()
			}()

			dialer := net.Dialer{Timeout: 2 * time.Second}
			rawConn, err := dialer.DialContext(t.Context(), "tcp", ln.Addr().String())
			if err != nil {
				return err
			}
			defer rawConn.Close()

			clientCfg := &ssh.ClientConfig{
				User:            "test",
				HostKeyCallback: cb,
				Timeout:         2 * time.Second,
			}
			conn, chans, reqs, err := ssh.NewClientConn(rawConn, "server.example:22", clientCfg)
			if err != nil {
				return err
			}
			go ssh.DiscardRequests(reqs)
			go func() {
				for ch := range chans {
					_ = ch.Reject(ssh.Prohibited, "test")
				}
			}()
			_ = conn.Close()
			return nil
		}

		if err := dialWithSigner(edSigner); err != nil {
			t.Fatalf("handshake with observed ed25519 key failed: %v", err)
		}
		if err := dialWithSigner(ecdsaSigner); err != nil {
			t.Fatalf("handshake with observed ecdsa key failed: %v", err)
		}
		if err := dialWithSigner(otherSigner); !errors.Is(err, hotaisle.ErrSSHHostKeyMismatch) {
			t.Fatalf("handshake with unexpected host key = %v, want ErrSSHHostKeyMismatch", err)
		}
	})
}
