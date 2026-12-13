package pkgsite

import (
	"context"
	"iter"
	"net/url"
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
	o := first(opts)
	q := url.Values{}
	setIf(q, "module", o.Module)
	setIf(q, "version", o.Version)
	setListOptions(q, o.ListOptions)

	var r importedByResponse
	if err := c.get(ctx, "/imported-by/"+path, q, &r, path); err != nil {
		return nil, err
	}
	return &Page[string]{Items: r.ImportedBy.Items, Total: r.ImportedBy.Total, NextPageToken: r.ImportedBy.NextPageToken}, nil
}

// ImportedByIter ranges over every import path that imports the given package,
// fetching successive pages as needed. On the first error it yields the zero
// value with that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) ImportedByIter(ctx context.Context, path string, opts ...ImportedByOptions) iter.Seq2[string, error] {
	o := first(opts)
	return paginate(o.Token, func(token string) (*Page[string], error) {
		o.Token = token
		return c.ImportedBy(ctx, path, o)
	})
}
