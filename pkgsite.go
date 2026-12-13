package pkgsite

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

const defaultBaseURL = "https://pkg.go.dev/v1beta"

// Client is a pkg.go.dev API client. The zero value is not usable; use NewClient.
type Client struct {
	http    *http.Client
	baseURL string
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithHTTPClient replaces the default HTTP client.
// Useful for setting custom timeouts or transport-level behavior.
func WithHTTPClient(c *http.Client) ClientOption {
	return func(cl *Client) { cl.http = c }
}

// WithBaseURL overrides the API base URL.
// Intended for testing against a local pkgsite instance.
func WithBaseURL(url string) ClientOption {
	return func(cl *Client) { cl.baseURL = url }
}

// NewClient returns a Client ready to make requests.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		http:    &http.Client{Timeout: 30 * time.Second},
		baseURL: defaultBaseURL,
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// convertError translates the raw error and response from httputil.Do into the
// public typed errors. path is the import path the caller requested; it is only
// used to fill ErrAmbiguousPath, since that path cannot be recovered reliably
// from the request URL across the different endpoints.
func (c *Client) convertError(err error, resp *http.Response, path string) error {
	if err == nil {
		return nil
	}

	// A 429 is identified by status alone so rate limiting is reported even
	// when the body is not the structured error shape. The reset timestamp
	// comes from the response headers, not the body.
	if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		return &ErrRateLimit{RetryAfter: rateLimitFromHeaders(resp.Header).Reset}
	}

	var ae *httputil.APIError
	if errors.As(err, &ae) {
		if len(ae.Candidates) > 0 {
			return &ErrAmbiguousPath{Path: path, Candidates: ae.Candidates}
		}
		return &APIError{Code: ae.Code, Message: ae.Message, Fixes: ae.Fixes}
	}

	return err
}

// get issues a GET for c.baseURL+endpoint with query q and decodes the JSON
// response into dst. path is forwarded to convertError for ErrAmbiguousPath.
func (c *Client) get(ctx context.Context, endpoint string, q url.Values, dst any, path string) error {
	u, err := url.Parse(c.baseURL + endpoint)
	if err != nil {
		return err
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	resp, err := httputil.Do(ctx, c.http, req, dst)
	return c.convertError(err, resp, path)
}

// first returns opts[0], or the zero value when no options were passed.
func first[T any](opts []T) T {
	var o T
	if len(opts) > 0 {
		o = opts[0]
	}
	return o
}

// setIf sets key in q only when v is non-empty.
func setIf(q url.Values, key, v string) {
	if v != "" {
		q.Set(key, v)
	}
}
