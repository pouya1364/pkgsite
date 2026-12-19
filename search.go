package pkgsite

import (
	"context"
	"iter"
	"net/url"
)

// SearchResult is one ranked hit from a search.
type SearchResult struct {
	PackagePath      string           `json:"packagePath"`
	ModulePath       string           `json:"modulePath"`
	Version          string           `json:"version"`
	Synopsis         string           `json:"synopsis"`
	ImportedByCounts ImportedByCounts `json:"importedByCounts"`
}

// ImportedByCounts is how many packages and modules import a search result.
type ImportedByCounts struct {
	Packages int `json:"packages"`
	Modules  int `json:"modules"`
}

type searchResponse struct {
	Items         []SearchResult `json:"items"`
	Total         int            `json:"total"`
	NextPageToken string         `json:"nextPageToken"`
}

// Search returns one page of ranked results for the query. When SearchOptions.Symbol
// is set, the search is narrowed to packages exporting that symbol. Use SearchIter
// to range over all results without handling page tokens.
func (c *Client) Search(ctx context.Context, query string, opts ...SearchOptions) (*Page[SearchResult], error) {
	o := first(opts)
	q := url.Values{}
	q.Set("q", query)
	setIf(q, "symbol", o.Symbol)
	setListOptions(q, o.ListOptions)

	var r searchResponse
	// Search is keyed by a query string, not an import path, so there is no
	// ambiguous-path case to disambiguate here.
	if err := c.get(ctx, "/search", q, &r, query); err != nil {
		return nil, err
	}
	return &Page[SearchResult]{Items: r.Items, Total: r.Total, NextPageToken: r.NextPageToken}, nil
}

// SearchIter ranges over every result for the query, fetching successive pages
// as needed. On the first error it yields the zero value with that error and
// stops. Breaking out of the range loop stops cleanly.
func (c *Client) SearchIter(ctx context.Context, query string, opts ...SearchOptions) iter.Seq2[SearchResult, error] {
	o := first(opts)
	return paginate(o.Token, func(token string) (*Page[SearchResult], error) {
		o.Token = token
		return c.Search(ctx, query, o)
	})
}
