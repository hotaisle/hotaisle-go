package hotaisle

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
	"golang.org/x/crypto/ssh"
)

// SSHKey describes a user's registered SSH public key.
type SSHKey struct {
	s *Session
	api.SSHKey
}

func (s *Session) newSSHKey(sshKey api.SSHKey) *SSHKey {
	return &SSHKey{s, sshKey}
}

func sshKeyURL(fingerprint string) string {
	return "user/ssh_keys/" + url.PathEscape(fingerprint) + "/"
}

// AuthenticateSSH proves possession of the user's SSH private key.
func (c *Client) AuthenticateSSH(ctx context.Context, signer ssh.Signer) (*Session, error) {
	if signer == nil {
		return nil, errors.New("SSH signer is required")
	}
	if !SupportedSSHKey(signer.PublicKey()) {
		return nil, errors.New("unsupported SSH public key")
	}
	challenge, err := httputil.GetJSONResponse[api.SSHChallengeResponse](
		//nolint:bodyclose // GetJSONResponse closes the challenge response body.
		c.do(ctx, http.MethodPost, "auth/ssh/challenges/", api.SSHChallengeRequest{
			PublicKey: strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))),
		}),
	)
	if err != nil {
		return nil, err
	}
	signature, err := SignSSHChallenge(challenge.Challenge, signer)
	if err != nil {
		return nil, err
	}
	pair, err := httputil.GetJSONResponse[api.TokenPair](
		//nolint:bodyclose // GetJSONResponse closes the token-pair response body.
		c.do(ctx, http.MethodPost, "auth/ssh/sessions/", api.SSHProofRequest{
			Challenge: challenge.Challenge, Signature: signature,
		}),
	)
	if err != nil {
		return nil, err
	}
	return c.NewSession(pair)
}

func (s *Session) ListSSHKeys(ctx context.Context) ([]*SSHKey, error) {
	res, err := httputil.GetJSONResponse[[]api.SSHKey](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodGet, "user/ssh_keys/", nil),
	)
	if err != nil {
		return nil, err
	}
	return mapSlice(res, s.newSSHKey), nil
}

func (s *Session) DeleteSSHKey(ctx context.Context, fingerprint string) error {
	resp, err := s.do(ctx, http.MethodDelete, sshKeyURL(fingerprint), nil)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (s *SSHKey) Delete(ctx context.Context) error {
	return s.s.DeleteSSHKey(ctx, s.Fingerprint)
}

func (s *Session) AddSSHKey(ctx context.Context, authorizedKey string) (*SSHKey, error) {
	req := api.SSHKeyRequest{
		AuthorizedKey: authorizedKey,
	}
	res, err := httputil.GetJSONResponse[api.SSHKey](
		//nolint:bodyclose // GetJSONResponse already closes the body
		s.do(ctx, http.MethodPost, "user/ssh_keys/", req),
	)
	if err != nil {
		return nil, err
	}
	return &SSHKey{
		s:      s,
		SSHKey: res,
	}, nil
}
