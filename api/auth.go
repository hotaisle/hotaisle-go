package api

import (
	"net/http"
	"strings"
)

const HeaderAuthorization = "Authorization"

// APIToken is an API key credential sent in Authorization: Bearer headers.
type APIToken string

func (a APIToken) Token() string { return string(a) }

// Prefix returns the public identifier portion of an API key, excluding its secret.
func (a APIToken) Prefix() string {
	lookup, _, _ := strings.Cut(strings.TrimPrefix(string(a), "ha_ak_"), ".")
	return lookup
}

func (a APIToken) SetHeaders(header http.Header) {
	if a != "" {
		header.Set(HeaderAuthorization, "Bearer "+string(a))
	}
}

// AccessToken authorizes resource operations for an active session.
type AccessToken string

func (a AccessToken) Token() string { return string(a) }

func (a AccessToken) SetHeaders(header http.Header) {
	if a != "" {
		header.Set(HeaderAuthorization, "Bearer "+string(a))
	}
}

// RefreshToken is accepted only by dedicated session lifecycle operations.
type RefreshToken string

func (r RefreshToken) Token() string { return string(r) }
