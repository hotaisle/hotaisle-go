package hotaisle

import (
	"cmp"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"

	"github.com/hotaisle/hotaisle-go/api"
)

// Error is an unsuccessful API HTTP response. Problem contains any structured
// error provided by the server. StatusCode is the actual HTTP response status.
type Error struct {
	StatusCode int
	Header     http.Header
	Problem    *api.Problem
}

func (e *Error) Error() string {
	message := http.StatusText(e.StatusCode)
	if e.Problem != nil && e.StatusCode >= http.StatusBadRequest && e.StatusCode < http.StatusInternalServerError {
		detail := e.Problem.Detail
		if detail == "" && len(e.Problem.Errors) > 0 {
			detail = e.Problem.Errors[0].Detail
		}
		message = cmp.Or(detail, e.Problem.Title, message)
	}
	return fmt.Sprintf("Hot Aisle API: HTTP %d: %s", e.StatusCode, cmp.Or(message, "Request failed"))
}

var (
	// ErrTeamHandleTaken identifies a conflict with an existing Team handle.
	ErrTeamHandleTaken = errors.New("Team handle already in use")
	// ErrTeamNameTaken identifies a conflict with an existing Team name.
	ErrTeamNameTaken = errors.New("Team name already in use")
	// ErrSSHKeyAlreadyRegistered identifies an SSH key already registered to an account.
	ErrSSHKeyAlreadyRegistered = errors.New("SSH key already registered")
)

func (e *Error) Is(target error) bool {
	if e == nil || e.StatusCode != http.StatusConflict || e.Problem == nil {
		return false
	}
	switch target {
	case ErrTeamHandleTaken:
		return e.Problem.Type == api.ProblemTeamHandleTaken
	case ErrTeamNameTaken:
		return e.Problem.Type == api.ProblemTeamNameTaken
	case ErrSSHKeyAlreadyRegistered:
		return e.Problem.Type == api.ProblemSSHKeyRegistered
	default:
		return false
	}
}

// ValidationError describes a rejection the caller can resolve by changing
// submitted fields. It can also wrap a conflict, such as a Team handle in use.
type ValidationError struct {
	Fields   []api.FieldError
	response *Error
}

func (e *ValidationError) Error() string {
	if e == nil {
		return "Validation failed"
	}
	if e.response != nil {
		return e.response.Error()
	}
	if len(e.Fields) > 0 && e.Fields[0].Detail != "" {
		return e.Fields[0].Detail
	}
	return "Validation failed"
}

func (e *ValidationError) Unwrap() error {
	if e == nil || e.response == nil {
		return nil
	}
	return e.response
}

// IsStatus reports whether err wraps an API response with the given HTTP status.
func IsStatus(err error, status int) bool {
	response, ok := errors.AsType[*Error](err)
	return ok && response != nil && response.StatusCode == status
}

func checkStatus(resp *http.Response) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	result := &Error{StatusCode: resp.StatusCode, Header: resp.Header.Clone()}
	if resp.Body == nil {
		return result
	}
	defer resp.Body.Close()
	const maxErrorBodyBytes = 64 << 10
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || (media != api.ProblemJSON && media != "application/json") ||
		resp.ContentLength > maxErrorBodyBytes {
		return result
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes+1))
	if err != nil || len(body) > maxErrorBodyBytes {
		return result
	}
	var problem api.Problem
	if err := json.Unmarshal(body, &problem); err != nil || problem.Type == "" {
		return result
	}
	result.Problem = &problem
	if result.StatusCode < http.StatusBadRequest || result.StatusCode >= http.StatusInternalServerError {
		return result
	}
	switch {
	case problem.Type == api.ProblemUnsupportedAPIVersion && result.StatusCode == http.StatusBadRequest:
		return unsupportedVersionError(result)
	case problem.Type == api.ProblemValidationFailed || len(problem.Errors) > 0:
		return &ValidationError{Fields: problem.Errors, response: result}
	default:
		return result
	}
}
