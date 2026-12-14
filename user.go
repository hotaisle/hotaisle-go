package hotaisle

import (
	"context"
	"errors"
	"net/http"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

type User struct {
	api.User
	s *Session
}

func (s *Session) newUser(user api.User) *User {
	return &User{User: user, s: s}
}

func (s *Session) GetUser(ctx context.Context) (*User, []*Team, error) {
	res, err := httputil.GetJSONResponse[api.GetUserResponse](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, "user/", nil),
	)
	if err != nil {
		return nil, nil, err
	}
	return s.newUser(res.User), mapSlice(res.Teams, s.newTeam), nil
}

func (s *Session) UpdateUser(ctx context.Context, name string) (*User, error) {
	req := api.UserUpdate{Name: name}
	res, err := httputil.GetJSONResponse[api.User](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPatch, "user/", req),
	)
	if err != nil {
		return nil, err
	}
	return s.newUser(res), nil
}

type emailAuthSettingsResponse struct {
	api.EmailAuthSettings
	Enabled *bool `json:"enabled"`
}

func decodeEmailAuthSettings(resp *http.Response, err error) (*api.EmailAuthSettings, error) {
	res, err := httputil.GetJSONResponse[emailAuthSettingsResponse](resp, err)
	if err != nil {
		return nil, err
	}
	if res.Enabled == nil {
		return nil, errors.New("email authentication settings response is missing enabled field")
	}
	res.EmailAuthSettings.Enabled = *res.Enabled
	return &res.EmailAuthSettings, nil
}

func (s *Session) GetEmailAuthSettings(ctx context.Context) (*api.EmailAuthSettings, error) {
	//nolint:bodyclose // decodeEmailAuthSettings consumes and closes the body.
	return decodeEmailAuthSettings(s.do(ctx, http.MethodGet, "user/email-auth/", nil))
}

func (s *Session) SetEmailAuthEnabled(ctx context.Context, enabled bool) (*api.EmailAuthSettings, error) {
	//nolint:bodyclose // decodeEmailAuthSettings consumes and closes the body.
	return decodeEmailAuthSettings(
		s.do(ctx, http.MethodPatch, "user/email-auth/", api.EmailAuthUpdate{Enabled: &enabled}),
	)
}

func (s *Session) CreateBillingPortal(ctx context.Context) (*api.BillingPortalResponse, error) {
	res, err := httputil.GetJSONResponse[api.BillingPortalResponse](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, "user/billing-portal/", nil),
	)
	if err != nil {
		return nil, err
	}
	if res.PortalURL == "" {
		return nil, errors.New("billing portal response is missing the portal link")
	}
	return &res, nil
}

func (u *User) BillingPortal(ctx context.Context) (*api.BillingPortalResponse, error) {
	return u.s.CreateBillingPortal(ctx)
}

func (u *User) Update(ctx context.Context, name string) error {
	updated, err := u.s.UpdateUser(ctx, name)
	if err != nil {
		return err
	}
	u.User = updated.User
	return nil
}

func (u *User) ListSSHKeys(ctx context.Context) ([]*SSHKey, error) {
	return u.s.ListSSHKeys(ctx)
}

func (u *User) AddSSHKey(ctx context.Context, authorizedKey string) (*SSHKey, error) {
	return u.s.AddSSHKey(ctx, authorizedKey)
}
