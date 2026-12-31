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
	"strings"
	"syscall"
	"time"
)

// Prefix searches use two native name ranges. Only default members from the
// abx_ range are exposed as managed templates under their public names.
const (
	ordinaryTemplateCursor = "tpl:ordinary:"
	managedTemplateCursor  = "tpl:managed:"
)

func templatePrefixParts(token string) (string, string) {
	// A native cursor resumes the ordinary range. Only managed has a phase-start marker.
	if cursor, ok := strings.CutPrefix(token, managedTemplateCursor); ok {
		return managedTemplateCursor, cursor
	}
	if cursor, ok := strings.CutPrefix(token, ordinaryTemplateCursor); ok && cursor != "" {
		return ordinaryTemplateCursor, cursor
	}
	return ordinaryTemplateCursor, token
}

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
	prefix := q.Get("prefix")
	phase := ""
	if prefix != "" {
		var cursor string
		phase, cursor = templatePrefixParts(q.Get("nextToken"))
		if cursor != "" {
			q.Set("nextToken", cursor)
		}
		if phase == managedTemplateCursor {
			q.Set("prefix", "abx_"+prefix)
			if cursor == "" {
				q.Del("nextToken")
			}
		}
	}
	r, err := p.profileRead(ctx, c)
	if err != nil {
		return r, err
	}
	raw, ok := r.Body["templates"].([]any)
	if !ok {
		return r, &ContractError{Action: p.action, Field: "templates"}
	}
	token := stringField(r.Body, "nextToken")
	visible, err := c.visibleTemplates(ctx, p.path["teamId"], raw, filters, phase, prefix)
	if err != nil {
		return r, err
	}
	if phase != "" && token != "" {
		r.Body["nextToken"] = phase + token
	} else if phase == ordinaryTemplateCursor {
		r.Body["nextToken"] = managedTemplateCursor
	}
	r.Body["templates"] = visible
	return r, nil
}

func (c *Client) visibleTemplates(ctx context.Context, team string, rows []any, filters []map[string]string, phase, prefix string) ([]any, error) {
	out := make([]any, 0, len(rows))
	for _, raw := range rows {
		row := obj(raw)
		if physicalProfileName.MatchString(stringField(row, "name")) && hasValidProfileTags(row) {
			hydrated, err := c.selectionCandidate(ctx, team, row, nil)
			if err != nil {
				var api *APIError
				if errors.As(err, &api) && api.StatusCode == http.StatusNotFound {
					continue
				}
				return nil, err
			}
			row = hydrated
		}
		// POP already validated the row. Display it as-is if it cannot be grouped.
		set, i, _ := nativeMember(row)
		if set != nil {
			if i != 0 || phase == ordinaryTemplateCursor || !strings.HasPrefix(set.name, prefix) {
				continue
			}
			if len(filters) > 0 {
				if err := set.discover(ctx, c, team, false, true); err != nil {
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
		} else if phase == managedTemplateCursor || !strings.HasPrefix(stringField(row, "name"), prefix) {
			continue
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
	var retryDeadline time.Time
	if !c.retriesSet && c.connection.RequestTimeout == nil && c.apiClient != nil && c.apiClient.matchesEndpoint(c.endpoint) {
		// Preserve HTTP phase timeouts on the initial attempt.
		retryDeadline = time.Now().Add(c.apiClient.retryWindow())
	} else if !c.retriesSet && c.readTimeout > 0 {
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
		if err == nil || c.retriesSet || attempt == 3 || ctx.Err() != nil || !transient {
			return r, p.receiptError(r, err)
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
		if !retryDeadline.IsZero() && time.Until(retryDeadline) <= delay {
			return r, p.receiptError(r, err)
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
		if attempt == 1 && !retryDeadline.IsZero() {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, retryDeadline)
			defer cancel()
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
