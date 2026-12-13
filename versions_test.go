package pkgsite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVersionsSinglePage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/versions/example.com/m" {
			t.Errorf("path = %q", r.URL.Path)
		}
		w.Write([]byte(`{"items":[{"modulePath":"example.com/m","version":"v1.0.0","latestVersion":"v1.1.0","retracted":true,"retractionReason":"security"},{"modulePath":"example.com/m","version":"v1.1.0","latestVersion":"v1.1.0","hasGoMod":true}],"total":2}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	page, err := c.Versions(context.Background(), "example.com/m")
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if len(page.Items) != 2 || page.Total != 2 {
		t.Errorf("page = %+v", page)
	}
	if page.HasMore() {
		t.Error("HasMore() = true for a final page")
	}
	old := page.Items[0]
	if old.Version != "v1.0.0" || old.LatestVersion != "v1.1.0" || !old.Retracted || old.RetractionReason != "security" {
		t.Errorf("version item 0 = %+v", old)
	}
	if cur := page.Items[1]; cur.Version != cur.LatestVersion || !cur.HasGoMod {
		t.Errorf("version item 1 = %+v", cur)
	}
}

func TestVersionsEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":[],"total":0}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	page, err := c.Versions(context.Background(), "example.com/m")
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if len(page.Items) != 0 || page.HasMore() {
		t.Errorf("empty page = %+v", page)
	}
}

func TestVersionsFilterEncoding(t *testing.T) {
	var gotRaw string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotRaw = r.URL.RawQuery
		// The server still sees the decoded value once parsed.
		if got := r.URL.Query().Get("filter"); got != `contains(path,"google")` {
			t.Errorf("decoded filter = %q", got)
		}
		w.Write([]byte(`{"items":[]}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	_, err := c.Versions(context.Background(), "example.com/m", VersionsOptions{
		ListOptions: ListOptions{Filter: `contains(path,"google")`, Limit: 50},
	})
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	if !strings.Contains(gotRaw, "filter=contains%28path%2C%22google%22%29") {
		t.Errorf("filter not URL-encoded in raw query: %q", gotRaw)
	}
	if !strings.Contains(gotRaw, "limit=50") {
		t.Errorf("limit missing from raw query: %q", gotRaw)
	}
}

func TestVersionsIterPaginates(t *testing.T) {
	var sawToken string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("token") {
		case "":
			w.Write([]byte(`{"items":[{"version":"v1.0.0"},{"version":"v1.1.0"}],"nextPageToken":"tok2"}`))
		case "tok2":
			sawToken = "tok2"
			w.Write([]byte(`{"items":[{"version":"v2.0.0"}],"nextPageToken":""}`))
		default:
			t.Errorf("unexpected token %q", r.URL.Query().Get("token"))
		}
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	var got []string
	for v, err := range c.VersionsIter(context.Background(), "example.com/m") {
		if err != nil {
			t.Fatalf("iter error: %v", err)
		}
		got = append(got, v.Version)
	}
	if sawToken != "tok2" {
		t.Error("page 2 request did not carry the token from page 1")
	}
	want := []string{"v1.0.0", "v1.1.0", "v2.0.0"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("item %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestVersionsIterStopsOnBreak(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "" {
			t.Error("iterator fetched a second page after an early break")
		}
		w.Write([]byte(`{"items":[{"version":"v1.0.0"},{"version":"v1.1.0"}],"nextPageToken":"tok2"}`))
	}))
	defer srv.Close()

	c := NewClient(WithBaseURL(srv.URL))
	var count int
	for v, err := range c.VersionsIter(context.Background(), "example.com/m") {
		if err != nil {
			t.Fatalf("iter error: %v", err)
		}
		count++
		_ = v
		break
	}
	if count != 1 {
		t.Errorf("yielded %d items before break, want 1", count)
	}
}

// Ranging over the same iterator twice must restart from the first page, not
// resume from wherever the previous range ended.
func TestVersionsIterIsReusable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "" {
			w.Write([]byte(`{"items":[{"version":"v1.0.0"}],"nextPageToken":"tok2"}`))
			return
		}
		w.Write([]byte(`{"items":[{"version":"v2.0.0"}]}`))
	}))
	defer srv.Close()

	seq := NewClient(WithBaseURL(srv.URL)).VersionsIter(context.Background(), "example.com/m")
	for run := range 2 {
		var n int
		for _, err := range seq {
			if err != nil {
				t.Fatalf("run %d: %v", run, err)
			}
			n++
		}
		if n != 2 {
			t.Errorf("run %d yielded %d items, want 2", run, n)
		}
	}
}
