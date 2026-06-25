package pkgsite

import (
	"net/url"
	"strconv"
)

// setListOptions applies the pagination and filter fields shared by every
// paginated endpoint. Filter is set as a plain value; url.Values.Encode then
// percent-encodes it, which is what the API expects for filter expressions.
func setListOptions(q url.Values, o ListOptions) {
	if o.Limit > 0 {
		q.Set("limit", strconv.Itoa(o.Limit))
	}
	if o.Token != "" {
		q.Set("token", o.Token)
	}
	if o.Filter != "" {
		q.Set("filter", o.Filter)
	}
}

// Page holds one page of results from a paginated endpoint.
type Page[T any] struct {
	Items         []T
	Total         int
	NextPageToken string
}

// HasMore reports whether there is at least one more page after this one.
func (p Page[T]) HasMore() bool {
	return p.NextPageToken != ""
}
