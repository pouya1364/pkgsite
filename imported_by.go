package pkgsite

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

// importedByResponse mirrors the real API shape: the paginated list is nested
// under an "importedBy" object, and each item is a plain import path string
// rather than an object.
type importedByResponse struct {
	ImportedBy struct {
		Items         []string `json:"items"`
		Total         int      `json:"total"`
		NextPageToken string   `json:"nextPageToken"`
	} `json:"importedBy"`
}

// ImportedBy returns one page of the import paths of packages that import the
// given package. Use ImportedByIter to range over all of them without handling
// page tokens.
func (c *Client) ImportedBy(ctx context.Context, path string, opts ...ImportedByOptions) (*Page[string], error) {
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
	return &Page[string]{Items: r.ImportedBy.Items, Total: r.ImportedBy.Total, NextPageToken: r.ImportedBy.NextPageToken}, nil
}

// ImportedByIter ranges over every import path that imports the given package,
// fetching successive pages as needed. On the first error it yields the zero
// value with that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) ImportedByIter(ctx context.Context, path string, opts ...ImportedByOptions) iter.Seq2[string, error] {
	var o ImportedByOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return func(yield func(string, error) bool) {
		for {
			page, err := c.ImportedBy(ctx, path, o)
			if err != nil {
				yield("", err)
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
