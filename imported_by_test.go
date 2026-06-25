package pkgsite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestImportedBySinglePageAndEmpty(t *testing.T) {
	t.Run("single page", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/imported-by/example.com/m/p" {
				t.Errorf("path = %q", r.URL.Path)
			}
			w.Write([]byte(`{"modulePath":"example.com/m","version":"latest","importedBy":{"items":["a.com/x","b.com/y"],"total":2}}`))
		}))
		defer srv.Close()

		c := NewClient(WithBaseURL(srv.URL))
		page, err := c.ImportedBy(context.Background(), "example.com/m/p")
		if err != nil {
			t.Fatalf("ImportedBy: %v", err)
		}
		if len(page.Items) != 2 || page.Items[0] != "a.com/x" || page.Total != 2 || page.HasMore() {
			t.Errorf("page = %+v", page)
		}
	})

	t.Run("empty", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"importedBy":{"items":[],"total":0}}`))
		}))
		defer srv.Close()

		c := NewClient(WithBaseURL(srv.URL))
		page, err := c.ImportedBy(context.Background(), "example.com/m/p")
		if err != nil {
			t.Fatalf("ImportedBy: %v", err)
		}
		if len(page.Items) != 0 || page.HasMore() {
			t.Errorf("empty page = %+v", page)
		}
	})
}

func TestImportedByPassesModuleAndFilter(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q = r.URL.Query()
		w.Write([]byte(`{"importedBy":{"items":[]}}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.ImportedBy(context.Background(), "example.com/m/p", ImportedByOptions{
		Module:      "example.com/m",
		Version:     "v1.2.3",
		ListOptions: ListOptions{Filter: `contains(path,"google")`},
	})
	if err != nil {
		t.Fatalf("ImportedBy: %v", err)
	}
	if q.Get("module") != "example.com/m" {
		t.Errorf("module = %q", q.Get("module"))
	}
	if q.Get("version") != "v1.2.3" {
		t.Errorf("version = %q", q.Get("version"))
	}
	// Query() returns the decoded value; the encoding itself is covered by the
	// versions filter test against RawQuery.
	if q.Get("filter") != `contains(path,"google")` {
		t.Errorf("filter = %q", q.Get("filter"))
	}
}

func TestImportedByIterPaginates(t *testing.T) {
	var sawToken bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("token") {
		case "":
			w.Write([]byte(`{"importedBy":{"items":["a.com/x"],"nextPageToken":"n2"}}`))
		case "n2":
			sawToken = true
			w.Write([]byte(`{"importedBy":{"items":["b.com/y"]}}`))
		default:
			t.Errorf("unexpected token %q", r.URL.Query().Get("token"))
		}
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	var got []string
	for p, err := range c.ImportedByIter(context.Background(), "example.com/m/p") {
		if err != nil {
			t.Fatalf("iter error: %v", err)
		}
		got = append(got, p)
	}
	if !sawToken {
		t.Error("page 2 request did not carry the token from page 1")
	}
	if len(got) != 2 || got[0] != "a.com/x" || got[1] != "b.com/y" {
		t.Errorf("got %v, want [a.com/x b.com/y]", got)
	}
}
