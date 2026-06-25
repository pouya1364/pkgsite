package pkgsite

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

func TestNewClientDefaults(t *testing.T) {
	c := NewClient()
	if c.http == nil {
		t.Fatal("default http client is nil")
	}
	if c.http.Timeout != 30*time.Second {
		t.Errorf("default timeout = %v, want 30s", c.http.Timeout)
	}
	if c.baseURL != defaultBaseURL {
		t.Errorf("default baseURL = %q, want %q", c.baseURL, defaultBaseURL)
	}
}

func TestNewClientWithHTTPClient(t *testing.T) {
	custom := &http.Client{Timeout: 5 * time.Second}
	c := NewClient(WithHTTPClient(custom))
	if c.http != custom {
		t.Error("WithHTTPClient did not install the custom client")
	}
}

func TestNewClientWithBaseURL(t *testing.T) {
	c := NewClient(WithBaseURL("http://127.0.0.1:8080/v1beta"))
	if c.baseURL != "http://127.0.0.1:8080/v1beta" {
		t.Errorf("baseURL = %q, want the overridden value", c.baseURL)
	}
}

func TestNewClientOptionsCombine(t *testing.T) {
	custom := &http.Client{}
	c := NewClient(WithHTTPClient(custom), WithBaseURL("http://example.test"))
	if c.http != custom || c.baseURL != "http://example.test" {
		t.Errorf("combined options not both applied: http=%v baseURL=%q", c.http == custom, c.baseURL)
	}
}

func TestConvertErrorRateLimit(t *testing.T) {
	c := NewClient()
	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     http.Header{"X-Ratelimit-Reset": []string{"1716240000"}},
	}
	// The body-level error need not be structured for a 429 to be recognized.
	got := c.convertError(errors.New("too many requests"), resp, "golang.org/x/time/rate")

	var rl *ErrRateLimit
	if !errors.As(got, &rl) {
		t.Fatalf("got %T (%v), want *ErrRateLimit", got, got)
	}
	if rl.RetryAfter != 1716240000 {
		t.Errorf("RetryAfter = %d, want 1716240000", rl.RetryAfter)
	}
}

func TestConvertErrorAmbiguousPath(t *testing.T) {
	c := NewClient()
	resp := &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{}}
	apiErr := &httputil.APIError{
		Code:       400,
		Message:    "ambiguous path",
		Candidates: []string{"a/b", "a"},
	}
	got := c.convertError(apiErr, resp, "a/b/c")

	var amb *ErrAmbiguousPath
	if !errors.As(got, &amb) {
		t.Fatalf("got %T (%v), want *ErrAmbiguousPath", got, got)
	}
	if amb.Path != "a/b/c" {
		t.Errorf("Path = %q, want %q", amb.Path, "a/b/c")
	}
	if len(amb.Candidates) != 2 || amb.Candidates[0] != "a/b" {
		t.Errorf("Candidates = %v, want [a/b a]", amb.Candidates)
	}
}

func TestConvertErrorAPIError(t *testing.T) {
	c := NewClient()
	resp := &http.Response{StatusCode: http.StatusNotFound, Header: http.Header{}}
	apiErr := &httputil.APIError{Code: 404, Message: "not found", Fixes: []string{"check the path"}}
	got := c.convertError(apiErr, resp, "does/not/exist")

	var ae *APIError
	if !errors.As(got, &ae) {
		t.Fatalf("got %T (%v), want *APIError", got, got)
	}
	if ae.Code != 404 || ae.Message != "not found" {
		t.Errorf("APIError = %+v, want code 404 message %q", ae, "not found")
	}
	if len(ae.Fixes) != 1 || ae.Fixes[0] != "check the path" {
		t.Errorf("Fixes = %v, want [check the path]", ae.Fixes)
	}
}

func TestConvertErrorNilAndPassthrough(t *testing.T) {
	c := NewClient()
	if got := c.convertError(nil, nil, ""); got != nil {
		t.Errorf("convertError(nil) = %v, want nil", got)
	}
	plain := errors.New("connection reset")
	resp := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}}
	if got := c.convertError(plain, resp, ""); got != plain {
		t.Errorf("non-API error not passed through: got %v", got)
	}
}
