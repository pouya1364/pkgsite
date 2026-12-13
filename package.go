package pkgsite

import (
	"context"
	"net/url"
	"time"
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
	o := first(opts)
	q := url.Values{}
	setIf(q, "module", o.Module)
	setIf(q, "version", o.Version)
	setIf(q, "goos", o.GOOS)
	setIf(q, "goarch", o.GOARCH)
	setIf(q, "doc", o.Doc)
	if o.Examples {
		q.Set("examples", "true")
	}
	if o.Imports {
		q.Set("imports", "true")
	}
	if o.Licenses {
		q.Set("licenses", "true")
	}

	var info PackageInfo
	if err := c.get(ctx, "/package/"+path, q, &info, path); err != nil {
		return nil, err
	}
	return &info, nil
}
