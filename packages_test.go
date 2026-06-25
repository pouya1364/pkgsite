package pkgsite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestModulePackagesSinglePageAndEmpty(t *testing.T) {
	t.Run("single page", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/packages/example.com/m" {
				t.Errorf("path = %q", r.URL.Path)
			}
			w.Write([]byte(`{"modulePath":"example.com/m","version":"v1.0.0","isStandardLibrary":false,"packages":{"items":[{"path":"example.com/m/a","name":"a"},{"path":"example.com/m/b","name":"b"}],"total":2}}`))
		}))
		defer srv.Close()

		c := NewClient(WithBaseURL(srv.URL))
		page, err := c.ModulePackages(context.Background(), "example.com/m")
		if err != nil {
			t.Fatalf("ModulePackages: %v", err)
		}
		if len(page.Items) != 2 || page.HasMore() {
			t.Errorf("page = %+v", page)
		}
	})

	t.Run("empty", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"modulePath":"example.com/m","version":"v1.0.0","packages":{"items":[],"total":0}}`))
		}))
		defer srv.Close()

		c := NewClient(WithBaseURL(srv.URL))
		page, err := c.ModulePackages(context.Background(), "example.com/m")
		if err != nil {
			t.Fatalf("ModulePackages: %v", err)
		}
		if len(page.Items) != 0 || page.HasMore() {
			t.Errorf("empty page = %+v", page)
		}
	})
}

func TestModulePackagesFilterEncoding(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRaw = r.URL.RawQuery
		w.Write([]byte(`{"packages":{"items":[]}}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.ModulePackages(context.Background(), "example.com/m", ListOptions{Filter: `contains(path,"v2")`})
	if err != nil {
		t.Fatalf("ModulePackages: %v", err)
	}
	if !strings.Contains(gotRaw, "filter=contains%28path%2C%22v2%22%29") {
		t.Errorf("filter not URL-encoded: %q", gotRaw)
	}
}

func TestModulePackagesIterPaginates(t *testing.T) {
	var sawToken bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("token") {
		case "":
			w.Write([]byte(`{"packages":{"items":[{"path":"example.com/m/a"}],"nextPageToken":"p2"}}`))
		case "p2":
			sawToken = true
			w.Write([]byte(`{"packages":{"items":[{"path":"example.com/m/b"}]}}`))
		default:
			t.Errorf("unexpected token %q", r.URL.Query().Get("token"))
		}
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	var got []string
	for p, err := range c.ModulePackagesIter(context.Background(), "example.com/m") {
		if err != nil {
			t.Fatalf("iter error: %v", err)
		}
		got = append(got, p.Path)
	}
	if !sawToken {
		t.Error("page 2 request did not carry the token from page 1")
	}
	if len(got) != 2 || got[0] != "example.com/m/a" || got[1] != "example.com/m/b" {
		t.Errorf("got %v, want [a b]", got)
	}
}
