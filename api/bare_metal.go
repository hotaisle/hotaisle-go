package api

import (
	"net/netip"
	"time"

	"uuid"
)

// BareMetalServer represents a bare metal server
// swagger:model BareMetalServer
type BareMetalServer struct {
	// Stable deployment identifier for this reservation
	// required: true
	// example: 195116dc-32ed-49e5-a738-5e2ad0cdd141
	DeploymentID uuid.UUID `json:"deployment_id"`

	// Current reservation, omitted when its start time is unknown.
	Reservation Reservation `json:"reservation,omitzero"`

	// Server Name
	// required: true
	// example: server-01
	Name string `json:"name"`

	// Server description
	// example: Production database server
	Description string `json:"description"`

	// Server's primary IP address
	// required: true
	// example: 192.168.1.100
	IPAddress netip.Addr `json:"ip_address"`

	// SSH access details if available
	SSHAccess *ExternalService `json:"ssh_access,omitempty"`

	// Server manufacturer
	// required: true
	// example: Dell
	Manufacturer string `json:"manufacturer"`

	// Server model
	// required: true
	// example: PowerEdge XE9680
	Model string `json:"model"`

	// Indicates if Hot Aisle Support is permitted to login to this server
	SupportAccessEnabled bool `json:"support_access_enabled"`
}

// BareMetalServerDetails represents a bare metal server with detailed hardware specifications
// swagger:model BareMetalServerDetails
type BareMetalServerDetails struct {
	// swagger:allOf
	BareMetalServer

	// swagger:allOf
	BareMetalServerSpecs

	OSStatus BareMetalServerOSStatus `json:"os_status"`
}

// BareMetalServerOSStatus represents the current state of OS installation on a server
// swagger:model BareMetalServerOSStatus
type BareMetalServerOSStatus struct {
	// OS Selection
	//
	// required: true
	// enum: ["ubuntu-2404.4", "ubuntu-2604"]
	// example: ubuntu-2404.4
	OSSelection string `json:"os_selection"`

	// OS Install Status
	//
	// The current stage in the OS installation process.
	// Progresses through various states from "shutting_down" through "installing_os" to "installed" or "failed" if an error occurs
	// required: true
	// enum: ["shutting_down", "ac_reset", "bios_reset", "booting_installer", "installing_os", "finalizing_os", "first_boot", "first_boot_tasks", "installed", "failed"]
	// example: installed
	OSStatus string `json:"os_install_status"`

	// Last Imaging Update Timestamp
	//
	// The date and time when the OS installation status was last updated
	// Can be used to track progress and determine if the installation process is active
	// required: true
	// example: 2024-12-10T19:20:04.825Z
	LastImagingUpdate time.Time `json:"last_imaging_update"`
}

// BareMetalServerSpecs contains the hardware specifications of a server
// swagger:model BareMetalServerSpecs
type BareMetalServerSpecs struct {
	// Total CPU Cores
	// required: true
	// example: 64
	CPUCores uint64 `json:"cpu_cores"`

	// Total RAM in bytes
	// required: true
	// example: 549755813888
	RAMCapacity uint64 `json:"ram_capacity"`

	// Total Disk in bytes
	// required: true
	// example: 4398046511104
	DiskCapacity uint64 `json:"disk_capacity"`

	// Detailed CPU information
	// Extensions:
	// x-nullable: true
	CPUs []*CPUs `json:"cpus"`

	// Detailed memory module information
	// Extensions:
	// x-nullable: true
	MemoryModules []*MemoryModules `json:"memory_modules"`

	// Detailed disk information
	// Extensions:
	// x-nullable: true
	Disks []*Disks `json:"disks"`

	// Detailed GPU information if present
	// Extensions:
	// x-nullable: true
	GPUs []*GPUs `json:"gpus"`
}

// BareMetalServerPowerState represents the current power status of a server
// swagger:model BareMetalServerPowerState
type BareMetalServerPowerState struct {
	// The current power state of the server reported by the server.
	// Values can be "On" or "Off".
	//
	// required: true
	// enum: ["On", "Off"]
	// example: On
	State string `json:"state"`
}

// BareMetalServerUpdate represents a bare metal server
// swagger:model BareMetalServerUpdate
type BareMetalServerUpdate struct {
	// Bare Metal Server description
	Description *string `json:"description,omitempty"`
}

// BareMetalServerConsoleURL has a temporary URL that can be used to access a local console
// swagger:model BareMetalServerConsoleURL
type BareMetalServerConsoleURL struct {
	// URL for console access
	//
	// required: true
	URL string `json:"url"`
}

// AvailableBareMetalTypes is how many bare metal servers of a given type are available to be reserved
// swagger:model AvailableBareMetalTypes
type AvailableBareMetalTypes struct {
	// Quantity of this server type available for reservation
	// required: true
	// example: 4
	Quantity int

	// Price per hour for on-demand usage in US Cents
	OnDemandPrice int64

	// Minimum reservation time in minutes
	// required: true
	// example: 480
	MinimumReservationMinutes int

	// Specs are the hardware specifications of this server type
	Specs BareMetalServerSpecs
}

// BareMetalServerReservation represents a request to reserve a bare metal server
// swagger:model BareMetalServerReservation
type BareMetalServerReservation struct {
	// Server description
	// example: Production GPU server for machine learning workloads
	Description string `json:"description"`

	// Hardware specifications of the server type to reserve
	// required: true
	Specs BareMetalServerSpecs `json:"specs"`
}

// BareMetalServerReservationResponse represents the response after successfully reserving a server
// swagger:model BareMetalServerReservationResponse
type BareMetalServerReservationResponse struct {
	// swagger:allOf
	BareMetalServer

	// Hardware specifications of the reserved server
	BareMetalServerSpecs `json:"specs"`

	// OS installation status
	OSStatus BareMetalServerOSStatus `json:"os_status"`
}
