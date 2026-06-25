package mock_test

import (
	"context"
	"errors"
	"testing"

	"github.com/pouya1364/pkgsite"
	"github.com/pouya1364/pkgsite/mock"
)

// packageLookup is the slice of the API a hypothetical consumer depends on. By
// coding against this interface instead of *pkgsite.Client directly, the
// consumer can substitute *mock.Client in tests.
type packageLookup interface {
	Package(ctx context.Context, path string, opts ...pkgsite.PackageOptions) (*pkgsite.PackageInfo, error)
}

// Both the real client and the mock satisfy the consumer's interface.
var (
	_ packageLookup = (*pkgsite.Client)(nil)
	_ packageLookup = (*mock.Client)(nil)
)

// fullClient lists every method, so this compile-time assertion fails if the
// mock ever drifts from the real client's signatures.
type fullClient interface {
	Package(ctx context.Context, path string, opts ...pkgsite.PackageOptions) (*pkgsite.PackageInfo, error)
	Module(ctx context.Context, path string, opts ...pkgsite.ModuleOptions) (*pkgsite.ModuleInfo, error)
	Versions(ctx context.Context, path string, opts ...pkgsite.VersionsOptions) (*pkgsite.Page[pkgsite.ModuleVersion], error)
	ModulePackages(ctx context.Context, path string, opts ...pkgsite.ListOptions) (*pkgsite.Page[pkgsite.ModulePackage], error)
	Search(ctx context.Context, query string, opts ...pkgsite.SearchOptions) (*pkgsite.Page[pkgsite.SearchResult], error)
	Symbols(ctx context.Context, path string, opts ...pkgsite.SymbolsOptions) (*pkgsite.Page[pkgsite.Symbol], error)
	ImportedBy(ctx context.Context, path string, opts ...pkgsite.ImportedByOptions) (*pkgsite.Page[string], error)
	Vulnerabilities(ctx context.Context, path string, opts ...pkgsite.VulnsOptions) (*pkgsite.Page[pkgsite.Vulnerability], error)
}

var (
	_ fullClient = (*pkgsite.Client)(nil)
	_ fullClient = (*mock.Client)(nil)
)

// synopsisOf is the consumer's own code under test.
func synopsisOf(ctx context.Context, c packageLookup, path string) (string, error) {
	pkg, err := c.Package(ctx, path)
	if err != nil {
		return "", err
	}
	return pkg.Synopsis, nil
}

func TestConsumerWithMockSuccess(t *testing.T) {
	c := &mock.Client{
		PackageFn: func(ctx context.Context, path string, opts ...pkgsite.PackageOptions) (*pkgsite.PackageInfo, error) {
			if path != "golang.org/x/time/rate" {
				t.Errorf("unexpected path %q", path)
			}
			return &pkgsite.PackageInfo{Name: "rate", Synopsis: "Package rate provides a rate limiter."}, nil
		},
	}

	got, err := synopsisOf(context.Background(), c, "golang.org/x/time/rate")
	if err != nil {
		t.Fatalf("synopsisOf: %v", err)
	}
	if got != "Package rate provides a rate limiter." {
		t.Errorf("synopsis = %q", got)
	}
}

func TestConsumerWithMockError(t *testing.T) {
	want := &pkgsite.ErrAmbiguousPath{Path: "a/b/c", Candidates: []string{"a/b", "a"}}
	c := &mock.Client{
		PackageFn: func(ctx context.Context, path string, opts ...pkgsite.PackageOptions) (*pkgsite.PackageInfo, error) {
			return nil, want
		},
	}

	_, err := synopsisOf(context.Background(), c, "a/b/c")
	var amb *pkgsite.ErrAmbiguousPath
	if !errors.As(err, &amb) {
		t.Fatalf("got %T (%v), want *pkgsite.ErrAmbiguousPath", err, err)
	}
	if amb.Path != "a/b/c" {
		t.Errorf("Path = %q", amb.Path)
	}
}

// An unset function field returns the zero value with no error.
func TestMockZeroValue(t *testing.T) {
	c := &mock.Client{}
	pkg, err := c.Package(context.Background(), "anything")
	if err != nil || pkg != nil {
		t.Errorf("zero-value mock returned (%v, %v), want (nil, nil)", pkg, err)
	}
}
