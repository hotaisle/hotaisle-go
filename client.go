package hotaisle

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// Client communicates with one HTTPS API origin. It is safe for concurrent use
// after configuration.
type Client struct {
	client             *http.Client
	transport          http.RoundTripper
	baseURL            *url.URL
	userAgent          string
	consoleDialer      func(context.Context, *http.Request) (io.ReadWriteCloser, error)
	emailLoginIdentity atomic.Pointer[emailLoginIdentity]
}

const (
	defaultUserAgent = "hotaisle-go/" + SDKVersion
	forceQuery       = "?force=true"
)

var errResponseBodyTooLarge = errors.New("API response body exceeds size limit")

const maxAPIResponseBodyBytes = 16 << 20

type limitedReadCloser struct {
	io.ReadCloser
	remaining int64
}

func (r *limitedReadCloser) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		var probe [1]byte
		n, err := r.ReadCloser.Read(probe[:])
		if n > 0 {
			return 0, errResponseBodyTooLarge
		}
		return 0, err
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.ReadCloser.Read(p)
	r.remaining -= int64(n)
	return n, err
}

func limitResponseBodies(maxBytes int64) httputil.TransportWrapper {
	return func(next http.RoundTripper) http.RoundTripper {
		return httputil.TransportFunc(func(req *http.Request) (*http.Response, error) {
			resp, err := next.RoundTrip(req)
			if err != nil || resp == nil || resp.Body == nil {
				return resp, err
			}
			if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
				return resp, nil
			}
			if resp.ContentLength > maxBytes {
				_ = resp.Body.Close()
				return nil, errResponseBodyTooLarge
			}
			resp.Body = &limitedReadCloser{ReadCloser: resp.Body, remaining: maxBytes}
			return resp, nil
		})
	}
}

// Option configures a client before its first request.
type Option func(*Client) error

// WithHTTPClient uses the supplied client's transport, timeout, cookie jar and
// redirect policy. The client is copied. Redirects must still remain on the
// configured HTTPS origin, even if its redirect policy permits other origins.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) error {
		if client == nil {
			return errors.New("HTTP client is required")
		}
		c.client = new(*client)
		return nil
	}
}

// WithConsoleDialer replaces the WebSocket console handshake. The dialer receives
// a prepared HTTPS request with current authorization, User-Agent, and SDK version headers.
func WithConsoleDialer(dial func(context.Context, *http.Request) (io.ReadWriteCloser, error)) Option {
	return func(c *Client) error {
		if dial == nil {
			return errors.New("console dialer is required")
		}
		c.consoleDialer = dial
		return nil
	}
}

// WithUserAgent sets the User-Agent header sent on API requests and console
// handshakes. When unset, the client sends "hotaisle-go/" + SDKVersion.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) error {
		userAgent = strings.TrimSpace(userAgent)
		if userAgent == "" || !utf8.ValidString(userAgent) || strings.ContainsFunc(userAgent, unicode.IsControl) {
			return errors.New("valid User-Agent is required")
		}
		c.userAgent = userAgent
		return nil
	}
}

// WithBaseURL sets the API base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) error {
		cURL, err := url.Parse(baseURL)
		if err != nil {
			return err
		}
		if cURL.Scheme != "https" || cURL.Hostname() == "" || cURL.User != nil ||
			cURL.Opaque != "" || cURL.RawQuery != "" || cURL.ForceQuery || cURL.Fragment != "" {
			return errors.New("API base URL must be a canonical HTTPS URL")
		}
		if !strings.HasSuffix(cURL.Path, "/") {
			cURL.Path += "/"
		}
		c.baseURL = cURL
		return nil
	}
}

// NewClient creates a client for the Hot Aisle API.
func NewClient(opts ...Option) (*Client, error) {
	c := &Client{client: &http.Client{}, userAgent: defaultUserAgent}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("client option is required")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	if c.baseURL == nil {
		if err := WithBaseURL("https://admin.hotaisle.app/api/")(c); err != nil {
			return nil, err
		}
	}
	c.transport = c.client.Transport
	if c.transport == nil {
		c.transport = http.DefaultTransport
	}
	redirect := c.client.CheckRedirect
	c.client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many API redirects")
		}
		if !sameHTTPSOrigin(c.baseURL, req.URL) {
			return errors.New("API redirect must remain on the same HTTPS origin")
		}
		if redirect != nil {
			return redirect(req, via)
		}
		return nil
	}
	c.client.Transport = c.apiTransport(limitResponseBodies(maxAPIResponseBodyBytes)(c.transport))
	return c, nil
}

// SetTimeout sets the HTTP request timeout. Configure it before concurrent use.
func (c *Client) SetTimeout(t time.Duration) {
	c.client.Timeout = t
}

func sameHTTPSOrigin(a, b *url.URL) bool {
	port := func(u *url.URL) string {
		if u.Port() == "" {
			return "443"
		}
		return u.Port()
	}
	return b.Scheme == "https" && b.User == nil &&
		strings.EqualFold(a.Hostname(), b.Hostname()) && port(a) == port(b)
}

func (c *Client) applyRequestHeaders(req *http.Request) {
	applyVersionHeaders(req)
	if req.Header.Get("User-Agent") == "" && c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
}

func (c *Client) apiTransport(next http.RoundTripper) http.RoundTripper {
	return httputil.TransportFunc(func(req *http.Request) (*http.Response, error) {
		req = req.Clone(req.Context())
		if !sameHTTPSOrigin(c.baseURL, req.URL) {
			return nil, errors.New("API request must use the configured HTTPS origin")
		}
		c.applyRequestHeaders(req)
		return next.RoundTrip(req)
	})
}

func sendRequest(client *http.Client, req *http.Request) (*http.Response, error) {
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if err := checkStatus(resp); err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *Client) newRequestWithContext(
	ctx context.Context, method string, url string, body any,
) (*http.Request, error) {
	req, err := httputil.NewJSONRequest(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	// Resolving a relative URL can collapse dot segments. Reject empty and dot
	// segments before resolution so an operation cannot change its target.
	for segment := range strings.SplitSeq(strings.TrimSuffix(req.URL.EscapedPath(), "/"), "/") {
		if segment == "" || segment == "." || segment == ".." {
			return nil, errors.New("invalid API resource path")
		}
	}
	req.URL = c.baseURL.ResolveReference(req.URL)
	return req, nil
}

// do automatically converts body of any type to json before submitting
func (c *Client) do(ctx context.Context, method string, url string, body any) (*http.Response, error) {
	req, err := c.newRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	return sendRequest(c.client, req)
}

// Session is either a direct API-key credential or a rotating token session.
// Refresh happens only on demand; callers must explicitly End token sessions.
type Session struct {
	c         *Client
	mu        sync.Mutex
	apiToken  api.APIToken
	pair      api.TokenPair
	refreshAt time.Time
	refresh   *refreshFlight
	ended     bool
}

type refreshFlight struct {
	done   chan struct{}
	err    error
	cancel context.CancelFunc
}

// ErrSessionEnded identifies a request made through a locally ended session.
var ErrSessionEnded = errors.New("API session has ended")

// Client returns the client that owns this session.
func (s *Session) Client() *Client {
	return s.c
}

// NewSession installs a token pair obtained from an approved authentication
// exchange while its access token is still valid. The pair is validated locally.
func (c *Client) NewSession(pair api.TokenPair) (*Session, error) {
	if err := pair.Validate(time.Now()); err != nil {
		return nil, fmt.Errorf("invalid API token pair: %w", err)
	}
	s := &Session{c: c}
	s.setPair(pair)
	return s, nil
}

// setPair is called only before publication or while holding mu.
func (s *Session) setPair(pair api.TokenPair) {
	s.pair = pair
	lead := min(30*time.Second, time.Until(pair.AccessTokenExpiresAt)/10)
	s.refreshAt = pair.AccessTokenExpiresAt.Add(-lead)
}

func (s *Session) setReqHeaders(ctx context.Context, header http.Header) error {
	credential, err := s.credential(ctx)
	if err != nil {
		return err
	}
	header.Set("Authorization", "Bearer "+credential)
	return nil
}

func (s *Session) credential(ctx context.Context) (string, error) {
	s.mu.Lock()
	if s.ended {
		s.mu.Unlock()
		return "", ErrSessionEnded
	}
	if s.apiToken != "" {
		token := s.apiToken.Token()
		s.mu.Unlock()
		return token, nil
	}
	if time.Now().Before(s.refreshAt) {
		token := s.pair.AccessToken.Token()
		s.mu.Unlock()
		return token, nil
	}
	if err := ctx.Err(); err != nil {
		s.mu.Unlock()
		return "", err
	}
	flight := s.refresh
	if flight == nil {
		// The exchange belongs to the session. A caller can stop waiting
		// without interrupting the rotation shared with other requests.
		timeout := s.c.client.Timeout
		if timeout <= 0 {
			timeout = 30 * time.Second
		}
		refreshCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		flight = &refreshFlight{done: make(chan struct{}), cancel: cancel}
		s.refresh = flight
		go s.finishRefresh(refreshCtx, flight, s.pair.RefreshToken)
	}
	s.mu.Unlock()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-flight.done:
		if flight.err != nil {
			return "", flight.err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return "", ErrSessionEnded
	}
	return s.pair.AccessToken.Token(), nil
}

func (s *Session) finishRefresh(ctx context.Context, flight *refreshFlight, token api.RefreshToken) {
	pair, err := s.c.refreshTokens(ctx, token)
	flight.cancel()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		err = ErrSessionEnded
	} else if err == nil {
		s.setPair(pair)
	}
	flight.err = err
	// A failed exchange may have consumed the token. Keep its result so later
	// requests cannot retry a possibly spent refresh credential.
	if err == nil || s.ended {
		s.refresh = nil
	}
	close(flight.done)
}

func (c *Client) refreshTokens(ctx context.Context, token api.RefreshToken) (api.TokenPair, error) {
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {token.Token()}}
	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost, c.baseURL.JoinPath("auth/token/").String(), strings.NewReader(form.Encode()),
	)
	if err != nil {
		return api.TokenPair{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := sendRequest(c.client, req)
	if err == nil && resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return api.TokenPair{}, errors.New("token refresh returned an unexpected response")
	}
	pair, err := httputil.GetJSONResponse[api.TokenPair](resp, err)
	if err != nil {
		return api.TokenPair{}, err
	}
	if err := pair.Validate(time.Now()); err != nil {
		return api.TokenPair{}, fmt.Errorf("invalid refreshed API token pair: %w", err)
	}
	return pair, nil
}

// do automatically converts body of any type to JSON before submitting.
func (s *Session) do(ctx context.Context, method string, url string, body any) (*http.Response, error) {
	req, err := s.c.newRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	if err := s.setReqHeaders(ctx, req.Header); err != nil {
		return nil, err
	}
	return sendRequest(s.c.client, req)
}

// AccessToken returns the current access credential without refreshing it.
func (s *Session) AccessToken() api.AccessToken {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pair.AccessToken
}

// SessionHandle returns the authoritative logical session handle.
// Direct API-key credentials do not have a session handle.
func (s *Session) SessionHandle() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pair.SessionHandle
}

// End is terminal locally, even if logout fails. It never revokes an API key.
func (s *Session) End(ctx context.Context) error {
	s.mu.Lock()
	if s.ended {
		s.mu.Unlock()
		return nil
	}
	s.ended = true
	refreshToken := s.pair.RefreshToken
	flight := s.refresh
	s.refresh = nil
	s.apiToken = ""
	s.pair = api.TokenPair{}
	s.mu.Unlock()
	if flight != nil {
		flight.cancel()
	}
	if refreshToken == "" {
		return nil
	}
	// A spent refresh token remains valid for logout. This also revokes a
	// concurrent refresh without waiting for it or letting it restore state.
	resp, err := s.c.do(ctx, http.MethodPost, "auth/logout/",
		api.LogoutRequest{RefreshToken: refreshToken})
	if resp != nil {
		_ = resp.Body.Close()
		if err == nil && resp.StatusCode != http.StatusNoContent {
			return errors.New("logout returned an unexpected response")
		}
	}
	return err
}
