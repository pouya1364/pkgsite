package pkgsite

import "testing"

func TestAPIErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  *APIError
		want string
	}{
		{
			name: "without fixes",
			err:  &APIError{Code: 404, Message: "not found"},
			want: "pkgsite: API error 404: not found",
		},
		{
			// Only the first fix is surfaced in the message; the rest stay
			// available on the struct for callers that inspect it.
			name: "with fixes",
			err:  &APIError{Code: 400, Message: "bad request", Fixes: []string{"set module", "check path"}},
			want: "pkgsite: API error 400: bad request (suggestion: set module)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestErrAmbiguousPathError(t *testing.T) {
	err := &ErrAmbiguousPath{Path: "a/b/c", Candidates: []string{"a/b", "a"}}
	want := `pkgsite: path "a/b/c" is ambiguous; candidates: [a/b a]`
	if got := err.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestErrRateLimitError(t *testing.T) {
	err := &ErrRateLimit{RetryAfter: 1716240000}
	want := "pkgsite: rate limit exceeded; retry after Unix timestamp 1716240000"
	if got := err.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
