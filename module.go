package pkgsite

import (
	"context"
	"net/url"
	"time"
)

// ModuleInfo holds metadata about a single Go module.
type ModuleInfo struct {
	Path              string    `json:"path"`
	Version           string    `json:"version"`
	CommitTime        time.Time `json:"commitTime"`
	IsLatest          bool      `json:"isLatest"`
	IsRedistributable bool      `json:"isRedistributable"`
	IsStandardLibrary bool      `json:"isStandardLibrary"`
	HasGoMod          bool      `json:"hasGoMod"`
	RepoURL           string    `json:"repoUrl"`
	Deprecated        bool      `json:"deprecated"`
	DeprecationReason string    `json:"deprecationReason"`
	Retracted         bool      `json:"retracted"`
	RetractionReason  string    `json:"retractionReason"`
}

// Module returns metadata for the module at the given module path.
func (c *Client) Module(ctx context.Context, path string, opts ...ModuleOptions) (*ModuleInfo, error) {
	o := first(opts)
	q := url.Values{}
	setIf(q, "version", o.Version)
	if o.Licenses {
		q.Set("licenses", "true")
	}
	if o.Readme {
		q.Set("readme", "true")
	}

	var info ModuleInfo
	if err := c.get(ctx, "/module/"+path, q, &info, path); err != nil {
		return nil, err
	}
	return &info, nil
}
