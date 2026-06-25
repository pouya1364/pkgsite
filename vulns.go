package pkgsite

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/pouya1364/pkgsite/internal/httputil"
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
	var o VulnsOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/vulns/%s", c.baseURL, path))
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

	var r vulnsResponse
	resp, err := httputil.Do(ctx, c.http, req, &r)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &Page[Vulnerability]{Items: r.Items, Total: r.Total}, nil
}
