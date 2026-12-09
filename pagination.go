package sandbox

import (
	"context"
	"fmt"
	"io"
	"net/url"
)

// PaginationError reports a pagination error. LastResult is the page the service returned.
type PaginationError struct {
	Action     string
	Reason     string
	LastResult any
}

func (e *PaginationError) Error() string {
	return fmt.Sprintf("sandbox: %s pagination: %s", e.Action, e.Reason)
}

// Pager reads pages in order and keeps the filters supplied at construction.
// NextPage returns io.EOF after the last page. A failed read keeps its cursor.
type Pager[T any] struct {
	client  *Client
	request controlRequest
	seen    map[string]bool
	done    bool
	turn    chan struct{}
}

func newPager[T any](c *Client, req controlRequest) *Pager[T] {
	return &Pager[T]{client: c, request: req, seen: map[string]bool{req.query.Get("nextToken"): true}, turn: make(chan struct{}, 1)}
}

func (p *Pager[T]) NextPage(ctx context.Context) (*T, error) {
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
	r, err := p.request.execute(ctx, p.client)
	if err != nil {
		return nil, err
	}
	page, err := decodeControl[T](r, "")
	if err != nil {
		return nil, err
	}
	fail := func(reason string) (*T, error) {
		p.done = true
		return page, &PaginationError{Action: p.request.action, Reason: reason, LastResult: page}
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
		p.done = true
		counters := r.Metadata.EnvelopeFields
		if number, _ := numberAsInt(counters["pageNumber"]); number == maxPreviewPageNumber {
			size, _ := numberAsInt(counters["pageSize"])
			total, _ := numberAsInt(counters["total"])
			if number*size < total {
				return fail(fmt.Sprintf("the service page limit (%d) was reached before all results were read", number))
			}
		}
	} else {
		p.seen[next] = true
		// The caller's filters are already frozen in request. Some transports retain their query map.
		q := make(url.Values, len(p.request.query))
		for k, vs := range p.request.query {
			q[k] = append([]string(nil), vs...)
		}
		q.Set("nextToken", next)
		p.request.query = q
	}
	return page, nil
}
