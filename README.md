# Hot Aisle Go SDK

The Go client for the HotAisle public API. The module is self-contained: import the root `hotaisle` package for authenticated clients and resource operations, and `api` for request and response types.

Requires **Go 1.27.4 or later**.

Install the latest tagged release with:

```sh
go get github.com/hotaisle/hotaisle-go@latest
```

## API-key authentication

```go
client, err := hotaisle.NewClient()
if err != nil {
    return err
}
session, err := client.AuthenticateAPIKey(ctx, api.APIToken(token))
if err != nil {
    return err
}
defer session.End(ctx)
teams, err := session.ListTeams(ctx)
```

Import `github.com/hotaisle/hotaisle-go` and `github.com/hotaisle/hotaisle-go/api`. `NewClient()` connects to `https://admin.hotaisle.app/api/`. Keep credentials in a secret store or environment variable, not source code. Ending an API-key session disables that local session; it does not revoke the key.

## Email login

1. Call `client.BeginEmailLogin(ctx, email)` to send a browser approval link.
2. Display `login.Fingerprint()` (or `api.EmailLoginFingerprint(claimTicket)`) in the initiating application. The User must compare it with the emailed approval page, check the requesting application, and explicitly approve only a sign-in they initiated.
3. Call `login.Wait(ctx)` until it returns `true`. Each call performs one bounded long poll; cancellation and HTTP errors are returned without retrying.
4. Call `login.Complete(ctx)` to exchange the private claim ticket for a token session.
5. Call `session.End(ctx)` when finished.

Approval waiting never consumes the ticket. Completion clears the ticket only after a valid token pair has been installed. The ticket travels only in request bodies and is not a session credential. Do not print or persist it.

Applications with an explicitly registered email-login signing identity can call `client.SetEmailLoginIdentity(clientID, ed25519PrivateKey, canonicalHTTPSOrigin)`. The SDK copies the key and signs only email-login initiation, with a fresh nonce for each request. It never discovers local keys, signs other operations, or forwards these signatures through redirects. The canonical origin must match the origin registered for signature verification.

Unsigned clients remain supported and are shown as **unverified** on the approval page. The approval page displays the registered service name for verified clients. Keep service signing keys on the registered service; never embed one in a distributable CLI, browser app, or SDK. Client signing and request-code comparison are not phishing resistance: approve only requests initiated in an application you trust.

## SSH authentication

`client.AuthenticateSSH(ctx, signer)` proves possession of **your own** SSH private key and returns a token session. The `ssh.Signer` may be backed by an SSH agent; private key material need not enter the SDK. Use `hotaisle.SupportedSSHKey(pubKey)` to check whether an `ssh.PublicKey` uses an accepted algorithm and key size before prompting or sending a challenge request.

For a custom challenge exchange, `hotaisle.SignSSHChallenge(challenge, signer)` produces an armored OpenSSH SSHSIG in the fixed `hotaisle-api-login` namespace. It treats the challenge as opaque (rejecting empty, oversized, non-UTF-8, or whitespace/control-containing inputs) and validates supported key algorithms. This helper does not authenticate a server's challenge: obtain the challenge only from your intended HTTPS API origin.

`client.NewSession(pair)` installs an `api.TokenPair` from a separate approved authentication exchange. The access token must still be valid when you install the pair. The SDK manages subsequent rotations in memory. The API verifies the credential on each request.

## Sessions, errors, and concurrency

Token sessions refresh on demand. Concurrent requests share one refresh and each caller can cancel its own wait. The shared exchange uses the HTTP client timeout, or 30 seconds if the client has no timeout. A failed or uncertain exchange is not retried with a potentially spent refresh token. `End` cancels an in-flight refresh, clears credentials locally, and attempts logout. It stays terminal even if logout fails. Use a fresh, bounded context for logout if your request context has already expired. To revoke the current access-token session directly via the authenticated session endpoint (`DELETE /api/user/session/`), call `DeleteCurrentSession`; prefer `End` when closing a local `Session` so in-memory credentials are also cleared.

Clients and sessions support concurrent requests. Resource wrappers retain their session; synchronize concurrent mutations of a wrapper's fields. `EmailLogin.Wait` and `Complete` should not be called concurrently on the same login object.

```go
if hotaisle.IsStatus(err, http.StatusTooManyRequests) {
    // Consult response metadata and let your application decide when to retry.
}
if response, ok := errors.AsType[*hotaisle.Error](err); ok {
    retryAfter := response.Header.Get("Retry-After")
    _ = retryAfter
}
```

`*hotaisle.Error` exposes the HTTP `StatusCode`, response `Header`, and decoded `Problem` when present. An unstructured or oversized response still provides the status and headers. The SDK limits success bodies to 16 MiB and Problem Details bodies to 64 KiB. It does not silently retry mutations.

A single response can give both a specific reason and field guidance. For example, a Team handle already in use returns HTTP 409 and supports both checks below.

```go
if errors.Is(err, hotaisle.ErrTeamHandleTaken) {
    // Ask the User to choose another Team handle.
}
if validation, ok := errors.AsType[*hotaisle.ValidationError](err); ok {
    for _, field := range validation.Fields {
        // Associate field.Detail with its JSON Pointer, such as /handle.
        showFieldError(field.Pointer, field.Detail)
    }
}
```

Use the response's problem type or a documented SDK sentinel for programmatic decisions. Titles and details are display text.

## HTTP configuration and consoles

```go
client, err := hotaisle.NewClient(hotaisle.WithHTTPClient(&http.Client{
    Timeout: 30 * time.Second,
    Transport: transport,
}))
```

The HTTP client is copied; its transport, timeout, cookie jar, and redirect policy are retained. HTTPS and same-origin redirect restrictions still apply. Configure `SetTimeout` before sharing the client; custom transports must implement the standard `http.RoundTripper` concurrency contract. By default, the client sends `User-Agent: hotaisle-go/<SDKVersion>`; pass `hotaisle.WithUserAgent("my-app/1.0")` to identify your application on API requests and console handshakes.

`session.ConnectToConsole(ctx, teamHandle, vmName)` returns an `io.ReadWriteCloser` for the VM console. It preserves bytes across WebSocket message boundaries and accepts writes larger than a single message. The context controls the handshake and connection lifetime. Close the connection when finished. Applications that supply an alternative console transport can use `WithConsoleDialer`, which receives the prepared HTTPS request with current authorization, `User-Agent`, and version headers.

To verify a server's SSH host keys before connecting, call `server.SSHHostKeys(ctx)` or `vm.SSHHostKeys(ctx)` (or `session.GetBareMetalServerSSHHostKeys` / `session.GetVirtualMachineSSHHostKeys`). Each returned `api.SSHHostKey` provides `Type`, `PublicKey`, `Fingerprint`, and `AuthorizedKey()`. Use `hotaisle.ParseSSHHostKey(key)` to decode and verify an entry as an `ssh.PublicKey` (for example, to write `known_hosts` entries), or `hotaisle.SSHHostKeyCallback(keys)` to build an `ssh.HostKeyCallback` for `ssh.ClientConfig` that fails with `hotaisle.ErrSSHHostKeyMismatch` on unexpected keys.

## Updating Teams and API keys

Pass an `api.TeamUpdate` to `session.UpdateTeam` or `team.Update`. Leave a field
nil to preserve its value. Set `Description: new("")` to clear the description.

Pass an `api.UserAPIKeyRequest` to `session.UpdateAPIKey` or `key.Update`.
Nil fields preserve their current values. The following update clears the label
and removes every Team grant.

```go
err := key.Update(ctx, api.UserAPIKeyRequest{
    Label: new(""),
    Teams: new([]api.UserAPIKeyTeamRoles{}),
})
```

## Automatic rebill

`team.AutomaticRebill(ctx)` returns active settings and any pending settings.
`team.SetupAutomaticRebill(ctx, settings)` returns a Checkout link when one is
available. A nil result and nil error mean the request was accepted without a
link. When `CanResumeSetup` is true, call `team.ResumeAutomaticRebillSetup(ctx)`
to retrieve an expiring Checkout link for the current purchaser's pending setup session.

Call `team.DisableAutomaticRebillWithActiveCheck(ctx, status.Enabled)` to
disable rebilling or cancel setup only if the enabled state still matches the
status you read. On HTTP 409, retrieve the current status before retrying.

## API compatibility

SDK releases and API versions are independent. `client.CheckCompatibility(ctx)` reports `unknown`, `compatible`, `update_available`, or `unsupported`. Old servers without metadata are reported as unknown. Additive revision differences and SDK recommendations do not automatically block operations; unsupported majors produce a typed `CompatibilityError`. Version metadata is sent for normal requests, token refreshes, and console handshakes.

## Examples and development

Runnable API-key and email-login examples are in [`examples/`](examples/). From this module directory:

```sh
go test ./...
go test -race ./...
go vet ./...
```

The public OpenAPI schema is in [`spec/swagger.json`](spec/swagger.json).

The `api` package also exposes `Email`/`NewEmail`, `EmailLoginFingerprint`, `FormatUSDCents`/`ParseUSDCents`, team and API-key role metadata/validators, request and token-pair `Validate` methods, `ValidateTeamHandle`, `ValidateDisplayName`, resource-total helpers, and `SSHKey.AuthorizedKey` / `SSHHostKey.AuthorizedKey` for third-party applications that need wire utilities without an authenticated client.

## Feedback and issues

Bug reports and feature requests are welcome via GitHub Issues.

## License

[Apache License 2.0](LICENSE).
