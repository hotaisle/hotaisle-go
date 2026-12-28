//nolint:testpackage // Exercises version metadata on the shared unexported HTTP request path.
package hotaisle

import (
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	api "github.com/hotaisle/hotaisle-go/api"
)

type versionTestTransport func(*http.Request) (*http.Response, error)

func (f versionTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestCheckCompatibility(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		statusCode  int
		body        string
		status      CompatibilityStatus
		wantError   bool
		unsupported bool
	}{
		{name: "legacy server", statusCode: 404, body: "not found", status: CompatibilityUnknown},
		{name: "metadata absent", statusCode: 200, body: `{}`, status: CompatibilityUnknown},
		{name: "empty response", statusCode: 204, status: CompatibilityUnknown},
		{name: "whitespace response", statusCode: 200, body: " \n\t", status: CompatibilityUnknown},
		{name: "null metadata", statusCode: 200, body: `null`, status: CompatibilityUnknown},
		{
			name:       "partial metadata",
			statusCode: 200,
			body:       `{"major":1,"supported_majors":[1]}`,
			status:     CompatibilityUnknown,
		},
		{
			name:       "current contract",
			statusCode: 200,
			body:       `{"major":1,"revision":2,"supported_majors":[1],"recommended_sdk_version":"` + SDKVersion + `"}`,
			status:     CompatibilityCompatible,
		},
		{
			name:       "older revision",
			statusCode: 200,
			body:       `{"major":1,"revision":0,"supported_majors":[1]}`,
			status:     CompatibilityCompatible,
		},
		{
			name:       "future additive revision and field",
			statusCode: 200,
			body:       `{"major":1,"revision":999,"supported_majors":[1,2],"future_field":{"feature":true}}`,
			status:     CompatibilityCompatible,
		},
		{
			name:       "newer recommendation",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"v1.0.0"}`,
			status:     CompatibilityUpdateAvailable,
		},
		{
			name:       "numeric semver ordering",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"v0.10.0"}`,
			status:     CompatibilityUpdateAvailable,
		},
		{
			name:       "newer prerelease recommendation",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"v1.0.0-beta.1"}`,
			status:     CompatibilityUpdateAvailable,
		},
		{
			name:       "older recommendation",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"v0.0.9"}`,
			status:     CompatibilityCompatible,
		},
		{
			name:       "current prerelease recommendation",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"` + SDKVersion + `-rc.1"}`,
			status:     CompatibilityCompatible,
		},
		{
			name:       "build metadata not update",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"` + SDKVersion + `+other"}`,
			status:     CompatibilityCompatible,
		},
		{
			name:       "invalid recommendation not update",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1],"recommended_sdk_version":"latest"}`,
			status:     CompatibilityCompatible,
		},
		{
			name:        "retired major",
			statusCode:  200,
			body:        `{"major":2,"revision":1,"supported_majors":[2],"retirement_notice":"Major 1 retired"}`,
			status:      CompatibilityUnsupported,
			wantError:   true,
			unsupported: true,
		},
		{
			name:       "wrong selected major is not compatible",
			statusCode: 200,
			body:       `{"major":2,"revision":1,"supported_majors":[1,2]}`,
			status:     CompatibilityUnknown,
		},
		{
			name:       "invalid supported major",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[0,1]}`,
			status:     CompatibilityUnknown,
		},
		{
			name:       "negative revision",
			statusCode: 200,
			body:       `{"major":1,"revision":-1,"supported_majors":[1]}`,
			status:     CompatibilityUnknown,
		},
		{
			name:       "malformed metadata",
			statusCode: 200,
			body:       `{`,
			status:     CompatibilityUnknown,
			wantError:  true,
		},
		{
			name:       "trailing metadata",
			statusCode: 200,
			body:       `{"major":1,"revision":1,"supported_majors":[1]} {}`,
			status:     CompatibilityUnknown,
			wantError:  true,
		},
		{
			name:       "server failure",
			statusCode: 503,
			body:       "unavailable",
			status:     CompatibilityUnknown,
			wantError:  true,
		},
		{
			name:        "unsupported selection",
			statusCode:  400,
			body:        `{"type":"https://admin.hotaisle.app/problems/unsupported-api-version","title":"Unsupported API version","status":400,"supported_majors":[2]}`,
			status:      CompatibilityUnsupported,
			wantError:   true,
			unsupported: true,
		},
		{
			name:       "other bad request",
			statusCode: 400,
			body:       `{"type":"https://admin.hotaisle.app/problems/invalid-api-version","title":"Invalid API version","status":400,"supported_majors":[1]}`,
			status:     CompatibilityUnknown,
			wantError:  true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			requests := 0
			client, err := NewClient(WithBaseURL("https://example.invalid/api/"), WithHTTPClient(&http.Client{
				Transport: versionTestTransport(func(req *http.Request) (*http.Response, error) {
					requests++
					if req.Method != http.MethodGet || req.URL.Path != "/api/version/" || req.Header.Get("Authorization") != "" {
						t.Fatalf("unexpected discovery request: %s %s headers=%v", req.Method, req.URL, req.Header)
					}
					assertVersionRequestHeaders(t, req.Header)
					return &http.Response{
						StatusCode: tc.statusCode,
						Header: http.Header{
							"Content-Type": {api.ProblemJSON},
							http.CanonicalHeaderKey(api.HeaderAPIVersion):  {"1"},
							http.CanonicalHeaderKey(api.HeaderAPIRevision): {"1"},
						},
						Body:    io.NopCloser(strings.NewReader(tc.body)),
						Request: req,
					}, nil
				}),
			}))
			if err != nil {
				t.Fatal(err)
			}
			report, err := client.CheckCompatibility(t.Context())
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v, want error %v", err, tc.wantError)
			}
			if report.Status != tc.status || report.APIMajor != api.APIMajor ||
				report.APIRevision != api.APIRevision || report.SDKVersion != SDKVersion {
				t.Fatalf("unexpected report: %+v", report)
			}
			compatibilityErr, unsupported := errors.AsType[*CompatibilityError](err)
			if unsupported != tc.unsupported {
				t.Fatalf("typed unsupported error = %v, want %v: %v", unsupported, tc.unsupported, err)
			}
			if unsupported && compatibilityErr.Report.Status != CompatibilityUnsupported {
				t.Fatalf("typed error lacks unsupported report: %+v", compatibilityErr)
			}
			if tc.statusCode == http.StatusBadRequest && tc.unsupported &&
				(!IsStatus(err, http.StatusBadRequest) || compatibilityErr.StatusCode != http.StatusBadRequest) {
				t.Fatalf("typed compatibility error lost HTTP status: %v", err)
			}
			if requests != 1 {
				t.Fatalf("discovery made %d requests, want 1", requests)
			}
		})
	}
}

func TestVersionHeadersAndErrorMetadataOnAuthenticationFailure(t *testing.T) {
	t.Parallel()
	client, err := NewClient(WithBaseURL("https://example.invalid/api/"), WithHTTPClient(&http.Client{
		Transport: versionTestTransport(func(req *http.Request) (*http.Response, error) {
			assertVersionRequestHeaders(t, req.Header)
			header := make(http.Header)
			header.Set(api.HeaderAPIVersion, "1")
			header.Set(api.HeaderAPIRevision, "999")
			return &http.Response{
				StatusCode: http.StatusUnauthorized, Header: header,
				Body: io.NopCloser(strings.NewReader("Unauthorized")), Request: req,
			}, nil
		}),
	}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.do(t.Context(), http.MethodGet, "user/", nil)
	httpErr, ok := errors.AsType[*Error](err)
	if !ok || !IsStatus(err, http.StatusUnauthorized) {
		t.Fatalf("expected typed 401, got %v", err)
	}
	if httpErr.Header.Get(api.HeaderAPIVersion) != "1" || httpErr.Header.Get(api.HeaderAPIRevision) != "999" {
		t.Fatalf("authentication error lost wire metadata: %v", httpErr.Header)
	}
}

func TestCompatibilityReportPreservesRetirementNotice(t *testing.T) {
	t.Parallel()
	body, err := json.Marshal(api.VersionInfo{
		SupportedMajors: []int{1}, Major: 1, Revision: 2, RetirementNotice: "Major 1 retires 2030-01-01",
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithBaseURL("https://example.invalid/api/"), WithHTTPClient(&http.Client{
		Transport: versionTestTransport(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK, Header: make(http.Header),
				Body: io.NopCloser(strings.NewReader(string(body))), Request: req,
			}, nil
		}),
	}))
	if err != nil {
		t.Fatal(err)
	}
	report, err := client.CheckCompatibility(t.Context())
	if err != nil || report.Status != CompatibilityCompatible ||
		report.Server.RetirementNotice != "Major 1 retires 2030-01-01" {
		t.Fatalf("retirement warning incorrectly blocked or lost: %+v, %v", report, err)
	}
}

func assertVersionRequestHeaders(t *testing.T, header http.Header) {
	t.Helper()
	if header.Get(api.HeaderAPIVersion) != strconv.Itoa(api.APIMajor) ||
		header.Get(api.HeaderAPIRevision) != strconv.Itoa(api.APIRevision) ||
		header.Get(api.HeaderSDKVersion) != SDKVersion {
		t.Fatalf("missing SDK request version metadata: %v", header)
	}
}
