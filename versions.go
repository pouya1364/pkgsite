package pkgsite

import (
	"context"
	"iter"
	"net/url"
	"time"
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
	o := first(opts)
	q := url.Values{}
	setListOptions(q, o.ListOptions)

	var r versionsResponse
	if err := c.get(ctx, "/versions/"+path, q, &r, path); err != nil {
		return nil, err
	}
	return &Page[ModuleVersion]{Items: r.Items, Total: r.Total, NextPageToken: r.NextPageToken}, nil
}

// VersionsIter ranges over every version of the module, fetching successive
// pages as needed. On the first error it yields the zero value with that error
// and stops. Breaking out of the range loop stops cleanly.
func (c *Client) VersionsIter(ctx context.Context, path string, opts ...VersionsOptions) iter.Seq2[ModuleVersion, error] {
	o := first(opts)
	return paginate(o.Token, func(token string) (*Page[ModuleVersion], error) {
		o.Token = token
		return c.Versions(ctx, path, o)
	})
}
