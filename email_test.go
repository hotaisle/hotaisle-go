package hotaisle_test

import (
	"io"
	"net/http"
	"testing"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

func TestTeamMemberIdentityCanonicalizesBeforePathEscaping(t *testing.T) {
	t.Parallel()

	const name = "McCase, Jane"
	const mailbox = "First/Last+Tag@Example.COM"
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/user/":
		case r.Method == http.MethodPatch:
			if r.URL.EscapedPath() != "/api/teams/CaseSensitive/members/first%2Flast+tag@example.com/" {
				t.Fatalf("member path = %q", r.URL.EscapedPath())
			}
			_, _ = io.WriteString(w, `{"name":"McCase, Jane","email":"first/last+tag@example.com"}`)
		case r.Method == http.MethodDelete:
			if r.URL.EscapedPath() != "/api/teams/CaseSensitive/members/first%2Flast+tag@example.com/" {
				t.Fatalf("member delete path = %q", r.URL.EscapedPath())
			}
		default:
			t.Fatalf("unexpected API request: %s %s", r.Method, r.URL.Path)
		}
	}))
	session, err := client.AuthenticateAPIKey(
		t.Context(),
		"ha_ak_aaaaaaaaaaaaaaaaaaaaaaaa.bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	)
	if err != nil {
		t.Fatal(err)
	}
	member, err := session.UpdateTeamMember(t.Context(), "CaseSensitive", mailbox, []string{api.RoleUser})
	if err != nil {
		t.Fatal(err)
	}
	if member.Name != name || member.Email != "first/last+tag@example.com" {
		t.Fatalf("member = %#v", member.TeamMember)
	}
	if err := member.Delete(t.Context()); err != nil {
		t.Fatal(err)
	}
}
