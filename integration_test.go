//go:build integration

package pkgsite_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/pouya1364/pkgsite"
)

// integrationClient returns a real client, skipping the test unless the
// PKGSITE_INTEGRATION environment variable is set. These tests make live calls
// to https://pkg.go.dev and so are excluded from the default unit test run by
// the integration build tag.
func integrationClient(t *testing.T) *pkgsite.Client {
	t.Helper()
	if os.Getenv("PKGSITE_INTEGRATION") == "" {
		t.Skip("set PKGSITE_INTEGRATION=1 to run")
	}
	return pkgsite.NewClient()
}

func integrationContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestIntegrationPackage(t *testing.T) {
	c := integrationClient(t)
	pkg, err := c.Package(integrationContext(t), "golang.org/x/time/rate")
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Name != "rate" {
		t.Errorf("Name = %q, want %q", pkg.Name, "rate")
	}
	if pkg.Path != "golang.org/x/time/rate" {
		t.Errorf("Path = %q", pkg.Path)
	}
}

func TestIntegrationModule(t *testing.T) {
	c := integrationClient(t)
	mod, err := c.Module(integrationContext(t), "golang.org/x/time")
	if err != nil {
		t.Fatal(err)
	}
	if mod.Path != "golang.org/x/time" {
		t.Errorf("Path = %q, want %q", mod.Path, "golang.org/x/time")
	}
	if mod.Version == "" {
		t.Error("Version is empty")
	}
}

func TestIntegrationSearch(t *testing.T) {
	c := integrationClient(t)
	page, err := c.Search(integrationContext(t), "rate limiter", pkgsite.SearchOptions{
		ListOptions: pkgsite.ListOptions{Limit: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 {
		t.Fatal("search returned no results")
	}
	if page.Items[0].PackagePath == "" {
		t.Error("first result has an empty PackagePath")
	}
}

func TestIntegrationVersions(t *testing.T) {
	c := integrationClient(t)
	page, err := c.Versions(integrationContext(t), "golang.org/x/time", pkgsite.VersionsOptions{
		ListOptions: pkgsite.ListOptions{Limit: 5},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 {
		t.Fatal("versions returned no results")
	}
	for _, v := range page.Items {
		if v.Version == "" {
			t.Error("version entry has an empty Version")
		}
		if v.LatestVersion == "" {
			t.Error("version entry has an empty LatestVersion")
		}
	}
}

func TestIntegrationPackageOptionalFields(t *testing.T) {
	c := integrationClient(t)
	pkg, err := c.Package(integrationContext(t), "golang.org/x/time/rate", pkgsite.PackageOptions{
		Doc: "md", Imports: true, Licenses: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if pkg.Docs == "" {
		t.Error("Docs is empty")
	}
	if len(pkg.Imports) == 0 {
		t.Error("Imports is empty")
	}
	if len(pkg.Licenses) == 0 || len(pkg.Licenses[0].Types) == 0 {
		t.Errorf("Licenses = %+v", pkg.Licenses)
	}
}

func TestIntegrationSearchImportedByCounts(t *testing.T) {
	c := integrationClient(t)
	page, err := c.Search(integrationContext(t), "yaml", pkgsite.SearchOptions{
		ListOptions: pkgsite.ListOptions{Limit: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 || page.Items[0].ImportedByCounts.Packages == 0 {
		t.Errorf("first result = %+v, want a non-zero ImportedByCounts", page.Items)
	}
}

func TestIntegrationModulePackages(t *testing.T) {
	c := integrationClient(t)
	page, err := c.ModulePackages(integrationContext(t), "golang.org/x/time")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 || page.Items[0].Path == "" {
		t.Errorf("items = %+v", page.Items)
	}
}

func TestIntegrationSymbols(t *testing.T) {
	c := integrationClient(t)
	page, err := c.Symbols(integrationContext(t), "golang.org/x/time/rate")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 || page.Items[0].Name == "" || page.Items[0].Kind == "" {
		t.Errorf("items = %+v", page.Items)
	}
}

func TestIntegrationImportedBy(t *testing.T) {
	c := integrationClient(t)
	page, err := c.ImportedBy(integrationContext(t), "golang.org/x/time/rate")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 || page.Total == 0 {
		t.Errorf("page = %+v", page)
	}
}

func TestIntegrationVulnerabilities(t *testing.T) {
	c := integrationClient(t)
	page, err := c.Vulnerabilities(integrationContext(t), "github.com/gin-gonic/gin", pkgsite.VulnsOptions{Version: "v1.6.0"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) == 0 || page.Items[0].ID == "" || page.Items[0].FixedVersion == "" {
		t.Errorf("items = %+v", page.Items)
	}
}
