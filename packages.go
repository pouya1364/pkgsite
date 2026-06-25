package pkgsite

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

// ModulePackage is one package contained in a module.
type ModulePackage struct {
	Path              string `json:"path"`
	Name              string `json:"name"`
	Synopsis          string `json:"synopsis"`
	IsRedistributable bool   `json:"isRedistributable"`
}

type packagesResponse struct {
	Packages      []ModulePackage `json:"packages"`
	Total         int             `json:"total"`
	NextPageToken string          `json:"nextPageToken"`
}

// ModulePackages returns one page of the packages within a module. Use
// ModulePackagesIter to range over all of them without handling page tokens.
func (c *Client) ModulePackages(ctx context.Context, path string, opts ...ListOptions) (*Page[ModulePackage], error) {
	var o ListOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/packages/%s", c.baseURL, path))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	setListOptions(q, o)
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var r packagesResponse
	resp, err := httputil.Do(ctx, c.http, req, &r)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &Page[ModulePackage]{Items: r.Packages, Total: r.Total, NextPageToken: r.NextPageToken}, nil
}

// ModulePackagesIter ranges over every package in the module, fetching
// successive pages as needed. On the first error it yields the zero value with
// that error and stops. Breaking out of the range loop stops cleanly.
func (c *Client) ModulePackagesIter(ctx context.Context, path string, opts ...ListOptions) iter.Seq2[ModulePackage, error] {
	var o ListOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return func(yield func(ModulePackage, error) bool) {
		for {
			page, err := c.ModulePackages(ctx, path, o)
			if err != nil {
				var zero ModulePackage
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
