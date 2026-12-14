package hotaisle

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"

	"github.com/hotaisle/hotaisle-go/api"
	"github.com/hotaisle/hotaisle-go/internal/httputil"
	"github.com/yaronf/httpsign"
)

type emailLoginIdentity struct {
	id  string
	key ed25519.PrivateKey
	url *url.URL
}

// SetEmailLoginIdentity explicitly enables verified client attribution on
// BeginEmailLogin only. The key is copied; no local keys are discovered. Origin
// is the canonical public HTTPS origin used to verify the signature.
// Configuration changes are atomic and safe alongside requests.
func (c *Client) SetEmailLoginIdentity(clientID string, key ed25519.PrivateKey, origin string) error {
	if !api.ValidEmailLoginClientID(clientID) || !api.ValidEmailLoginClientOrigin(origin) ||
		len(key) != ed25519.PrivateKeySize {
		return errors.New("invalid email login client identity configuration")
	}
	// A length-correct but inconsistent private key would otherwise produce
	// signatures its advertised public half can never verify.
	if !bytes.Equal(key, ed25519.NewKeyFromSeed(key[:ed25519.SeedSize])) {
		return errors.New("invalid email login client identity configuration")
	}
	u, _ := url.Parse(origin + api.EmailLoginClientPath)
	c.emailLoginIdentity.Store(&emailLoginIdentity{id: clientID, key: bytes.Clone(key), url: u})
	return nil
}

func (c *Client) doEmailLogin(ctx context.Context, body *api.EmailLoginRequest) (*http.Response, error) {
	identity := c.emailLoginIdentity.Load()
	if identity == nil {
		return c.do(ctx, http.MethodPost, "user/email/login/", body)
	}
	req, err := c.newRequestWithContext(ctx, http.MethodPost, "user/email/login/", body)
	if err != nil {
		return nil, err
	}
	defer func() { _ = req.Body.Close() }()
	digest, err := httpsign.GenerateContentDigestHeader(&req.Body, []string{httpsign.DigestSha256},
		httpsign.NewDigestOptions().SetMaxBodySize(httputil.MaxJSONRequestBodyBytes))
	if err != nil {
		return nil, errors.New("cannot sign email login request")
	}
	req.Header.Set("Content-Digest", digest)
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, errors.New("cannot sign email login request")
	}
	// A new configuration and nonce are required for every initiation; neither
	// signatures nor their lifetime are cached with the long-lived client.
	config := httpsign.NewSignConfig().SignAlg(true).SignCreated(true).
		SetExpiresAfter(int64(api.EmailLoginClientLifetime.Seconds())).SetKeyID(identity.id).
		SetTag(api.EmailLoginClientSignatureTag).SetNonce(base64.RawURLEncoding.EncodeToString(nonce[:]))
	signer, err := httpsign.NewEd25519Signer(
		identity.key,
		config,
		httpsign.Headers("@method", "@target-uri", "content-digest"),
	)
	if err != nil {
		return nil, errors.New("cannot sign email login request")
	}
	canonical := req.Clone(ctx)
	canonical.URL = identity.url.Clone()
	canonical.Host = canonical.URL.Host
	canonical.RequestURI = ""
	input, signature, err := httpsign.SignRequest(api.EmailLoginClientSignatureName, *signer, canonical)
	if err != nil {
		return nil, errors.New("cannot sign email login request")
	}
	req.Header.Set("Signature-Input", input)
	req.Header.Set("Signature", signature)
	// Do not forward identity signatures to a redirect target. Only this one
	// initiation request is authorized to carry the configured signing identity.
	client := *c.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return sendRequest(&client, req)
}
