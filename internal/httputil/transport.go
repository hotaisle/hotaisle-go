package httputil

import "net/http"

type TransportFunc func(*http.Request) (*http.Response, error)

func (f TransportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type TransportWrapper func(http.RoundTripper) http.RoundTripper
