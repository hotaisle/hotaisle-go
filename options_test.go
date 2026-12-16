//nolint:testpackage // Exercises client configuration and transport invariants.
package hotaisle

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

func TestHTTPClientOptionsPreserveConfigurationAndOriginRestrictions(t *testing.T) {
	t.Parallel()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	var redirects, requests int
	transport := httputil.TransportFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.URL.Scheme != "https" || req.URL.Host != "sdk.example" {
			t.Errorf("request escaped configured origin: %s", req.URL)
		}
		if req.Header.Get(api.HeaderAPIVersion) != "1" || req.Header.Get(api.HeaderAPIRevision) != "1" ||
			req.Header.Get(api.HeaderSDKVersion) != SDKVersion ||
			req.Header.Get("User-Agent") != "hotaisle-go/"+SDKVersion {
			t.Errorf("SDK default headers missing from injected transport: %v", req.Header)
		}
		location := "/api/final/"
		if req.URL.Path == "/api/cross/" {
			location = "https://attacker.example/stolen/"
		}
		if req.URL.Path == "/api/final/" {
			return &http.Response{StatusCode: http.StatusNoContent, Header: make(http.Header), Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: http.StatusTemporaryRedirect,
			Header: http.Header{"Location": {location}}, Body: http.NoBody}, nil
	})
	original := &http.Client{Transport: transport, Timeout: 2 * time.Second, Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { redirects++; return nil }}
	client, err := NewClient(WithBaseURL("https://sdk.example/api/"), WithHTTPClient(original))
	if err != nil {
		t.Fatal(err)
	}
	if client.client == original || client.client.Timeout != original.Timeout || client.client.Jar != jar {
		t.Fatal("HTTP client configuration was not copied")
	}
	resp, err := client.do(t.Context(), http.MethodGet, "same/", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if redirects != 1 || requests != 2 {
		t.Fatalf("same-origin redirect: callbacks=%d requests=%d", redirects, requests)
	}
	resp, err = client.do(t.Context(), http.MethodGet, "cross/", nil)
	if resp != nil {
		_ = resp.Body.Close()
	}
	if err == nil || redirects != 1 || requests != 3 {
		t.Fatalf("cross-origin redirect bypassed policy: err=%v callbacks=%d requests=%d", err, redirects, requests)
	}
	client.SetTimeout(time.Second)
	if original.Timeout != 2*time.Second {
		t.Fatal("SDK timeout mutated the supplied HTTP client")
	}
}

func TestRedirectLeftByHTTPClientIsAnSDKError(t *testing.T) {
	t.Parallel()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login/" {
			t.Error("redirect policy allowed another request")
		}
		w.Header().Set("Location", "/login/")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	httpClient := server.Client()
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client, err := NewClient(WithBaseURL(server.URL+"/api/"), WithHTTPClient(httpClient))
	if err != nil {
		t.Fatal(err)
	}
	if session, err := client.AuthenticateAPIKey(t.Context(), "test-key"); session != nil ||
		!IsStatus(err, http.StatusTemporaryRedirect) {
		t.Fatalf("authentication after a redirect = %v, %v", session, err)
	}
	session, err := client.NewSession(testTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	if err := session.DeleteSession(t.Context(), "another-session"); !IsStatus(err, http.StatusTemporaryRedirect) {
		t.Fatalf("delete after a redirect = %v", err)
	}
}

type consoleFixture struct{ bytes.Buffer }

func (*consoleFixture) Close() error { return nil }

func TestConsoleDialerReceivesPreparedHTTPSRequest(t *testing.T) {
	t.Parallel()
	fixture := &consoleFixture{}
	var calls int
	pair := testTokenPair()
	client, err := NewClient(WithBaseURL("https://sdk.example/api/"), WithConsoleDialer(func(ctx context.Context, req *http.Request) (io.ReadWriteCloser, error) {
		calls++
		if req.Context() != ctx || req.Method != http.MethodGet ||
			req.URL.String() != "https://sdk.example/api/teams/team/virtual_machines/vm/console/" ||
			req.Header.Get("Authorization") != "Bearer "+pair.AccessToken.Token() ||
			req.Header.Get(api.HeaderAPIVersion) != "1" || req.Header.Get(api.HeaderSDKVersion) != SDKVersion ||
			req.Header.Get("User-Agent") != "hotaisle-go/"+SDKVersion {
			t.Errorf("unprepared console request: %s %s headers=%v", req.Method, req.URL, req.Header)
		}
		return fixture, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	session, err := client.NewSession(pair)
	if err != nil {
		t.Fatal(err)
	}
	console, err := session.ConnectToConsole(t.Context(), "team", "vm")
	if err != nil || console != fixture || calls != 1 {
		t.Fatalf("custom console = %v, %v; calls=%d", console, err, calls)
	}
}

func TestStatusErrorRetainsMetadataWhenProblemBodyExceedsLimit(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("x", (64<<10)+1)
	client := NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(api.HeaderAPIVersion, "1")
		w.Header().Set("Retry-After", "42")
		w.Header().Set("Content-Type", api.ProblemJSON)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, body)
	}))
	_, err := client.AuthenticateAPIKey(t.Context(), "test-api-key")
	status, ok := errors.AsType[*Error](err)
	if !ok || !IsStatus(err, http.StatusTooManyRequests) || IsStatus(err, http.StatusUnauthorized) ||
		status.Problem != nil || status.Header.Get("Retry-After") != "42" ||
		status.Header.Get(api.HeaderAPIVersion) != "1" {
		t.Fatalf("status response = %v", err)
	}
}

func TestWithUserAgentAppliesToRequestsAndConsoleAndRejectsInvalidValues(t *testing.T) {
	t.Parallel()
	for _, invalid := range []string{"", "   ", "app/1.0\r\nX-Injected: 1", "app/\x00", "app/\x7f", "bad\xffutf8"} {
		if _, err := NewClient(WithUserAgent(invalid)); err == nil {
			t.Errorf("NewClient(WithUserAgent(%q)) succeeded, want error", invalid)
		}
	}

	var seenAPI, seenConsole string
	transport := httputil.TransportFunc(func(req *http.Request) (*http.Response, error) {
		seenAPI = req.Header.Get("User-Agent")
		return &http.Response{StatusCode: http.StatusNoContent, Header: make(http.Header), Body: http.NoBody}, nil
	})
	fixture := &consoleFixture{}
	client, err := NewClient(
		WithBaseURL("https://sdk.example/api/"),
		WithHTTPClient(&http.Client{Transport: transport}),
		WithUserAgent("  hotaisle/2.0.0  "),
		WithConsoleDialer(func(_ context.Context, req *http.Request) (io.ReadWriteCloser, error) {
			seenConsole = req.Header.Get("User-Agent")
			return fixture, nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.do(t.Context(), http.MethodGet, "version/", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	session, err := client.NewSession(testTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := session.ConnectToConsole(t.Context(), "team", "vm"); err != nil {
		t.Fatal(err)
	}
	if seenAPI != "hotaisle/2.0.0" || seenConsole != "hotaisle/2.0.0" {
		t.Fatalf("User-Agent api=%q console=%q, want %q", seenAPI, seenConsole, "hotaisle/2.0.0")
	}
}
