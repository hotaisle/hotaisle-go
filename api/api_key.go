package api

import "time"

// UserAPIKey represents a user's API key
// swagger:model UserAPIKey
type UserAPIKey struct {
	// When the API key was created.
	// required: true
	// format: date-time
	Created time.Time `json:"created"`

	// When the API key was last updated, if recorded.
	// format: date-time
	Updated time.Time `json:"updated,omitzero"`

	// Stable public lookup prefix for the API key; never includes the ha_ak_ credential marker or secret.
	// example: 6ddfaa4539b4c7e046fe4b94
	// Extensions:
	// x-order: "0"
	Prefix string `json:"prefix"`

	// A descriptive label for the API key
	// example: Development key
	// Extensions:
	// x-order: "2"
	Label string `json:"label"`

	// The role this API Key has on the user
	// Keys with a user role of 'owner' can modify the user, including changing name, leaving or accepting invites to teams, and creating api keys
	// required: true
	// example: owner
	// enum: ["owner", "user"]
	// Extensions:
	// x-order: "3"
	UserRole string `json:"user_role"`

	// Teams that this API key has access to and the roles on each team
	// Extensions:
	// x-order: "4"
	Teams []UserAPIKeyTeam `json:"teams"`
}

// UserAPIKeyTeam represents a team that the API Key has access to
// swagger:model APIKeyTeam
type UserAPIKeyTeam struct {
	// swagger:allOf
	// Extensions:
	// x-order: "0"
	Team

	// The complete list of roles this API Key has on the team
	// required: true
	// example: ["owner", "purchaser", "operator"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	// Extensions:
	// x-order: "2"
	Roles []string `json:"roles"`
}

// UserAPIKeyWithToken represents an API key with its full token value
// Only returned when creating a new API key
// swagger:model UserAPIKeyWithToken
type UserAPIKeyWithToken struct {
	// swagger:allOf
	UserAPIKey

	// The full token value. This is the only time the full token will be returned, as it is not stored plaintext on the server and cannot be recovered.
	// example: ha_ak_6ddfaa4539b4c7e046fe4b94.ee7003caf1bca1c01bb37b7a870af156d29bfdd5d86113eef99e2f476f91659c
	Token string `json:"token"`
}

// UserAPIKeyRequest represents the data needed to create or update an API key
// swagger:model UserAPIKeyRequest
type UserAPIKeyRequest struct {
	// A descriptive label for the API key
	// example: Development key
	// Extensions:
	// x-order: "0"
	Label *string `json:"label,omitempty"`

	// The role this API key has on the user
	// enum: ["owner", "user"]
	// example: user
	// Extensions:
	// x-order: "1"
	UserRole *string `json:"user_role,omitempty"`

	// Teams and their associated permissions for this API key
	// Extensions:
	// x-order: "2"
	Teams *[]UserAPIKeyTeamRoles `json:"teams,omitempty"`
}

// UserAPIKeyTeamRoles defines the permissions for an API key on a specific team
// swagger:model UserAPIKeyTeamRoles
type UserAPIKeyTeamRoles struct {
	// Team handle
	// required: true
	// example: hotaisle-development
	Team string `json:"team"`

	// The roles assigned to this API key for the team
	// required: true
	// example: ["operator", "user"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	Roles []string `json:"roles"`
}
