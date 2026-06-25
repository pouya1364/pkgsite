package pkgsite

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/pouya1364/pkgsite/internal/httputil"
)

// PackageInfo holds metadata about a single Go package.
type PackageInfo struct {
	ModulePath        string    `json:"modulePath"`
	Version           string    `json:"version"`
	CommitTime        time.Time `json:"commitTime"`
	IsLatest          bool      `json:"isLatest"`
	IsStandardLibrary bool      `json:"isStandardLibrary"`
	GOOS              string    `json:"goos"`
	GOARCH            string    `json:"goarch"`
	Path              string    `json:"path"`
	Name              string    `json:"name"`
	Synopsis          string    `json:"synopsis"`
	IsRedistributable bool      `json:"isRedistributable"`
}

// Package returns metadata for the package at the given import path.
func (c *Client) Package(ctx context.Context, path string, opts ...PackageOptions) (*PackageInfo, error) {
	var o PackageOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	u, err := url.Parse(fmt.Sprintf("%s/package/%s", c.baseURL, path))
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
	if o.GOOS != "" {
		q.Set("goos", o.GOOS)
	}
	if o.GOARCH != "" {
		q.Set("goarch", o.GOARCH)
	}
	if o.Doc != "" {
		q.Set("doc", o.Doc)
	}
	if o.Examples {
		q.Set("examples", "true")
	}
	if o.Imports {
		q.Set("imports", "true")
	}
	if o.Licenses {
		q.Set("licenses", "true")
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	var info PackageInfo
	resp, err := httputil.Do(ctx, c.http, req, &info)
	if err != nil {
		return nil, c.convertError(err, resp, path)
	}
	return &info, nil
}
