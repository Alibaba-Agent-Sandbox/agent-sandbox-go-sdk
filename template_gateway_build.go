package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
)

// BuildTemplateRequest starts a build of an E2B template recipe for this Team.
// Name takes precedence over Alias. Optional numeric pointers preserve zero.
type BuildTemplateRequest struct {
	TeamID        string
	Template      TemplateBuildConfig
	Name, Alias   string
	Tags          []string
	CPUCount      *float64
	MemoryMB      *int
	MinFreeDiskMB *int
	SkipCache     bool
	OnBuildLogs   func(slog.Record)
}

// TemplateBuildResult identifies the reserved build. RequestMetadata is the
// reservation receipt, and ResponseMetadata is the receipt from starting the build.
type TemplateBuildResult struct {
	TemplateID, BuildID, Name, Alias string
	Tags                             []string
	ExtraFields                      map[string]any
	RequestMetadata                  ResponseMetadata
	ResponseMetadata                 ResponseMetadata
}

// TemplateBuildError retains the IDs once reservation succeeds and the original
// error returned during upload, submission or polling.
type TemplateBuildError struct {
	TemplateID, BuildID string
	RequestMetadata     ResponseMetadata
	ResponseMetadata    ResponseMetadata
	Err                 error
}

func (e *TemplateBuildError) Error() string {
	var api *APIError
	if errors.As(e.Err, &api) && api.Message != "" {
		return api.Message
	}
	return e.Err.Error()
}
func (e *TemplateBuildError) Unwrap() error { return e.Err }

func (r *TemplateBuildResult) failure(meta ResponseMetadata, err error) error {
	return &TemplateBuildError{TemplateID: r.TemplateID, BuildID: r.BuildID, RequestMetadata: r.RequestMetadata, ResponseMetadata: meta, Err: err}
}

func buildMessage(callback func(slog.Record), level slog.Level, message string) {
	if callback != nil {
		callback(slog.NewRecord(time.Now(), level, message, 0))
	}
}

// BuildInBackground submits the recipe and returns its identifiers after the
// gateway accepts the build. It does not poll for completion.
func (s TemplateService) BuildInBackground(ctx context.Context, req BuildTemplateRequest) (*TemplateBuildResult, error) {
	name := req.Name
	if name == "" {
		name = req.Alias
	}
	if name == "" {
		return nil, errors.New("sandbox: a template name is required")
	}
	recipe, uploads, err := req.Template.prepareBuildRecipe()
	if err != nil {
		return nil, err
	}
	body := map[string]any{"name": name}
	if req.Tags != nil {
		body["tags"] = req.Tags
	}
	if req.CPUCount != nil {
		body["cpuCount"] = *req.CPUCount
	}
	if req.MemoryMB != nil {
		body["memoryMB"] = *req.MemoryMB
	}
	if req.MinFreeDiskMB != nil {
		body["minFreeDiskMb"] = *req.MinFreeDiskMB
	}
	msg := "Requesting build for template: " + name
	if len(req.Tags) != 0 {
		msg += " with tags: " + strings.Join(req.Tags, ", ")
	}
	buildMessage(req.OnBuildLogs, slog.LevelInfo, msg)
	r, data, err := s.catalogRequest(ctx, req.TeamID, http.MethodPost, "/v3/templates", nil, body)
	if err != nil {
		return nil, err
	}
	fields := obj(data)
	result := &TemplateBuildResult{
		Name: name, Alias: name, TemplateID: stringField(fields, "templateID"), BuildID: stringField(fields, "buildID"),
		RequestMetadata: r.Metadata,
	}
	if r.Metadata.StatusCode != http.StatusAccepted || result.TemplateID == "" || result.BuildID == "" {
		return nil, result.failure(r.Metadata, resourceContract("RequestTemplateBuild", "templateID/buildID", r))
	}
	tags, ok := fields["tags"].([]any)
	if !ok {
		return nil, result.failure(r.Metadata, resourceContract("RequestTemplateBuild", "tags", r))
	}
	result.Tags = make([]string, len(tags))
	for i, item := range tags {
		if result.Tags[i], ok = item.(string); !ok {
			return nil, result.failure(r.Metadata, resourceContract("RequestTemplateBuild", "tags", r))
		}
	}
	result.ExtraFields = fields
	for _, field := range []string{"templateID", "buildID", "tags"} {
		delete(result.ExtraFields, field)
	}
	buildMessage(req.OnBuildLogs, slog.LevelInfo, fmt.Sprintf("Template created with ID: %s, Build ID: %s", result.TemplateID, result.BuildID))
	if req.SkipCache {
		recipe.Force = true
	}
	for _, file := range uploads {
		meta, err := s.uploadBuildFile(ctx, req, result.TemplateID, file)
		if err != nil {
			return nil, result.failure(meta, err)
		}
	}
	buildMessage(req.OnBuildLogs, slog.LevelInfo, "All file uploads completed")
	encoded, err := json.Marshal(recipe)
	if err != nil {
		return nil, result.failure(ResponseMetadata{}, err)
	}
	var trigger map[string]any
	if err := json.Unmarshal(encoded, &trigger); err != nil {
		return nil, result.failure(ResponseMetadata{}, err)
	}
	buildMessage(req.OnBuildLogs, slog.LevelInfo, "Starting building...")
	path := "/v2/templates/" + escapeID(result.TemplateID) + "/builds/" + escapeID(result.BuildID)
	r, _, err = s.catalogRequest(ctx, req.TeamID, http.MethodPost, path, nil, trigger)
	if err != nil {
		return nil, result.failure(r.Metadata, err)
	}
	if r.Metadata.StatusCode != http.StatusAccepted {
		return nil, result.failure(r.Metadata, resourceContract("TriggerTemplateBuild", "status", r))
	}
	result.ResponseMetadata = r.Metadata
	return result, nil
}

// Build submits the same recipe as BuildInBackground, then waits until the
// gateway reports ready or error and drains any remaining ordered build logs.
func (s TemplateService) Build(ctx context.Context, req BuildTemplateRequest) (*TemplateBuildResult, error) {
	if req.Name == "" && req.Alias == "" {
		return nil, errors.New("sandbox: a template name is required")
	}
	buildMessage(req.OnBuildLogs, slog.LevelDebug, "Build started")
	defer buildMessage(req.OnBuildLogs, slog.LevelDebug, "Build finished")
	result, err := s.BuildInBackground(ctx, req)
	if err != nil {
		return nil, err
	}
	buildMessage(req.OnBuildLogs, slog.LevelInfo, "Waiting for logs...")
	var terminal *TemplateBuildStatusResult
	offset := 0
	for {
		status, err := s.GetBuildStatus(ctx, GetTemplateBuildStatusRequest{TeamID: req.TeamID, TemplateID: result.TemplateID, BuildID: result.BuildID, LogsOffset: &offset})
		if err != nil {
			var api *APIError
			var contract *ContractError
			var meta ResponseMetadata
			switch {
			case errors.As(err, &api):
				meta = ResponseMetadata{StatusCode: api.StatusCode, RequestID: api.RequestID, Headers: api.Headers}
			case errors.As(err, &contract):
				meta = ResponseMetadata{StatusCode: contract.StatusCode, RequestID: contract.RequestID}
			}
			return nil, result.failure(meta, err)
		}
		if status.TemplateID != result.TemplateID || status.BuildID != result.BuildID {
			return nil, result.failure(status.ResponseMetadata, resourceContract("GetTemplateBuildStatus", "templateID/buildID", wireResponse{Metadata: status.ResponseMetadata}))
		}
		for _, event := range status.LogEntries {
			if req.OnBuildLogs != nil {
				record, err := buildLogRecord(event)
				if err != nil {
					return nil, result.failure(status.ResponseMetadata, err)
				}
				req.OnBuildLogs(record)
			}
		}
		offset += len(status.LogEntries)
		if terminal == nil {
			switch status.Status {
			case "ready", "error":
				terminal = status
			case "building", "waiting":
			default:
				return nil, result.failure(status.ResponseMetadata, fmt.Errorf("sandbox: unknown build status %q", status.Status))
			}
		}
		if terminal != nil {
			if len(status.LogEntries) > 0 {
				continue
			}
			if terminal.Status == "ready" {
				return result, nil
			}
			message := "Build failed"
			if reason, present := terminal.Reason.Get(); present {
				if text, ok := reason["message"].(string); ok {
					message = text
				}
			}
			reason, _ := terminal.Reason.Get()
			api := &APIError{Code: terminal.Status, RawCode: terminal.Status, Message: message,
				StatusCode: terminal.ResponseMetadata.StatusCode, RequestID: terminal.ResponseMetadata.RequestID,
				Headers: terminal.ResponseMetadata.Headers, Details: reason}
			return nil, result.failure(terminal.ResponseMetadata, api)
		}
		select {
		case <-ctx.Done():
			return nil, result.failure(ResponseMetadata{}, ctx.Err())
		case <-time.After(200 * time.Millisecond):
		}
	}
}

var buildANSI = regexp.MustCompile("(?:\\x1b[\\]PX^_][\\s\\S]*?(?:\\x07|\\x1b\\\\|\\x{009c})|[\\x1b\\x{009b}][\\[\\]()#;?]*(?:\\d{1,4}(?:[;:]\\d{0,4})*)?[\\dA-PR-TZcf-nq-uy=><~])")

func buildLogRecord(row map[string]any) (slog.Record, error) {
	timestamp, err := time.Parse(time.RFC3339Nano, stringField(row, "timestamp"))
	if err != nil {
		return slog.Record{}, fmt.Errorf("sandbox: invalid template build log timestamp: %w", err)
	}
	level, ok := row["level"].(string)
	if !ok {
		return slog.Record{}, errors.New("sandbox: invalid template build log severity")
	}
	msg, ok := row["message"].(string)
	if !ok {
		return slog.Record{}, errors.New("sandbox: invalid template build log message")
	}
	record := slog.NewRecord(timestamp, slog.LevelInfo, buildANSI.ReplaceAllString(msg, ""), 0)
	switch level {
	case "debug":
		record.Level = slog.LevelDebug
	case "info":
	case "warn":
		record.Level = slog.LevelWarn
	case "error":
		record.Level = slog.LevelError
	default:
		record.AddAttrs(slog.String("build_level", level))
	}
	return record, nil
}

func (s TemplateService) uploadBuildFile(ctx context.Context, req BuildTemplateRequest, templateID string, file recipeBuildUpload) (ResponseMetadata, error) {
	path := "/templates/" + escapeID(templateID) + "/files/" + escapeID(file.Hash)
	r, value, err := s.catalogRequest(ctx, req.TeamID, http.MethodGet, path, nil, nil)
	if err != nil {
		return r.Metadata, err
	}
	fields := obj(value)
	present, ok := fields["present"].(bool)
	if (r.Metadata.StatusCode != http.StatusOK && r.Metadata.StatusCode != http.StatusCreated) || !ok {
		return r.Metadata, resourceContract("GetTemplateFileUpload", "present", r)
	}
	address, addressString := fields["url"].(string)
	if fields["url"] != nil && !addressString || !present && address == "" {
		return r.Metadata, resourceContract("GetTemplateFileUpload", "url", r)
	}
	headers := http.Header{}
	if value, exists := fields["headers"]; exists {
		rawHeaders, ok := value.(map[string]any)
		if !ok {
			return r.Metadata, resourceContract("GetTemplateFileUpload", "headers", r)
		}
		for key, value := range rawHeaders {
			text, ok := value.(string)
			if !ok {
				return r.Metadata, resourceContract("GetTemplateFileUpload", "headers", r)
			}
			if !strings.EqualFold(key, "Content-Length") {
				headers.Set(key, text)
			}
		}
	}
	if address == "" || (present && !file.Force) {
		buildMessage(req.OnBuildLogs, slog.LevelInfo, "Skipping upload of '"+file.Source+"', already cached")
		return r.Metadata, nil
	}
	archive, size, err := file.archive()
	if err != nil {
		return ResponseMetadata{}, err
	}
	defer archive.Close()
	// net/http owns the request body; only this scope removes the temporary archive.
	request, err := http.NewRequestWithContext(ctx, http.MethodPut, address, io.NopCloser(archive))
	if err != nil {
		return ResponseMetadata{}, err
	}
	if (request.URL.Scheme != "http" && request.URL.Scheme != "https") || request.URL.Host == "" || request.URL.User != nil {
		return r.Metadata, resourceContract("GetTemplateFileUpload", "url", r)
	}
	request.Header = headers
	request.ContentLength = size
	timeout := time.Hour
	if selected := envd.Timeout(ctx, s.c.connection.RequestTimeout); selected != nil {
		timeout = *selected
	}
	// Use a clean client for the presigned URL. The Team gateway client's cookies,
	// authorization headers and caller-supplied origin transport stay at that gateway.
	client := http.Client{Timeout: timeout, CheckRedirect: stopAPIRedirect}
	if s.c.connection.Proxy != "" || s.c.directProxy {
		proxy, err := proxyTransport(nil, s.c.connection.Proxy)
		if err != nil {
			return ResponseMetadata{}, err
		}
		defer proxy.CloseIdleConnections()
		client.Transport = proxy
	}
	resp, err := client.Do(request)
	if err != nil {
		return ResponseMetadata{}, err
	}
	defer resp.Body.Close()
	meta := publicMetadata(resp)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return meta, err
		}
		var detail map[string]any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		_ = decoder.Decode(&detail)
		for _, key := range []string{"requestId", "RequestId"} {
			if id := stringField(detail, key); strings.TrimSpace(id) != "" {
				meta.RequestID = id
				break
			}
		}
		return meta, newAPIError(meta, detail, string(raw))
	}
	buildMessage(req.OnBuildLogs, slog.LevelInfo, "Uploaded '"+file.Source+"'")
	return meta, nil
}
