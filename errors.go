package pkgsite

import "fmt"

// APIError is returned when the API responds with a non-2xx status code
// that is not a known structured error (rate limit, ambiguous path, etc.).
type APIError struct {
	Code    int
	Message string
	Fixes   []string
}

func (e *APIError) Error() string {
	if len(e.Fixes) > 0 {
		return fmt.Sprintf("pkgsite: API error %d: %s (suggestion: %s)", e.Code, e.Message, e.Fixes[0])
	}
	return fmt.Sprintf("pkgsite: API error %d: %s", e.Code, e.Message)
}

// ErrAmbiguousPath is returned when a path could refer to more than one module.
// Retry the call with the Module option set to one of the Candidates.
type ErrAmbiguousPath struct {
	Path       string
	Candidates []string
}

func (e *ErrAmbiguousPath) Error() string {
	return fmt.Sprintf("pkgsite: path %q is ambiguous; candidates: %v", e.Path, e.Candidates)
}

// ErrRateLimit is returned when the API responds with HTTP 429.
type ErrRateLimit struct {
	RetryAfter int64 // Unix timestamp when the limit resets
}

func (e *ErrRateLimit) Error() string {
	return fmt.Sprintf("pkgsite: rate limit exceeded; retry after Unix timestamp %d", e.RetryAfter)
}
