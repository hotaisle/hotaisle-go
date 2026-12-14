package api

// API versions describe the public wire contract, not the server binary version.
const (
	APIMajor    = 1
	APIRevision = 1

	HeaderAPIVersion  = "HotAisle-API-Version"
	HeaderAPIRevision = "HotAisle-API-Revision"
	HeaderSDKVersion  = "HotAisle-SDK-Version"
)

// VersionInfo is public, unauthenticated API compatibility metadata. Revisions
// are additive within a major; recommended SDK versions are advisory only.
// swagger:model VersionInfo
type VersionInfo struct {
	SupportedMajors       []int  `json:"supported_majors"`
	Major                 int    `json:"major"`
	Revision              int    `json:"revision"`
	RecommendedSDKVersion string `json:"recommended_sdk_version"`
	RetirementNotice      string `json:"retirement_notice,omitempty"`
}
