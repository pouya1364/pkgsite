package pkgsite

import (
	"iter"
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

// paginate ranges over every item across pages, starting at token. fetch
// requests the page for a given token. On the first error it yields the zero
// value with that error and stops; breaking out of the range stops cleanly.
// The returned sequence restarts from token each time it is ranged over.
func paginate[T any](token string, fetch func(token string) (*Page[T], error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		tok := token
		for {
			page, err := fetch(tok)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, v := range page.Items {
				if !yield(v, nil) {
					return
				}
			}
			if page.NextPageToken == "" {
				return
			}
			tok = page.NextPageToken
		}
	}
}
