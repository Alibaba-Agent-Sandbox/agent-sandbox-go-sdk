package sandbox

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// AvailableResourcePage contains physical entries with the gateway's original field names.
type AvailableResourcePage struct {
	Items            []map[string]any
	NextToken        *string
	ResponseMetadata ResponseMetadata
}

type ListAvailableTemplatesRequest struct {
	TeamID    string
	Limit     *int
	NextToken *string
}

type ListAvailableVolumesRequest struct {
	TeamID string
}

// ListAvailable reads one page of the Team Key physical template catalog.
func (s TemplateService) ListAvailable(ctx context.Context, req ListAvailableTemplatesRequest) (*AvailableResourcePage, error) {
	limit := 100
	if req.Limit != nil {
		limit = *req.Limit
	}
	if limit <= 0 {
		return nil, errors.New("sandbox: limit must be positive")
	}
	query := url.Values{"teamID": {req.TeamID}, "limit": {strconv.Itoa(limit)}}
	if req.NextToken != nil {
		query.Set("nextToken", *req.NextToken)
	}
	return s.c.availableResources(ctx, req.TeamID, "/templates", "templateID", query)
}

// ListAvailable reads the volumes visible to the Team Key.
func (s VolumeService) ListAvailable(ctx context.Context, req ListAvailableVolumesRequest) (*AvailableResourcePage, error) {
	return s.c.availableResources(ctx, req.TeamID, "/volumes", "volumeID", nil)
}

func (c *Client) availableResources(ctx context.Context, team, path, idField string, query url.Values) (*AvailableResourcePage, error) {
	c, ctx, cancel, err := c.controlContext(ctx)
	if err != nil {
		return nil, err
	}
	defer cancel()
	r, value, err := c.teamResourceHTTP(ctx, team, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	rows, ok := value.([]any)
	if r.Metadata.StatusCode != 200 || !ok {
		return nil, resourceContract(path, "items", r)
	}
	page := &AvailableResourcePage{Items: make([]map[string]any, 0, len(rows)), ResponseMetadata: r.Metadata}
	if r.nextTokenPresent {
		page.NextToken = Ptr(r.nextToken)
	}
	for _, row := range rows {
		m := obj(row)
		if stringField(m, idField) == "" {
			return nil, resourceContract(path, idField, r)
		}
		page.Items = append(page.Items, m)
	}
	return page, nil
}

func resourceContract(action, field string, r wireResponse) error {
	return &ContractError{Action: action, Field: field, StatusCode: r.Metadata.StatusCode, RequestID: r.Metadata.RequestID}
}

// teamResourceHTTP sends Team Key requests under the configured read retry budget.
func (c *Client) teamResourceHTTP(ctx context.Context, team, method, path string, query url.Values, body map[string]any) (wireResponse, any, error) {
	if ctx == nil {
		return wireResponse{}, nil, errors.New("sandbox: nil context")
	}
	if strings.TrimSpace(team) == "" || (c.apiKey != "" && team != c.keyTeam) {
		return wireResponse{}, nil, errors.New("sandbox: Team must match the configured credential")
	}
	if c.sandboxEndpoint == "" {
		return wireResponse{}, nil, &UnsupportedError{path, "a custom control origin requires SandboxEndpoint"}
	}
	key := c.apiKey
	if key == "" {
		var err error
		key, err = c.teamKey(ctx, team)
		if err != nil {
			return wireResponse{}, nil, err
		}
	}
	var data any
	send := func(current context.Context) (wireResponse, error) {
		req, _, err := c.request(current, method, c.sandboxEndpoint+path, query, body)
		if err != nil {
			return wireResponse{}, err
		}
		req.Header.Set("X-API-Key", key)
		var r wireResponse
		r, data, err = c.do(req)
		return r, err
	}
	var r wireResponse
	var err error
	if method == http.MethodGet {
		r, err = c.readAttempts(ctx, send)
	} else {
		r, err = send(ctx)
	}
	return r, data, err
}

func (c *Client) teamSnapshot(ctx context.Context, action string, p map[string]string, q url.Values, b map[string]any) (wireResponse, error) {
	team := p["teamId"]
	if team == "" {
		team = c.keyTeam
	}
	method, path := http.MethodGet, "/snapshots"
	query := url.Values{}
	var body map[string]any
	switch action {
	case "CreateSnapshot":
		if err := unsupportedFields(action, b, "sandboxId", "name"); err != nil {
			return wireResponse{}, err
		}
		id := stringField(b, "sandboxId")
		if id == "" || id == "." || id == ".." {
			return wireResponse{}, errors.New("sandbox: invalid sandbox ID")
		}
		method, path = http.MethodPost, "/sandboxes/"+escapeID(id)+"/snapshots"
		body = map[string]any{}
		if v, ok := b["name"]; ok {
			body["name"] = v
		}
	case "ListSnapshots":
		fields := map[string]string{"sandboxId": "sandboxID", "name": "name", "maxResults": "limit", "nextToken": "nextToken"}
		for field, values := range q {
			wire, ok := fields[field]
			if !ok {
				return wireResponse{}, &UnsupportedError{action, "unsupported Team Key query field " + field}
			}
			query[wire] = values
		}
	case "DeleteSnapshot":
		id := p["snapshotId"]
		if id == "" || id == "." || id == ".." {
			return wireResponse{}, errors.New("sandbox: invalid snapshot ID")
		}
		if err := c.checkListedSnapshot(ctx, team, id); err != nil {
			return wireResponse{}, err
		}
		method, path = http.MethodDelete, "/templates/"+escapeID(id)
	}
	r, data, err := c.teamResourceHTTP(ctx, team, method, path, query, body)
	if err != nil {
		return r, err
	}
	r.Body = map[string]any{}
	if r.Metadata.RequestID != "" {
		r.Body["requestId"] = r.Metadata.RequestID
	}
	snapshot := func(row any) (map[string]any, error) {
		m := obj(row)
		id := stringField(m, "snapshotID")
		if id == "" {
			return nil, resourceContract(action, "snapshotID", r)
		}
		delete(m, "snapshotID")
		m["snapshotId"] = id
		return m, nil
	}
	switch action {
	case "CreateSnapshot":
		if r.Metadata.StatusCode != 200 && r.Metadata.StatusCode != 201 {
			return r, resourceContract(action, "status", r)
		}
		r.Body["snapshot"], err = snapshot(data)
	case "ListSnapshots":
		items, ok := data.([]any)
		if r.Metadata.StatusCode != 200 || !ok {
			return r, resourceContract(action, "snapshots", r)
		}
		rows := make([]map[string]any, 0, len(items))
		for _, item := range items {
			m, e := snapshot(item)
			if e != nil {
				return r, e
			}
			rows = append(rows, m)
		}
		r.Body["snapshots"] = rows
		if r.nextTokenPresent {
			r.Body["nextToken"] = r.nextToken
		}
	case "DeleteSnapshot":
		if r.Metadata.StatusCode != 200 && r.Metadata.StatusCode != 204 {
			return r, resourceContract(action, "status", r)
		}
		if data != nil {
			m, ok := data.(map[string]any)
			if !ok {
				return r, resourceContract(action, "response", r)
			}
			for k, v := range m {
				r.Body[k] = v
			}
		}
	}
	return r, err
}

func (c *Client) checkListedSnapshot(ctx context.Context, team, id string) error {
	page, err := c.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: Ptr(team)})
	for err == nil {
		for _, row := range page.Snapshots {
			if row.SnapshotID == id {
				return nil
			}
		}
		page, err = page.NextPage(ctx)
	}
	if errors.Is(err, io.EOF) {
		return &UnsupportedError{"DeleteSnapshot", "snapshot ID was not found in this Team's snapshot list"}
	}
	return err
}
