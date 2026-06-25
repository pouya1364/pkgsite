package pkgsite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSymbolsSuccessAllFields(t *testing.T) {
	var q url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/symbols/encoding/json" {
			t.Errorf("path = %q", r.URL.Path)
		}
		q = r.URL.Query()
		w.Write([]byte(`{"modulePath":"std","version":"go1.22","symbols":{"items":[{"name":"Marshal","kind":"Function","synopsis":"func Marshal(v any) ([]byte, error)","parent":""},{"name":"Decoder.Decode","kind":"Method","synopsis":"func (dec *Decoder) Decode(v any) error","parent":"Decoder"}],"total":2}}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	page, err := c.Symbols(context.Background(), "encoding/json", SymbolsOptions{
		Module:  "std",
		Version: "go1.22",
		GOOS:    "linux",
		GOARCH:  "amd64",
	})
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	for k, want := range map[string]string{"module": "std", "version": "go1.22", "goos": "linux", "goarch": "amd64"} {
		if q.Get(k) != want {
			t.Errorf("query %q = %q, want %q", k, q.Get(k), want)
		}
	}
	if len(page.Items) != 2 {
		t.Fatalf("got %d symbols, want 2", len(page.Items))
	}
	if page.Items[0].Name != "Marshal" || page.Items[0].Kind != "Function" {
		t.Errorf("symbol 0 = %+v", page.Items[0])
	}
	m := page.Items[1]
	if m.Name != "Decoder.Decode" || m.Kind != "Method" || m.Parent != "Decoder" {
		t.Errorf("symbol 1 = %+v", m)
	}
}

func TestSymbolsFilterEncoding(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRaw = r.URL.RawQuery
		w.Write([]byte(`{"symbols":{"items":[]}}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Symbols(context.Background(), "encoding/json", SymbolsOptions{
		ListOptions: ListOptions{Filter: `contains(name,"Marshal")`},
	})
	if err != nil {
		t.Fatalf("Symbols: %v", err)
	}
	if !strings.Contains(gotRaw, "filter=contains%28name%2C%22Marshal%22%29") {
		t.Errorf("filter not URL-encoded: %q", gotRaw)
	}
}

func TestSymbolsIterPaginates(t *testing.T) {
	var sawToken bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("token") {
		case "":
			w.Write([]byte(`{"symbols":{"items":[{"name":"A"},{"name":"B"}],"nextPageToken":"y2"}}`))
		case "y2":
			sawToken = true
			w.Write([]byte(`{"symbols":{"items":[{"name":"C"}]}}`))
		default:
			t.Errorf("unexpected token %q", r.URL.Query().Get("token"))
		}
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	var got []string
	for s, err := range c.SymbolsIter(context.Background(), "encoding/json") {
		if err != nil {
			t.Fatalf("iter error: %v", err)
		}
		got = append(got, s.Name)
	}
	if !sawToken {
		t.Error("page 2 request did not carry the token from page 1")
	}
	want := []string{"A", "B", "C"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d = %q, want %q", i, got[i], want[i])
		}
	}
}
