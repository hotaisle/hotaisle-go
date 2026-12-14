// Package httputil contains the SDK's bounded JSON wire handling.
package httputil

import (
	"bytes"
	"context"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"io"
	"net/http"

	"github.com/hotaisle/hotaisle-go/api"
)

const MaxJSONRequestBodyBytes = 64 << 10
const maxJSONResponseBodyBytes = 16 << 20

func GetJSONResponse[T any](resp *http.Response, err error) (T, error) {
	if err != nil {
		var zero T
		return zero, err
	}
	return GetJSONBody[T](resp)
}

func GetJSONBody[T any](resp *http.Response) (T, error) {
	defer resp.Body.Close()
	var result T
	if resp.ContentLength > maxJSONResponseBodyBytes {
		return result, errors.New("API response body exceeds size limit")
	}
	limited := &io.LimitedReader{R: resp.Body, N: maxJSONResponseBodyBytes + 1}
	dec := jsontext.NewDecoder(limited)
	// Preserve the established wire contract, including v1 field matching and
	// null behavior. Moving to v2 defaults would be an API behavior change.
	err := json.UnmarshalDecode(dec, &result, jsonv1.DefaultOptionsV1())
	if limited.N == 0 {
		return result, errors.New("API response body exceeds size limit")
	}
	if errors.Is(err, io.EOF) {
		return result, io.ErrUnexpectedEOF
	}
	if err != nil {
		return result, err
	}
	var trailing any
	err = json.UnmarshalDecode(dec, &trailing, jsonv1.DefaultOptionsV1())
	if limited.N == 0 {
		return result, errors.New("API response body exceeds size limit")
	}
	if err == nil {
		return result, errors.New("multiple JSON values in body")
	}
	if !errors.Is(err, io.EOF) {
		return result, err
	}
	return result, nil
}

func NewJSONRequest(ctx context.Context, method, url string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		encoded := new(bytes.Buffer)
		if err := json.MarshalWrite(encoded, body, jsonv1.DefaultOptionsV1()); err != nil {
			return nil, err
		}
		encoded.WriteByte('\n')
		reader = encoded
	}
	req, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, "+api.ProblemJSON)
	return req, nil
}
