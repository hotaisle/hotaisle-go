package hotaisle

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// BareMetalServer is a server resource bound to its originating session and team.
type BareMetalServer struct {
	api.BareMetalServer
	team string
	s    *Session
}

func (s *Session) newBareMetalServer(teamHandle string, server api.BareMetalServer) *BareMetalServer {
	return &BareMetalServer{BareMetalServer: server, team: teamHandle, s: s}
}

func (t *Team) newBareMetalServer(server api.BareMetalServer) *BareMetalServer {
	return t.s.newBareMetalServer(t.Handle, server)
}

func bareMetalServerURL(team, server string) string {
	return teamURL(team) + "bare_metal/" + url.PathEscape(server) + "/"
}

// BareMetalServerDetails includes server specifications and lifecycle operations.
type BareMetalServerDetails struct {
	api.BareMetalServerDetails
	team string
	s    *Session
}

func (s *Session) newBareMetalServerDetails(
	teamHandle string, server api.BareMetalServerDetails,
) *BareMetalServerDetails {
	return &BareMetalServerDetails{BareMetalServerDetails: server, team: teamHandle, s: s}
}

// ListBareMetalServers lists the team's servers with their specifications.
func (s *Session) ListBareMetalServers(ctx context.Context, teamHandle string) ([]*BareMetalServerDetails, error) {
	res, err := httputil.GetJSONResponse[[]api.BareMetalServerDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"bare_metal/", nil),
	)
	if err != nil {
		return nil, err
	}
	mapBM := func(bm api.BareMetalServerDetails) *BareMetalServerDetails {
		return s.newBareMetalServerDetails(teamHandle, bm)
	}
	return mapSlice(res, mapBM), nil
}

// ListBareMetalServers lists this team's servers with their specifications.
func (t *Team) ListBareMetalServers(ctx context.Context) ([]*BareMetalServerDetails, error) {
	return t.s.ListBareMetalServers(ctx, t.Handle)
}

// ListAvailableBareMetalServers lists bare-metal configurations available to reserve.
func (s *Session) ListAvailableBareMetalServers(
	ctx context.Context, teamHandle string,
) ([]*api.AvailableBareMetalTypes, error) {
	res, err := httputil.GetJSONResponse[[]*api.AvailableBareMetalTypes](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"bare_metal/available/", nil),
	)
	if err != nil {
		return nil, err
	}
	return res, nil
}

// ListAvailableBareMetalServers lists configurations available to this team.
func (t *Team) ListAvailableBareMetalServers(ctx context.Context) ([]*api.AvailableBareMetalTypes, error) {
	return t.s.ListAvailableBareMetalServers(ctx, t.Handle)
}

func (s *Session) GetBareMetalServer(ctx context.Context, teamHandle, server string) (*BareMetalServerDetails, error) {
	res, err := httputil.GetJSONResponse[api.BareMetalServerDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, bareMetalServerURL(teamHandle, server), nil),
	)
	if err != nil {
		return nil, err
	}
	return s.newBareMetalServerDetails(teamHandle, res), nil
}

func (t *Team) GetBareMetalServer(ctx context.Context, server string) (*BareMetalServerDetails, error) {
	return t.s.GetBareMetalServer(ctx, t.Handle, server)
}

func (bm *BareMetalServer) Refresh(ctx context.Context) error {
	updated, err := bm.s.GetBareMetalServer(ctx, bm.team, bm.Name)
	if err != nil {
		return err
	}
	bm.BareMetalServer = updated.BareMetalServer
	return nil
}

func (bm *BareMetalServerDetails) Refresh(ctx context.Context) error {
	updated, err := bm.s.GetBareMetalServer(ctx, bm.team, bm.Name)
	if err != nil {
		return err
	}
	bm.BareMetalServerDetails = updated.BareMetalServerDetails
	return nil
}

func (s *Session) GetBareMetalServerPowerState(ctx context.Context, teamHandle, server string) (string, error) {
	res, err := httputil.GetJSONResponse[api.BareMetalServerPowerState](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, bareMetalServerURL(teamHandle, server)+"power/", nil),
	)
	if err != nil {
		return "", err
	}
	if res.State == "" {
		return "", errors.New("bare metal server power state response is missing the state")
	}
	return res.State, nil
}

func (bm *BareMetalServer) PowerState(ctx context.Context) (string, error) {
	return bm.s.GetBareMetalServerPowerState(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) PowerState(ctx context.Context) (string, error) {
	return bm.s.GetBareMetalServerPowerState(ctx, bm.team, bm.Name)
}

// GetBareMetalServerSSHHostKeys retrieves the SSH host keys observed from a bare metal server.
func (s *Session) GetBareMetalServerSSHHostKeys(
	ctx context.Context, teamHandle, server string,
) (*api.SSHHostKeys, error) {
	res, err := httputil.GetJSONResponse[api.SSHHostKeys](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, bareMetalServerURL(teamHandle, server)+"ssh_host_keys/", nil),
	)
	if err != nil {
		return nil, err
	}
	return validateSSHHostKeys(res, "bare metal server")
}

// GetBareMetalServerSSHHostKeys retrieves the SSH host keys observed from a bare metal server.
func (t *Team) GetBareMetalServerSSHHostKeys(ctx context.Context, server string) (*api.SSHHostKeys, error) {
	return t.s.GetBareMetalServerSSHHostKeys(ctx, t.Handle, server)
}

// SSHHostKeys retrieves the SSH host keys observed from this bare metal server.
func (bm *BareMetalServer) SSHHostKeys(ctx context.Context) (*api.SSHHostKeys, error) {
	return bm.s.GetBareMetalServerSSHHostKeys(ctx, bm.team, bm.Name)
}

// SSHHostKeys retrieves the SSH host keys observed from this bare metal server.
func (bm *BareMetalServerDetails) SSHHostKeys(ctx context.Context) (*api.SSHHostKeys, error) {
	return bm.s.GetBareMetalServerSSHHostKeys(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerACReset(ctx context.Context, teamHandle, server string) error {
	resp, err := s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"power/ac_reset/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) ACReset(ctx context.Context) error {
	return bm.s.BareMetalServerACReset(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) ACReset(ctx context.Context) error {
	return bm.s.BareMetalServerACReset(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerColdReboot(ctx context.Context, teamHandle, server string) error {
	resp, err := s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"power/cold_reboot/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) ColdReboot(ctx context.Context) error {
	return bm.s.BareMetalServerColdReboot(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) ColdReboot(ctx context.Context) error {
	return bm.s.BareMetalServerColdReboot(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerForceShutdown(ctx context.Context, teamHandle, server string) error {
	resp, err := s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"power/force_shutdown/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) ForceShutdown(ctx context.Context) error {
	return bm.s.BareMetalServerForceShutdown(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) ForceShutdown(ctx context.Context) error {
	return bm.s.BareMetalServerForceShutdown(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerGracefulShutdown(ctx context.Context, teamHandle, server string) error {
	resp, err := s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"power/graceful_shutdown/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) GracefulShutdown(ctx context.Context) error {
	return bm.s.BareMetalServerGracefulShutdown(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) GracefulShutdown(ctx context.Context) error {
	return bm.s.BareMetalServerGracefulShutdown(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerPowerOn(ctx context.Context, teamHandle, server string) error {
	resp, err := s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"power/power_on/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) PowerOn(ctx context.Context) error {
	return bm.s.BareMetalServerPowerOn(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) PowerOn(ctx context.Context) error {
	return bm.s.BareMetalServerPowerOn(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerWarmReboot(ctx context.Context, teamHandle, server string) error {
	resp, err := s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"power/warm_reboot/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) WarmReboot(ctx context.Context) error {
	return bm.s.BareMetalServerWarmReboot(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) WarmReboot(ctx context.Context) error {
	return bm.s.BareMetalServerWarmReboot(ctx, bm.team, bm.Name)
}

func (s *Session) BareMetalServerReinstall(
	ctx context.Context, teamHandle, server string,
) (*BareMetalServerDetails, error) {
	res, err := httputil.GetJSONResponse[api.BareMetalServerDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"reinstall/", nil),
	)
	if err != nil {
		return nil, err
	}
	return s.newBareMetalServerDetails(teamHandle, res), nil
}

func (bm *BareMetalServer) Reinstall(ctx context.Context) error {
	updated, err := bm.s.BareMetalServerReinstall(ctx, bm.team, bm.Name)
	if err != nil {
		return err
	}
	bm.BareMetalServer = updated.BareMetalServer
	return nil
}

func (bm *BareMetalServerDetails) Reinstall(ctx context.Context) error {
	updated, err := bm.s.BareMetalServerReinstall(ctx, bm.team, bm.Name)
	if err != nil {
		return err
	}
	bm.BareMetalServerDetails = updated.BareMetalServerDetails
	return nil
}

func (s *Session) BareMetalServerSetSupportAccess(ctx context.Context, teamHandle, server string, enabled bool) error {
	method := http.MethodDelete
	if enabled {
		method = http.MethodPut
	}
	resp, err := s.do(ctx, method, bareMetalServerURL(teamHandle, server)+"support_access_enable/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) SetSupportAccess(ctx context.Context, enabled bool) error {
	err := bm.s.BareMetalServerSetSupportAccess(ctx, bm.team, bm.Name, enabled)
	if err != nil {
		return err
	}
	bm.SupportAccessEnabled = enabled
	return nil
}

func (bm *BareMetalServerDetails) SetSupportAccess(ctx context.Context, enabled bool) error {
	err := bm.s.BareMetalServerSetSupportAccess(ctx, bm.team, bm.Name, enabled)
	if err != nil {
		return err
	}
	bm.SupportAccessEnabled = enabled
	return nil
}

func (s *Session) BareMetalServerSetDescription(ctx context.Context, teamHandle, server, description string) error {
	update := api.BareMetalServerUpdate{Description: &description}
	resp, err := s.do(ctx, http.MethodPatch, bareMetalServerURL(teamHandle, server), update)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (bm *BareMetalServer) SetDescription(ctx context.Context, description string) error {
	err := bm.s.BareMetalServerSetDescription(ctx, bm.team, bm.Name, description)
	if err != nil {
		return err
	}
	bm.Description = description
	return nil
}

func (bm *BareMetalServerDetails) SetDescription(ctx context.Context, description string) error {
	err := bm.s.BareMetalServerSetDescription(ctx, bm.team, bm.Name, description)
	if err != nil {
		return err
	}
	bm.Description = description
	return nil
}

func (s *Session) GetBareMetalServerConsoleURL(ctx context.Context, teamHandle, server string) (string, error) {
	res, err := httputil.GetJSONResponse[api.BareMetalServerConsoleURL](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, bareMetalServerURL(teamHandle, server)+"console/", nil),
	)
	if err != nil {
		return "", err
	}
	if res.URL == "" {
		return "", errors.New("bare metal server console response is missing the console URL")
	}
	return res.URL, nil
}

func (bm *BareMetalServer) ConsoleURL(ctx context.Context) (string, error) {
	return bm.s.GetBareMetalServerConsoleURL(ctx, bm.team, bm.Name)
}

func (bm *BareMetalServerDetails) ConsoleURL(ctx context.Context) (string, error) {
	return bm.s.GetBareMetalServerConsoleURL(ctx, bm.team, bm.Name)
}

func (s *Session) ReserveBareMetalServer(
	ctx context.Context, teamHandle string, reservation api.BareMetalServerReservation, force bool,
) (*BareMetalServerDetails, error) {
	requestURL := teamURL(teamHandle) + "bare_metal/"
	if force {
		requestURL += forceQuery
	}
	res, err := httputil.GetJSONResponse[api.BareMetalServerReservationResponse](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, requestURL, reservation),
	)
	if err != nil {
		return nil, err
	}
	return s.newBareMetalServerDetails(teamHandle, api.BareMetalServerDetails(res)), nil
}

func (t *Team) ReserveBareMetalServer(
	ctx context.Context, reservation api.BareMetalServerReservation, force bool,
) (*BareMetalServerDetails, error) {
	return t.s.ReserveBareMetalServer(ctx, t.Handle, reservation, force)
}

func (s *Session) ReleaseBareMetalServer(
	ctx context.Context, teamHandle, serverName string, force bool,
) error {
	url := bareMetalServerURL(teamHandle, serverName)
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

func (t *Team) ReleaseBareMetalServer(ctx context.Context, serverName string, force bool) error {
	return t.s.ReleaseBareMetalServer(ctx, t.Handle, serverName, force)
}

func (bm *BareMetalServer) Release(ctx context.Context, force bool) error {
	return bm.s.ReleaseBareMetalServer(ctx, bm.team, bm.Name, force)
}

func (bm *BareMetalServerDetails) Release(ctx context.Context, force bool) error {
	return bm.s.ReleaseBareMetalServer(ctx, bm.team, bm.Name, force)
}
