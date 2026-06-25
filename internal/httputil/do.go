package httputil

// Structured-error bridge: APIError is exported from this internal package on
// purpose. The internal/ rule restricts which packages may import httputil
// (only code rooted at the module's top level — i.e. the pkgsite package), not
// whether httputil may export identifiers. Because pkgsite is allowed to import
// this package, the cleanest way to carry a structured API error across the
// boundary is to return *APIError here and let pkgsite.convertError recover it
// with a single errors.As, then translate it into the public typed errors.
// This decodes the response body exactly once and keeps every structured field
// intact — no sentinel value and no re-decoding in the caller.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// APIError mirrors the JSON error shape the API returns for non-2xx responses.
type APIError struct {
	Code       int      `json:"code"`
	Message    string   `json:"message"`
	Fixes      []string `json:"fixes"`
	Candidates []string `json:"candidates"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api error %d: %s", e.Code, e.Message)
}

// Do executes the request and decodes a successful JSON response into dst.
// On a non-2xx response with a structured body it returns *APIError, which the
// caller recovers with errors.As; otherwise it returns a plain status error.
// The raw http.Response is always returned (even on error) so callers can read
// headers such as the rate limit state regardless of the outcome.
func Do(ctx context.Context, c *http.Client, req *http.Request, dst any) (*http.Response, error) {
	req = req.WithContext(ctx)
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp, fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var ae APIError
		if err := json.Unmarshal(body, &ae); err == nil && ae.Message != "" {
			// Some error bodies omit the code field; fall back to the HTTP
			// status so convertError always has a usable code to switch on.
			if ae.Code == 0 {
				ae.Code = resp.StatusCode
			}
			return resp, &ae
		}
		return resp, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	if dst != nil {
		if err := json.Unmarshal(body, dst); err != nil {
			return resp, fmt.Errorf("decoding response: %w", err)
		}
	}
	return resp, nil
}
