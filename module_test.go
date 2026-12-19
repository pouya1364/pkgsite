package pkgsite

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestModuleSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/module/golang.org/x/time" {
			t.Errorf("request path = %q", got)
		}
		w.Write([]byte(`{"path":"golang.org/x/time","version":"v0.15.0","isLatest":true,"isRedistributable":true,"isStandardLibrary":false,"hasGoMod":true,"repoUrl":"https://cs.opensource.google/go/x/time","deprecated":true,"deprecationReason":"use v2","retracted":true,"retractionReason":"broken build"}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	mod, err := c.Module(context.Background(), "golang.org/x/time")
	if err != nil {
		t.Fatalf("Module: %v", err)
	}
	if mod.Path != "golang.org/x/time" || mod.Version != "v0.15.0" || !mod.IsLatest {
		t.Errorf("decoded = %+v", mod)
	}
	if !mod.HasGoMod || mod.RepoURL != "https://cs.opensource.google/go/x/time" {
		t.Errorf("decoded module metadata = %+v", mod)
	}
	if !mod.Deprecated || mod.DeprecationReason != "use v2" || !mod.Retracted || mod.RetractionReason != "broken build" {
		t.Errorf("decoded deprecation and retraction = %+v", mod)
	}
}

func TestModuleQueryParams(t *testing.T) {
	var gotValues url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotValues = r.URL.Query()
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Module(context.Background(), "example.com/m", ModuleOptions{
		Version:  "v2.1.0",
		Licenses: true,
		Readme:   true,
	})
	if err != nil {
		t.Fatalf("Module: %v", err)
	}
	for k, want := range map[string]string{"version": "v2.1.0", "licenses": "true", "readme": "true"} {
		if got := gotValues.Get(k); got != want {
			t.Errorf("query %q = %q, want %q", k, got, want)
		}
	}
}

func TestModuleOmitsUnsetParams(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRaw = r.URL.RawQuery
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	if _, err := c.Module(context.Background(), "example.com/m"); err != nil {
		t.Fatalf("Module: %v", err)
	}
	if gotRaw != "" {
		t.Errorf("unset options produced query params: %q", gotRaw)
	}
}

func TestModuleAmbiguousPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":400,"message":"ambiguous path","candidates":["example.com/a/b","example.com/a"]}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Module(context.Background(), "example.com/a/b")

	var amb *ErrAmbiguousPath
	if !errors.As(err, &amb) {
		t.Fatalf("got %T (%v), want *ErrAmbiguousPath", err, err)
	}
	if amb.Path != "example.com/a/b" || len(amb.Candidates) != 2 {
		t.Errorf("ErrAmbiguousPath = %+v", amb)
	}
}

func TestModuleAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"code":500,"message":"internal error"}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Module(context.Background(), "example.com/m")

	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("got %T (%v), want *APIError", err, err)
	}
	if ae.Code != 500 || ae.Message != "internal error" {
		t.Errorf("APIError = %+v", ae)
	}
}
