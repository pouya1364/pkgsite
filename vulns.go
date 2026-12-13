package pkgsite

import (
	"context"
	"net/url"
)

// Vulnerability is one entry from the Go vulnerability database affecting the
// queried module or package.
type Vulnerability struct {
	ID           string `json:"id"`
	Summary      string `json:"summary"`
	Details      string `json:"details"`
	FixedVersion string `json:"fixedVersion"`
}

type vulnsResponse struct {
	Items []Vulnerability `json:"items"`
	Total int             `json:"total"`
}

// Vulnerabilities returns the known vulnerabilities for the given module or
// package. The result is a single Page: the API does not paginate this endpoint
// because vulnerability lists are short, so there is no iterator variant. The
// common case is an empty list (no known vulnerabilities).
func (c *Client) Vulnerabilities(ctx context.Context, path string, opts ...VulnsOptions) (*Page[Vulnerability], error) {
	o := first(opts)
	q := url.Values{}
	setIf(q, "module", o.Module)
	setIf(q, "version", o.Version)
	setListOptions(q, o.ListOptions)

	var r vulnsResponse
	if err := c.get(ctx, "/vulns/"+path, q, &r, path); err != nil {
		return nil, err
	}
	return &Page[Vulnerability]{Items: r.Items, Total: r.Total}, nil
}
