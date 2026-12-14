package api

import (
	"time"
)

// GetUserResponse represents information about the authenticated user and their teams
// swagger:model GetUserResponse
type GetUserResponse struct {
	// User's basic information
	// required: true
	User User `json:"user"`

	// Teams the user belongs to
	// required: true
	Teams []UserTeam `json:"teams"`
}

// User represents a registered user in the system
// swagger:model User
type User struct {
	// User's full name
	// required: true
	// example: John Doe
	Name string `json:"name"`

	// User's email address
	// required: true
	// example: john.doe@example.com
	Email Email `json:"email"`

	// When the user account was created
	// required: true
	// example: 2025-04-10T14:30:00Z
	Created time.Time `json:"created"`

	// Whether email-link authentication is enabled for this User.
	// required: true
	EmailAuthEnabled bool `json:"email_auth_enabled"`
}

// UserUpdate represents the updateable fields for a user
// swagger:model UserUpdate
type UserUpdate struct {
	// User's full name
	// required: true
	// example: Jane Smith
	Name string `json:"name"`
}

// EmailAuthSettings represents the current email authentication preference.
// swagger:model EmailAuthSettings
type EmailAuthSettings struct {
	// Whether email-link authentication is enabled.
	// required: true
	Enabled bool `json:"enabled"`
}

// EmailAuthUpdate changes the email authentication preference.
// swagger:model EmailAuthUpdate
type EmailAuthUpdate struct {
	// Explicitly enable or disable email-link authentication.
	// required: true
	Enabled *bool `json:"enabled"`
}

// SSHKeyRequest represents the data needed to add a new SSH key
// swagger:model SSHKeyRequest
type SSHKeyRequest struct {
	// SSH public key in the authorized key format of <type> <public_key> <comment>
	// required: true
	// example: ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC... user@example.com
	AuthorizedKey string `json:"authorized_key"`
}

// SSHKey represents an SSH public key associated with a user
// swagger:model SSHKey
type SSHKey struct {
	// The type of SSH key (e.g., ssh-rsa, ssh-ed25519)
	// required: true
	// example: ssh-rsa
	Type string `json:"type"`

	// The base64-encoded public key portion
	// required: true
	// example: AAAAB3NzaC1yc2EAAAADAQABAAABgQC...
	PublicKey string `json:"public_key"`

	// A descriptive comment or label for the key
	// example: user@example.com
	Comment string `json:"comment"`

	// The unique fingerprint of the SSH key
	// required: true
	// example: SHA256:AbCdEfGhIjKlMnOpQrStUvWxYz12345678901234
	Fingerprint string `json:"fingerprint"`
}

func (s *SSHKey) AuthorizedKey() string {
	if s.Comment == "" {
		return s.Type + " " + s.PublicKey
	}
	return s.Type + " " + s.PublicKey + " " + s.Comment
}

// EmailLoginRequest starts a stateless email-link sign-in.
// swagger:model EmailLoginRequest
type EmailLoginRequest struct {
	// Mailbox to verify; no registration name is accepted.
	// required: true
	Email string `json:"email"`
}

// EmailLoginResponse contains the private authenticated ticket, never sent in email.
// swagger:model EmailLoginResponse
type EmailLoginResponse struct {
	// Normalized mailbox for this login attempt.
	// required: true
	Email Email `json:"email"`
	// Opaque private claim ticket retained only by the initiating client.
	// required: true
	ClaimTicket string `json:"claim_ticket"`
	// Server-derived deadline for the original approval link.
	// required: true
	ExpiresAt time.Time `json:"expires_at"`
}

// EmailLoginClaimRequest authenticates a wait or completion in the original client.
// swagger:model EmailLoginClaimRequest
type EmailLoginClaimRequest struct {
	// Private ticket returned to this client at initiation, not the emailed token.
	// required: true
	ClaimTicket string `json:"claim_ticket"`
}

// Session describes a logical session without exposing its credentials.
// swagger:model Session
type Session struct {
	Handle            string    `json:"handle"`
	APIKeyPrefix      string    `json:"api_key_prefix,omitempty"`
	SSHKeyFingerprint string    `json:"ssh_key_fingerprint,omitempty"`
	Created           time.Time `json:"created"`
	AuthenticatedAt   time.Time `json:"authenticated_at"`
	ExpiresAt         time.Time `json:"expires_at"`
	IdleExpiresAt     time.Time `json:"idle_expires_at"`
	IsCurrent         bool      `json:"is_current"`
}
