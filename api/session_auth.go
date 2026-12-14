package api

import (
	"errors"
	"strings"
	"time"
)

// TokenPair contains opaque credentials returned only by login or refresh.
// swagger:model TokenPair
type TokenPair struct {
	// Short-lived resource credential. Send only in Authorization: Bearer.
	// required: true
	AccessToken AccessToken `json:"access_token"`
	// Single-use refresh credential. Retain privately; never send on resource requests.
	// required: true
	RefreshToken RefreshToken `json:"refresh_token"`
	// The resource authentication scheme, always Bearer.
	// required: true
	TokenType string `json:"token_type"`
	// Access credential deadline, capped by the logical session's absolute deadline.
	// required: true
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
	// Refresh credential deadline; idle expiration or revocation may end authority sooner.
	// required: true
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	// Fixed absolute session deadline, measured from the original authentication.
	// required: true
	SessionExpiresAt time.Time `json:"session_expires_at"`
	// Public identifier shared by all token rotations in this session.
	// required: true
	SessionHandle string `json:"session_handle"`
}

// Validate rejects incomplete or expired exchanges before a client installs credentials.
func (p TokenPair) Validate(now time.Time) error {
	accessBody, ok := strings.CutPrefix(string(p.AccessToken), "ha_at_")
	if !ok || !validOpaqueValue(accessBody) {
		return errors.New("invalid access token in session response")
	}
	refreshBody, ok := strings.CutPrefix(string(p.RefreshToken), "ha_rt_")
	if !ok || !validOpaqueValue(refreshBody) {
		return errors.New("invalid refresh token in session response")
	}
	if p.TokenType != "Bearer" || !validOpaqueValue(p.SessionHandle) ||
		!p.AccessTokenExpiresAt.After(now) || !p.RefreshTokenExpiresAt.After(now) ||
		!p.SessionExpiresAt.After(now) || p.AccessTokenExpiresAt.After(p.SessionExpiresAt) ||
		p.RefreshTokenExpiresAt.After(p.SessionExpiresAt) {
		return errors.New("invalid session response deadlines or identity")
	}
	return nil
}

func validOpaqueValue(value string) bool {
	if value == "" {
		return false
	}
	for i := range len(value) {
		if value[i] <= ' ' || value[i] >= 0x7f {
			return false
		}
	}
	return true
}

// SSHChallengeRequest requests a login challenge for the User's registered SSH key.
// swagger:model SSHChallengeRequest
type SSHChallengeRequest struct {
	// The User's registered public key in OpenSSH authorized-key format, without key options.
	// required: true
	PublicKey string `json:"public_key"`
}

// SSHChallengeResponse contains an authenticated stateless payload to sign with SSHSIG.
// swagger:model SSHChallengeResponse
type SSHChallengeResponse struct {
	// Sign these exact UTF-8 string bytes with the User's SSH private key using SSHSIG namespace hotaisle-api-login.
	// required: true
	Challenge string `json:"challenge"`
	// Server-authenticated proof deadline.
	// required: true
	ExpiresAt time.Time `json:"expires_at"`
}

// SSHProofRequest carries the User's SSHSIG signature over the issued challenge.
// swagger:model SSHProofRequest
type SSHProofRequest struct {
	// Exact challenge string returned by the challenge operation.
	// required: true
	Challenge string `json:"challenge"`
	// Armored OpenSSH SSHSIG signature made with the private key matching the challenge request's public key.
	// required: true
	Signature string `json:"signature"`
}

// LogoutRequest revokes the logical session associated with a refresh credential.
// swagger:model LogoutRequest
type LogoutRequest struct {
	// Current or previously rotated refresh credential from the session to revoke.
	// required: true
	RefreshToken RefreshToken `json:"refresh_token"`
}
