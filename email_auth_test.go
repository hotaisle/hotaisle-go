package hotaisle_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"testing"

	"github.com/hotaisle/hotaisle-go"
)

func TestEmailAuthSettingsUsesAuthenticatedTransport(t *testing.T) {
	t.Parallel()
	enabled := true
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/user/" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path != "/api/user/email-auth/" || r.URL.RawQuery != "" {
			t.Errorf("unexpected route: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPatch {
			var body map[string]bool
			if err := json.UnmarshalRead(r.Body, &body); err != nil || len(body) != 1 {
				t.Errorf("invalid settings request: %v", err)
			}
			enabled = body["enabled"]
		} else if r.Method != http.MethodGet {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.MarshalWrite(w, map[string]bool{"enabled": enabled})
	}))
	session, err := client.AuthenticateAPIKey(
		t.Context(),
		"ha_ak_aaaaaaaaaaaaaaaaaaaaaaaa.bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.End(t.Context()) }()
	settings, err := session.GetEmailAuthSettings(t.Context())
	if err != nil || !settings.Enabled {
		t.Fatalf("get settings: %v, %v", settings, err)
	}
	for _, want := range []bool{false, true} {
		settings, err = session.SetEmailAuthEnabled(t.Context(), want)
		if err != nil || settings.Enabled != want {
			t.Fatalf("set settings: %v, %v", settings, err)
		}
	}
}

func TestEmailAuthSettingsRequiresEnabledField(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		body        string
		wantErr     bool
		wantEnabled bool
	}{
		{name: "explicit false", body: `{"enabled":false}`, wantEnabled: false},
		{name: "explicit true", body: `{"enabled":true}`, wantEnabled: true},
		{name: "empty object", body: `{}`, wantErr: true},
		{name: "null enabled", body: `{"enabled":null}`, wantErr: true},
		{name: "null body", body: `null`, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodGet && r.URL.Path == "/api/user/" {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				if r.URL.Path != "/api/user/email-auth/" {
					http.NotFound(w, r)
					return
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			session, err := client.AuthenticateAPIKey(
				t.Context(),
				"ha_ak_aaaaaaaaaaaaaaaaaaaaaaaa.bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = session.End(t.Context()) }()

			got, err := session.GetEmailAuthSettings(t.Context())
			if tc.wantErr {
				if err == nil || got != nil {
					t.Errorf("GetEmailAuthSettings() = (%+v, %v), want error", got, err)
				}
			} else if err != nil || got == nil || got.Enabled != tc.wantEnabled {
				t.Errorf("GetEmailAuthSettings() = (%+v, %v), want enabled=%t", got, err, tc.wantEnabled)
			}

			patched, err := session.SetEmailAuthEnabled(t.Context(), true)
			if tc.wantErr {
				if err == nil || patched != nil {
					t.Errorf("SetEmailAuthEnabled() = (%+v, %v), want error", patched, err)
				}
			} else if err != nil || patched == nil || patched.Enabled != tc.wantEnabled {
				t.Errorf("SetEmailAuthEnabled() = (%+v, %v), want enabled=%t", patched, err, tc.wantEnabled)
			}
		})
	}
}
