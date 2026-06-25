// Package mock provides a test double for pkgsite.Client so consumers of the
// library can test their own code without making real HTTP calls.
//
// The real pkgsite.Client is a concrete type. To swap it for this mock, declare
// an interface in your own package listing the methods you use and accept that
// interface; both *pkgsite.Client and *mock.Client satisfy it.
package mock

import (
	"context"

	"github.com/pouya1364/pkgsite"
)

// Client is a test double for pkgsite.Client. Set the function fields to control
// what each method returns. A method whose function field is nil returns the
// zero value and a nil error.
type Client struct {
	PackageFn         func(ctx context.Context, path string, opts ...pkgsite.PackageOptions) (*pkgsite.PackageInfo, error)
	ModuleFn          func(ctx context.Context, path string, opts ...pkgsite.ModuleOptions) (*pkgsite.ModuleInfo, error)
	VersionsFn        func(ctx context.Context, path string, opts ...pkgsite.VersionsOptions) (*pkgsite.Page[pkgsite.ModuleVersion], error)
	ModulePackagesFn  func(ctx context.Context, path string, opts ...pkgsite.ListOptions) (*pkgsite.Page[pkgsite.ModulePackage], error)
	SearchFn          func(ctx context.Context, query string, opts ...pkgsite.SearchOptions) (*pkgsite.Page[pkgsite.SearchResult], error)
	SymbolsFn         func(ctx context.Context, path string, opts ...pkgsite.SymbolsOptions) (*pkgsite.Page[pkgsite.Symbol], error)
	ImportedByFn      func(ctx context.Context, path string, opts ...pkgsite.ImportedByOptions) (*pkgsite.Page[string], error)
	VulnerabilitiesFn func(ctx context.Context, path string, opts ...pkgsite.VulnsOptions) (*pkgsite.Page[pkgsite.Vulnerability], error)
}

func (m *Client) Package(ctx context.Context, path string, opts ...pkgsite.PackageOptions) (*pkgsite.PackageInfo, error) {
	if m.PackageFn != nil {
		return m.PackageFn(ctx, path, opts...)
	}
	return nil, nil
}

func (m *Client) Module(ctx context.Context, path string, opts ...pkgsite.ModuleOptions) (*pkgsite.ModuleInfo, error) {
	if m.ModuleFn != nil {
		return m.ModuleFn(ctx, path, opts...)
	}
	return nil, nil
}

func (m *Client) Versions(ctx context.Context, path string, opts ...pkgsite.VersionsOptions) (*pkgsite.Page[pkgsite.ModuleVersion], error) {
	if m.VersionsFn != nil {
		return m.VersionsFn(ctx, path, opts...)
	}
	return nil, nil
}

func (m *Client) ModulePackages(ctx context.Context, path string, opts ...pkgsite.ListOptions) (*pkgsite.Page[pkgsite.ModulePackage], error) {
	if m.ModulePackagesFn != nil {
		return m.ModulePackagesFn(ctx, path, opts...)
	}
	return nil, nil
}

func (m *Client) Search(ctx context.Context, query string, opts ...pkgsite.SearchOptions) (*pkgsite.Page[pkgsite.SearchResult], error) {
	if m.SearchFn != nil {
		return m.SearchFn(ctx, query, opts...)
	}
	return nil, nil
}

func (m *Client) Symbols(ctx context.Context, path string, opts ...pkgsite.SymbolsOptions) (*pkgsite.Page[pkgsite.Symbol], error) {
	if m.SymbolsFn != nil {
		return m.SymbolsFn(ctx, path, opts...)
	}
	return nil, nil
}

func (m *Client) ImportedBy(ctx context.Context, path string, opts ...pkgsite.ImportedByOptions) (*pkgsite.Page[string], error) {
	if m.ImportedByFn != nil {
		return m.ImportedByFn(ctx, path, opts...)
	}
	return nil, nil
}

func (m *Client) Vulnerabilities(ctx context.Context, path string, opts ...pkgsite.VulnsOptions) (*pkgsite.Page[pkgsite.Vulnerability], error) {
	if m.VulnerabilitiesFn != nil {
		return m.VulnerabilitiesFn(ctx, path, opts...)
	}
	return nil, nil
}
