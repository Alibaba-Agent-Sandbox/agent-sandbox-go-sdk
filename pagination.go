package sandbox

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// PaginationError reports a pagination error. LastResult contains the returned
// page for public lists and is nil for private credential lookups.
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
	token := req.query.Get("nextToken")
	if req.action == "ListTemplates" && req.query.Get("prefix") != "" && token != "" {
		phase, cursor := templatePrefixParts(token)
		token = phase + cursor
	}
	seen := map[any]bool{}
	if req.query.Has("nextToken") {
		seen[token] = true
	} else if page := req.query.Get("pageNumber"); page != "" {
		if req.action == "ListCustomDomains" {
			number, _ := strconv.Atoi(page)
			seen[number] = true
		} else {
			seen[page] = true
		}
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
	r, err := p.executeListPage(ctx, client)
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
		if source := p.request.templateSource; source != nil && source.memberIDs != nil && !source.exact {
			for i, row := range r.Body["sandboxes"].([]any) {
				item := &v.Sandboxes[i]
				raw := obj(row)
				item.ExtraFields["templateID"] = raw["templateId"]
				if name, ok := raw["templateName"]; ok {
					item.ExtraFields["templateName"] = name
				}
				item.TemplateID = Ptr(source.id)
				item.TemplateName = Some(source.name)
			}
		}
		if err := json.Unmarshal(p.request.listQueryJSON, &v.Query); err != nil {
			return nil, err
		}
		if p.request.query.Has("templateName") {
			v.Query.TemplateName = Ptr(p.request.query.Get("templateName"))
		}
	case *SnapshotPage:
		if err := json.Unmarshal(p.request.listQueryJSON, &v.Query); err != nil {
			return nil, err
		}
	}
	any(page).(interface{ attachPager(*pager[T]) }).attachPager(p)
	fail := func(reason string) (*T, error) {
		p.done = true
		failure := &PaginationError{Action: p.request.action, Reason: reason, RequestID: r.Metadata.RequestID}
		// A sandbox operation can fail while looking up credentials. Only
		// the caller's own resource page belongs on the exported error.
		switch any(page).(type) {
		case *apiKeyPage, *teamPage:
		default:
			failure.LastResult = page
		}
		return page, failure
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
	if req := p.request; next != "" && req.templateAnchor != "" && req.query.Has("templateName") {
		// Keep the resolved physical ID when another program resumes by token.
		fields := []string{req.path["teamId"], req.query.Get("templateName"), req.templateAnchor, "pop", next}
		raw, err := json.Marshal(fields)
		if err != nil {
			return fail("invalid template continuation")
		}
		any(page).(*SandboxPage).NextToken = Ptr(templateNameCursor + base64.RawURLEncoding.EncodeToString(raw))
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
		q.Del("pageNumber")
		if p.request.action == "ListCustomDomains" {
			q.Del("pageSize")
		}
		q.Set("nextToken", next)
		p.request.query = q
	}
	return page, nil
}

const templateNameCursor = "asbx-name-v1."

func (p *controlRequest) restoreTemplateCursor() error {
	token, ok := strings.CutPrefix(p.query.Get("nextToken"), templateNameCursor)
	if !ok {
		return nil
	}
	encoded, err := base64.RawURLEncoding.DecodeString(token)
	var parts []string
	if err != nil || json.Unmarshal(encoded, &parts) != nil || len(parts) != 5 ||
		parts[0] == "" || parts[1] == "" || parts[2] == "" || parts[3] != "pop" || parts[4] == "" {
		return nil // Native service cursors can share the prefix.
	}
	if parts[0] != p.path["teamId"] || parts[1] != p.query.Get("templateName") {
		return &ControlValidationError{p.action, "request", "$.query.nextToken"}
	}
	p.templateAnchor = parts[2]
	p.query.Set("nextToken", parts[4])
	return nil
}
