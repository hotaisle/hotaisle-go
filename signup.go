package hotaisle

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

// EmailLogin retains the authenticated private claim ticket until completion.
// The ticket is sent only in claim request bodies, never as session auth.
type EmailLogin struct {
	api.EmailLoginResponse
	c *Client
}

// Fingerprint returns the visual request-matching code (XXXX-XXXX) for this
// login attempt's private claim ticket.
func (e *EmailLogin) Fingerprint() string {
	return api.EmailLoginFingerprint(e.ClaimTicket)
}

// BeginEmailLogin sends a browser approval link without creating an account.
func (c *Client) BeginEmailLogin(ctx context.Context, email string) (*EmailLogin, error) {
	req := api.EmailLoginRequest{Email: email}
	resp, err := c.doEmailLogin(ctx, &req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, errors.New("email login initiation returned an unexpected response")
	}
	res, err := httputil.GetJSONResponse[api.EmailLoginResponse](resp, nil)
	if err != nil {
		return nil, err
	}
	if res.Email == "" {
		return nil, errors.New("email login response is missing the email")
	}
	if res.ClaimTicket == "" {
		return nil, errors.New("email login response is missing the claim ticket")
	}
	if res.ExpiresAt.IsZero() {
		return nil, errors.New("email login response is missing the expiration time")
	}
	return &EmailLogin{EmailLoginResponse: res, c: c}, nil
}

// Wait performs one bounded approval wait without consuming the login or creating
// a session. A false result means the caller may wait again. The network deadline
// allows five seconds beyond the server's twenty-second long-poll bound.
func (e *EmailLogin) Wait(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	resp, err := e.c.do(ctx, http.MethodPost, "user/email/wait/",
		&api.EmailLoginClaimRequest{ClaimTicket: e.ClaimTicket})
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	switch resp.StatusCode {
	case http.StatusNoContent:
		return true, nil
	case http.StatusAccepted:
		return false, nil
	default:
		return false, errors.New("email login wait returned an unexpected response")
	}
}

// Complete exchanges the approved private ticket for a normal API session.
func (e *EmailLogin) Complete(ctx context.Context) (*Session, error) {
	resp, err := e.c.do(ctx, http.MethodPost, "user/email/complete/",
		&api.EmailLoginClaimRequest{ClaimTicket: e.ClaimTicket})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, errors.New("email login completion returned an unexpected response")
	}
	pair, err := httputil.GetJSONResponse[api.TokenPair](resp, nil)
	if err != nil {
		return nil, err
	}
	session, err := e.c.NewSession(pair)
	if err != nil {
		return nil, err
	}
	e.ClaimTicket = ""
	return session, nil
}
