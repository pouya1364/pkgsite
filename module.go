package pkgsite

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/pouya1364/pkgsite/internal/httputil"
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
}

// Module returns metadata for the module at the given module path.
func (c *Client) Module(ctx context.Context, path string, opts ...ModuleOptions) (*ModuleInfo, error) {
	var o ModuleOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/module/%s", c.baseURL, path))
	if err != nil {
		return nil, err
	}

	q := u.Query()
	if o.Version != "" {
		q.Set("version", o.Version)
	}
	if o.Licenses {
		q.Set("licenses", "true")
	}
	if o.Readme {
		q.Set("readme", "true")
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var info ModuleInfo
	resp, err := httputil.Do(ctx, c.http, req, &info)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &info, nil
}
