package pkgsite

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"net/url"
	"time"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

// ModuleVersion is one released version of a module. LatestVersion reports the
// latest version of the module, so a version is current when Version equals
// LatestVersion; the API does not send a per-item "is latest" flag.
type ModuleVersion struct {
	ModulePath        string    `json:"modulePath"`
	Version           string    `json:"version"`
	CommitTime        time.Time `json:"commitTime"`
	IsRedistributable bool      `json:"isRedistributable"`
	HasGoMod          bool      `json:"hasGoMod"`
	LatestVersion     string    `json:"latestVersion"`
	Deprecated        bool      `json:"deprecated"`
	DeprecationReason string    `json:"deprecationReason"`
	Retracted         bool      `json:"retracted"`
	RetractionReason  string    `json:"retractionReason"`
}

type versionsResponse struct {
	Items         []ModuleVersion `json:"items"`
	Total         int             `json:"total"`
	NextPageToken string          `json:"nextPageToken"`
}

// Versions returns one page of a module's version history. Use VersionsIter to
// range over every version without handling page tokens.
func (c *Client) Versions(ctx context.Context, path string, opts ...VersionsOptions) (*Page[ModuleVersion], error) {
	var o VersionsOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/versions/%s", c.baseURL, path))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	setListOptions(q, o.ListOptions)
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var r versionsResponse
	resp, err := httputil.Do(ctx, c.http, req, &r)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &Page[ModuleVersion]{Items: r.Items, Total: r.Total, NextPageToken: r.NextPageToken}, nil
}

// VersionsIter ranges over every version of the module, fetching successive
// pages as needed. On the first error it yields the zero value with that error
// and stops. Breaking out of the range loop stops cleanly.
func (c *Client) VersionsIter(ctx context.Context, path string, opts ...VersionsOptions) iter.Seq2[ModuleVersion, error] {
	var o VersionsOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	return func(yield func(ModuleVersion, error) bool) {
		for {
			page, err := c.Versions(ctx, path, o)
			if err != nil {
				var zero ModuleVersion
				yield(zero, err)
				return
			}
			for _, v := range page.Items {
				if !yield(v, nil) {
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
