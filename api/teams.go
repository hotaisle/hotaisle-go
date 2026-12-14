package api

import (
	"time"
)

const (
	RoleOwner     = "owner"
	RolePurchaser = "purchaser"
	RoleOperator  = "operator"
	RoleUser      = "user"
)

// ValidTeamRoles returns a fresh slice of all valid team membership roles.
func ValidTeamRoles() []string {
	return []string{RoleOwner, RolePurchaser, RoleOperator, RoleUser}
}

// ValidTeamRole reports whether role is a valid team membership role.
func ValidTeamRole(role string) bool {
	switch role {
	case RoleOwner, RolePurchaser, RoleOperator, RoleUser:
		return true
	default:
		return false
	}
}

// TeamRoleDescription returns a short human-readable description for a team role.
func TeamRoleDescription(role string) string {
	switch role {
	case RoleOwner:
		return "manage team members"
	case RolePurchaser:
		return "purchase credits for team"
	case RoleOperator:
		return "perform lifecycle operations on resources (create/delete/console/reboot/shutdown)"
	case RoleUser:
		return "login to resources over ssh"
	default:
		return ""
	}
}

// ValidAPIKeyUserRoles returns a fresh slice of all valid API-key user roles.
func ValidAPIKeyUserRoles() []string {
	return []string{RoleOwner, RoleUser}
}

// ValidAPIKeyUserRole reports whether role is a valid API-key user role.
func ValidAPIKeyUserRole(role string) bool {
	return role == RoleOwner || role == RoleUser
}

// APIKeyUserRoleDescription returns a short human-readable description for an API-key user role.
func APIKeyUserRoleDescription(role string) string {
	switch role {
	case RoleOwner:
		return "edit user name, create/delete/edit api and ssh keys"
	case RoleUser:
		return "cannot edit user"
	default:
		return ""
	}
}

// Team represents a team
// swagger:model Team
type Team struct {
	// Team's unique identifier handle
	// required: true
	// example: acme-corporation
	// Extensions:
	// x-order: "0"
	Handle string `json:"handle"`

	// Team's display name
	// required: true
	// example: Acme Corporation
	// Extensions:
	// x-order: "1"
	Name string `json:"name"`

	// Team description
	// Extensions:
	// x-order: "2"
	Description string `json:"description"`

	// Maximum number of virtual machines this team can create
	// example: 10
	// Extensions:
	// x-order: "4"
	MaximumVirtualMachines int `json:"maximum_virtual_machines,omitempty"`

	// Maximum number of bare metal servers this team can create
	// example: 5
	// Extensions:
	// x-order: "5"
	MaximumBareMetalServers int `json:"maximum_bare_metal_servers,omitempty"`
}

// UserTeam represents a team that the user belongs to
// swagger:model UserTeam
type UserTeam struct {
	// swagger:allOf
	Team

	// The complete list of roles this user has on the team
	// required: true
	// example: ["owner", "purchaser", "operator"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	// Extensions:
	// x-order: "3"
	Roles []string `json:"roles"`

	// The list of effective roles that this authenticated request has, based on API Key restrictions
	// required: true
	// example: ["operator", "user"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	// Extensions:
	// x-order: "4"
	EffectiveRoles []string `json:"effective_roles"`

	// Whether this membership is a pending invitation.
	// example: true
	// Extensions:
	// x-order: "5"
	Invitation bool `json:"invitation,omitempty"`
}

// UserTeamWithMembers represents a team with detailed member information
// swagger:model UserTeamWithMembers
type UserTeamWithMembers struct {
	// swagger:allOf
	UserTeam

	// Team members
	// Extensions:
	// x-order: "6"
	Members []TeamMember `json:"members"`
}

// UserTeamDetails represents a team with detailed information including members and resources
// swagger:model UserTeamDetails
type UserTeamDetails struct {
	// swagger:allOf
	UserTeamWithMembers

	// Bare metal servers
	// Extensions:
	// x-order: "7"
	BareMetalServers []BareMetalServer `json:"bare_metal_servers"`

	// Virtual Machines
	// Extensions:
	// x-order: "8"
	VirtualMachines []VirtualMachine `json:"virtual_machines"`
}

// TeamMember represents a team member or pending invitation
// swagger:model TeamMember
type TeamMember struct {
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

	// The complete list of roles this user has on the team
	// required: true
	// example: ["owner", "purchaser", "operator"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	Roles []string `json:"roles"`

	// Whether this membership is a pending invitation.
	// example: true
	Invitation bool `json:"invitation,omitempty"`
}

// TeamInvitationRequest contains the information needed to invite a user to a team
// swagger:model TeamInvitationRequest
type TeamInvitationRequest struct {
	// Invitee's full name
	// required: true
	// example: John Doe
	// maxLength: 100
	Name string `json:"name"`

	// Invitee's email address
	// required: true
	// example: john.doe@example.com
	// maxLength: 254
	Email string `json:"email"`

	// Roles to assign to the invitee
	// required: true
	// example: ["operator", "user"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	Roles []string `json:"roles"`
}

// TeamMemberUpdate represents the data needed to update a team member's roles
// swagger:model TeamMemberUpdate
type TeamMemberUpdate struct {
	// Updated roles for the team member
	// required: true
	// example: ["operator", "user"]
	// type: array
	// items.type: string
	// items.enum: ["owner", "purchaser", "operator", "user"]
	Roles []string `json:"roles"`
}

// TeamUpdate contains optional changes to a Team.
// swagger:model TeamUpdate
type TeamUpdate struct {
	// New Team handle. Omit to keep the current value.
	// example: acme-corporation
	// Extensions:
	// x-order: "0"
	Handle *string `json:"handle,omitempty"`

	// New Team display name. Omit to keep the current value.
	// example: Acme Corporation
	// Extensions:
	// x-order: "1"
	Name *string `json:"name,omitempty"`

	// New Team description. Omit to keep the current value, or send an empty string to clear it.
	// Extensions:
	// x-order: "2"
	Description *string `json:"description,omitempty"`
}
