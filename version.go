package hotaisle

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"

	api "github.com/hotaisle/hotaisle-go/api"
	"golang.org/x/mod/semver"
)

// SDKVersion identifies this SDK release, independently of the API wire version.
const SDKVersion = "v0.1.1"

// CompatibilityStatus is an assessment of public API compatibility.
type CompatibilityStatus string

const (
	CompatibilityUnknown         CompatibilityStatus = "unknown"
	CompatibilityCompatible      CompatibilityStatus = "compatible"
	CompatibilityUpdateAvailable CompatibilityStatus = "update_available"
	CompatibilityUnsupported     CompatibilityStatus = "unsupported"
)

// CompatibilityReport separates compatibility from advisory SDK updates. An
// unknown status is not proof of compatibility or incompatibility.
type CompatibilityReport struct {
	Status      CompatibilityStatus `json:"status"`
	SDKVersion  string              `json:"sdk_version"`
	APIMajor    int                 `json:"api_major"`
	APIRevision int                 `json:"api_revision"`
	Server      api.VersionInfo     `json:"server"`
}

// CompatibilityError indicates that the server cannot serve the selected API
// major. CheckCompatibility can return it even after successful HTTP discovery;
// StatusCode is zero in that case. HTTP rejections also unwrap to *Error.
type CompatibilityError struct {
	Report     CompatibilityReport
	StatusCode int
	cause      *Error
}

func (e *CompatibilityError) Error() string {
	return fmt.Sprintf(
		"HotAisle API major %d is unsupported by server (supported majors: %v)",
		e.Report.APIMajor, e.Report.Server.SupportedMajors,
	)
}

func (e *CompatibilityError) Unwrap() error {
	if e.cause == nil {
		return nil
	}
	return e.cause
}

func newCompatibilityReport() CompatibilityReport {
	return CompatibilityReport{
		Status:      CompatibilityUnknown,
		SDKVersion:  SDKVersion,
		APIMajor:    api.APIMajor,
		APIRevision: api.APIRevision,
	}
}

// CheckCompatibility discovers the public API contract without authentication.
// Older servers lacking discovery metadata return unknown, not a false success.
// Additive revision differences and SDK recommendations never block requests.
func (c *Client) CheckCompatibility(ctx context.Context) (CompatibilityReport, error) {
	report := newCompatibilityReport()
	resp, err := c.do(ctx, http.MethodGet, "version/", nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		if IsStatus(err, http.StatusNotFound) {
			return report, nil
		}
		if compatibilityErr, ok := errors.AsType[*CompatibilityError](err); ok {
			return compatibilityErr.Report, err
		}
		return report, err
	}
	defer resp.Body.Close()

	// Pointers distinguish absent metadata from an older, valid revision zero.
	var metadata struct {
		SupportedMajors       []int  `json:"supported_majors"`
		Major                 *int   `json:"major"`
		Revision              *int   `json:"revision"`
		RecommendedSDKVersion string `json:"recommended_sdk_version"`
		RetirementNotice      string `json:"retirement_notice"`
	}
	decoder := jsontext.NewDecoder(resp.Body)
	if err := json.UnmarshalDecode(decoder, &metadata); err != nil {
		if errors.Is(err, io.EOF) {
			return report, nil
		}
		return report, fmt.Errorf("decode API version metadata: %w", err)
	}
	if _, err := decoder.ReadToken(); !errors.Is(err, io.EOF) {
		if err != nil {
			return report, fmt.Errorf("decode API version metadata: %w", err)
		}
		return report, errors.New("multiple JSON values in API version metadata")
	}
	report.Server.SupportedMajors = metadata.SupportedMajors
	report.Server.RecommendedSDKVersion = metadata.RecommendedSDKVersion
	report.Server.RetirementNotice = metadata.RetirementNotice
	if metadata.Major != nil {
		report.Server.Major = *metadata.Major
	}
	if metadata.Revision != nil {
		report.Server.Revision = *metadata.Revision
	}
	if len(metadata.SupportedMajors) == 0 || metadata.Major == nil || *metadata.Major <= 0 ||
		metadata.Revision == nil || *metadata.Revision < 0 {
		return report, nil
	}
	for _, major := range metadata.SupportedMajors {
		if major <= 0 {
			return report, nil
		}
	}
	if !slices.Contains(metadata.SupportedMajors, api.APIMajor) {
		report.Status = CompatibilityUnsupported
		return report, &CompatibilityError{Report: report}
	}
	// A server that advertises support but selected a different major has not
	// established compatibility with this request's selected wire contract.
	if *metadata.Major != api.APIMajor {
		return report, nil
	}
	report.Status = CompatibilityCompatible
	if semver.IsValid(metadata.RecommendedSDKVersion) &&
		semver.Compare(metadata.RecommendedSDKVersion, SDKVersion) > 0 {
		report.Status = CompatibilityUpdateAvailable
	}
	return report, nil
}

func applyVersionHeaders(req *http.Request) {
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set(api.HeaderAPIVersion, strconv.Itoa(api.APIMajor))
	req.Header.Set(api.HeaderAPIRevision, strconv.Itoa(api.APIRevision))
	req.Header.Set(api.HeaderSDKVersion, SDKVersion)
}

func unsupportedVersionError(err *Error) *CompatibilityError {
	report := newCompatibilityReport()
	report.Status = CompatibilityUnsupported
	report.Server.SupportedMajors = err.Problem.SupportedMajors
	report.Server.Major, _ = strconv.Atoi(err.Header.Get(api.HeaderAPIVersion))
	report.Server.Revision, _ = strconv.Atoi(err.Header.Get(api.HeaderAPIRevision))
	return &CompatibilityError{Report: report, StatusCode: err.StatusCode, cause: err}
}
