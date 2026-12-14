package hotaisle

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// Team is a user's team membership with session-bound resource operations.
type Team struct {
	api.UserTeam
	s *Session
}

func (s *Session) newTeam(team api.UserTeam) *Team {
	return &Team{s: s, UserTeam: team}
}

func teamURL(team string) string {
	return "teams/" + url.PathEscape(team) + "/"
}

// ListTeams lists the authenticated user's team memberships.
func (s *Session) ListTeams(ctx context.Context) ([]*Team, error) {
	res, err := httputil.GetJSONResponse[[]api.UserTeam](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, "teams/", nil),
	)
	if err != nil {
		return nil, err
	}
	return mapSlice(res, s.newTeam), nil
}

// TeamWithMembers combines a team membership with its current members.
type TeamWithMembers struct {
	*Team
	Members []*TeamMember
}

func (s *Session) CreateTeam(ctx context.Context, name, handle, description string) (*TeamWithMembers, error) {
	req := api.Team{Handle: handle, Name: name, Description: description}
	res, err := httputil.GetJSONResponse[api.UserTeamWithMembers](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, "teams/", req),
	)
	if err != nil {
		return nil, err
	}
	t := s.newTeam(res.UserTeam)
	return &TeamWithMembers{
		Team:    t,
		Members: mapSlice(res.Members, t.newMember),
	}, nil
}

type TeamDetails struct {
	*TeamWithMembers
	BareMetalServers []*BareMetalServer
	VirtualMachines  []*VirtualMachine
}

func (s *Session) GetTeamDetails(ctx context.Context, teamHandle string) (
	*TeamDetails, error,
) {
	res, err := httputil.GetJSONResponse[api.UserTeamDetails](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle), nil),
	)
	if err != nil {
		return nil, err
	}
	t := s.newTeam(res.UserTeam)
	return &TeamDetails{
		TeamWithMembers: &TeamWithMembers{
			Team:    t,
			Members: mapSlice(res.Members, t.newMember),
		},
		BareMetalServers: mapSlice(res.BareMetalServers, t.newBareMetalServer),
		VirtualMachines:  mapSlice(res.VirtualMachines, t.newVirtualMachine),
	}, nil
}

func (t *Team) Details(ctx context.Context) (*TeamDetails, error) {
	nt, err := t.s.GetTeamDetails(ctx, t.Handle)
	if err != nil {
		return nil, err
	}
	t.UserTeam = nt.UserTeam
	return nt, nil
}

// UpdateTeam changes the supplied fields and returns the updated Team.
// Set Description to a pointer to an empty string to clear it.
func (s *Session) UpdateTeam(ctx context.Context, teamHandle string, req api.TeamUpdate) (*TeamWithMembers, error) {
	res, err := httputil.GetJSONResponse[api.UserTeamWithMembers](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPatch, teamURL(teamHandle), req),
	)
	if err != nil {
		return nil, err
	}
	t := s.newTeam(res.UserTeam)
	return &TeamWithMembers{
		Team:    t,
		Members: mapSlice(res.Members, t.newMember),
	}, nil
}

// Update changes the supplied fields and refreshes the Team on success.
func (t *Team) Update(ctx context.Context, req api.TeamUpdate) (*TeamWithMembers, error) {
	nt, err := t.s.UpdateTeam(ctx, t.Handle, req)
	if err != nil {
		return nil, err
	}
	t.UserTeam = nt.UserTeam
	return nt, nil
}

// ListPendingInvitations lists the authenticated user's pending team invitations.
func (s *Session) ListPendingInvitations(ctx context.Context) ([]*Team, error) {
	res, err := httputil.GetJSONResponse[[]api.UserTeam](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, "teams/invitations/", nil),
	)
	if err != nil {
		return nil, err
	}
	return mapSlice(res, s.newTeam), nil
}

// ListTeamInvitations lists pending invitations sent for a team.
func (s *Session) ListTeamInvitations(ctx context.Context, teamHandle string) ([]*TeamMember, error) {
	res, err := httputil.GetJSONResponse[[]api.TeamMember](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"members/invitations/", nil),
	)
	if err != nil {
		return nil, err
	}
	mapMember := func(member api.TeamMember) *TeamMember {
		return s.newMember(teamHandle, member)
	}
	return mapSlice(res, mapMember), nil
}

// ListInvitations lists pending invitations sent for this team.
func (t *Team) ListInvitations(ctx context.Context) ([]*TeamMember, error) {
	return t.s.ListTeamInvitations(ctx, t.Handle)
}

func (s *Session) AcceptTeamInvitation(ctx context.Context, teamHandle string) (*Team, []*TeamMember, error) {
	res, err := httputil.GetJSONResponse[api.UserTeamWithMembers](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, teamURL(teamHandle)+"accept-invitation/", nil),
	)
	if err != nil {
		return nil, nil, err
	}
	t := s.newTeam(res.UserTeam)
	return t, mapSlice(res.Members, t.newMember), nil
}

func (t *Team) AcceptInvitation(ctx context.Context) ([]*TeamMember, error) {
	nt, members, err := t.s.AcceptTeamInvitation(ctx, t.Handle)
	if err != nil {
		return nil, err
	}
	t.UserTeam = nt.UserTeam
	return members, nil
}

func (s *Session) InviteToTeam(
	ctx context.Context, teamHandle, name, email string, roles []string,
) error {
	if addr, err := mail.ParseAddress(email); err == nil {
		email = api.NewEmail(addr.Address).String()
		if addr.Name != "" {
			addr.Address = email
			email = addr.String()
		}
	}
	req := api.TeamInvitationRequest{
		Name:  name,
		Email: email,
		Roles: roles,
	}
	resp, err := s.do(ctx, http.MethodPost, teamURL(teamHandle)+"members/invitations/", req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (t *Team) Invite(ctx context.Context, name, email string, roles []string) error {
	return t.s.InviteToTeam(ctx, t.Handle, name, email, roles)
}

func (u *User) LeaveTeam(ctx context.Context, team *Team) error {
	return team.DeleteMember(ctx, u.Email.String())
}

// PurchaseTeamCredits creates a Stripe checkout session for purchasing credits for the team
func (s *Session) PurchaseTeamCredits(
	ctx context.Context, teamHandle string, cents int64,
) (*api.PurchaseTeamCreditsResponse, error) {
	req := api.PurchaseTeamCreditsRequest{Cents: cents}
	res, err := httputil.GetJSONResponse[api.PurchaseTeamCreditsResponse](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, teamURL(teamHandle)+"purchase-credits/", req),
	)
	if err != nil {
		return nil, err
	}
	if res.CheckoutURL == "" {
		return nil, errors.New("purchase credits response is missing the Checkout link")
	}
	if res.ExpiresAt.IsZero() {
		return nil, errors.New("purchase credits response is missing the expiration time")
	}
	return &res, nil
}

// PurchaseCredits creates a Stripe checkout session for purchasing credits for this team
func (t *Team) PurchaseCredits(ctx context.Context, cents int64) (*api.PurchaseTeamCreditsResponse, error) {
	return t.s.PurchaseTeamCredits(ctx, t.Handle, cents)
}

type automaticRebillStatusResponse struct {
	api.AutomaticRebillStatus
	Enabled *bool `json:"enabled"`
}

func (s *Session) GetAutomaticRebill(
	ctx context.Context, teamHandle string,
) (*api.AutomaticRebillStatus, error) {
	res, err := httputil.GetJSONResponse[automaticRebillStatusResponse](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"auto-rebill/", nil),
	)
	if err != nil {
		return nil, err
	}
	if res.Enabled == nil {
		return nil, errors.New("automatic rebill status response is missing enabled field")
	}
	res.AutomaticRebillStatus.Enabled = *res.Enabled
	return &res.AutomaticRebillStatus, nil
}

func (t *Team) AutomaticRebill(ctx context.Context) (*api.AutomaticRebillStatus, error) {
	return t.s.GetAutomaticRebill(ctx, t.Handle)
}

// SetupAutomaticRebill requests setup for the Team and returns a Checkout link
// when available. A nil response and nil error mean the server accepted the
// request without providing a link (HTTP 202).
func (s *Session) SetupAutomaticRebill(
	ctx context.Context, teamHandle string, settings api.AutomaticRebillSettingsRequest,
) (*api.AutomaticRebillSetupResponse, error) {
	resp, err := s.do(ctx, http.MethodPost, teamURL(teamHandle)+"auto-rebill/", settings)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusAccepted {
		_ = resp.Body.Close()
		return nil, nil //nolint:nilnil // HTTP 202 is a success with no Checkout link.
	}
	return automaticRebillSetupResponse(resp, nil)
}

func automaticRebillSetupResponse(resp *http.Response, err error) (*api.AutomaticRebillSetupResponse, error) {
	res, err := httputil.GetJSONResponse[api.AutomaticRebillSetupResponse](resp, err)
	if err != nil {
		return nil, err
	}
	if res.CheckoutURL == "" {
		return nil, errors.New("automatic rebill setup response is missing the Checkout link")
	}
	if res.ExpiresAt.IsZero() {
		return nil, errors.New("automatic rebill setup response is missing the expiration time")
	}
	return &res, nil
}

// SetupAutomaticRebill requests setup for this Team. A nil response and nil
// error mean the request was accepted without a Checkout link.
func (t *Team) SetupAutomaticRebill(
	ctx context.Context, settings api.AutomaticRebillSettingsRequest,
) (*api.AutomaticRebillSetupResponse, error) {
	return t.s.SetupAutomaticRebill(ctx, t.Handle, settings)
}

// ResumeAutomaticRebillSetup retrieves an expiring Checkout link for a pending
// setup started by the current purchaser. It returns HTTP 409 when no link can be resumed.
func (s *Session) ResumeAutomaticRebillSetup(
	ctx context.Context, teamHandle string,
) (*api.AutomaticRebillSetupResponse, error) {
	//nolint:bodyclose // automaticRebillSetupResponse consumes and closes the body.
	return automaticRebillSetupResponse(s.do(ctx, http.MethodGet, teamURL(teamHandle)+"auto-rebill/setup/", nil))
}

// ResumeAutomaticRebillSetup retrieves an expiring setup link for the current
// purchaser's pending setup on this Team.
func (t *Team) ResumeAutomaticRebillSetup(ctx context.Context) (*api.AutomaticRebillSetupResponse, error) {
	return t.s.ResumeAutomaticRebillSetup(ctx, t.Handle)
}

func (s *Session) UpdateAutomaticRebill(
	ctx context.Context, teamHandle string, update api.AutomaticRebillSettingsUpdate,
) error {
	resp, err := s.do(ctx, http.MethodPatch, teamURL(teamHandle)+"auto-rebill/", update)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (t *Team) UpdateAutomaticRebill(
	ctx context.Context, update api.AutomaticRebillSettingsUpdate,
) error {
	return t.s.UpdateAutomaticRebill(ctx, t.Handle, update)
}

// DisableAutomaticRebill disables rebilling and cancels any pending setup for the Team.
func (s *Session) DisableAutomaticRebill(ctx context.Context, teamHandle string) error {
	return s.disableAutomaticRebill(ctx, teamHandle, nil)
}

// DisableAutomaticRebillWithActiveCheck disables rebilling only when the Team's
// Enabled state matches expectedActive. On HTTP 409, fetch the current status.
func (s *Session) DisableAutomaticRebillWithActiveCheck(
	ctx context.Context, teamHandle string, expectedActive bool,
) error {
	return s.disableAutomaticRebill(ctx, teamHandle, new(expectedActive))
}

func (s *Session) disableAutomaticRebill(ctx context.Context, teamHandle string, expectedActive *bool) error {
	path := teamURL(teamHandle) + "auto-rebill/"
	if expectedActive != nil {
		path += "?active=" + strconv.FormatBool(*expectedActive)
	}
	resp, err := s.do(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func (t *Team) DisableAutomaticRebill(ctx context.Context) error {
	return t.s.DisableAutomaticRebill(ctx, t.Handle)
}

// DisableAutomaticRebillWithActiveCheck disables rebilling only when this
// Team's Enabled state matches expectedActive.
func (t *Team) DisableAutomaticRebillWithActiveCheck(ctx context.Context, expectedActive bool) error {
	return t.s.DisableAutomaticRebillWithActiveCheck(ctx, t.Handle, expectedActive)
}

// GetTeamBalance retrieves balance information for the specified team
func (s *Session) GetTeamBalance(ctx context.Context, teamHandle string) (*api.BalanceInfo, error) {
	res, err := httputil.GetJSONResponse[api.BalanceInfo](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, teamURL(teamHandle)+"balance/", nil),
	)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// Balance retrieves balance information for this team
func (t *Team) Balance(ctx context.Context) (*api.BalanceInfo, error) {
	return t.s.GetTeamBalance(ctx, t.Handle)
}
