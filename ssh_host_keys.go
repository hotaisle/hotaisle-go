package hotaisle

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"slices"

	"github.com/hotaisle/hotaisle-go/api"
	"golang.org/x/crypto/ssh"
)

// ErrSSHHostKeyMismatch reports that a server presented an SSH host key that is
// not in the expected observed host key set.
var ErrSSHHostKeyMismatch = errors.New("SSH host key mismatch")

func validateSSHHostKeys(res api.SSHHostKeys, resource string) (*api.SSHHostKeys, error) {
	if len(res.HostKeys) == 0 {
		return nil, fmt.Errorf("%s SSH host keys response is missing host keys", resource)
	}
	if res.ObservedAt.IsZero() {
		return nil, fmt.Errorf("%s SSH host keys response is missing observation time", resource)
	}
	for _, key := range res.HostKeys {
		if key.Type == "" || key.PublicKey == "" || key.Fingerprint == "" {
			return nil, fmt.Errorf("%s SSH host keys response contains an incomplete host key", resource)
		}
	}
	return &res, nil
}

// ParseSSHHostKey decodes and validates a single observed SSH host key into an
// ssh.PublicKey, verifying that the canonical Base64 payload, key algorithm
// type, and SHA-256 fingerprint all match and rejecting SSH certificates.
func ParseSSHHostKey(key api.SSHHostKey) (ssh.PublicKey, error) {
	if key.Type == "" || key.PublicKey == "" || key.Fingerprint == "" {
		return nil, errors.New("SSH host key is incomplete")
	}
	if len(key.PublicKey) > base64.StdEncoding.EncodedLen(maxSSHPublicKeyBytes) {
		return nil, errors.New("SSH host key exceeds maximum size")
	}
	raw, err := base64.StdEncoding.DecodeString(key.PublicKey)
	if err != nil || len(raw) == 0 || len(raw) > maxSSHPublicKeyBytes ||
		base64.StdEncoding.EncodeToString(raw) != key.PublicKey {
		return nil, errors.New("SSH host key has invalid base64 public key payload")
	}
	pub, err := ssh.ParsePublicKey(raw)
	if err != nil {
		return nil, fmt.Errorf("parse SSH host key: %w", err)
	}
	if _, isCert := pub.(*ssh.Certificate); isCert {
		return nil, errors.New("SSH host key must not be a certificate")
	}
	if !bytes.Equal(pub.Marshal(), raw) {
		return nil, errors.New("SSH host key payload is not canonical")
	}
	if pub.Type() != key.Type {
		return nil, fmt.Errorf(
			"SSH host key type %q does not match public key algorithm %q",
			key.Type, pub.Type(),
		)
	}
	if got := ssh.FingerprintSHA256(pub); got != key.Fingerprint {
		return nil, fmt.Errorf(
			"SSH host key fingerprint %q does not match public key fingerprint %q",
			key.Fingerprint, got,
		)
	}
	return pub, nil
}

// SSHHostKeyCallback returns an ssh.HostKeyCallback that accepts only raw SSH
// host keys present in keys. Every entry in keys must parse and validate via
// ParseSSHHostKey.
func SSHHostKeyCallback(keys *api.SSHHostKeys) (ssh.HostKeyCallback, error) {
	if keys == nil || len(keys.HostKeys) == 0 {
		return nil, errors.New("SSH host keys response is missing host keys")
	}
	allowed := make([]ssh.PublicKey, 0, len(keys.HostKeys))
	for i, key := range keys.HostKeys {
		pub, err := ParseSSHHostKey(key)
		if err != nil {
			return nil, fmt.Errorf("host key %d: %w", i, err)
		}
		allowed = append(allowed, pub)
	}
	return func(_ string, _ net.Addr, presented ssh.PublicKey) error {
		if presented == nil {
			return fmt.Errorf("%w: server presented nil host key", ErrSSHHostKeyMismatch)
		}
		if _, isCert := presented.(*ssh.Certificate); isCert {
			return fmt.Errorf("%w: received certificate %s", ErrSSHHostKeyMismatch, presented.Type())
		}
		presentedBytes := presented.Marshal()
		matched := slices.ContainsFunc(allowed, func(want ssh.PublicKey) bool {
			return presented.Type() == want.Type() && bytes.Equal(presentedBytes, want.Marshal())
		})
		if !matched {
			return fmt.Errorf(
				"%w: %s %s",
				ErrSSHHostKeyMismatch, presented.Type(), ssh.FingerprintSHA256(presented),
			)
		}
		return nil
	}, nil
}
