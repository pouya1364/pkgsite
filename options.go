package pkgsite

// PackageOptions controls optional fields in a Package request.
type PackageOptions struct {
	Module   string // disambiguate when the path matches multiple modules
	Version  string // specific version; defaults to latest
	GOOS     string
	GOARCH   string
	Doc      string // documentation format: text, html, md, markdown
	Examples bool   // include examples in documentation; requires Doc
	Imports  bool   // include the packages this one imports
	Licenses bool   // include license information
}

// ModuleOptions controls optional fields in a Module request.
type ModuleOptions struct {
	Version  string
	Licenses bool
	Readme   bool
}

// ListOptions are shared by paginated endpoints.
type ListOptions struct {
	Limit  int
	Token  string // page token from a previous response
	Filter string // Go expression; will be URL-encoded automatically
}

// SearchOptions controls a Search request.
type SearchOptions struct {
	Symbol string // if set, search for this symbol within matching packages
	ListOptions
}

// VersionsOptions controls a Versions request.
type VersionsOptions struct {
	ListOptions
}

// SymbolsOptions controls a Symbols request.
type SymbolsOptions struct {
	Module  string
	Version string
	GOOS    string
	GOARCH  string
	ListOptions
}

// ImportedByOptions controls an ImportedBy request.
type ImportedByOptions struct {
	Module  string
	Version string
	ListOptions
}

// VulnsOptions controls a Vulnerabilities request.
type VulnsOptions struct {
	Module  string
	Version string
	ListOptions
}
