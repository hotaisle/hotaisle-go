package hotaisle_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

func TestDeleteCurrentSession(t *testing.T) {
	t.Parallel()

	pair := api.TokenPair{
		AccessToken:           api.AccessToken("ha_at_" + strings.Repeat("1", 24) + "." + strings.Repeat("2", 64)),
		RefreshToken:          api.RefreshToken("ha_rt_" + strings.Repeat("3", 24) + "." + strings.Repeat("4", 64)),
		TokenType:             "Bearer",
		AccessTokenExpiresAt:  time.Now().Add(10 * time.Minute),
		RefreshTokenExpiresAt: time.Now().Add(20 * time.Minute),
		SessionExpiresAt:      time.Now().Add(12 * time.Hour),
		SessionHandle:         strings.Repeat("5", 24),
	}

	var authHeader string
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/user/session/" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		authHeader = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))

	session, err := client.NewSession(pair)
	if err != nil {
		t.Fatal(err)
	}
	if err := session.DeleteCurrentSession(t.Context()); err != nil {
		t.Fatalf("DeleteCurrentSession returned error: %v", err)
	}
	if want := "Bearer " + pair.AccessToken.Token(); authHeader != want {
		t.Fatalf("Authorization header = %q, want %q", authHeader, want)
	}
}

func TestDeleteCurrentSessionRejectsAPIKeySession(t *testing.T) {
	t.Parallel()

	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/user/" {
			w.WriteHeader(http.StatusOK)
			return
		}
		if r.Method == http.MethodDelete && r.URL.Path == "/api/user/session/" {
			w.Header().Set("Content-Type", api.ProblemJSON)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprint(w,
				`{"type":"about:blank","title":"Bad Request","status":400,`+
					`"detail":"An API key does not identify a current session"}`)
			return
		}
		t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNotFound)
	}))

	session, err := client.AuthenticateAPIKey(t.Context(), "test-key")
	if err != nil {
		t.Fatal(err)
	}
	err = session.DeleteCurrentSession(t.Context())
	response, ok := errors.AsType[*hotaisle.Error](err)
	if !ok || !hotaisle.IsStatus(err, http.StatusBadRequest) ||
		response.Problem == nil || response.Problem.Detail != "An API key does not identify a current session" {
		t.Fatalf("DeleteCurrentSession error = %v", err)
	}
}

func TestListSessionsReturnsNilSliceOnError(t *testing.T) {
	t.Parallel()

	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	session, err := client.NewSession(api.TokenPair{
		AccessToken:           api.AccessToken("ha_at_" + strings.Repeat("1", 24) + "." + strings.Repeat("2", 64)),
		RefreshToken:          api.RefreshToken("ha_rt_" + strings.Repeat("3", 24) + "." + strings.Repeat("4", 64)),
		TokenType:             "Bearer",
		AccessTokenExpiresAt:  time.Now().Add(10 * time.Minute),
		RefreshTokenExpiresAt: time.Now().Add(20 * time.Minute),
		SessionExpiresAt:      time.Now().Add(12 * time.Hour),
		SessionHandle:         strings.Repeat("5", 24),
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := session.ListSessions(t.Context())
	if !hotaisle.IsStatus(err, http.StatusServiceUnavailable) || sessions != nil {
		t.Fatalf("ListSessions() = (%#v, %v), want (nil, 503)", sessions, err)
	}
}
