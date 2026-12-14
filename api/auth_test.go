package api_test

import (
	"testing"
	"time"

	"github.com/hotaisle/hotaisle-go/api"
)

func TestAPITokenPrefix(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		token api.APIToken
		want  string
	}{
		{name: "typed", token: "ha_ak_publicprefix.secretpart", want: "publicprefix"},
		{name: "legacy", token: "publicprefix.secretpart", want: "publicprefix"},
		{name: "no separator", token: "ha_ak_publicprefix", want: "publicprefix"},
		{name: "empty", token: "", want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := tc.token.Prefix(); got != tc.want {
				t.Fatalf("Prefix() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTokenPairValidate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	validPair := func() api.TokenPair {
		return api.TokenPair{
			AccessToken:           "ha_at_opaque-v2-access-token",
			RefreshToken:          "ha_rt_opaque-v2-refresh-token",
			TokenType:             "Bearer",
			AccessTokenExpiresAt:  now.Add(10 * time.Minute),
			RefreshTokenExpiresAt: now.Add(30 * time.Minute),
			SessionExpiresAt:      now.Add(time.Hour),
			SessionHandle:         "opaque-session-handle",
		}
	}

	if err := validPair().Validate(now); err != nil {
		t.Fatalf("opaque TokenPair rejected: %v", err)
	}

	for _, tc := range []struct {
		name   string
		mutate func(*api.TokenPair)
	}{
		{name: "empty access token", mutate: func(p *api.TokenPair) { p.AccessToken = "" }},
		{name: "access prefix only", mutate: func(p *api.TokenPair) { p.AccessToken = "ha_at_" }},
		{
			name:   "swapped refresh into access",
			mutate: func(p *api.TokenPair) { p.AccessToken = api.AccessToken(p.RefreshToken) },
		},
		{name: "access whitespace", mutate: func(p *api.TokenPair) { p.AccessToken = "ha_at_bad token" }},
		{name: "access control byte", mutate: func(p *api.TokenPair) { p.AccessToken = "ha_at_bad\ntoken" }},
		{name: "empty refresh token", mutate: func(p *api.TokenPair) { p.RefreshToken = "" }},
		{name: "refresh prefix only", mutate: func(p *api.TokenPair) { p.RefreshToken = "ha_rt_" }},
		{
			name:   "swapped access into refresh",
			mutate: func(p *api.TokenPair) { p.RefreshToken = api.RefreshToken(p.AccessToken) },
		},
		{name: "refresh whitespace", mutate: func(p *api.TokenPair) { p.RefreshToken = "ha_rt_bad\ttoken" }},
		{name: "wrong token type", mutate: func(p *api.TokenPair) { p.TokenType = "Token" }},
		{name: "empty session handle", mutate: func(p *api.TokenPair) { p.SessionHandle = "" }},
		{name: "whitespace session handle", mutate: func(p *api.TokenPair) { p.SessionHandle = "bad handle" }},
		{name: "expired access", mutate: func(p *api.TokenPair) { p.AccessTokenExpiresAt = now }},
		{name: "expired refresh", mutate: func(p *api.TokenPair) { p.RefreshTokenExpiresAt = now }},
		{name: "expired session", mutate: func(p *api.TokenPair) { p.SessionExpiresAt = now }},
		{
			name:   "access outlives session",
			mutate: func(p *api.TokenPair) { p.AccessTokenExpiresAt = p.SessionExpiresAt.Add(time.Second) },
		},
		{
			name:   "refresh outlives session",
			mutate: func(p *api.TokenPair) { p.RefreshTokenExpiresAt = p.SessionExpiresAt.Add(time.Second) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pair := validPair()
			tc.mutate(&pair)
			if err := pair.Validate(now); err == nil {
				t.Fatalf("Validate() accepted %s", tc.name)
			}
		})
	}
}
