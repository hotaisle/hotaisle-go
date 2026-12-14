package hotaisle

import (
	"bytes"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hiddeco/sshsig"
	"golang.org/x/crypto/ssh"
)

const sshLoginNamespace = "hotaisle-api-login"
const maxSSHProofBytes = 32 << 10
const maxSSHPublicKeyBytes = 16 << 10

// ErrInvalidSSHChallenge identifies an invalid challenge string or unsupported signer.
var ErrInvalidSSHChallenge = errors.New("invalid SSH authentication challenge or signer")

// SignSSHChallenge signs the exact opaque challenge bytes in the
// hotaisle-api-login SSHSIG namespace. Agent-backed signers are supported.
// Key algorithms and basic opaque challenge bounds are validated, but server
// authenticity and expiry are not: obtain challenges only from the HTTPS API
// origin you intend to authenticate with.
func SignSSHChallenge(challenge string, signer ssh.Signer) (string, error) {
	if signer == nil || !SupportedSSHKey(signer.PublicKey()) || !validOpaqueSSHChallenge(challenge) {
		return "", ErrInvalidSSHChallenge
	}
	signature, err := sshsig.Sign(strings.NewReader(challenge), signer, sshsig.HashSHA512, sshLoginNamespace)
	if err != nil {
		return "", fmt.Errorf("SSH authentication signing: %w", err)
	}
	armored := sshsig.Armor(signature)
	if len(armored) > maxSSHProofBytes {
		return "", ErrInvalidSSHChallenge
	}
	block, rest := pem.Decode(armored)
	if block == nil || block.Type != sshsig.PEMType || len(block.Headers) != 0 || len(rest) != 0 {
		return "", ErrInvalidSSHChallenge
	}
	parsed, err := sshsig.ParseSignature(block.Bytes)
	if err != nil || !SupportedSSHKey(parsed.PublicKey) || parsed.Namespace != sshLoginNamespace ||
		!bytes.Equal(block.Bytes, parsed.Marshal()) ||
		(parsed.PublicKey.Type() != ssh.KeyAlgoRSA && parsed.Signature.Format != parsed.PublicKey.Type()) {
		return "", ErrInvalidSSHChallenge
	}
	return string(armored), nil
}

func validOpaqueSSHChallenge(challenge string) bool {
	if len(challenge) == 0 || len(challenge) > maxSSHProofBytes || !utf8.ValidString(challenge) {
		return false
	}
	return strings.IndexFunc(challenge, func(r rune) bool {
		return unicode.IsControl(r) || unicode.IsSpace(r)
	}) == -1
}

// SupportedSSHKey reports whether key uses an algorithm and key size accepted
// for Hot Aisle SSH authentication (Ed25519, ECDSA P-256/P-384/P-521, or RSA
// 2048-8192 bits).
func SupportedSSHKey(key ssh.PublicKey) bool {
	if key == nil {
		return false
	}
	wire := key.Marshal()
	if len(wire) > maxSSHPublicKeyBytes {
		return false
	}
	switch key.Type() {
	case ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoECDSA384, ssh.KeyAlgoECDSA521:
		return true
	case ssh.KeyAlgoRSA:
		cryptoKey, ok := key.(ssh.CryptoPublicKey)
		if !ok {
			parsed, err := ssh.ParsePublicKey(wire)
			if err != nil {
				return false
			}
			cryptoKey, ok = parsed.(ssh.CryptoPublicKey)
			if !ok {
				return false
			}
		}
		rsaKey, ok := cryptoKey.CryptoPublicKey().(*rsa.PublicKey)
		return ok && rsaKey.N.BitLen() >= 2048 && rsaKey.N.BitLen() <= 8192
	default:
		return false
	}
}
