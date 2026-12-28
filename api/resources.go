package api

import (
	"net/netip"
	"time"
)

// Reservation describes the current assignment of a machine to a Team.
// swagger:model Reservation
type Reservation struct {
	// Time the reservation began, independent of boot or reinstall time.
	// required: true
	// example: 2026-06-12T14:30:00Z
	StartedAt time.Time `json:"started_at"`
}

// ExternalService represents information about an externally accessible service
// swagger:model ExternalService
type ExternalService struct {
	// Public IP address for service access
	// required: true
	// example: 203.0.113.10
	IPAddress netip.Addr `json:"ip_address"`

	// Service port number
	// required: true
	// example: 22
	Port int `json:"port"`

	// DNS hostname for the service if available
	// example: server1.example.com
	DNSName string `json:"dns_name"`
}

// SSHHostKey represents an SSH host public key observed from a server.
// swagger:model SSHHostKey
type SSHHostKey struct {
	// SSH key algorithm type (for example, ssh-ed25519, ecdsa-sha2-nistp256, or ssh-rsa)
	// required: true
	// example: ssh-ed25519
	Type string `json:"type"`

	// Base64-encoded SSH public key wire payload
	// required: true
	// example: AAAAC3NzaC1lZDI1NTE5AAAAINdamAGCsQq31Uv+08lkBzoO4XLz2qYjJa8CGmj3B1Ea
	PublicKey string `json:"public_key"`

	// SHA-256 fingerprint of the SSH host key
	// required: true
	// example: SHA256:bbXpuKG6zhzdmnxq256TlqzFBzRl2f6OOg722cYNbU8
	Fingerprint string `json:"fingerprint"`
}

// AuthorizedKey returns the host key in OpenSSH public key format (<type> <public_key>).
func (k SSHHostKey) AuthorizedKey() string {
	return k.Type + " " + k.PublicKey
}

// SSHHostKeys contains the SSH host keys observed from a server over the internal network.
// swagger:model SSHHostKeys
type SSHHostKeys struct {
	// Observed SSH host keys ordered by algorithm preference
	// required: true
	HostKeys []SSHHostKey `json:"host_keys"`

	// UTC timestamp when the server's SSH host keys were observed
	// required: true
	// example: 2026-06-12T14:30:00Z
	ObservedAt time.Time `json:"observed_at"`
}

// Components represents common attributes for hardware components
// swagger:model Components
type Components struct {
	// Number of components of this type
	// required: true
	// example: 4
	Count uint64 `json:"count"`

	// Component manufacturer
	// required: true
	// example: Intel
	Manufacturer string `json:"manufacturer"`

	// Component model
	// required: true
	// example: Xeon Platinum 8470
	Model string `json:"model"`
}

// CPUs represents processor information
// swagger:model CPUs
type CPUs struct {
	// swagger:allOf
	Components

	// Cores per processor
	// required: true
	// example: 32
	Cores uint64 `json:"cores"`

	// CPU Frequency in Hertz
	// required: true
	// example: 2600000000
	Frequency uint64 `json:"frequency"`
}

func (c *CPUs) TotalCores() uint64 {
	return c.Count * c.Cores
}

// MemoryModules represents memory module information
// swagger:model MemoryModules
type MemoryModules struct {
	// swagger:allOf
	Components

	// Capacity in bytes per module
	// required: true
	// example: 34359738368
	Capacity uint64 `json:"capacity"`
}

func (m *MemoryModules) TotalCapacity() uint64 {
	return m.Count * m.Capacity
}

// Disks represents storage device information
// swagger:model Disks
type Disks struct {
	// swagger:allOf
	Components

	// Disk type, NVMe or SATA-SSD
	// required: true
	// example: NVMe
	// enum: ["NVMe", "SATA SSD"]
	Type string `json:"type"`

	// Capacity in bytes per disk
	// required: true
	// example: 1099511627776
	Capacity uint64 `json:"capacity"`
}

func (d *Disks) TotalCapacity() uint64 {
	return d.Count * d.Capacity
}

// GPUs represents graphics processing unit information
// swagger:model GPUs
type GPUs struct {
	// Number of GPUs of this type
	// required: true
	// example: 4
	Count uint64 `json:"count"`

	// GPU manufacturer
	// example: AMD
	Manufacturer string `json:"manufacturer"`

	// GPU model
	// example: MI300X
	Model string `json:"model"`
}
