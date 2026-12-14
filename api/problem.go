package api

const (
	// ProblemJSON is the media type for RFC 9457 Problem Details.
	ProblemJSON = "application/problem+json"

	ProblemValidationFailed      = "https://admin.hotaisle.app/problems/validation-failed"
	ProblemTeamHandleTaken       = "https://admin.hotaisle.app/problems/team-handle-taken"
	ProblemTeamNameTaken         = "https://admin.hotaisle.app/problems/team-name-taken"
	ProblemSSHKeyRegistered      = "https://admin.hotaisle.app/problems/ssh-key-already-registered"
	ProblemInvalidAPIVersion     = "https://admin.hotaisle.app/problems/invalid-api-version"
	ProblemUnsupportedAPIVersion = "https://admin.hotaisle.app/problems/unsupported-api-version"
)

// Problem is an RFC 9457 error response. Type identifies the problem for
// programs. Title and Detail are for display. Errors and SupportedMajors are
// extensions for field-level rejections and API version selection, respectively.
//
// swagger:model Problem
type Problem struct {
	// Stable URI identifying the problem type.
	// required: true
	Type string `json:"type"`
	// Summary of the problem type.
	// required: true
	Title string `json:"title"`
	// HTTP status sent by the server that created the problem.
	// required: true
	Status int `json:"status"`
	// Public guidance for correcting this request.
	Detail string `json:"detail,omitempty"`
	// Optional URI identifying an occurrence of the problem.
	Instance string `json:"instance,omitempty"`
	// Fields the caller can change to resolve the problem.
	Errors []FieldError `json:"errors,omitempty"`
	// API major versions supported by the server.
	SupportedMajors []int `json:"supported_majors,omitempty"`
}

// FieldError contains public correction guidance for a submitted field.
//
// swagger:model FieldError
type FieldError struct {
	// JSON Pointer to the field in the request body.
	// required: true
	Pointer string `json:"pointer"`
	// Public message explaining how to correct the field.
	// required: true
	Detail string `json:"detail"`
}

func (e *FieldError) Error() string { return e.Detail }
