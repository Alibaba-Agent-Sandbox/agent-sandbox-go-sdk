package sandbox

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// PaginationError reports a malformed page. LastResult is the page the service returned.
type PaginationError struct {
	RequestID  string
	Action     string
	Reason     string
	LastResult any
}

func (e *PaginationError) Error() string {
	return fmt.Sprintf("sandbox: %s pagination: %s", e.Action, e.Reason)
}

type pageContinuation[T any] struct {
	cursor *pager[T]
}

// NextPage reads the next service page using the original filters. An optional
// header override applies to this request only. It returns io.EOF after the last
// page. A failed transport request can be retried with the same page.
func (p pageContinuation[T]) NextPage(ctx context.Context, headers ...http.Header) (*T, error) {
	if p.cursor == nil {
		return nil, io.EOF
	}
	return p.cursor.nextPage(ctx, headers...)
}

func (p *pageContinuation[T]) attachPager(cursor *pager[T]) {
	p.cursor = cursor
}

type pager[T any] struct {
	client  *Client
	request controlRequest
	seen    map[any]bool // string cursors and numeric domain pages are independent
	done    bool
	turn    chan struct{}
}

func newPager[T any](c *Client, req controlRequest) *pager[T] {
	seen := map[any]bool{}
	if req.query.Has("nextToken") {
		seen[req.query.Get("nextToken")] = true
	} else if req.action == "ListCustomDomains" && req.query.Has("pageNumber") {
		number, _ := strconv.Atoi(req.query.Get("pageNumber"))
		seen[number] = true
	}
	return &pager[T]{client: c, request: req, seen: seen, turn: make(chan struct{}, 1)}
}

func (p *pager[T]) nextPage(ctx context.Context, headers ...http.Header) (*T, error) {
	if ctx == nil {
		return nil, fmt.Errorf("sandbox: nil context")
	}
	select {
	case p.turn <- struct{}{}:
		defer func() { <-p.turn }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if p.done {
		return nil, io.EOF
	}
	client := p.client
	if len(headers) > 1 {
		return nil, fmt.Errorf("sandbox: at most one set of page headers is accepted")
	}
	if len(headers) == 1 {
		var err error
		client, err = client.WithAPIHeaders(headers[0])
		if err != nil {
			return nil, err
		}
	}
	r, err := p.request.execute(ctx, client)
	if err != nil {
		return nil, err
	}
	page, err := decodeControl[T](r, "")
	if err != nil {
		return nil, err
	}
	// Decode a fresh copy for each page so changes by the caller cannot alter
	// the filters or cursor used by subsequent requests.
	switch v := any(page).(type) {
	case *SandboxPage:
		if err := json.Unmarshal(p.request.listQueryJSON, &v.Query); err != nil {
			return nil, err
		}
	case *SnapshotPage:
		if err := json.Unmarshal(p.request.listQueryJSON, &v.Query); err != nil {
			return nil, err
		}
	}
	any(page).(interface{ attachPager(*pager[T]) }).attachPager(p)
	if p.request.templatePrefix != "" {
		templates := any(page).(*TemplatePage)
		templates.Templates = slices.DeleteFunc(templates.Templates, func(item TemplateInfo) bool {
			return !strings.HasPrefix(pointerValue(item.Name), p.request.templatePrefix)
		})
	}
	fail := func(reason string) (*T, error) {
		p.done = true
		return page, &PaginationError{Action: p.request.action, Reason: reason, LastResult: page, RequestID: r.Metadata.RequestID}
	}
	if _, ok := r.Body[controlRoutes[p.request.action].items].([]any); !ok {
		return fail("missing item list")
	}
	next := ""
	if token := r.Body["nextToken"]; token != nil {
		var valid bool
		if next, valid = token.(string); !valid {
			return fail("non-string cursor")
		}
	}
	if next != "" && p.seen[next] {
		return fail("repeated cursor")
	}
	if next == "" {
		if domains, ok := any(page).(*CustomDomainPage); ok {
			number, size, total := domains.PageNumber, domains.PageSize, domains.Total
			if number != nil && size != nil && total != nil && *number > 0 && *size > 0 &&
				*total > 0 && int64(*number) <= (*total-1)/int64(*size) {
				if p.seen[*number+1] {
					return fail("repeated domain page")
				}
				p.seen[*number+1] = true
				q := make(url.Values, len(p.request.query))
				for name, values := range p.request.query {
					q[name] = append([]string(nil), values...)
				}
				q.Set("pageNumber", strconv.Itoa(*number+1))
				q.Set("pageSize", strconv.Itoa(*size))
				q.Del("nextToken")
				q.Del("maxResults")
				p.request.query = q
				return page, nil
			}
			if domains.HasMore != nil && *domains.HasMore {
				return fail("service reported more domains without a usable next page")
			}
		}
		p.done = true
	} else {
		p.seen[next] = true
		// The caller's filters are already frozen in request. Some transports retain their query map.
		q := make(url.Values, len(p.request.query))
		for k, vs := range p.request.query {
			q[k] = append([]string(nil), vs...)
		}
		q.Set("nextToken", next)
		if p.request.action == "ListCustomDomains" {
			q.Del("pageNumber")
			q.Del("pageSize")
		}
		p.request.query = q
	}
	return page, nil
}
