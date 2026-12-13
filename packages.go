package pkgsite

import (
	"context"
	"iter"
	"net/url"
)

// ModulePackage is one package contained in a module.
type ModulePackage struct {
	Path              string `json:"path"`
	Name              string `json:"name"`
	Synopsis          string `json:"synopsis"`
	IsRedistributable bool   `json:"isRedistributable"`
}

// packagesResponse mirrors the real API shape: the paginated list is nested
// under a "packages" object alongside the enclosing module's metadata.
type packagesResponse struct {
	Packages struct {
		Items         []ModulePackage `json:"items"`
		Total         int             `json:"total"`
		NextPageToken string          `json:"nextPageToken"`
	} `json:"packages"`
}

// ModulePackages returns one page of the packages within a module. Use
// ModulePackagesIter to range over all of them without handling page tokens.
func (c *Client) ModulePackages(ctx context.Context, path string, opts ...ListOptions) (*Page[ModulePackage], error) {
	q := url.Values{}
	setListOptions(q, first(opts))

	var r packagesResponse
	if err := c.get(ctx, "/packages/"+path, q, &r, path); err != nil {
		return nil, err
	}
	return &Page[ModulePackage]{Items: r.Packages.Items, Total: r.Packages.Total, NextPageToken: r.Packages.NextPageToken}, nil
}

// ModulePackagesIter ranges over every package in the module, fetching
// successive pages as needed. On the first error it yields the zero value with
// that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) ModulePackagesIter(ctx context.Context, path string, opts ...ListOptions) iter.Seq2[ModulePackage, error] {
	o := first(opts)
	return paginate(o.Token, func(token string) (*Page[ModulePackage], error) {
		o.Token = token
		return c.ModulePackages(ctx, path, o)
	})
}
