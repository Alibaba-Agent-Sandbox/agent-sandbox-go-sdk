package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"syscall"
	"time"
)

func (c *Client) templateProfilePage(ctx context.Context, p controlRequest) (wireResponse, error) {
	var filters []map[string]string
	if tags := p.query.Get("resourceTags"); tags != "" {
		if err := json.Unmarshal([]byte(tags), &filters); err != nil {
			return wireResponse{}, err
		}
	}
	q := make(url.Values)
	for k, v := range p.query {
		q[k] = append([]string(nil), v...)
	}
	p.query = q
	limit := 20
	if s := q.Get("maxResults"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return wireResponse{}, errors.New("sandbox: maxResults must be positive")
		}
		limit = n
	}
	items := make([]any, 0)
	seen := map[string]bool{q.Get("nextToken"): true}
	for {
		q.Set("maxResults", strconv.Itoa(limit-len(items)))
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return r, err
		}
		raw, ok := r.Body["templates"].([]any)
		if !ok || len(raw) > limit-len(items) {
			return r, &ContractError{Action: p.action, Field: "templates"}
		}
		visible, err := c.visibleTemplates(ctx, p.path["teamId"], raw, filters)
		if err != nil {
			return r, err
		}
		items = append(items, visible...)
		token := stringField(r.Body, "nextToken")
		if token != "" && seen[token] {
			return r, &ContractError{Action: p.action, Field: "nextToken"}
		}
		if len(items) == limit || token == "" {
			r.Body["templates"] = items
			r.Body["maxResults"] = limit
			return r, nil
		}
		seen[token] = true
		q.Set("nextToken", token)
	}
}

func (c *Client) visibleTemplates(ctx context.Context, team string, rows []any, filters []map[string]string) ([]any, error) {
	out := make([]any, 0, len(rows))
	for _, raw := range rows {
		row := obj(raw)
		set, i, err := nativeMember(row)
		if err != nil {
			return nil, err
		}
		if set != nil {
			if i != 0 {
				continue
			}
			if len(filters) > 0 {
				set, err = c.nativeTemplateSet(ctx, team, row)
				if err != nil {
					return nil, err
				}
				if !set.allTags(filters) {
					continue
				}
			}
			_, _, tags, _ := profileTags(row)
			if tags == nil {
				tags = []any{}
			}
			row["name"], row["resourceTags"] = set.name, tags
		}
		out = append(out, row)
	}
	return out, nil
}

func matchesProfileTags(tags []any, filters []map[string]string) bool {
	for _, filter := range filters {
		if !slices.ContainsFunc(tags, func(v any) bool {
			tag := obj(v)
			for k, val := range filter {
				if tag[k] != val {
					return false
				}
			}
			return true
		}) {
			return false
		}
	}
	return true
}

// Only read-only requests can be re-issued. Context cancellation bounds both
// each request and the server-advertised Retry-After delay.
func (p controlRequest) profileRead(ctx context.Context, c *Client) (wireResponse, error) {
	if ctx == nil {
		return wireResponse{}, errors.New("sandbox: nil context")
	}
	if c.readTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.readTimeout)
		defer cancel()
	}
	for attempt := 1; ; attempt++ {
		r, err := p.physical(ctx, c)
		var api *APIError
		transient := transientProfileRead(err)
		if errors.As(err, &api) {
			transient = api.StatusCode == 429 || api.StatusCode == 502 || api.StatusCode == 503 || api.StatusCode == 504
		}
		if err == nil || attempt == 3 || ctx.Err() != nil || !transient {
			return r, err
		}
		delay := time.Duration(attempt) * time.Second
		after := ""
		if api != nil {
			after = api.Headers.Get("Retry-After")
		}
		if seconds, e := strconv.ParseInt(after, 10, 32); e == nil {
			delay = max(delay, time.Duration(seconds)*time.Second)
		} else if date, e := http.ParseTime(after); e == nil {
			delay = max(delay, time.Until(date))
		}
		if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) <= delay {
			return r, errors.Join(err, context.DeadlineExceeded)
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return r, ctx.Err()
		case <-timer.C:
		}
	}
}

func transientProfileRead(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return dns.Timeout() || dns.Temporary()
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNABORTED) || errors.Is(err, syscall.ENETUNREACH) ||
		errors.Is(err, syscall.EHOSTUNREACH) || errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ETIMEDOUT)
}
