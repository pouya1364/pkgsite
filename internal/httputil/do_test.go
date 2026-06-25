package httputil

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type payload struct {
	Name string `json:"name"`
}

func newRequest(t *testing.T, url string) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	return req
}

func TestDoSuccessDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"name":"rate"}`))
	}))
	defer srv.Close()

	var got payload
	resp, err := Do(context.Background(), srv.Client(), newRequest(t, srv.URL), &got)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
	if got.Name != "rate" {
		t.Errorf("Name = %q, want %q", got.Name, "rate")
	}
}

func TestDoStructuredAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":400,"message":"ambiguous path","candidates":["a/b","a"],"fixes":["set module"]}`))
	}))
	defer srv.Close()

	resp, err := Do(context.Background(), srv.Client(), newRequest(t, srv.URL), nil)
	if resp == nil {
		t.Fatal("response is nil; want it returned alongside the error")
	}
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("error is %T (%v), want *APIError", err, err)
	}
	if ae.Code != 400 || ae.Message != "ambiguous path" {
		t.Errorf("APIError = %+v, want code 400 message %q", ae, "ambiguous path")
	}
	if len(ae.Candidates) != 2 || ae.Candidates[0] != "a/b" {
		t.Errorf("Candidates = %v, want [a/b a]", ae.Candidates)
	}
	if len(ae.Fixes) != 1 || ae.Fixes[0] != "set module" {
		t.Errorf("Fixes = %v, want [set module]", ae.Fixes)
	}
}

func TestDoRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Reset", "1716240000")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"message":"rate limit exceeded"}`))
	}))
	defer srv.Close()

	resp, err := Do(context.Background(), srv.Client(), newRequest(t, srv.URL), nil)
	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("error is %T (%v), want *APIError", err, err)
	}
	// The body omitted code, so Do backfills it from the HTTP status.
	if ae.Code != http.StatusTooManyRequests {
		t.Errorf("Code = %d, want %d", ae.Code, http.StatusTooManyRequests)
	}
	if resp.Header.Get("X-RateLimit-Reset") != "1716240000" {
		t.Errorf("rate limit header not preserved on the returned response")
	}
}

func TestDoUnstructuredError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("upstream exploded"))
	}))
	defer srv.Close()

	_, err := Do(context.Background(), srv.Client(), newRequest(t, srv.URL), nil)
	if err == nil {
		t.Fatal("Do returned nil error for a 500 response")
	}
	var ae *APIError
	if errors.As(err, &ae) {
		t.Errorf("got *APIError for an unstructured body; want a plain status error")
	}
}
