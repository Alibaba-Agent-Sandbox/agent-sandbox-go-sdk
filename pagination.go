package sandbox

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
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
	seen    map[string]bool
	done    bool
	turn    chan struct{}
}

func newPager[T any](c *Client, req controlRequest) *pager[T] {
	return &pager[T]{client: c, request: req, seen: map[string]bool{req.query.Get("nextToken"): true}, turn: make(chan struct{}, 1)}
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
	if p.request.verifyTemplateCursor {
		team, id := p.request.path["teamId"], p.request.query.Get("templateId")
		result, err := client.Template.GetInfo(ctx, GetTemplateRequest{TeamID: team, TemplateID: id})
		if err != nil {
			return nil, err
		}
		item := result.Template
		if item.TemplateID != id || pointerValue(item.Name) != p.request.templateName || item.TeamID != nil && *item.TeamID != team || pointerValue(item.TemplateType) == "layer" {
			return nil, &ContractError{Action: "GetTemplate", Field: "$.template", RequestID: result.ResponseMetadata.RequestID, StatusCode: result.ResponseMetadata.StatusCode}
		}
		p.request.verifyTemplateCursor = false
	}
	if p.request.templateName != "" && !p.request.query.Has("templateId") {
		id, err := client.resolveSandboxListName(ctx, p.request.path["teamId"], p.request.templateName)
		if err != nil {
			return nil, err
		}
		p.request.query.Set("templateId", id)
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
		if p.request.templateName != "" {
			v.Query.TemplateName = Ptr(p.request.templateName)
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
	if req := p.request; next != "" && req.templateName != "" && req.query.Has("templateId") {
		// Keep the resolved physical ID when another program resumes by token.
		fields := []string{req.path["teamId"], req.templateName, req.query.Get("templateId"), req.nameCursorRoute(), next}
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
				expected := p.request.query.Get("pageNumber")
				if expected == "" {
					expected = "1"
				}
				if strconv.Itoa(*number) != expected {
					return fail("unexpected domain page number")
				}
				q := make(url.Values, len(p.request.query))
				for name, values := range p.request.query {
					q[name] = append([]string(nil), values...)
				}
				q.Set("pageNumber", strconv.Itoa(*number+1))
				q.Set("pageSize", strconv.Itoa(*size))
				q.Del("nextToken")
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
		p.request.query = q
	}
	return page, nil
}

// Resolve once per pager. The public Template list already applies the
// edition's naming rules. Check all pages to distinguish one exact name from two.
func (c *Client) resolveSandboxListName(ctx context.Context, team, name string) (string, error) {
	page, err := c.Template.List(ctx, ListTemplatesRequest{TeamID: team, Prefix: Ptr(name), MaxResults: Ptr(int32(100))})
	var id string
	for err == nil {
		for _, item := range page.Templates {
			if pointerValue(item.Name) != name || pointerValue(item.TemplateType) == "layer" {
				continue
			}
			if item.TemplateID == "" || (item.TeamID != nil && *item.TeamID != team) {
				return "", &ContractError{Action: "ListTemplates", Field: "$.templates", StatusCode: page.ResponseMetadata.StatusCode, RequestID: page.ResponseMetadata.RequestID}
			}
			if id != "" && id != item.TemplateID {
				return "", errors.New("sandbox: template name matches multiple ordinary templates in this Team")
			}
			id = item.TemplateID
		}
		page, err = page.NextPage(ctx)
	}
	if !errors.Is(err, io.EOF) {
		return "", err
	}
	if id == "" {
		return "", errors.New("sandbox: no ordinary template in this Team matches the template name")
	}
	return id, nil
}

const templateNameCursor = "asbx-name-v1."

func (p controlRequest) nameCursorRoute() string {
	return "pop"
}

func (p *controlRequest) restoreTemplateCursor() error {
	token, ok := strings.CutPrefix(p.query.Get("nextToken"), templateNameCursor)
	if !ok {
		return nil
	}
	encoded, err := base64.RawURLEncoding.DecodeString(token)
	var parts []string
	if err != nil || json.Unmarshal(encoded, &parts) != nil || len(parts) != 5 || p.templateName == "" ||
		parts[0] != p.path["teamId"] || parts[1] != p.templateName || parts[2] == "" || parts[3] != p.nameCursorRoute() || parts[4] == "" {
		return &ControlValidationError{p.action, "request", "$.query.nextToken"}
	}
	p.verifyTemplateCursor = true
	p.query.Set("templateId", parts[2])
	p.query.Set("nextToken", parts[4])
	return nil
}
