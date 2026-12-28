package hotaisle_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"testing"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

func TestTeamDetailsHandlesErrorsWithoutPanicking(t *testing.T) {
	t.Parallel()

	fail := true
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/teams/":
			_ = json.MarshalWrite(w, []api.UserTeam{{
				Handle: "acme", Name: "Original",
			}})
		case "/api/teams/acme/":
			if fail {
				http.Error(w, "backend unavailable", http.StatusServiceUnavailable)
				return
			}
			_ = json.MarshalWrite(w, api.UserTeamDetails{
				Handle: "acme", Name: "Updated",
			})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))

	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	teams, err := session.ListTeams(t.Context())
	if err != nil || len(teams) != 1 {
		t.Fatalf("ListTeams() = %v, %v", teams, err)
	}
	team := teams[0]
	if details, err := team.Details(t.Context()); !hotaisle.IsStatus(err, http.StatusServiceUnavailable) ||
		details != nil {
		t.Fatalf("failed Details() = %v, %v", details, err)
	}
	if team.Name != "Original" {
		t.Fatalf("failed Details() mutated team name to %q", team.Name)
	}

	fail = false
	details, err := team.Details(t.Context())
	if err != nil || details == nil || details.Name != "Updated" || team.Name != "Updated" {
		t.Fatalf("succeeded Details() = %v, %v; team.Name = %q", details, err, team.Name)
	}
}

func TestUpdateTeamCanClearDescription(t *testing.T) {
	t.Parallel()
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/teams/acme/" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var req api.TeamUpdate
		if err := json.UnmarshalRead(r.Body, &req); err != nil {
			t.Error(err)
		}
		if req.Handle != nil || req.Name != nil || req.Description == nil || *req.Description != "" {
			t.Errorf("unexpected team update: %+v", req)
		}
		_ = json.MarshalWrite(w, api.UserTeamWithMembers{Handle: "acme"})
	}))
	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	team, err := session.UpdateTeam(t.Context(), "acme", api.TeamUpdate{Description: new("")})
	if err != nil || team.Handle != "acme" {
		t.Fatalf("update team = %v, %v", team, err)
	}
}

func TestAPIKeyUpdateDistinguishesOmittedAndEmptyTeamGrants(t *testing.T) {
	t.Parallel()
	var updates []api.UserAPIKeyRequest
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/user/api_keys/key/" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var req api.UserAPIKeyRequest
		if err := json.UnmarshalRead(r.Body, &req); err != nil {
			t.Error(err)
		}
		updates = append(updates, req)
		_ = json.MarshalWrite(w, api.UserAPIKey{Prefix: "key"})
	}))
	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	key, err := session.UpdateAPIKey(t.Context(), "key", api.UserAPIKeyRequest{Label: new("new label")})
	if err != nil {
		t.Fatal(err)
	}
	var noGrants []api.UserAPIKeyTeamRoles
	if err := key.Update(t.Context(), api.UserAPIKeyRequest{
		Label: new(""),
		Teams: &noGrants,
	}); err != nil {
		t.Fatal(err)
	}
	if len(updates) != 2 || updates[0].Teams != nil || updates[1].Teams == nil ||
		*updates[1].Teams == nil || len(*updates[1].Teams) != 0 ||
		updates[1].Label == nil || *updates[1].Label != "" {
		t.Fatalf("unexpected Team grants in API key updates: %+v", updates)
	}
}

func TestCreateAPIKeyRejectsMissingToken(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"", "null", "{}"} {
		t.Run("body="+body, func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, body)
			}))
			session, err := client.NewSession(sdkTokenPair())
			if err != nil {
				t.Fatal(err)
			}
			key, token, err := session.CreateAPIKey(t.Context(), "key", api.RoleUser)
			if key != nil || token != "" || err == nil {
				t.Fatalf("invalid create response accepted: %v", err)
			}
		})
	}
}

func TestInvalidSessionHandlesAndEmptyAPIKeysDoNotSendRequests(t *testing.T) {
	t.Parallel()
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	if _, err := client.AuthenticateAPIKey(t.Context(), ""); err == nil {
		t.Error("empty API key was accepted")
	}
	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	for _, handle := range []string{"", ".", ".."} {
		if err := session.DeleteSession(t.Context(), handle); err == nil {
			t.Errorf("invalid session handle %q was accepted", handle)
		}
	}
}

func TestListPendingAndTeamInvitations(t *testing.T) {
	t.Parallel()

	var deleted bool
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/teams/invitations/":
			_ = json.MarshalWrite(w, []api.UserTeam{{
				Handle: "invited-team", Name: "Invited Team",
				Roles:      []string{api.RoleOperator},
				Invitation: true,
			}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/teams/invited-team/members/invitations/":
			_ = json.MarshalWrite(w, []api.TeamMember{{
				Name:       "Pending User",
				Email:      api.NewEmail("pending@example.com"),
				Roles:      []string{api.RoleUser},
				Invitation: true,
			}})
		case r.Method == http.MethodDelete && r.URL.Path == "/api/teams/invited-team/members/pending@example.com/":
			deleted = true
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	pending, err := session.ListPendingInvitations(t.Context())
	if err != nil || len(pending) != 1 || pending[0].Handle != "invited-team" || !pending[0].Invitation {
		t.Fatalf("ListPendingInvitations() = %v, %v", pending, err)
	}
	members, err := pending[0].ListInvitations(t.Context())
	if err != nil || len(members) != 1 || members[0].Email.String() != "pending@example.com" || !members[0].Invitation {
		t.Fatalf("ListInvitations() = %v, %v", members, err)
	}
	if err := members[0].Delete(t.Context()); err != nil || !deleted {
		t.Fatalf("Delete() on invited TeamMember failed: err=%v deleted=%t", err, deleted)
	}
}

func TestProvisionAndRebuildVMUserData(t *testing.T) {
	t.Parallel()

	const userDataURL = "https://example.com/cloud-init.yaml"
	var rebuildBodies [][]byte
	var provisionForce string
	var provisionReq api.VMProvisionRequest

	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		if r.Body != nil {
			var err error
			body, err = io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
				return
			}
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/teams/acme/virtual_machines/":
			provisionForce = r.URL.Query().Get("force")
			if err := json.Unmarshal(body, &provisionReq); err != nil {
				t.Errorf("decode provision request: %v", err)
				return
			}
			_ = json.MarshalWrite(w, api.VirtualMachineDetails{
				Name:                "vm-01",
				VirtualMachineSpecs: provisionReq.VirtualMachineSpecs,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/teams/acme/virtual_machines/vm-01/rebuild/":
			rebuildBodies = append(rebuildBodies, body)
			w.WriteHeader(http.StatusAccepted)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}
	vm, err := session.ProvisionVirtualMachine(t.Context(), "acme", api.VMProvisionRequest{
		CPUCores: 8, RAMCapacity: 1024, DiskCapacity: 2048,
		UserDataURL: new(userDataURL),
	}, true)
	if err != nil {
		t.Fatalf("ProvisionVirtualMachine() error = %v", err)
	}
	if provisionForce != "true" || provisionReq.CPUCores != 8 ||
		provisionReq.UserDataURL == nil || *provisionReq.UserDataURL != userDataURL {
		t.Fatalf("unexpected provision request: force=%q req=%+v", provisionForce, provisionReq)
	}

	if err := vm.Rebuild(t.Context(), nil); err != nil {
		t.Fatalf("Rebuild(nil) error = %v", err)
	}
	if err := vm.Rebuild(t.Context(), &api.VMResetRequest{UserDataURL: new(userDataURL)}); err != nil {
		t.Fatalf("Rebuild(userData) error = %v", err)
	}
	if len(rebuildBodies) != 2 {
		t.Fatalf("got %d rebuild requests, want 2", len(rebuildBodies))
	}
	if len(rebuildBodies[0]) != 0 {
		t.Fatalf("Rebuild(nil) sent body %q, want empty", rebuildBodies[0])
	}
	var decoded api.VMResetRequest
	if err := json.Unmarshal(rebuildBodies[1], &decoded); err != nil ||
		decoded.UserDataURL == nil || *decoded.UserDataURL != userDataURL {
		t.Fatalf("Rebuild(userData) sent %q, err=%v", rebuildBodies[1], err)
	}
}

func TestGetBareMetalServerConsoleURLRejectsEmptyURL(t *testing.T) {
	t.Parallel()

	for _, body := range []string{`{}`, `{"url":""}`, `null`} {
		t.Run(body, func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/teams/acme/bare_metal/bm-01/console/" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			session, err := client.NewSession(sdkTokenPair())
			if err != nil {
				t.Fatal(err)
			}
			if consoleURL, err := session.GetBareMetalServerConsoleURL(t.Context(), "acme", "bm-01"); err == nil ||
				consoleURL != "" {
				t.Fatalf("GetBareMetalServerConsoleURL(%s) = (%q, %v), want error", body, consoleURL, err)
			}
		})
	}
}

func TestGetBareMetalServerPowerStateRejectsEmptyState(t *testing.T) {
	t.Parallel()

	for _, body := range []string{`{}`, `{"state":""}`, `null`} {
		t.Run(body, func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/teams/acme/bare_metal/bm-01/power/" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			session, err := client.NewSession(sdkTokenPair())
			if err != nil {
				t.Fatal(err)
			}
			if state, err := session.GetBareMetalServerPowerState(t.Context(), "acme", "bm-01"); err == nil ||
				state != "" {
				t.Fatalf("GetBareMetalServerPowerState(%s) = (%q, %v), want error", body, state, err)
			}
		})
	}
}

func TestGetSSHHostKeysForBareMetalAndVM(t *testing.T) {
	t.Parallel()

	sample := `{"host_keys":[{"type":"ssh-ed25519","public_key":"AAAAC3NzaC1lZDI1NTE5AAAAIExample",` +
		`"fingerprint":"SHA256:examplefingerprint"}],"observed_at":"2026-12-28T15:00:00Z"}`
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/teams/acme/bare_metal/bm-01/ssh_host_keys/":
		case r.Method == http.MethodGet && r.URL.Path == "/api/teams/acme/virtual_machines/vm-01/ssh_host_keys/":
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, sample)
	}))
	session, err := client.NewSession(sdkTokenPair())
	if err != nil {
		t.Fatal(err)
	}

	bmKeys, err := session.GetBareMetalServerSSHHostKeys(t.Context(), "acme", "bm-01")
	if err != nil || len(bmKeys.HostKeys) != 1 ||
		bmKeys.HostKeys[0].Fingerprint != "SHA256:examplefingerprint" ||
		bmKeys.HostKeys[0].AuthorizedKey() != "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExample" {
		t.Fatalf("GetBareMetalServerSSHHostKeys() = (%+v, %v)", bmKeys, err)
	}
	vmKeys, err := session.GetVirtualMachineSSHHostKeys(t.Context(), "acme", "vm-01")
	if err != nil || len(vmKeys.HostKeys) != 1 || vmKeys.HostKeys[0].Type != "ssh-ed25519" {
		t.Fatalf("GetVirtualMachineSSHHostKeys() = (%+v, %v)", vmKeys, err)
	}
}

func TestGetSSHHostKeysRejectsEmptyOrIncompleteResponses(t *testing.T) {
	t.Parallel()

	invalidBodies := []string{
		`{}`,
		`{"host_keys":[],"observed_at":"2026-12-28T15:00:00Z"}`,
		`{"host_keys":[{"type":"ssh-ed25519","public_key":"AAA","fingerprint":"SHA256:fp"}]}`,
		`{"host_keys":[{"type":"ssh-ed25519","public_key":"AAA","fingerprint":"SHA256:fp"}],"observed_at":null}`,
		`{"host_keys":[{"type":"ssh-ed25519"}],"observed_at":"2026-12-28T15:00:00Z"}`,
		`{"host_keys":[{"type":"ssh-ed25519","public_key":"AAA","fingerprint":""}],"observed_at":"2026-12-28T15:00:00Z"}`,
		`null`,
	}
	for _, body := range invalidBodies {
		t.Run(body, func(t *testing.T) {
			t.Parallel()
			client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, body)
			}))
			session, err := client.NewSession(sdkTokenPair())
			if err != nil {
				t.Fatal(err)
			}
			if res, err := session.GetBareMetalServerSSHHostKeys(t.Context(), "acme", "bm-01"); err == nil || res != nil {
				t.Fatalf("bare metal accepted invalid response %s: %+v", body, res)
			}
			if res, err := session.GetVirtualMachineSSHHostKeys(t.Context(), "acme", "vm-01"); err == nil || res != nil {
				t.Fatalf("vm accepted invalid response %s: %+v", body, res)
			}
		})
	}
}
