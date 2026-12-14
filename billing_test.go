package hotaisle_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"

	hotaisle "github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

const billingTestAPIKey = "ha_ak_aaaaaaaaaaaaaaaaaaaaaaaa." +
	"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

func newBillingTestSession(t *testing.T, handler http.HandlerFunc) (*hotaisle.User, *hotaisle.Team) {
	t.Helper()
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/api/user/" {
			_ = json.MarshalWrite(w, api.GetUserResponse{
				User:  api.User{Name: "Pat"},
				Teams: []api.UserTeam{{Handle: "gpu-team"}},
			})
			return
		}
		handler(w, r)
	}))
	session, err := client.AuthenticateAPIKey(t.Context(), billingTestAPIKey)
	if err != nil {
		t.Fatal(err)
	}
	user, teams, err := session.GetUser(t.Context())
	if err != nil || len(teams) != 1 {
		t.Fatalf("GetUser() = (%+v, %v, %v)", user, teams, err)
	}
	return user, teams[0]
}

func TestAutomaticRebillClientRoutesAndDecodes(t *testing.T) {
	t.Parallel()

	var setup api.AutomaticRebillSettingsRequest
	var update api.AutomaticRebillSettingsUpdate
	var purchase api.PurchaseTeamCreditsRequest
	setupStatus := http.StatusOK
	resumeStatus := http.StatusOK
	var disableQueries []string
	_, team := newBillingTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/teams/gpu-team/purchase-credits/":
			if err := json.UnmarshalRead(r.Body, &purchase); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			_ = json.MarshalWrite(w, api.PurchaseTeamCreditsResponse{
				CheckoutURL: "https://checkout.stripe.test/purchase", ExpiresAt: time.Now().Add(time.Hour),
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/teams/gpu-team/auto-rebill/":
			_ = json.MarshalWrite(w, api.AutomaticRebillStatus{
				Enabled: true, State: api.AutomaticRebillEnabled, RebillAmountCents: 2500,
				SetupPending: true, CanResumeSetup: true,
				PendingSettings: &api.AutomaticRebillSettingsRequest{
					ThresholdCents: 5000, RebillAmountCents: 7500, MonthlyCapCents: 15000,
				},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/teams/gpu-team/auto-rebill/":
			if err := json.UnmarshalRead(r.Body, &setup); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if setupStatus != http.StatusOK {
				w.WriteHeader(setupStatus)
				return
			}
			_ = json.MarshalWrite(w, api.AutomaticRebillSetupResponse{
				CheckoutURL: "https://checkout.stripe.test/setup", ExpiresAt: time.Now().Add(time.Hour),
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/teams/gpu-team/auto-rebill/setup/":
			if resumeStatus == http.StatusConflict {
				w.Header().Set("Content-Type", api.ProblemJSON)
				w.WriteHeader(http.StatusConflict)
				_ = json.MarshalWrite(w, api.Problem{Type: "about:blank", Title: "Conflict", Status: http.StatusConflict})
				return
			}
			_ = json.MarshalWrite(w, api.AutomaticRebillSetupResponse{
				CheckoutURL: "https://checkout.stripe.test/resume", ExpiresAt: time.Now().Add(time.Hour),
			})
		case r.Method == http.MethodPatch && r.URL.Path == "/api/teams/gpu-team/auto-rebill/":
			if err := json.UnmarshalRead(r.Body, &update); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/api/teams/gpu-team/auto-rebill/":
			disableQueries = append(disableQueries, r.URL.RawQuery)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	})

	purchased, err := team.PurchaseCredits(t.Context(), 5000)
	if err != nil || purchased == nil || purchased.CheckoutURL != "https://checkout.stripe.test/purchase" ||
		purchased.ExpiresAt.IsZero() || purchase.Cents != 5000 {
		t.Fatalf("PurchaseCredits() = (%+v, %v), request=%+v", purchased, err, purchase)
	}
	status, err := team.AutomaticRebill(t.Context())
	if err != nil || !status.Enabled || status.State != api.AutomaticRebillEnabled ||
		status.RebillAmountCents != 2500 || !status.SetupPending || !status.CanResumeSetup ||
		status.PendingSettings == nil || status.PendingSettings.RebillAmountCents != 7500 {
		t.Fatalf("AutomaticRebill() = (%+v, %v)", status, err)
	}
	settings := api.AutomaticRebillSettingsRequest{
		ThresholdCents: 5000, RebillAmountCents: 10000, MonthlyCapCents: 30000,
	}
	response, err := team.SetupAutomaticRebill(t.Context(), settings)
	if err != nil || response == nil || response.CheckoutURL == "" || response.ExpiresAt.IsZero() || setup != settings {
		t.Fatalf("SetupAutomaticRebill() = (%+v, %v), request=%+v", response, err, setup)
	}
	setupStatus = http.StatusAccepted
	if response, err := team.SetupAutomaticRebill(t.Context(), settings); err != nil || response != nil {
		t.Fatalf("accepted setup without Checkout = (%+v, %v)", response, err)
	}
	resumed, err := team.ResumeAutomaticRebillSetup(t.Context())
	if err != nil || resumed == nil || resumed.CheckoutURL != "https://checkout.stripe.test/resume" ||
		resumed.ExpiresAt.IsZero() {
		t.Fatalf("ResumeAutomaticRebillSetup() = (%+v, %v)", resumed, err)
	}
	resumeStatus = http.StatusConflict
	resumed, err = team.ResumeAutomaticRebillSetup(t.Context())
	if resumed != nil || !hotaisle.IsStatus(err, http.StatusConflict) {
		t.Fatalf("unavailable setup = (%+v, %v)", resumed, err)
	}
	newAmount := int64(15000)
	err = team.UpdateAutomaticRebill(t.Context(), api.AutomaticRebillSettingsUpdate{
		RebillAmountCents: new(newAmount),
	})
	if err != nil ||
		update.RebillAmountCents == nil || *update.RebillAmountCents != newAmount {
		t.Fatalf("UpdateAutomaticRebill() error=%v, request=%+v", err, update)
	}
	if err := team.DisableAutomaticRebill(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, active := range []bool{true, false} {
		if err := team.DisableAutomaticRebillWithActiveCheck(t.Context(), active); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(disableQueries, []string{"", "active=true", "active=false"}) {
		t.Fatalf("unexpected disable query strings: %q", disableQueries)
	}
}

func TestAutomaticRebillStatusRequiresEnabledField(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		body        string
		wantErr     bool
		wantEnabled bool
	}{
		{name: "explicit false", body: `{"enabled":false,"state":"disabled"}`, wantEnabled: false},
		{name: "explicit true", body: `{"enabled":true,"state":"enabled"}`, wantEnabled: true},
		{name: "missing enabled", body: `{"state":"disabled"}`, wantErr: true},
		{name: "empty object", body: `{}`, wantErr: true},
		{name: "null enabled", body: `{"enabled":null,"state":"disabled"}`, wantErr: true},
		{name: "null body", body: `null`, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, team := newBillingTestSession(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/teams/gpu-team/auto-rebill/" {
					http.NotFound(w, r)
					return
				}
				_, _ = io.WriteString(w, tc.body)
			})
			status, err := team.AutomaticRebill(t.Context())
			if tc.wantErr {
				if err == nil || status != nil {
					t.Fatalf("AutomaticRebill() = (%+v, %v), want error", status, err)
				}
				return
			}
			if err != nil || status == nil || status.Enabled != tc.wantEnabled {
				t.Fatalf("AutomaticRebill() = (%+v, %v), want enabled=%t", status, err, tc.wantEnabled)
			}
		})
	}
}

func TestBillingCheckoutResponsesRequireURLAndExpiration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "missing checkout URL", body: `{"expires_at":"2026-12-12T19:00:00Z"}`},
		{name: "empty checkout URL", body: `{"checkout_url":"","expires_at":"2026-12-12T19:00:00Z"}`},
		{name: "missing expiration", body: `{"checkout_url":"https://checkout.stripe.test/session"}`},
		{name: "zero expiration", body: `{"checkout_url":"https://checkout.stripe.test/session","expires_at":"0001-01-01T00:00:00Z"}`},
		{name: "null body", body: `null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, team := newBillingTestSession(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodPost && r.URL.Path == "/api/teams/gpu-team/purchase-credits/",
					r.Method == http.MethodPost && r.URL.Path == "/api/teams/gpu-team/auto-rebill/",
					r.Method == http.MethodGet && r.URL.Path == "/api/teams/gpu-team/auto-rebill/setup/":
					_, _ = io.WriteString(w, tc.body)
				default:
					http.NotFound(w, r)
				}
			})
			if res, err := team.PurchaseCredits(t.Context(), 5000); err == nil || res != nil {
				t.Errorf("PurchaseCredits() = (%+v, %v), want error", res, err)
			}
			settings := api.AutomaticRebillSettingsRequest{
				ThresholdCents: 5000, RebillAmountCents: 10000, MonthlyCapCents: 30000,
			}
			if res, err := team.SetupAutomaticRebill(t.Context(), settings); err == nil || res != nil {
				t.Errorf("SetupAutomaticRebill() = (%+v, %v), want error", res, err)
			}
			if res, err := team.ResumeAutomaticRebillSetup(t.Context()); err == nil || res != nil {
				t.Errorf("ResumeAutomaticRebillSetup() = (%+v, %v), want error", res, err)
			}
		})
	}
}

func TestBillingPortalClientUsesAuthenticatedUserRoute(t *testing.T) {
	t.Parallel()

	var authHeader string
	user, _ := newBillingTestSession(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/user/billing-portal/" {
			http.NotFound(w, r)
			return
		}
		authHeader = r.Header.Get("Authorization")
		_, _ = io.WriteString(w, `{"portal_url":"https://billing.stripe.test/session"}`)
	})
	response, err := user.BillingPortal(t.Context())
	if err != nil || response.PortalURL != "https://billing.stripe.test/session" {
		t.Fatalf("BillingPortal() = (%+v, %v)", response, err)
	}
	if want := "Bearer " + billingTestAPIKey; authHeader != want {
		t.Fatalf("Authorization = %q, want %q", authHeader, want)
	}
}

func TestBillingPortalRejectsMissingPortalURL(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		body string
	}{
		{name: "empty object", body: `{}`},
		{name: "empty portal URL", body: `{"portal_url":""}`},
		{name: "null body", body: `null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			user, _ := newBillingTestSession(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/user/billing-portal/" {
					http.NotFound(w, r)
					return
				}
				_, _ = io.WriteString(w, tc.body)
			})
			if res, err := user.BillingPortal(t.Context()); err == nil || res != nil {
				t.Fatalf("BillingPortal() = (%+v, %v), want error", res, err)
			}
		})
	}
}
