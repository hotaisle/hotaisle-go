// Package hotaisle provides the HotAisle public API client.
//
// Create a Client with NewClient. AuthenticateAPIKey,
// AuthenticateSSH, or BeginEmailLogin establish a Session; API wire types live
// in the api subpackage. A Client and its Sessions support concurrent requests.
// Resource wrappers returned by the SDK retain the Session that created them;
// callers must synchronize concurrent mutations of those wrappers themselves.
//
// Token sessions refresh on demand, coalescing concurrent refresh requests.
// Call Session.End explicitly to revoke a token session. End is locally terminal
// even when logout fails; API-key sessions never revoke the underlying API key.
// Credentials and private email claim tickets must not be logged or shared.
//
// Clients enforce HTTPS and same-origin redirects, including with an injected
// HTTP client. Response bodies are bounded, and unsuccessful responses are
// reported as *Error; use IsStatus to match a wrapped HTTP status. API version
// metadata is sent on requests and retained on status errors. Use
// Client.CheckCompatibility for explicit compatibility discovery.
package hotaisle
