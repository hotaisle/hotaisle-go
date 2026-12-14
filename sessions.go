package hotaisle

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// DeleteCurrentSession revokes the current access-token session on the server.
// API-key sessions do not identify a current logical session and receive HTTP
// 400. Prefer End when closing the local Session so in-memory credentials are
// also cleared.
func (s *Session) DeleteCurrentSession(ctx context.Context) error {
	resp, err := s.do(ctx, http.MethodDelete, "user/session/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// DeleteSessions revokes all of the user's token sessions except the current one.
func (s *Session) DeleteSessions(ctx context.Context) error {
	resp, err := s.do(ctx, http.MethodDelete, "user/sessions/", nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// AuthSession is a server-reported logical login session, not an API key.
type AuthSession struct {
	s *Session
	api.Session
}

func (s *Session) newAuthSession(session api.Session) *AuthSession {
	return &AuthSession{s, session}
}

func sessionURL(handle string) string {
	return "user/sessions/" + url.PathEscape(handle) + "/"
}

// ListSessions lists the authenticated user's active logical login sessions.
func (s *Session) ListSessions(ctx context.Context) ([]*AuthSession, error) {
	res, err := httputil.GetJSONResponse[[]api.Session](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, "user/sessions/", nil),
	)
	if err != nil {
		return nil, err
	}
	return mapSlice(res, s.newAuthSession), nil
}

// DeleteSession revokes the logical session identified by handle.
func (s *Session) DeleteSession(ctx context.Context, handle string) error {
	resp, err := s.do(ctx, http.MethodDelete, sessionURL(handle), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

// Delete revokes this logical session.
func (s *AuthSession) Delete(ctx context.Context) error {
	return s.s.DeleteSession(ctx, s.Handle)
}
