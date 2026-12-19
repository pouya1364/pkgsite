package pkgsite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSearchSuccessAllFields(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("path = %q", r.URL.Path)
		}
		q = r.URL.Query()
		w.Write([]byte(`{"items":[{"packagePath":"github.com/x/bloom","modulePath":"github.com/x/bloom","version":"v1.2.0","synopsis":"a bloom filter","importedByCounts":{"packages":12,"modules":7}}],"total":1}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	page, err := c.Search(context.Background(), "bloom filter")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if q.Get("q") != "bloom filter" {
		t.Errorf("q = %q, want %q", q.Get("q"), "bloom filter")
	}
	if len(page.Items) != 1 {
		t.Fatalf("got %d results, want 1", len(page.Items))
	}
	r := page.Items[0]
	if r.PackagePath != "github.com/x/bloom" || r.ModulePath != "github.com/x/bloom" ||
		r.Version != "v1.2.0" || r.Synopsis != "a bloom filter" ||
		r.ImportedByCounts != (ImportedByCounts{Packages: 12, Modules: 7}) {
		t.Errorf("decoded = %+v", r)
	}
}

func TestSearchSymbolParam(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q = r.URL.Query()
		w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Search(context.Background(), "json", SearchOptions{Symbol: "Marshal"})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if q.Get("q") != "json" {
		t.Errorf("q = %q", q.Get("q"))
	}
	if q.Get("symbol") != "Marshal" {
		t.Errorf("symbol = %q, want %q", q.Get("symbol"), "Marshal")
	}
}

func TestSearchFilterEncoding(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRaw = r.URL.RawQuery
		w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Search(context.Background(), "bloom filter", SearchOptions{
		ListOptions: ListOptions{Filter: `contains(path,"google")`},
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	// The space in the query must encode too, confirming q is properly escaped.
	if !strings.Contains(gotRaw, "q=bloom+filter") {
		t.Errorf("query not encoded: %q", gotRaw)
	}
	if !strings.Contains(gotRaw, "filter=contains%28path%2C%22google%22%29") {
		t.Errorf("filter not URL-encoded: %q", gotRaw)
	}
}

func TestSearchIterPaginates(t *testing.T) {
	var sawToken bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The query string must persist unchanged across paged requests.
		if r.URL.Query().Get("q") != "bloom" {
			t.Errorf("q changed across pages: %q", r.URL.Query().Get("q"))
		}
		switch r.URL.Query().Get("token") {
		case "":
			w.Write([]byte(`{"items":[{"packagePath":"a/x"},{"packagePath":"a/y"}],"nextPageToken":"s2"}`))
		case "s2":
			sawToken = true
			w.Write([]byte(`{"items":[{"packagePath":"a/z"}]}`))
		default:
			t.Errorf("unexpected token %q", r.URL.Query().Get("token"))
		}
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	var got []string
	for res, err := range c.SearchIter(context.Background(), "bloom") {
		if err != nil {
			t.Fatalf("iter error: %v", err)
		}
		got = append(got, res.PackagePath)
	}
	if !sawToken {
		t.Error("page 2 request did not carry the token from page 1")
	}
	want := []string{"a/x", "a/y", "a/z"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d = %q, want %q", i, got[i], want[i])
		}
	}
}
