package bitbucket

import (
	"context"
	"net/url"
	"strconv"
)

// Page is a paginated Bitbucket collection. Cloud uses next cursors; Data
// Center uses start/nextPageStart offsets.
type Page[T any] struct {
	Values        []T    `json:"values"`
	Next          string `json:"next"`
	Page          int    `json:"page"`
	Pagelen       int    `json:"pagelen"`
	Size          int    `json:"size"`
	IsLastPage    bool   `json:"isLastPage"`
	NextPageStart *int   `json:"nextPageStart"`
}

const (
	// defaultPageSize is the page size requested when the caller does not
	// impose a lower limit.
	defaultPageSize = 100
	// maxPages guards against a server that never signals the end.
	maxPages = 1000
)

func cloneValues(src url.Values) url.Values {
	out := url.Values{}
	for key, values := range src {
		out[key] = append([]string(nil), values...)
	}
	return out
}

// GetAll follows pagination until limit items are collected (0 means all) or
// the collection ends.
func GetAll[T any](ctx context.Context, c *Client, path string, q url.Values, limit int) ([]T, error) {
	var out []T
	nextURL := ""
	start := -1

	for pageNo := 0; pageNo < maxPages; pageNo++ {
		requestPath := path
		var query url.Values
		if nextURL != "" {
			// Cloud next URLs are absolute and already carry their query
			// parameters; adding ours would be both redundant and, if the URL
			// is fetched verbatim, wrong.
			requestPath = nextURL
		} else {
			query = cloneValues(q)
			if start >= 0 {
				query.Set("start", strconv.Itoa(start))
			}
			pageSize := defaultPageSize
			if limit > 0 {
				remaining := limit - len(out)
				if remaining <= 0 {
					break
				}
				if remaining < pageSize {
					pageSize = remaining
				}
			}
			if c.IsCloud() {
				query.Set("pagelen", strconv.Itoa(pageSize))
			} else {
				query.Set("limit", strconv.Itoa(pageSize))
			}
		}

		var page Page[T]
		if err := c.Get(ctx, requestPath, query, &page); err != nil {
			return nil, err
		}
		out = append(out, page.Values...)
		if limit > 0 && len(out) >= limit {
			return out[:limit], nil
		}
		if page.Next != "" {
			nextURL = page.Next
			start = -1
			continue
		}
		if !c.IsCloud() && !page.IsLastPage && page.NextPageStart != nil {
			nextURL = ""
			start = *page.NextPageStart
			continue
		}
		break
	}
	return out, nil
}

// ListWorkspaces lists workspaces the authenticated user belongs to.
func (c *Client) ListWorkspaces(ctx context.Context, limit int) ([]Workspace, error) {
	if !c.IsCloud() {
		return nil, unsupported("workspace list")
	}
	return GetAll[Workspace](ctx, c, "/workspaces", nil, limit)
}
