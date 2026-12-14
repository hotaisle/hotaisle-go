package hotaisle_test

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

func TestProblemMatchesTeamConflictAndValidation(t *testing.T) {
	t.Parallel()
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Header().Set("Content-Type", api.ProblemJSON)
		w.Header().Set("X-Request-ID", "test-request")
		w.WriteHeader(http.StatusConflict)
		_, _ = fmt.Fprint(w, `{"type":"https://admin.hotaisle.app/problems/team-handle-taken","title":"Team handle already in use","status":409,"detail":"Choose a different Team handle.","errors":[{"pointer":"/handle","detail":"Choose a different Team handle."}],"future_member":true}`)
	}))
	session, err := client.AuthenticateAPIKey(t.Context(), "test-key")
	if err != nil {
		t.Fatal(err)
	}
	_, err = session.CreateTeam(t.Context(), "Example", "example", "")
	validation, ok := errors.AsType[*hotaisle.ValidationError](err)
	if !ok || !errors.Is(err, hotaisle.ErrTeamHandleTaken) || errors.Is(err, hotaisle.ErrTeamNameTaken) ||
		!hotaisle.IsStatus(err, http.StatusConflict) ||
		len(validation.Fields) != 1 || validation.Fields[0].Pointer != "/handle" ||
		!strings.Contains(err.Error(), validation.Fields[0].Detail) {
		t.Fatalf("team conflict = %v", err)
	}
	response, ok := errors.AsType[*hotaisle.Error](err)
	if !ok || response.Header.Get("X-Request-ID") != "test-request" ||
		response.Problem == nil || response.Problem.Type != api.ProblemTeamHandleTaken {
		t.Fatalf("HTTP response = %+v", response)
	}
}

func TestUnstructuredHTTPErrorKeepsStatusAndHeaders(t *testing.T) {
	t.Parallel()
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "42")
		http.Error(w, "private gateway detail", http.StatusServiceUnavailable)
	}))
	_, err := client.AuthenticateAPIKey(t.Context(), "test-key")
	response, ok := errors.AsType[*hotaisle.Error](err)
	if !ok || !hotaisle.IsStatus(err, http.StatusServiceUnavailable) || response.Problem != nil ||
		response.Header.Get("Retry-After") != "42" || strings.Contains(err.Error(), "private") {
		t.Fatalf("HTTP error = %v", err)
	}
}

func TestStandaloneValidationError(t *testing.T) {
	t.Parallel()
	err := &hotaisle.ValidationError{Fields: []api.FieldError{{Pointer: "/handle", Detail: "Choose a Team handle."}}}
	if _, ok := errors.AsType[*hotaisle.Error](err); ok ||
		errors.Unwrap(err) != nil || errors.Is(err, hotaisle.ErrTeamHandleTaken) {
		t.Fatalf("standalone validation error = %v", err)
	}
}

func TestGatewayFieldErrorsAreNotRequestValidation(t *testing.T) {
	t.Parallel()
	client := hotaisle.NewHandlerTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", api.ProblemJSON)
		w.WriteHeader(http.StatusBadGateway)
		_, _ = fmt.Fprint(w, `{"type":"about:blank","errors":[{"pointer":"/handle","detail":"private gateway error"}]}`)
	}))
	_, err := client.AuthenticateAPIKey(t.Context(), "test-key")
	if _, ok := errors.AsType[*hotaisle.ValidationError](err); ok ||
		!hotaisle.IsStatus(err, http.StatusBadGateway) || strings.Contains(err.Error(), "private") {
		t.Fatalf("gateway error = %v", err)
	}
}
