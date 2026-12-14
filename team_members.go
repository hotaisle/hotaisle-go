package hotaisle

import (
	"context"
	"net/http"
	"net/mail"
	"net/url"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

type TeamMember struct {
	api.TeamMember
	team string
	s    *Session
}

func (s *Session) newMember(teamHandle string, member api.TeamMember) *TeamMember {
	return &TeamMember{TeamMember: member, team: teamHandle, s: s}
}

func (t *Team) newMember(member api.TeamMember) *TeamMember {
	return t.s.newMember(t.Handle, member)
}

func teamMemberURL(team, email string) string {
	if addr, err := mail.ParseAddress(email); err == nil {
		email = api.NewEmail(addr.Address).String()
	}
	return teamURL(team) + "members/" + url.PathEscape(email) + "/"
}

func (s *Session) UpdateTeamMember(ctx context.Context, teamHandle, email string, roles []string) (*TeamMember, error) {
	req := api.TeamMemberUpdate{
		Roles: roles,
	}
	res, err := httputil.GetJSONResponse[api.TeamMember](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPatch, teamMemberURL(teamHandle, email), req),
	)
	if err != nil {
		return nil, err
	}
	return s.newMember(teamHandle, res), nil
}

func (t *Team) UpdateMember(ctx context.Context, email string, roles []string) (*TeamMember, error) {
	return t.s.UpdateTeamMember(ctx, t.Handle, email, roles)
}

func (m *TeamMember) Update(ctx context.Context, roles []string) error {
	updated, err := m.s.UpdateTeamMember(ctx, m.team, m.Email.String(), roles)
	if err != nil {
		return err
	}
	m.TeamMember = updated.TeamMember
	return nil
}

func (s *Session) DeleteTeamMember(ctx context.Context, teamHandle, email string) error {
	resp, err := s.do(ctx, http.MethodDelete, teamMemberURL(teamHandle, email), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (t *Team) DeleteMember(ctx context.Context, email string) error {
	return t.s.DeleteTeamMember(ctx, t.Handle, email)
}

func (m *TeamMember) Delete(ctx context.Context) error {
	return m.s.DeleteTeamMember(ctx, m.team, m.Email.String())
}
