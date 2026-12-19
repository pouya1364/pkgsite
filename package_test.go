package pkgsite

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPackageSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/package/golang.org/x/time/rate" {
			t.Errorf("request path = %q", got)
		}
		w.Write([]byte(`{"modulePath":"golang.org/x/time","path":"golang.org/x/time/rate","name":"rate","version":"v0.5.0","synopsis":"rate limiting"}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	pkg, err := c.Package(context.Background(), "golang.org/x/time/rate")
	if err != nil {
		t.Fatalf("Package: %v", err)
	}
	if pkg.Name != "rate" || pkg.ModulePath != "golang.org/x/time" || pkg.Version != "v0.5.0" {
		t.Errorf("decoded = %+v", pkg)
	}
}

func TestPackageOptionalFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"path":"golang.org/x/time/rate","docs":"package rate","imports":["context","sync"],"licenses":[{"types":["BSD-3-Clause"],"filePath":"LICENSE","contents":"Copyright"}]}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	pkg, err := c.Package(context.Background(), "golang.org/x/time/rate", PackageOptions{Doc: "text", Imports: true, Licenses: true})
	if err != nil {
		t.Fatalf("Package: %v", err)
	}
	if pkg.Docs != "package rate" {
		t.Errorf("Docs = %q", pkg.Docs)
	}
	if len(pkg.Imports) != 2 || pkg.Imports[0] != "context" || pkg.Imports[1] != "sync" {
		t.Errorf("Imports = %q", pkg.Imports)
	}
	if len(pkg.Licenses) != 1 || pkg.Licenses[0].FilePath != "LICENSE" ||
		len(pkg.Licenses[0].Types) != 1 || pkg.Licenses[0].Types[0] != "BSD-3-Clause" || pkg.Licenses[0].Contents != "Copyright" {
		t.Errorf("Licenses = %+v", pkg.Licenses)
	}
}

func TestPackageQueryParams(t *testing.T) {
	var gotValues url.Values
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotValues = r.URL.Query()
		gotRaw = r.URL.RawQuery
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Package(context.Background(), "example.com/m/p", PackageOptions{
		Module:   "example.com/m",
		Version:  "v1.0.0+incompatible",
		GOOS:     "linux",
		GOARCH:   "amd64",
		Doc:      "html",
		Examples: true,
		Imports:  true,
		Licenses: true,
	})
	if err != nil {
		t.Fatalf("Package: %v", err)
	}

	checks := map[string]string{
		"module":   "example.com/m",
		"version":  "v1.0.0+incompatible",
		"goos":     "linux",
		"goarch":   "amd64",
		"doc":      "html",
		"examples": "true",
		"imports":  "true",
		"licenses": "true",
	}
	for k, want := range checks {
		if got := gotValues.Get(k); got != want {
			t.Errorf("query %q = %q, want %q", k, got, want)
		}
	}
	// The "+" in the version must travel as %2B, not a literal plus (which a
	// server would otherwise read as a space).
	if !strings.Contains(gotRaw, "v1.0.0%2Bincompatible") {
		t.Errorf("raw query did not URL-encode the version: %q", gotRaw)
	}
}

func TestPackageAmbiguousPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"code":400,"message":"ambiguous path","candidates":["example.com/a/b","example.com/a"]}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Package(context.Background(), "example.com/a/b/c")

	var amb *ErrAmbiguousPath
	if !errors.As(err, &amb) {
		t.Fatalf("got %T (%v), want *ErrAmbiguousPath", err, err)
	}
	if amb.Path != "example.com/a/b/c" {
		t.Errorf("Path = %q", amb.Path)
	}
	if len(amb.Candidates) != 2 {
		t.Errorf("Candidates = %v", amb.Candidates)
	}
}

func TestPackageAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"code":404,"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Package(context.Background(), "does/not/exist")

	var ae *APIError
	if !errors.As(err, &ae) {
		t.Fatalf("got %T (%v), want *APIError", err, err)
	}
	if ae.Code != 404 || ae.Message != "not found" {
		t.Errorf("APIError = %+v", ae)
	}
}
