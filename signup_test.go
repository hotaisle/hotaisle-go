package hotaisle_test

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

func sdkTokenPair() api.TokenPair {
	return api.TokenPair{
		AccessToken:  api.AccessToken("ha_at_" + strings.Repeat("1", 24) + "." + strings.Repeat("2", 64)),
		RefreshToken: api.RefreshToken("ha_rt_" + strings.Repeat("3", 24) + "." + strings.Repeat("4", 64)),
		TokenType:    "Bearer", AccessTokenExpiresAt: time.Now().Add(10 * time.Minute),
		RefreshTokenExpiresAt: time.Now().Add(20 * time.Minute),
		SessionExpiresAt:      time.Now().Add(12 * time.Hour), SessionHandle: strings.Repeat("5", 24),
	}
}

func TestEmailLoginWaitsWithoutConsumingTicket(t *testing.T) {
	t.Parallel()
	const ticket = "private-claim-ticket"
	pair := sdkTokenPair()
	var begins, waits, completions, sessionRequests int
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if r.Body != nil {
			var err error
			body, err = io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
				return
			}
		}
		for key, values := range r.Header {
			if strings.Contains(strings.Join(values, " "), ticket) || strings.EqualFold(key, "X-Verification-Code") {
				t.Errorf("bootstrap credential in header %q", key)
			}
		}
		switch r.URL.Path {
		case "/api/user/email/login/":
			begins++
			if r.Method != http.MethodPost || strings.TrimSpace(string(body)) != `{"email":"user@example.com"}` {
				t.Errorf("initiation = %s %s", r.Method, body)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.MarshalWrite(w, api.EmailLoginResponse{
				Email: "user@example.com", ClaimTicket: ticket, ExpiresAt: time.Now().Add(10 * time.Minute),
			})
		case "/api/user/email/wait/", "/api/user/email/complete/":
			if r.Method != http.MethodPost ||
				strings.TrimSpace(string(body)) != `{"claim_ticket":"private-claim-ticket"}` {
				t.Errorf("claim = %s %s", r.Method, body)
			}
			if r.Header.Get("Authorization") != "" {
				t.Error("claim must not carry session credentials")
			}
			if r.URL.Path == "/api/user/email/wait/" {
				waits++
				if waits == 1 {
					w.WriteHeader(http.StatusAccepted)
				} else {
					w.WriteHeader(http.StatusNoContent)
				}
				return
			}
			completions++
			w.Header().Set("Content-Type", "application/json")
			_ = json.MarshalWrite(w, pair)
		case "/api/user/":
			sessionRequests++
			if r.Header.Get("Authorization") != "Bearer "+pair.AccessToken.Token() ||
				strings.Contains(string(body), ticket) {
				t.Error("ordinary request did not use access-token auth")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"user":{"name":"User","email":"user@example.com"},"teams":[]}`)
		case "/api/auth/logout/":
			var request api.LogoutRequest
			if err := json.Unmarshal(body, &request); err != nil ||
				r.Method != http.MethodPost || request.RefreshToken != pair.RefreshToken ||
				r.Header.Get("Authorization") != "" {
				t.Errorf("unexpected logout request: %s", r.Method)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected API path: %s", r.URL.Path)
		}
	}))
	ctx := t.Context()
	login, err := client.BeginEmailLogin(ctx, "user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := login.Fingerprint(), api.EmailLoginFingerprint(ticket); got != want {
		t.Fatalf("login.Fingerprint() = %q, want %q", got, want)
	}
	for _, want := range []bool{false, true, true} {
		approved, err := login.Wait(ctx)
		if err != nil || approved != want {
			t.Fatalf("approval = %v, %v; want %v", approved, err, want)
		}
		if login.ClaimTicket != ticket || completions != 0 {
			t.Fatal("approval wait consumed ticket or created a session")
		}
	}
	session, err := login.Complete(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.End(ctx) }()
	if login.ClaimTicket != "" || session.AccessToken() != pair.AccessToken ||
		session.SessionHandle() != pair.SessionHandle {
		t.Fatal("completion failed to exchange the ticket for token-pair auth")
	}
	for range 25 {
		if _, _, err := session.GetUser(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if begins != 1 || waits != 3 || completions != 1 || sessionRequests != 25 {
		t.Fatalf("request counts: begin=%d wait=%d complete=%d session=%d", begins, waits, completions, sessionRequests)
	}
}

func TestEmailLoginWaitPropagatesStatusAndKeepsTicket(t *testing.T) {
	t.Parallel()
	for _, status := range []int{
		http.StatusUnauthorized, http.StatusConflict, http.StatusTooManyRequests, http.StatusServiceUnavailable,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/user/email/login/" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(
						w,
						`{"email":"user@example.com","claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`,
					)
					return
				}
				if r.URL.Path != "/api/user/email/wait/" {
					t.Errorf("unexpected API path: %s", r.URL.Path)
				}
				w.WriteHeader(status)
			}))
			login, err := client.BeginEmailLogin(t.Context(), "user@example.com")
			if err != nil {
				t.Fatal(err)
			}
			approved, err := login.Wait(t.Context())
			statusErr, ok := errors.AsType[*hotaisle.Error](err)
			if approved || !ok || statusErr.StatusCode != status || login.ClaimTicket != "private-ticket" {
				t.Fatalf("wait = %v, %v; ticket retained = %v", approved, err, login.ClaimTicket != "")
			}
		})
	}
}

func TestEmailLoginWaitCancellationReachesTransport(t *testing.T) {
	t.Parallel()
	for _, network := range []bool{false, true} {
		name := "injected transport"
		if network {
			name = "network"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			started, canceled := make(chan struct{}), make(chan struct{})
			var requests atomic.Int32
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/user/email/login/" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(
						w,
						`{"email":"user@example.com","claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`,
					)
					return
				}
				var claim api.EmailLoginClaimRequest
				if err := json.UnmarshalRead(r.Body, &claim); err != nil {
					t.Error(err)
					return
				}
				requests.Add(1)
				close(started)
				<-r.Context().Done()
				close(canceled)
			})
			client := hotaisle.NewHandlerTestClient(t, handler)
			if network {
				server := httptest.NewTLSServer(handler)
				defer server.Close()
				client = hotaisle.NewTLSTestClient(t, server)
			}
			login, err := client.BeginEmailLogin(t.Context(), "user@example.com")
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, err := login.Wait(ctx)
				done <- err
			}()
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("wait request did not start")
			}
			cancel()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("wait cancellation = %v", err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("wait did not stop after cancellation")
			}
			select {
			case <-canceled:
			case <-time.After(5 * time.Second):
				t.Fatal("request context did not cancel")
			}
			if requests.Load() != 1 || login.ClaimTicket == "" {
				t.Fatal("one bounded wait must not retry or consume the ticket")
			}
		})
	}
}

func TestEmailLoginRejectsInvalidCompletionTokenPairs(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name   string
		status int
		change func(*api.TokenPair)
	}{
		{name: "old no-content exchange", status: http.StatusNoContent},
		{name: "missing refresh token", change: func(pair *api.TokenPair) { pair.RefreshToken = "" }},
		{name: "wrong credential kind", change: func(pair *api.TokenPair) {
			pair.AccessToken = api.AccessToken(pair.RefreshToken)
		}},
		{name: "expired access token", change: func(pair *api.TokenPair) {
			pair.AccessTokenExpiresAt = time.Now().Add(-time.Second)
		}},
		{name: "expired refresh token", change: func(pair *api.TokenPair) {
			pair.RefreshTokenExpiresAt = time.Now().Add(-time.Second)
		}},
		{name: "missing handle", change: func(pair *api.TokenPair) { pair.SessionHandle = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			pair := sdkTokenPair()
			if test.change != nil {
				test.change(&pair)
			}
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/api/user/email/login/":
					_, _ = io.WriteString(
						w,
						`{"email":"user@example.com","claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`,
					)
				case "/api/user/email/complete/":
					if test.status != 0 {
						w.WriteHeader(test.status)
						return
					}
					_ = json.MarshalWrite(w, pair)
				default:
					t.Errorf("invalid completion triggered extra API call %s", r.URL.Path)
				}
			}))
			login, err := client.BeginEmailLogin(t.Context(), "user@example.com")
			if err != nil {
				t.Fatal(err)
			}
			if session, err := login.Complete(t.Context()); err == nil || session != nil || login.ClaimTicket == "" {
				t.Fatalf("invalid completion = %v, %v", session, err)
			}
		})
	}
}

func TestEmailLoginWaitHonorsShorterNetworkTimeout(t *testing.T) {
	t.Parallel()
	canceled := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/user/email/login/" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(
				w,
				`{"email":"user@example.com","claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`,
			)
			return
		}
		var claim api.EmailLoginClaimRequest
		if err := json.UnmarshalRead(r.Body, &claim); err != nil {
			t.Error(err)
			return
		}
		<-r.Context().Done()
		close(canceled)
	}))
	defer server.Close()
	client := hotaisle.NewTLSTestClient(t, server)
	login, err := client.BeginEmailLogin(t.Context(), "user@example.com")
	if err != nil {
		t.Fatal(err)
	}
	client.SetTimeout(time.Second)
	approved, err := login.Wait(t.Context())
	if approved || !errors.Is(err, context.DeadlineExceeded) || login.ClaimTicket == "" {
		t.Fatalf("timed-out wait = %v, %v; ticket retained = %v", approved, err, login.ClaimTicket != "")
	}
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("network timeout did not cancel the backend wait")
	}
}

func TestBeginEmailLoginRejectsIncompleteResponses(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "unexpected 204 status", status: http.StatusNoContent},
		{
			name:   "unexpected 202 status",
			status: http.StatusAccepted,
			body:   `{"email":"user@example.com","claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`,
		},
		{name: "empty object", status: http.StatusOK, body: `{}`},
		{name: "null body", status: http.StatusOK, body: `null`},
		{
			name:   "missing email",
			status: http.StatusOK,
			body:   `{"claim_ticket":"private-ticket","expires_at":"2030-01-01T00:00:00Z"}`,
		},
		{
			name:   "missing claim ticket",
			status: http.StatusOK,
			body:   `{"email":"user@example.com","expires_at":"2030-01-01T00:00:00Z"}`,
		},
		{
			name:   "missing expires_at",
			status: http.StatusOK,
			body:   `{"email":"user@example.com","claim_ticket":"private-ticket"}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/user/email/login/" {
					t.Errorf("unexpected path %s", r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				if tc.body != "" {
					w.Header().Set("Content-Type", "application/json")
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			if login, err := client.BeginEmailLogin(t.Context(), "user@example.com"); err == nil || login != nil {
				t.Fatalf("BeginEmailLogin(%s) = (%+v, %v), want error", tc.name, login, err)
			}
		})
	}
}
