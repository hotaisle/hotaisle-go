package httputil_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hotaisle/hotaisle-go/internal/httputil"
)

func TestJSONRequestPreservesEstablishedEncoding(t *testing.T) {
	t.Parallel()
	body := struct {
		Items []string `json:"items"`
		Name  string   `json:"name"`
	}{Name: "<tag>"}
	req, err := httputil.NewJSONRequest(t.Context(), http.MethodPost, "https://sdk.example/api/test/", body)
	if err != nil {
		t.Fatal(err)
	}
	defer req.Body.Close()
	encoded, err := io.ReadAll(req.Body)
	if err != nil || string(encoded) != "{\"items\":null,\"name\":\"\\u003ctag\\u003e\"}\n" {
		t.Fatalf("encoded request = %q, %v", encoded, err)
	}
	if req.Header.Get("Content-Type") != "application/json" ||
		req.Header.Get("Accept") != "application/json, application/problem+json" {
		t.Fatal("JSON request headers missing")
	}
}

func TestJSONResponseRejectsTrailingValuesAndPreservesFieldMatching(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, body string
		wantError  bool
	}{
		{name: "single", body: `{"NAME":"value"}`},
		{name: "empty", wantError: true},
		{name: "whitespace", body: " \n\t", wantError: true},
		{name: "trailing whitespace", body: "{\"NAME\":\"value\"}\n \t"},
		{name: "second value", body: `{"NAME":"value"} {}`, wantError: true},
		{name: "trailing garbage", body: `{"NAME":"value"} nope`, wantError: true},
		{name: "truncated", body: `{"NAME":`, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			reader := &closingReader{Reader: strings.NewReader(test.body)}
			resp := &http.Response{Body: reader, ContentLength: -1}
			result, err := httputil.GetJSONBody[struct {
				Name string `json:"name"`
			}](resp)
			if (err != nil) != test.wantError || !reader.closed {
				t.Fatalf("decode = %+v, %v; closed=%v", result, err, reader.closed)
			}
			if !test.wantError && result.Name != "value" {
				t.Fatalf("legacy field matching changed: %+v", result)
			}
		})
	}
}

type closingReader struct {
	io.Reader
	closed bool
}

func (r *closingReader) Close() error { r.closed = true; return nil }

func TestJSONResponseClosesOversizedDeclaredBody(t *testing.T) {
	t.Parallel()
	reader := &closingReader{Reader: strings.NewReader("")}
	_, err := httputil.GetJSONBody[any](&http.Response{Body: reader, ContentLength: (16 << 20) + 1})
	if err == nil || !reader.closed {
		t.Fatalf("oversized body = %v; closed=%v", err, reader.closed)
	}
}
