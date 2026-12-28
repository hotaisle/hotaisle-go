package api

import (
	"net/netip"

	"uuid"
)

// VirtualMachine represents a virtual machine instance
// swagger:model VirtualMachine
type VirtualMachine struct {
	// Durable lifecycle status. Readiness does not imply that a guest is powered on.
	// required: true
	// enum: ready,rebuild_queued,rebuilding,unavailable
	Status string `json:"status"`

	// Stable deployment identifier for this reservation
	// required: true
	// example: 195116dc-32ed-49e5-a738-5e2ad0cdd141
	DeploymentID uuid.UUID `json:"deployment_id"`

	// Current reservation, omitted when its start time is unknown.
	Reservation Reservation `json:"reservation,omitzero"`

	// VM Name
	// required: true
	// example: vm-01
	Name string `json:"name"`

	// VM description
	// example: Production web server
	Description string `json:"description"`

	// VM's primary IP address
	// required: true
	// example: 192.168.1.200
	IPAddress netip.Addr `json:"ip_address"`

	// SSH access details if available
	SSHAccess *ExternalService `json:"ssh_access,omitempty"`
}

// VirtualMachineDetails represents a virtual machine with detailed specifications
// swagger:model VirtualMachineDetails
type VirtualMachineDetails struct {
	// swagger:allOf
	VirtualMachine

	// swagger:allOf
	VirtualMachineSpecs
}

// VirtualMachineSpecs contains the specifications of a virtual machine
// swagger:model VirtualMachineSpecs
type VirtualMachineSpecs struct {
	// Total CPU Cores
	// required: true
	// example: 8
	CPUCores uint64 `json:"cpu_cores"`

	// Total RAM in bytes
	// required: true
	// example: 34359738368
	RAMCapacity uint64 `json:"ram_capacity"`

	// Total Disk in bytes
	// required: true
	// example: 107374182400
	DiskCapacity uint64 `json:"disk_capacity"`

	// CPU information
	// Extensions:
	// x-nullable: true
	CPU *CPUs `json:"cpus"`

	// GPU information if any GPUs are assigned
	// Extensions:
	// x-nullable: true
	GPUs []*GPUs `json:"gpus"`
}

// VMProvisionRequest represents a request to provision a virtual machine
// swagger:model VMProvisionRequest
type VMProvisionRequest struct {
	// VM specification requirements
	// swagger:allOf
	VirtualMachineSpecs

	// Optional URL to custom cloud-init user-data
	// When provided, the VM will be provisioned with this user-data applied
	// Note: This will significantly increase provisioning time as the VM will be rebuilt
	// example: https://example.com/my-user-data.yaml
	UserDataURL *string `json:"user_data_url,omitempty"`
}

// VMResetRequest represents a request to reset/rebuild a virtual machine
// swagger:model VMResetRequest
type VMResetRequest struct {
	// Optional URL to custom cloud-init user-data
	// When provided, the VM will be rebuilt with this user-data applied
	// example: https://example.com/my-user-data.yaml
	UserDataURL *string `json:"user_data_url,omitempty"`
}

// AvailableVirtualTypes is how many virtual machines of a given type are available to be deployed
// swagger:model AvailableVirtualMachineTypes
type AvailableVirtualMachineTypes struct {
	// Quantity of this VM Type available for deployment
	// required: true
	// example: 4
	Quantity int

	// Price per hour for on-demand usage in US Cents
	OnDemandPrice int64

	// Minimum reservation time in minutes
	// required: true
	// example: 30
	MinimumReservationMinutes int

	// Specs are the specifications of this VM type
	Specs VirtualMachineSpecs
}

// VirtualMachineUpdate represents the updateable fields for a virtual machine.
// swagger:model VirtualMachineUpdate
type VirtualMachineUpdate struct {
	// Virtual Machine description
	Description *string `json:"description,omitempty"`
}

// VirtualMachineState represents the current state of a virtual machine
// swagger:model VirtualMachineState
type VirtualMachineState struct {
	// The current state of the virtual machine.
	// Values can include "running", "shut off", "paused", etc.
	//
	// required: true
	// example: running
	State string `json:"state"`

	// The host where the VM is running
	//
	// required: true
	// example: vm-host-01
	Host string `json:"host"`
}
