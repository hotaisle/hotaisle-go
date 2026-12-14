package api

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Email login clients sign only initiation requests using the RFC 9421 profile
// below.
const (
	EmailLoginClientSignatureName = "client"
	EmailLoginClientSignatureTag  = "hotmanager-email-login"
	EmailLoginClientPath          = "/api/user/email/login/"
	EmailLoginClientLifetime      = time.Minute
)

// ValidEmailLoginClientOrigin accepts only a canonical absolute HTTPS origin,
// without a path, query, fragment, credentials, trailing slash, or default port.
// DNS names must be lowercase ASCII and IP addresses must use canonical syntax.
func ValidEmailLoginClientOrigin(origin string) bool {
	if len(origin) == 0 || len(origin) > 512 {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.Opaque != "" ||
		u.Path != "" || u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.RawFragment != "" ||
		u.String() != origin || strings.ContainsAny(origin, "?#") {
		return false
	}
	host := u.Hostname()
	if host == "" || host != strings.ToLower(host) {
		return false
	}
	canonicalHost := host
	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.Zone() != "" || addr.String() != host {
			return false
		}
		if addr.Is6() && !strings.HasPrefix(u.Host, "[") {
			return false
		}
		if addr.Is6() {
			canonicalHost = "[" + host + "]"
		}
	} else {
		if len(host) > 253 {
			return false
		}
		for label := range strings.SplitSeq(host, ".") {
			if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
				return false
			}
			for _, c := range label {
				if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
					return false
				}
			}
		}
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 || n == 443 || strconv.Itoa(n) != port {
			return false
		}
		canonicalHost += ":" + port
	} else if strings.HasSuffix(u.Host, ":") {
		return false
	}
	return u.Host == canonicalHost
}

// ValidEmailLoginClientID accepts a public lowercase ASCII client handle.
func ValidEmailLoginClientID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for i, c := range id {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			continue
		}
		if i == 0 || c != '-' && c != '_' && c != '.' {
			return false
		}
	}
	return true
}
