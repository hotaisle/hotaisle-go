package hotaisle

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// APIKey describes an API key without exposing its secret token.
type APIKey struct {
	s *Session
	api.UserAPIKey
}

func (s *Session) newAPIKey(apiKey api.UserAPIKey) *APIKey {
	return &APIKey{s, apiKey}
}

func apiKeyURL(prefix string) string {
	return "user/api_keys/" + url.PathEscape(prefix) + "/"
}

// AuthenticateAPIKey validates an API key without creating a logical auth session.
func (c *Client) AuthenticateAPIKey(ctx context.Context, apiToken api.APIToken) (*Session, error) {
	if apiToken == "" {
		return nil, errors.New("API key is required")
	}
	s := &Session{c: c, apiToken: apiToken}
	resp, err := s.do(ctx, http.MethodGet, "user/", nil)
	if resp != nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		_ = resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Session) CreateAPIKey(
	ctx context.Context, label string, userRole string, teamRoles ...api.UserAPIKeyTeamRoles,
) (*APIKey, api.APIToken, error) {
	req := api.UserAPIKeyRequest{}
	if label != "" {
		req.Label = &label
	}
	if userRole != "" {
		req.UserRole = &userRole
	}
	if len(teamRoles) > 0 {
		req.Teams = &teamRoles
	}
	res, err := httputil.GetJSONResponse[api.UserAPIKeyWithToken](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, "user/api_keys/", &req),
	)
	if err != nil {
		return nil, "", err
	}
	if res.Token == "" {
		return nil, "", errors.New("API key creation response is missing the token")
	}
	return s.newAPIKey(res.UserAPIKey), api.APIToken(res.Token), nil
}

func (s *Session) ListAPIKeys(ctx context.Context) ([]*APIKey, error) {
	res, err := httputil.GetJSONResponse[[]api.UserAPIKey](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, "user/api_keys/", nil),
	)
	if err != nil {
		return nil, err
	}
	return mapSlice(res, s.newAPIKey), nil
}

// UpdateAPIKey changes the supplied fields and returns the updated API key.
// Use an empty label or Team grant list to clear that field.
func (s *Session) UpdateAPIKey(ctx context.Context, prefix string, req api.UserAPIKeyRequest) (*APIKey, error) {
	if req.Teams != nil && *req.Teams == nil {
		req.Teams = new([]api.UserAPIKeyTeamRoles{})
	}
	res, err := httputil.GetJSONResponse[api.UserAPIKey](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPatch, apiKeyURL(prefix), &req),
	)
	if err != nil {
		return nil, err
	}
	return s.newAPIKey(res), nil
}

// Update changes the supplied fields and refreshes the API key on success.
func (a *APIKey) Update(ctx context.Context, req api.UserAPIKeyRequest) error {
	n, err := a.s.UpdateAPIKey(ctx, a.Prefix, req)
	if err != nil {
		return err
	}
	a.UserAPIKey = n.UserAPIKey
	return nil
}

func (s *Session) DeleteAPIKey(ctx context.Context, prefix string) error {
	resp, err := s.do(ctx, http.MethodDelete, apiKeyURL(prefix), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (a *APIKey) Delete(ctx context.Context) error {
	return a.s.DeleteAPIKey(ctx, a.Prefix)
}

func (s *Session) GetAPIKey(ctx context.Context, prefix string) (*APIKey, error) {
	res, err := httputil.GetJSONResponse[api.UserAPIKey](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, apiKeyURL(prefix), nil),
	)
	if err != nil {
		return nil, err
	}
	return s.newAPIKey(res), nil
}

func (a *APIKey) Refresh(ctx context.Context) error {
	n, err := a.s.GetAPIKey(ctx, a.Prefix)
	if err != nil {
		return err
	}
	a.UserAPIKey = n.UserAPIKey
	return nil
}
