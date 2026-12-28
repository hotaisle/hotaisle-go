package hotaisle

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// VirtualMachine is a VM resource bound to its originating session and team.
type VirtualMachine struct {
	api.VirtualMachine
	team string
	s    *Session
}

func (s *Session) newVirtualMachine(teamHandle string, vm api.VirtualMachine) *VirtualMachine {
	return &VirtualMachine{VirtualMachine: vm, team: teamHandle, s: s}
}

func (t *Team) newVirtualMachine(vm api.VirtualMachine) *VirtualMachine {
	return t.s.newVirtualMachine(t.Handle, vm)
}

func virtualMachineURL(team, vm string) string {
	return teamURL(team) + "virtual_machines/" + url.PathEscape(vm) + "/"
}

// VirtualMachineDetails includes a VM's specifications and lifecycle operations.
type VirtualMachineDetails struct {
	api.VirtualMachineDetails
	team string
	s    *Session
}

func (s *Session) newVirtualMachineDetails(teamHandle string, vm api.VirtualMachineDetails) *VirtualMachineDetails {
	return &VirtualMachineDetails{VirtualMachineDetails: vm, team: teamHandle, s: s}
}

// ListVirtualMachines lists the team's VMs with their specifications.
func (s *Session) ListVirtualMachines(ctx context.Context, teamHandle string) ([]*VirtualMachineDetails, error) {
	res, err := httputil.GetJSONResponse[[]api.VirtualMachineDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"virtual_machines/", nil),
	)
	if err != nil {
		return nil, err
	}
	mapVM := func(vm api.VirtualMachineDetails) *VirtualMachineDetails {
		return s.newVirtualMachineDetails(teamHandle, vm)
	}
	return mapSlice(res, mapVM), nil
}

// ListVirtualMachines lists this team's VMs with their specifications.
func (t *Team) ListVirtualMachines(ctx context.Context) ([]*VirtualMachineDetails, error) {
	return t.s.ListVirtualMachines(ctx, t.Handle)
}

func (s *Session) GetVirtualMachine(ctx context.Context, teamHandle, vm string) (*VirtualMachineDetails, error) {
	res, err := httputil.GetJSONResponse[api.VirtualMachineDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, virtualMachineURL(teamHandle, vm), nil),
	)
	if err != nil {
		return nil, err
	}
	return s.newVirtualMachineDetails(teamHandle, res), nil
}

func (t *Team) GetVirtualMachine(ctx context.Context, vm string) (*VirtualMachineDetails, error) {
	return t.s.GetVirtualMachine(ctx, t.Handle, vm)
}

func (vm *VirtualMachine) Refresh(ctx context.Context) error {
	updated, err := vm.s.GetVirtualMachine(ctx, vm.team, vm.Name)
	if err != nil {
		return err
	}
	vm.VirtualMachine = updated.VirtualMachine
	return nil
}

func (vm *VirtualMachineDetails) Refresh(ctx context.Context) error {
	updated, err := vm.s.GetVirtualMachine(ctx, vm.team, vm.Name)
	if err != nil {
		return err
	}
	vm.VirtualMachineDetails = updated.VirtualMachineDetails
	return nil
}

func (s *Session) VirtualMachineSetDescription(ctx context.Context, teamHandle, vm, description string) error {
	update := api.VirtualMachineUpdate{Description: &description}
	resp, err := s.do(ctx, http.MethodPatch, virtualMachineURL(teamHandle, vm), update)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (vm *VirtualMachine) SetDescription(ctx context.Context, description string) error {
	err := vm.s.VirtualMachineSetDescription(ctx, vm.team, vm.Name, description)
	if err != nil {
		return err
	}
	vm.Description = description
	return nil
}

func (vm *VirtualMachineDetails) SetDescription(ctx context.Context, description string) error {
	err := vm.s.VirtualMachineSetDescription(ctx, vm.team, vm.Name, description)
	if err != nil {
		return err
	}
	vm.Description = description
	return nil
}

// VirtualMachineState represents the current state of a VM
type VirtualMachineState struct {
	api.VirtualMachineState
	team string
	vm   string
	s    *Session
}

// GetVirtualMachineState retrieves the current state of a virtual machine
func (s *Session) GetVirtualMachineState(ctx context.Context, teamHandle, vmName string) (*VirtualMachineState, error) {
	url := virtualMachineURL(teamHandle, vmName) + "state/"
	res, err := httputil.GetJSONResponse[api.VirtualMachineState](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, url, nil),
	)
	if err != nil {
		return nil, err
	}
	return &VirtualMachineState{
		VirtualMachineState: res,
		team:                teamHandle,
		vm:                  vmName,
		s:                   s,
	}, nil
}

// GetState retrieves the current state of a virtual machine
func (t *Team) GetVirtualMachineState(ctx context.Context, vmName string) (*VirtualMachineState, error) {
	return t.s.GetVirtualMachineState(ctx, t.Handle, vmName)
}

// GetState retrieves the state for this virtual machine
func (vm *VirtualMachine) GetState(ctx context.Context) (*VirtualMachineState, error) {
	return vm.s.GetVirtualMachineState(ctx, vm.team, vm.Name)
}

// GetState retrieves the state for this virtual machine
func (vm *VirtualMachineDetails) GetState(ctx context.Context) (*VirtualMachineState, error) {
	return vm.s.GetVirtualMachineState(ctx, vm.team, vm.Name)
}

// GetVirtualMachineSSHHostKeys retrieves the SSH host keys observed from a virtual machine.
func (s *Session) GetVirtualMachineSSHHostKeys(
	ctx context.Context, teamHandle, vmName string,
) (*api.SSHHostKeys, error) {
	res, err := httputil.GetJSONResponse[api.SSHHostKeys](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, virtualMachineURL(teamHandle, vmName)+"ssh_host_keys/", nil),
	)
	if err != nil {
		return nil, err
	}
	return validateSSHHostKeys(res, "virtual machine")
}

// GetVirtualMachineSSHHostKeys retrieves the SSH host keys observed from a virtual machine.
func (t *Team) GetVirtualMachineSSHHostKeys(ctx context.Context, vmName string) (*api.SSHHostKeys, error) {
	return t.s.GetVirtualMachineSSHHostKeys(ctx, t.Handle, vmName)
}

// SSHHostKeys retrieves the SSH host keys observed from this virtual machine.
func (vm *VirtualMachine) SSHHostKeys(ctx context.Context) (*api.SSHHostKeys, error) {
	return vm.s.GetVirtualMachineSSHHostKeys(ctx, vm.team, vm.Name)
}

// SSHHostKeys retrieves the SSH host keys observed from this virtual machine.
func (vm *VirtualMachineDetails) SSHHostKeys(ctx context.Context) (*api.SSHHostKeys, error) {
	return vm.s.GetVirtualMachineSSHHostKeys(ctx, vm.team, vm.Name)
}

// StartVM starts a virtual machine that is currently stopped
func (s *Session) StartVM(ctx context.Context, teamHandle, vmName string) error {
	url := virtualMachineURL(teamHandle, vmName) + "start/"
	resp, err := s.do(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// StartVM starts a virtual machine that is currently stopped
func (t *Team) StartVM(ctx context.Context, vmName string) error {
	return t.s.StartVM(ctx, t.Handle, vmName)
}

// Start starts this virtual machine
func (vm *VirtualMachine) Start(ctx context.Context) error {
	return vm.s.StartVM(ctx, vm.team, vm.Name)
}

// Start starts this virtual machine
func (vm *VirtualMachineDetails) Start(ctx context.Context) error {
	return vm.s.StartVM(ctx, vm.team, vm.Name)
}

// Start starts this virtual machine
func (vm *VirtualMachineState) Start(ctx context.Context) error {
	return vm.s.StartVM(ctx, vm.team, vm.vm)
}

// ShutdownVM sends a graceful shutdown signal to a running virtual machine
func (s *Session) ShutdownVM(ctx context.Context, teamHandle, vmName string) error {
	url := virtualMachineURL(teamHandle, vmName) + "shutdown/"
	resp, err := s.do(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// ShutdownVM sends a graceful shutdown signal to a running virtual machine
func (t *Team) ShutdownVM(ctx context.Context, vmName string) error {
	return t.s.ShutdownVM(ctx, t.Handle, vmName)
}

// Shutdown sends a graceful shutdown signal to this virtual machine
func (vm *VirtualMachine) Shutdown(ctx context.Context) error {
	return vm.s.ShutdownVM(ctx, vm.team, vm.Name)
}

// Shutdown sends a graceful shutdown signal to this virtual machine
func (vm *VirtualMachineDetails) Shutdown(ctx context.Context) error {
	return vm.s.ShutdownVM(ctx, vm.team, vm.Name)
}

// Shutdown sends a graceful shutdown signal to this virtual machine
func (vm *VirtualMachineState) Shutdown(ctx context.Context) error {
	return vm.s.ShutdownVM(ctx, vm.team, vm.vm)
}

// StopVM forcefully stops a running virtual machine
func (s *Session) StopVM(ctx context.Context, teamHandle, vmName string) error {
	url := virtualMachineURL(teamHandle, vmName) + "stop/"
	resp, err := s.do(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// StopVM forcefully stops a running virtual machine
func (t *Team) StopVM(ctx context.Context, vmName string) error {
	return t.s.StopVM(ctx, t.Handle, vmName)
}

// Stop forcefully stops this virtual machine
func (vm *VirtualMachine) Stop(ctx context.Context) error {
	return vm.s.StopVM(ctx, vm.team, vm.Name)
}

// Stop forcefully stops this virtual machine
func (vm *VirtualMachineDetails) Stop(ctx context.Context) error {
	return vm.s.StopVM(ctx, vm.team, vm.Name)
}

// Stop forcefully stops this virtual machine
func (vm *VirtualMachineState) Stop(ctx context.Context) error {
	return vm.s.StopVM(ctx, vm.team, vm.vm)
}

// RebuildVM queues a rebuild to the initial state, deleting all data when processed.
// Pass a non-nil req to apply optional custom cloud-init user-data during the rebuild.
func (s *Session) RebuildVM(ctx context.Context, teamHandle, vmName string, req *api.VMResetRequest) error {
	url := virtualMachineURL(teamHandle, vmName) + "rebuild/"
	var body any
	if req != nil {
		body = req
	}
	resp, err := s.do(ctx, http.MethodPost, url, body)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// RebuildVM queues a rebuild to the initial state, deleting all data when processed.
// Pass a non-nil req to apply optional custom cloud-init user-data during the rebuild.
func (t *Team) RebuildVM(ctx context.Context, vmName string, req *api.VMResetRequest) error {
	return t.s.RebuildVM(ctx, t.Handle, vmName, req)
}

// Rebuild queues a rebuild to the initial state, deleting all data when processed.
// Pass a non-nil req to apply optional custom cloud-init user-data during the rebuild.
func (vm *VirtualMachine) Rebuild(ctx context.Context, req *api.VMResetRequest) error {
	return vm.s.RebuildVM(ctx, vm.team, vm.Name, req)
}

// Rebuild queues a rebuild to the initial state, deleting all data when processed.
// Pass a non-nil req to apply optional custom cloud-init user-data during the rebuild.
func (vm *VirtualMachineDetails) Rebuild(ctx context.Context, req *api.VMResetRequest) error {
	return vm.s.RebuildVM(ctx, vm.team, vm.Name, req)
}

// Rebuild queues a rebuild to the initial state, deleting all data when processed.
// Pass a non-nil req to apply optional custom cloud-init user-data during the rebuild.
func (vm *VirtualMachineState) Rebuild(ctx context.Context, req *api.VMResetRequest) error {
	return vm.s.RebuildVM(ctx, vm.team, vm.vm, req)
}

// HardResetVM forcibly resets a running virtual machine (equivalent to pressing the reset button)
func (s *Session) HardResetVM(ctx context.Context, teamHandle, vmName string) error {
	url := virtualMachineURL(teamHandle, vmName) + "hard-reset/"
	resp, err := s.do(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// HardResetVM forcibly resets a running virtual machine (equivalent to pressing the reset button)
func (t *Team) HardResetVM(ctx context.Context, vmName string) error {
	return t.s.HardResetVM(ctx, t.Handle, vmName)
}

// HardReset forcibly resets this running virtual machine (equivalent to pressing the reset button)
func (vm *VirtualMachine) HardReset(ctx context.Context) error {
	return vm.s.HardResetVM(ctx, vm.team, vm.Name)
}

// HardReset forcibly resets this running virtual machine (equivalent to pressing the reset button)
func (vm *VirtualMachineDetails) HardReset(ctx context.Context) error {
	return vm.s.HardResetVM(ctx, vm.team, vm.Name)
}

// HardReset forcibly resets this running virtual machine (equivalent to pressing the reset button)
func (vm *VirtualMachineState) HardReset(ctx context.Context) error {
	return vm.s.HardResetVM(ctx, vm.team, vm.vm)
}

// RebootVM gracefully reboots a running virtual machine through the ACPI interface
func (s *Session) RebootVM(ctx context.Context, teamHandle, vmName string) error {
	url := virtualMachineURL(teamHandle, vmName) + "reboot/"
	resp, err := s.do(ctx, http.MethodPost, url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// RebootVM gracefully reboots a running virtual machine through the ACPI interface
func (t *Team) RebootVM(ctx context.Context, vmName string) error {
	return t.s.RebootVM(ctx, t.Handle, vmName)
}

// Reboot gracefully reboots this running virtual machine through the ACPI interface
func (vm *VirtualMachine) Reboot(ctx context.Context) error {
	return vm.s.RebootVM(ctx, vm.team, vm.Name)
}

// Reboot gracefully reboots this running virtual machine through the ACPI interface
func (vm *VirtualMachineDetails) Reboot(ctx context.Context) error {
	return vm.s.RebootVM(ctx, vm.team, vm.Name)
}

// Reboot gracefully reboots this running virtual machine through the ACPI interface
func (vm *VirtualMachineState) Reboot(ctx context.Context) error {
	return vm.s.RebootVM(ctx, vm.team, vm.vm)
}

// DeleteVM completely deletes a virtual machine and all its resources
func (s *Session) DeleteVM(ctx context.Context, teamHandle, vmName string, force bool) error {
	url := virtualMachineURL(teamHandle, vmName)
	if force {
		url += forceQuery
	}
	resp, err := s.do(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// DeleteVM completely deletes a virtual machine and all its resources
func (t *Team) DeleteVM(ctx context.Context, vmName string, force bool) error {
	return t.s.DeleteVM(ctx, t.Handle, vmName, force)
}

// Delete completely deletes this virtual machine and all its resources
func (vm *VirtualMachine) Delete(ctx context.Context, force bool) error {
	return vm.s.DeleteVM(ctx, vm.team, vm.Name, force)
}

// Delete completely deletes this virtual machine and all its resources
func (vm *VirtualMachineDetails) Delete(ctx context.Context, force bool) error {
	return vm.s.DeleteVM(ctx, vm.team, vm.Name, force)
}

// Delete completely deletes this virtual machine and all its resources
func (vm *VirtualMachineState) Delete(ctx context.Context, force bool) error {
	return vm.s.DeleteVM(ctx, vm.team, vm.vm, force)
}

// ListAvailableVirtualMachines retrieves virtual machine types available to provision.
func (s *Session) ListAvailableVirtualMachines(
	ctx context.Context, teamHandle string,
) ([]*api.AvailableVirtualMachineTypes, error) {
	res, err := httputil.GetJSONResponse[[]*api.AvailableVirtualMachineTypes](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"virtual_machines/available/", nil),
	)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ListAvailableVirtualMachines retrieves virtual machine types available to provision.
func (t *Team) ListAvailableVirtualMachines(
	ctx context.Context,
) ([]*api.AvailableVirtualMachineTypes, error) {
	return t.s.ListAvailableVirtualMachines(ctx, t.Handle)
}

// ProvisionVirtualMachine assigns and provisions an available virtual machine matching the specified requirements.
func (s *Session) ProvisionVirtualMachine(
	ctx context.Context, teamHandle string, req api.VMProvisionRequest, force bool,
) (*VirtualMachineDetails, error) {
	requestURL := teamURL(teamHandle) + "virtual_machines/"
	if force {
		requestURL += forceQuery
	}
	res, err := httputil.GetJSONResponse[api.VirtualMachineDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, requestURL, req),
	)
	if err != nil {
		return nil, err
	}
	return s.newVirtualMachineDetails(teamHandle, res), nil
}

// ProvisionVirtualMachine assigns and provisions an available virtual machine matching the specified requirements.
func (t *Team) ProvisionVirtualMachine(
	ctx context.Context, req api.VMProvisionRequest, force bool,
) (*VirtualMachineDetails, error) {
	return t.s.ProvisionVirtualMachine(ctx, t.Handle, req, force)
}
