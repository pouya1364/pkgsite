package pkgsite

import (
	"context"
	"iter"
	"net/url"
)

// Symbol is one exported symbol in a package.
type Symbol struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"` // const, var, type, func, method
	Synopsis string `json:"synopsis"`
	Parent   string `json:"parent"` // enclosing type for methods and fields
}

// symbolsResponse mirrors the real API shape: the paginated list is nested
// under a "symbols" object alongside the enclosing module's metadata.
type symbolsResponse struct {
	Symbols struct {
		Items         []Symbol `json:"items"`
		Total         int      `json:"total"`
		NextPageToken string   `json:"nextPageToken"`
	} `json:"symbols"`
}

// Symbols returns one page of the exported symbols in a package. Use SymbolsIter
// to range over all of them without handling page tokens.
func (c *Client) Symbols(ctx context.Context, path string, opts ...SymbolsOptions) (*Page[Symbol], error) {
	o := first(opts)
	q := url.Values{}
	setIf(q, "module", o.Module)
	setIf(q, "version", o.Version)
	setIf(q, "goos", o.GOOS)
	setIf(q, "goarch", o.GOARCH)
	setListOptions(q, o.ListOptions)

	var r symbolsResponse
	if err := c.get(ctx, "/symbols/"+path, q, &r, path); err != nil {
		return nil, err
	}
	return &Page[Symbol]{Items: r.Symbols.Items, Total: r.Symbols.Total, NextPageToken: r.Symbols.NextPageToken}, nil
}

// SymbolsIter ranges over every exported symbol in the package, fetching
// successive pages as needed. On the first error it yields the zero value with
// that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) SymbolsIter(ctx context.Context, path string, opts ...SymbolsOptions) iter.Seq2[Symbol, error] {
	o := first(opts)
	return paginate(o.Token, func(token string) (*Page[Symbol], error) {
		o.Token = token
		return c.Symbols(ctx, path, o)
	})
}
