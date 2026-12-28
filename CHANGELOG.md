# Changelog

## v0.3.0 - 2026-12-28

- Add `SSHHostKey` and `SSHHostKeys` wire types plus `GetBareMetalServerSSHHostKeys`, `GetVirtualMachineSSHHostKeys`, and resource `SSHHostKeys` methods to retrieve server SSH host keys and SHA-256 fingerprints observed over the internal network (API major 1, revision 3).
- Add `ParseSSHHostKey`, `SSHHostKeyCallback`, and `ErrSSHHostKeyMismatch` helpers for validating observed host keys as `ssh.PublicKey` values and verifying SSH connections.

## v0.2.0 - 2026-12-28

- Expose the current reservation's start time as `Reservation.StartedAt` on virtual machines and bare metal servers (API major 1, revision 2). The time is zero when unavailable.

## v0.1.2 - 2026-12-16

- Send a default `User-Agent: hotaisle-go/<SDKVersion>` header on API requests and console handshakes.
- Add `WithUserAgent` option to customize the `User-Agent` header on API requests and console handshakes (applications previously relying on an injected transport to fill an empty `User-Agent` should pass `WithUserAgent`).

## v0.1.1 - 2026-12-14

- Clean up README documentation.
- Retract `v0.1.0` in favor of `v0.1.1`.

## v0.1.0 - 2026-12-14

- Standalone `github.com/hotaisle/hotaisle-go` module with the `hotaisle` client and zero-dependency `api` wire package.
- Go 1.27.4 minimum.
- `hotaisle.NewClient()` connects to the Hot Aisle API at `https://admin.hotaisle.app/api/`.
- API-key, user-key SSH, and browser-approved email-link authentication, with on-demand rotating token sessions.
- User, Team, invitation, billing, bare-metal, VM (including custom cloud-init user-data), SSH-key, session, and console operations.
- Automatic rebill setup, pending status, link resumption, and conditional disablement.
- Public email normalization, email-login request fingerprints, USD cents formatting/parsing, team/API-key role metadata and validators, SSH key validation, SSH challenge signing, status-error inspection, and wire validation helpers.
- RFC 9457 API errors with HTTP status and headers, typed validation details, and specific Team and SSH-key conflict checks.
- Explicit API major 1, additive revision 1, compatibility discovery, and advisory SDK update notices.
- Apache-2.0 licensing and self-contained public API specification.
