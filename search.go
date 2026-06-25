package pkgsite

import (
	"context"
	"iter"
	"net/http"
	"net/url"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

// SearchResult is one ranked hit from a search.
type SearchResult struct {
	PackagePath string  `json:"packagePath"`
	ModulePath  string  `json:"modulePath"`
	Version     string  `json:"version"`
	Name        string  `json:"name"`
	Synopsis    string  `json:"synopsis"`
	Score       float64 `json:"score"`
}

type searchResponse struct {
	Results       []SearchResult `json:"results"`
	Total         int            `json:"total"`
	NextPageToken string         `json:"nextPageToken"`
}

// Search returns one page of ranked results for the query. When SearchOptions.Symbol
// is set, the search is narrowed to packages exporting that symbol. Use SearchIter
// to range over all results without handling page tokens.
func (c *Client) Search(ctx context.Context, query string, opts ...SearchOptions) (*Page[SearchResult], error) {
	var o SearchOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(c.baseURL + "/search")
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("q", query)
	if o.Symbol != "" {
		q.Set("symbol", o.Symbol)
	}
	setListOptions(q, o.ListOptions)
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var r searchResponse
	resp, err := httputil.Do(ctx, c.http, req, &r)
	if err != nil {
		// Search is keyed by a query string, not an import path, so there is
		// no ambiguous-path case to disambiguate here.
		return nil, c.convertError(err, resp, query)
	}
	return &Page[SearchResult]{Items: r.Results, Total: r.Total, NextPageToken: r.NextPageToken}, nil
}

// SearchIter ranges over every result for the query, fetching successive pages
// as needed. On the first error it yields the zero value with that error and
// stops. Breaking out of the range loop stops cleanly.
func (c *Client) SearchIter(ctx context.Context, query string, opts ...SearchOptions) iter.Seq2[SearchResult, error] {
	var o SearchOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return func(yield func(SearchResult, error) bool) {
		for {
			page, err := c.Search(ctx, query, o)
			if err != nil {
				var zero SearchResult
				yield(zero, err)
				return
			}
			for _, res := range page.Items {
				if !yield(res, nil) {
					return
				}
			}
			if page.NextPageToken == "" {
				return
			}
			o.Token = page.NextPageToken
		}
	}
}
