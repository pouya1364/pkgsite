package pkgsite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestVulnerabilitiesEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/vulns/gopkg.in/yaml.v2" {
			t.Errorf("path = %q", r.URL.Path)
		}
		// The real API returns a null items array when there are no vulns.
		w.Write([]byte(`{"items":null,"total":0}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	page, err := c.Vulnerabilities(context.Background(), "gopkg.in/yaml.v2")
	if err != nil {
		t.Fatalf("Vulnerabilities: %v", err)
	}
	if len(page.Items) != 0 || page.Total != 0 || page.HasMore() {
		t.Errorf("page = %+v", page)
	}
}

func TestVulnerabilitiesPopulated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":[{"id":"GO-2020-0017","summary":"auth bypass","details":"Authorization bypass in jwt-go","fixedVersion":"v4.0.0"}],"total":1}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	page, err := c.Vulnerabilities(context.Background(), "github.com/dgrijalva/jwt-go")
	if err != nil {
		t.Fatalf("Vulnerabilities: %v", err)
	}
	if len(page.Items) != 1 || page.Total != 1 {
		t.Fatalf("page = %+v", page)
	}
	v := page.Items[0]
	if v.ID != "GO-2020-0017" || v.Summary != "auth bypass" ||
		v.Details != "Authorization bypass in jwt-go" || v.FixedVersion != "v4.0.0" {
		t.Errorf("vulnerability = %+v", v)
	}
}

func TestVulnerabilitiesModuleAndVersion(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q = r.URL.Query()
		w.Write([]byte(`{"items":null,"total":0}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Vulnerabilities(context.Background(), "example.com/m/p", VulnsOptions{
		Module:  "example.com/m",
		Version: "v1.4.2",
	})
	if err != nil {
		t.Fatalf("Vulnerabilities: %v", err)
	}
	if q.Get("module") != "example.com/m" {
		t.Errorf("module = %q, want %q", q.Get("module"), "example.com/m")
	}
	if q.Get("version") != "v1.4.2" {
		t.Errorf("version = %q, want %q", q.Get("version"), "v1.4.2")
	}
}
