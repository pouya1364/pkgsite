package pkgsite

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"

	"github.com/pouya1364/pkgsite/internal/httputil"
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
	var o SymbolsOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/symbols/%s", c.baseURL, path))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	if o.Module != "" {
		q.Set("module", o.Module)
	}
	if o.Version != "" {
		q.Set("version", o.Version)
	}
	if o.GOOS != "" {
		q.Set("goos", o.GOOS)
	}
	if o.GOARCH != "" {
		q.Set("goarch", o.GOARCH)
	}
	setListOptions(q, o.ListOptions)
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var r symbolsResponse
	resp, err := httputil.Do(ctx, c.http, req, &r)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &Page[Symbol]{Items: r.Symbols.Items, Total: r.Symbols.Total, NextPageToken: r.Symbols.NextPageToken}, nil
}

// SymbolsIter ranges over every exported symbol in the package, fetching
// successive pages as needed. On the first error it yields the zero value with
// that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) SymbolsIter(ctx context.Context, path string, opts ...SymbolsOptions) iter.Seq2[Symbol, error] {
	var o SymbolsOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return func(yield func(Symbol, error) bool) {
		for {
			page, err := c.Symbols(ctx, path, o)
			if err != nil {
				var zero Symbol
				yield(zero, err)
				return
			}
			for _, s := range page.Items {
				if !yield(s, nil) {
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
