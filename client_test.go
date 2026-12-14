//nolint:testpackage // Tests exercise the unexported response readers used by every API client request.
package hotaisle

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// NewTLSTestClient trusts only this test server while retaining production URL,
// response, and redirect policies. It is available only in test builds.
func NewTLSTestClient(t *testing.T, server *httptest.Server) *Client {
	t.Helper()
	client, err := NewClient(WithBaseURL(server.URL+"/api/"), WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// NewHandlerTestClient exercises public HTTP injection without server trust.
func NewHandlerTestClient(t *testing.T, handler http.Handler) *Client {
	t.Helper()
	client, err := NewClient(WithBaseURL("https://sdk.example/api/"), WithHTTPClient(&http.Client{
		Transport: httputil.TransportFunc(func(req *http.Request) (*http.Response, error) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			return recorder.Result(), nil
		}),
	}))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func testTokenPair() api.TokenPair {
	return api.TokenPair{
		AccessToken:  api.AccessToken("ha_at_" + strings.Repeat("1", 24) + "." + strings.Repeat("2", 64)),
		RefreshToken: api.RefreshToken("ha_rt_" + strings.Repeat("3", 24) + "." + strings.Repeat("4", 64)),
		TokenType:    "Bearer", AccessTokenExpiresAt: time.Now().Add(10 * time.Minute),
		RefreshTokenExpiresAt: time.Now().Add(20 * time.Minute),
		SessionExpiresAt:      time.Now().Add(12 * time.Hour), SessionHandle: strings.Repeat("5", 24),
	}
}

func TestLimitedReadCloserRejectsOversizedResponse(t *testing.T) {
	t.Parallel()

	const limit = 8
	reader := &limitedReadCloser{
		ReadCloser: io.NopCloser(strings.NewReader(strings.Repeat("x", limit+1))),
		remaining:  limit,
	}
	got, err := io.ReadAll(reader)
	if !errors.Is(err, errResponseBodyTooLarge) {
		t.Fatalf("read error = %v, want %v", err, errResponseBodyTooLarge)
	}
	if len(got) != limit {
		t.Fatalf("response length = %d, want %d", len(got), limit)
	}
}

func TestLimitedReadCloserAllowsResponseAtLimit(t *testing.T) {
	t.Parallel()

	const limit = 8
	reader := &limitedReadCloser{
		ReadCloser: io.NopCloser(strings.NewReader(strings.Repeat("x", limit))),
		remaining:  limit,
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read response at limit: %v", err)
	}
	if len(got) != limit {
		t.Fatalf("response length = %d, want %d", len(got), limit)
	}
}

func TestAPIKeyAuthenticationDoesNotCreateOrRevokeSession(t *testing.T) {
	t.Parallel()
	raw := strings.Repeat("a", 24) + "." + strings.Repeat("b", 64)
	var requests int
	client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.Path != "/api/user/" {
			t.Errorf("unexpected session lifecycle request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"user":{"email":"user@example.com"},"teams":[]}`)
	}))
	session, err := client.AuthenticateAPIKey(t.Context(), api.APIToken(raw))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := session.GetUser(t.Context()); err != nil {
		t.Fatal(err)
	}
	if session.AccessToken() != "" || session.SessionHandle() != "" {
		t.Fatal("API key was upgraded into an auth session")
	}
	if err := session.End(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := session.GetUser(t.Context()); !errors.Is(err, ErrSessionEnded) || requests != 2 {
		t.Fatalf("terminal API-key session: requests=%d err=%v", requests, err)
	}
}

func TestTokenRefreshSingleFlightAndRotation(t *testing.T) {
	t.Parallel()
	initial, rotated := testTokenPair(), testTokenPair()
	rotated.AccessToken = api.AccessToken("ha_at_" + strings.Repeat("6", 24) + "." + strings.Repeat("7", 64))
	rotated.RefreshToken = api.RefreshToken("ha_rt_" + strings.Repeat("8", 24) + "." + strings.Repeat("9", 64))
	started, release := make(chan struct{}), make(chan struct{})
	var refreshes atomic.Int32
	client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/token/":
			if refreshes.Add(1) != 1 {
				t.Error("concurrent calls refreshed more than once")
			}
			if err := r.ParseForm(); err != nil || r.Form.Get("grant_type") != "refresh_token" ||
				r.Form.Get("refresh_token") != initial.RefreshToken.Token() || r.Header.Get("Authorization") != "" {
				t.Error("refresh did not use only the current refresh-token form grant")
			}
			close(started)
			<-release
			_ = json.MarshalWrite(w, rotated)
		case "/api/user/":
			if r.Header.Get("Authorization") != "Bearer "+rotated.AccessToken.Token() {
				t.Error("request did not use rotated access token")
			}
			_, _ = io.WriteString(w, `{"user":{"email":"user@example.com"},"teams":[]}`)
		case "/api/auth/logout/":
			var body api.LogoutRequest
			if err := json.UnmarshalRead(r.Body, &body); err != nil || body.RefreshToken != rotated.RefreshToken {
				t.Error("logout did not use latest rotated refresh token")
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	session, err := client.NewSession(initial)
	if err != nil {
		t.Fatal(err)
	}
	session.refreshAt = time.Now().Add(-time.Second)
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if _, _, err := session.GetUser(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("on-demand refresh did not start")
	}
	close(release)
	wg.Wait()
	if refreshes.Load() != 1 || session.AccessToken() != rotated.AccessToken ||
		session.SessionHandle() != initial.SessionHandle {
		t.Fatal("single-flight refresh failed to preserve logical session")
	}
	if err := session.End(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestCanceledRequestDoesNotStartRefresh(t *testing.T) {
	t.Parallel()
	var refreshes int
	client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/token/":
			refreshes++
			_ = json.MarshalWrite(w, testTokenPair())
		case "/api/user/":
			_ = json.MarshalWrite(w, api.GetUserResponse{})
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	session, err := client.NewSession(testTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	session.refreshAt = time.Now().Add(-time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := session.GetUser(ctx); !errors.Is(err, context.Canceled) || refreshes != 0 {
		t.Fatalf("canceled request = %v, refreshes = %d", err, refreshes)
	}
	if _, _, err := session.GetUser(t.Context()); err != nil || refreshes != 1 {
		t.Fatalf("next request = %v, refreshes = %d", err, refreshes)
	}
}

func TestInitiatingCallerCanCancelWithoutCancelingSharedRefresh(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	started, release := make(chan struct{}), make(chan struct{}, 1)
	defer close(release)
	var refreshes atomic.Int32
	client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/token/":
			if refreshes.Add(1) != 1 {
				t.Error("started another refresh")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			close(started)
			<-release
			if r.Context().Err() != nil {
				t.Error("initiating caller canceled the shared refresh")
				return
			}
			_ = json.MarshalWrite(w, testTokenPair())
		case "/api/user/":
			_ = json.MarshalWrite(w, api.GetUserResponse{})
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	session, err := client.NewSession(testTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	session.refreshAt = time.Now().Add(-time.Second)
	first, cancelFirst := context.WithCancel(ctx)
	defer cancelFirst()
	firstResult := make(chan error, 1)
	go func() {
		_, _, err := session.GetUser(first)
		firstResult <- err
	}()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("refresh did not start")
	}
	cancelFirst()
	select {
	case err := <-firstResult:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("initiating request = %v, want context cancellation", err)
		}
	case <-ctx.Done():
		t.Fatal("initiating request waited for refresh after cancellation")
	}
	release <- struct{}{}
	if _, _, err := session.GetUser(ctx); err != nil || refreshes.Load() != 1 {
		t.Fatalf("subsequent request = %v, refreshes = %d", err, refreshes.Load())
	}
}

func TestUncertainRefreshIsNotRetriedByLaterRequests(t *testing.T) {
	t.Parallel()
	pair := testTokenPair()
	refreshes, resources, logouts := 0, 0, 0
	client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/token/":
			refreshes++
			if refreshes > 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// Rotation succeeded, but the replacement pair was lost in transit.
			_, _ = io.WriteString(w, `{"access_token":`)
		case "/api/auth/logout/":
			logouts++
			w.WriteHeader(http.StatusNoContent)
		default:
			resources++
			w.WriteHeader(http.StatusOK)
		}
	}))
	session, err := client.NewSession(pair)
	if err != nil {
		t.Fatal(err)
	}
	session.refreshAt = time.Now().Add(-time.Second)
	for range 2 {
		if _, _, err := session.GetUser(t.Context()); err == nil {
			t.Fatal("uncertain renewal allowed an authenticated resource request")
		}
	}
	if refreshes != 1 || resources != 0 {
		t.Fatalf("uncertain renewal retried a potentially spent credential: refreshes=%d resources=%d",
			refreshes, resources)
	}
	if err := session.End(t.Context()); err != nil {
		t.Fatal(err)
	}
	if logouts != 1 {
		t.Fatal("uncertain renewal prevented explicit session revocation")
	}
}

func TestEndIsTerminalDuringInflightRefresh(t *testing.T) {
	t.Parallel()
	for _, logoutStatus := range []int{http.StatusNoContent, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(logoutStatus), func(t *testing.T) {
			t.Parallel()
			pair := testTokenPair()
			started, release := make(chan struct{}), make(chan struct{})
			canceled := make(chan struct{})
			var logouts atomic.Int32
			client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/auth/token/":
					close(started)
					<-r.Context().Done()
					close(canceled)
					<-release
					_ = json.MarshalWrite(w, pair)
				case "/api/auth/logout/":
					logouts.Add(1)
					var body api.LogoutRequest
					if err := json.UnmarshalRead(r.Body, &body); err != nil || body.RefreshToken != pair.RefreshToken {
						t.Error("logout must revoke even a concurrently spent refresh token")
					}
					w.WriteHeader(logoutStatus)
				default:
					t.Error("ended session sent an authenticated request")
				}
			}))
			session, err := client.NewSession(pair)
			if err != nil {
				t.Fatal(err)
			}
			session.refreshAt = time.Now().Add(-time.Second)
			done := make(chan error, 1)
			go func() {
				_, _, err := session.GetUser(t.Context())
				done <- err
			}()
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("refresh did not start")
			}
			err = session.End(t.Context())
			if (err == nil) != (logoutStatus == http.StatusNoContent) {
				t.Fatalf("logout returned unexpected error: %v", err)
			}
			if session.AccessToken() != "" || session.SessionHandle() != "" {
				t.Fatal("End retained token state")
			}
			select {
			case <-canceled:
			case <-time.After(5 * time.Second):
				t.Fatal("End did not cancel the in-flight refresh")
			}
			close(release)
			select {
			case err := <-done:
				if !errors.Is(err, ErrSessionEnded) {
					t.Fatalf("in-flight refresh restored ended session: %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("in-flight refresh did not finish")
			}
			if _, _, err := session.GetUser(t.Context()); !errors.Is(err, ErrSessionEnded) {
				t.Fatalf("post-End request returned %v", err)
			}
			if err := session.End(t.Context()); err != nil || logouts.Load() != 1 {
				t.Fatalf("repeated End was not idempotent: %v", err)
			}
		})
	}
}

func TestRemoteClientRequiresHTTPSAndSameOriginRedirects(t *testing.T) {
	t.Parallel()
	for _, base := range []string{
		"http://api.example/api/", "https://user:secret@api.example/api/",
		"https://api.example/api/?secret=x", "https://api.example/api/#fragment", "/api/",
	} {
		if _, err := NewClient(WithBaseURL(base)); err == nil {
			t.Errorf("accepted insecure or ambiguous base URL %q", base)
		}
	}
	var targetRequests atomic.Int32
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetRequests.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer target.Close()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/same/":
			w.Header().Set("Location", "/api/final/")
		case "/api/cross/":
			w.Header().Set("Location", target.URL+"/api/final/")
		case "/api/downgrade/":
			w.Header().Set("Location", "http://"+r.Host+"/api/final/")
		case "/api/final/":
			w.WriteHeader(http.StatusNoContent)
			return
		default:
			t.Errorf("unexpected redirect path %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	client := NewTLSTestClient(t, server)
	for _, path := range []string{"same/", "cross/", "downgrade/"} {
		resp, err := client.do(t.Context(), http.MethodGet, path, nil)
		if resp != nil {
			resp.Body.Close()
		}
		if (err == nil) != (path == "same/") {
			t.Errorf("redirect %s: %v", path, err)
		}
	}
	if targetRequests.Load() != 0 {
		t.Fatal("credentials could reach a cross-origin redirect target")
	}
}
