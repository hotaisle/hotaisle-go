package api_test

import (
	"errors"
	"strings"
	"testing"

	types "github.com/hotaisle/hotaisle-go/api"
)

func TestTeamValidationRejectsPersistentControlAndOversizedInput(t *testing.T) {
	t.Parallel()

	for _, team := range []types.Team{
		{Handle: "team-a", Name: "\u202eadmin"},
		{Handle: "Team-A", Name: "Team A"},
		{Handle: "team-a", Name: "Team A", Description: strings.Repeat("x", types.MaxDescriptionBytes+1)},
	} {
		if err := team.Validate(); err == nil {
			t.Fatalf("Team.Validate accepted %+v", team)
		}
	}
}

func TestTeamValidationAcceptsPlainBoundedInput(t *testing.T) {
	t.Parallel()

	team := types.Team{Handle: "team_a-1", Name: "Team A", Description: "GPU research"}
	if err := team.Validate(); err != nil {
		t.Fatalf("Team.Validate rejected valid input: %v", err)
	}
}

func TestResourceDescriptionValidationRejectsTerminalControls(t *testing.T) {
	t.Parallel()

	description := "safe\x1b]52;c;payload\a"
	if err := (&types.VirtualMachineUpdate{Description: &description}).Validate(); err == nil {
		t.Fatal("VirtualMachineUpdate.Validate accepted terminal control characters")
	}
	if err := (&types.BareMetalServerUpdate{Description: &description}).Validate(); err == nil {
		t.Fatal("BareMetalServerUpdate.Validate accepted terminal control characters")
	}
}

func TestValidateDisplayNameRejectsBlankAndBidirectionalControls(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"   ", "admin\u202euser", "line\nbreak"} {
		if err := types.ValidateDisplayName(name); err == nil {
			t.Fatalf("ValidateDisplayName(%q) accepted unsafe input", name)
		}
	}
}

func TestPurchaseTeamCreditsRequestValidationBoundsAmount(t *testing.T) {
	t.Parallel()

	for _, cents := range []int64{1999, 100000000} {
		err := (types.PurchaseTeamCreditsRequest{Cents: cents}).Validate()
		fieldErr, ok := errors.AsType[*types.FieldError](err)
		if !ok || fieldErr.Pointer != "/cents" {
			t.Fatalf("PurchaseTeamCreditsRequest{Cents: %d}.Validate() = %v, want /cents FieldError", cents, err)
		}
	}
	for _, cents := range []int64{2000, 99999999} {
		if err := (types.PurchaseTeamCreditsRequest{Cents: cents}).Validate(); err != nil {
			t.Fatalf("PurchaseTeamCreditsRequest{Cents: %d}.Validate() rejected valid amount: %v", cents, err)
		}
	}
}

func TestValidateTeamHandle(t *testing.T) {
	t.Parallel()

	for _, valid := range []string{"a", "team-1", "team_a-1", strings.Repeat("a", types.MaxTeamHandleBytes)} {
		if err := types.ValidateTeamHandle(valid); err != nil {
			t.Fatalf("ValidateTeamHandle(%q) rejected valid handle: %v", valid, err)
		}
	}
	for _, invalid := range []string{
		"", "-team", "team-", "_team", "team_", "Team", "team space", strings.Repeat("a", types.MaxTeamHandleBytes+1),
	} {
		if err := types.ValidateTeamHandle(invalid); err == nil {
			t.Fatalf("ValidateTeamHandle(%q) accepted invalid handle", invalid)
		}
	}
}

func TestSSHKeyAuthorizedKeyOmitsTrailingSpaceWithoutComment(t *testing.T) {
	t.Parallel()

	withComment := &types.SSHKey{Type: "ssh-ed25519", PublicKey: "AAAAC3NzaC1lZDI1NTE5", Comment: "user@example.com"}
	if got := withComment.AuthorizedKey(); got != "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5 user@example.com" {
		t.Fatalf("AuthorizedKey with comment = %q", got)
	}
	withoutComment := &types.SSHKey{Type: "ssh-ed25519", PublicKey: "AAAAC3NzaC1lZDI1NTE5"}
	if got := withoutComment.AuthorizedKey(); got != "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5" {
		t.Fatalf("AuthorizedKey without comment = %q", got)
	}
}
