package pkgsite

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

// ImportingPackage is a package that imports the queried package.
type ImportingPackage struct {
	Path string `json:"path"`
}

type importedByResponse struct {
	ImportedBy    []ImportingPackage `json:"importedBy"`
	Total         int                `json:"total"`
	NextPageToken string             `json:"nextPageToken"`
}

// ImportedBy returns one page of the packages that import the given package.
// Use ImportedByIter to range over all of them without handling page tokens.
func (c *Client) ImportedBy(ctx context.Context, path string, opts ...ImportedByOptions) (*Page[ImportingPackage], error) {
	var o ImportedByOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/imported-by/%s", c.baseURL, path))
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
	setListOptions(q, o.ListOptions)
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var r importedByResponse
	resp, err := httputil.Do(ctx, c.http, req, &r)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &Page[ImportingPackage]{Items: r.ImportedBy, Total: r.Total, NextPageToken: r.NextPageToken}, nil
}

// ImportedByIter ranges over every package that imports the given package,
// fetching successive pages as needed. On the first error it yields the zero
// value with that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) ImportedByIter(ctx context.Context, path string, opts ...ImportedByOptions) iter.Seq2[ImportingPackage, error] {
	var o ImportedByOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return func(yield func(ImportingPackage, error) bool) {
		for {
			page, err := c.ImportedBy(ctx, path, o)
			if err != nil {
				var zero ImportingPackage
				yield(zero, err)
				return
			}
			for _, p := range page.Items {
				if !yield(p, nil) {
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
