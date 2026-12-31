package sandbox

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// These methods read the regional Team Key catalog. Template tags identify
// builds; POP resource tags and the current template build state have different APIs.
type TemplateExistsRequest struct {
	TeamID, Name string
}
type TemplateAliasExistsRequest struct {
	TeamID, Alias string
}
type GetTemplateTagsRequest struct {
	TeamID, TemplateID string
}
type GetTemplateBuildStatusRequest struct {
	TeamID, TemplateID, BuildID string
	LogsOffset                  *int
}

type TemplateTagsResult struct {
	Items            []map[string]any
	ResponseMetadata ResponseMetadata
}

type TemplateBuildStatusResult struct {
	controlResultFields `json:"-"`
	TemplateID          string                   `json:"templateID"`
	BuildID             string                   `json:"buildID"`
	Status              string                   `json:"status"`
	Logs                []string                 `json:"logs"`
	LogEntries          []map[string]any         `json:"logEntries"`
	Reason              Optional[map[string]any] `json:"reason,omitzero"`
}

func (s TemplateService) catalogRequest(ctx context.Context, team, method, path string, query url.Values, body map[string]any) (wireResponse, any, error) {
	c, ctx, cancel, err := s.c.controlContext(ctx)
	if err != nil {
		return wireResponse{}, nil, err
	}
	defer cancel()
	return c.teamResourceHTTP(ctx, team, method, path, query, body)
}

// Exists probes the regional alias endpoint and, on 404 with RAM credentials,
// also checks SDK-managed multi-size templates. As in E2B, a 403 from the alias
// lookup means the alias exists but its owner is inaccessible.
func (s TemplateService) Exists(ctx context.Context, req TemplateExistsRequest) (bool, error) {
	if req.Name == "" {
		return false, errors.New("sandbox: empty path field name")
	}
	c, ctx, cancel, err := s.c.controlContext(ctx)
	if err != nil {
		return false, err
	}
	defer cancel()
	r, data, err := c.teamResourceHTTP(ctx, req.TeamID, http.MethodGet, "/templates/aliases/"+escapeID(req.Name), nil, nil)
	if err != nil {
		switch r.Metadata.StatusCode {
		case http.StatusNotFound:
			if c.useTeamKeyResources {
				return false, nil
			}
			seed, lookupErr := c.lookupNativeName(ctx, req.TeamID, req.Name, true, false)
			if lookupErr != nil {
				var api *APIError
				if unsignedCredentialFailure(lookupErr) || errors.As(lookupErr, &api) && (api.StatusCode == http.StatusBadRequest || api.StatusCode == http.StatusUnauthorized || api.StatusCode == http.StatusForbidden) {
					return false, nil
				}
				return false, lookupErr
			}
			return seed != nil, nil
		case http.StatusForbidden:
			return true, nil
		}
		return false, err
	}
	if r.Metadata.StatusCode != http.StatusOK || stringField(obj(data), "templateID") == "" {
		return false, resourceContract("TemplateExists", "templateID", r)
	}
	return true, nil
}

// AliasExists is the E2B alias for Exists.
func (s TemplateService) AliasExists(ctx context.Context, req TemplateAliasExistsRequest) (bool, error) {
	return s.Exists(ctx, TemplateExistsRequest{TeamID: req.TeamID, Name: req.Alias})
}

// GetTags reads the builds and creation times associated with the template's tags.
func (s TemplateService) GetTags(ctx context.Context, req GetTemplateTagsRequest) (*TemplateTagsResult, error) {
	path := "/templates/" + escapeID(req.TemplateID) + "/tags"
	r, data, err := s.catalogRequest(ctx, req.TeamID, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, err
	}
	items, ok := data.([]any)
	if r.Metadata.StatusCode != http.StatusOK || !ok {
		return nil, resourceContract("GetTemplateTags", "items", r)
	}
	out := &TemplateTagsResult{Items: make([]map[string]any, 0, len(items)), ResponseMetadata: r.Metadata}
	for _, item := range items {
		tag, ok := item.(map[string]any)
		if !ok {
			return nil, resourceContract("GetTemplateTags", "tag", r)
		}
		for _, field := range []string{"tag", "buildID", "createdAt"} {
			if _, ok := tag[field].(string); !ok {
				return nil, resourceContract("GetTemplateTags", field, r)
			}
		}
		out.Items = append(out.Items, tag)
	}
	return out, nil
}

// GetBuildStatus retrieves the named build's status and logs. A nil LogsOffset
// leaves the gateway's default unchanged; a pointer to zero sends logsOffset=0.
func (s TemplateService) GetBuildStatus(ctx context.Context, req GetTemplateBuildStatusRequest) (*TemplateBuildStatusResult, error) {
	query := url.Values{}
	if req.LogsOffset != nil {
		query.Set("logsOffset", strconv.Itoa(*req.LogsOffset))
	}
	path := "/templates/" + escapeID(req.TemplateID) + "/builds/" + escapeID(req.BuildID) + "/status"
	r, data, err := s.catalogRequest(ctx, req.TeamID, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	row, ok := data.(map[string]any)
	if r.Metadata.StatusCode != http.StatusOK || !ok {
		return nil, resourceContract("GetTemplateBuildStatus", "response", r)
	}
	r.Body = row
	for _, key := range []string{"templateID", "buildID", "status"} {
		if value, ok := row[key].(string); !ok || (key != "status" && value == "") {
			return nil, resourceContract("GetTemplateBuildStatus", key, r)
		}
	}
	if !containsOnly[string](row["logs"]) {
		return nil, resourceContract("GetTemplateBuildStatus", "logs", r)
	}
	if !containsOnly[map[string]any](row["logEntries"]) {
		return nil, resourceContract("GetTemplateBuildStatus", "logEntries", r)
	}
	out, err := decodeControl[TemplateBuildStatusResult](r, "")
	if err != nil {
		return nil, resourceContract("GetTemplateBuildStatus", "response", r)
	}
	return out, nil
}

// encoding/json accepts null in a []string by decoding it as an empty string.
// Verify each response item before projecting a list into a Go value.
func containsOnly[T any](value any) bool {
	items, ok := value.([]any)
	if !ok {
		return false
	}
	for _, item := range items {
		if _, ok := item.(T); !ok {
			return false
		}
	}
	return true
}

type AssignTemplateTagsRequest struct {
	TeamID, TargetName string
	Tags               []string
}

type RemoveTemplateTagsRequest struct {
	TeamID, Name string
	Tags         []string
}

type AssignedTemplateTags struct {
	controlResultFields `json:"-"`
	BuildID             string   `json:"buildID"`
	Tags                []string `json:"tags"`
}

// AssignTags submits a single POST for all tags, preserving their order. The
// gateway returns the build ID and assigned tags.
func (s TemplateService) AssignTags(ctx context.Context, req AssignTemplateTagsRequest) (*AssignedTemplateTags, error) {
	r, data, err := s.catalogRequest(ctx, req.TeamID, http.MethodPost, "/templates/tags", nil, map[string]any{"target": req.TargetName, "tags": req.Tags})
	if err != nil {
		return nil, err
	}
	r.Body = obj(data)
	_, hasBuildID := r.Body["buildID"].(string)
	if r.Metadata.StatusCode != http.StatusCreated || !hasBuildID || !containsOnly[string](r.Body["tags"]) {
		return nil, resourceContract("AssignTemplateTags", "response", r)
	}
	result, err := decodeControl[AssignedTemplateTags](r, "")
	if err != nil {
		return nil, resourceContract("AssignTemplateTags", "response", r)
	}
	return result, nil
}

// RemoveTags submits a single DELETE for the supplied tags and returns the acknowledgement.
func (s TemplateService) RemoveTags(ctx context.Context, req RemoveTemplateTagsRequest) (*OperationSuccessResult, error) {
	r, data, err := s.catalogRequest(ctx, req.TeamID, http.MethodDelete, "/templates/tags", nil, map[string]any{"name": req.Name, "tags": req.Tags})
	if err != nil {
		return nil, err
	}
	if r.Metadata.StatusCode != http.StatusNoContent {
		return nil, resourceContract("RemoveTemplateTags", "status", r)
	}
	r.Body = obj(data)
	if r.Body == nil {
		r.Body = map[string]any{}
	}
	return decodeControl[OperationSuccessResult](r, "")
}
