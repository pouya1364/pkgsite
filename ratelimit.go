package pkgsite

import (
	"net/http"
	"strconv"
)

// RateLimit holds the rate limit state read from the API response headers.
// It is zero-valued when the response did not include rate limit headers.
type RateLimit struct {
	Limit     int
	Remaining int
	Reset     int64 // Unix timestamp
}

func rateLimitFromHeaders(h http.Header) RateLimit {
	return RateLimit{
		Limit:     headerInt(h, "X-RateLimit-Limit"),
		Remaining: headerInt(h, "X-RateLimit-Remaining"),
		Reset:     headerInt64(h, "X-RateLimit-Reset"),
	}
}

func headerInt(h http.Header, key string) int {
	v, _ := strconv.Atoi(h.Get(key))
	return v
}

func headerInt64(h http.Header, key string) int64 {
	v, _ := strconv.ParseInt(h.Get(key), 10, 64)
	return v
}
