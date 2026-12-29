package sandbox

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"strings"
	"sync"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/contract"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/net/http/httpguts"
)

//go:generate python3 scripts/generate_controls.py

// Ptr supplies an optional scalar, including false, zero, or an empty string.
func Ptr[T any](value T) *T { return &value }

func pointerValue[T any](p *T) (v T) {
	if p != nil {
		return *p
	}
	return v
}

// Optional distinguishes a missing field, JSON null, and a supplied value.
type Optional[T any] struct {
	set   bool
	value *T
}

// Some supplies a value for a nullable field.
func Some[T any](value T) Optional[T] {
	v := reflect.ValueOf(value)
	if !v.IsValid() {
		return Null[T]()
	}
	switch v.Kind() {
	case reflect.Slice, reflect.Map, reflect.Pointer:
		if v.IsNil() {
			return Null[T]()
		}
	}
	return Optional[T]{set: true, value: &value}
}

// Null explicitly sends JSON null for a nullable field.
func Null[T any]() Optional[T] { return Optional[T]{set: true} }

func (o Optional[T]) IsSet() bool  { return o.set }
func (o Optional[T]) IsNull() bool { return o.set && o.value == nil }

// IsZero allows encoding/json to omit fields that were never assigned.
func (o Optional[T]) IsZero() bool { return !o.set }

// Get returns the concrete value and true when present and non-null.
func (o Optional[T]) Get() (T, bool) { return pointerValue(o.value), o.value != nil }

func (o Optional[T]) MarshalJSON() ([]byte, error) { return json.Marshal(o.value) }
func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	var value *T
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	o.set, o.value = true, value
	return nil
}

type controlOperation struct {
	regionalMethod, regionalPath string
	teamContext                  bool
	optionalTeam                 bool
	path                         []string
	query                        map[string]string
	bodyRequired                 bool
	items                        string
}

// CreateSandboxNullFields sends explicit JSON null for the selected optional
// fields. Leave the corresponding request fields unset.
type CreateSandboxNullFields struct {
	Metadata bool
	EnvVars  bool
	Network  bool
}

type controlRequest struct {
	listQueryJSON  []byte
	templateAnchor string // Physical ID used only to resolve multi-size membership.
	templateSource *sandboxListSource
	teamKey        string
	action         string
	path           map[string]string
	query          url.Values
	body           map[string]any
	profileCPU     *float64
	profileMemory  *int32
	idempotencyKey *string
}

//go:embed internal/contract/schemas.json
var schemaJSON []byte

type schemas struct{ request, preview *jsonschema.Schema }

var compiledSchemas = sync.OnceValues(func() (map[string]schemas, error) {
	const uri = "urn:agent-sandbox:control"
	var document any
	parser := json.NewDecoder(bytes.NewReader(schemaJSON))
	parser.UseNumber()
	if err := parser.Decode(&document); err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	if err := c.AddResource(uri, document); err != nil {
		return nil, err
	}
	all := make(map[string]schemas, len(controlRoutes))
	for action := range controlRoutes {
		input, err := c.Compile(uri + "#/$defs/req_" + action)
		if err != nil {
			return nil, err
		}
		preview, err := c.Compile(uri + "#/$defs/pre_" + action)
		if err != nil {
			return nil, err
		}
		all[action] = schemas{input, preview}
	}
	return all, nil
})

// ControlValidationError identifies the operation and invalid JSON location.
// Field values are deliberately omitted since a rejected value may be a secret.
type ControlValidationError struct{ Operation, Direction, Field string }

func (e *ControlValidationError) Error() string {
	return fmt.Sprintf("%s: %s does not match the contract at %s", e.Operation, e.Direction, e.Field)
}

func validateControl(action, direction string, value any) error {
	byAction, err := compiledSchemas()
	if err != nil {
		return fmt.Errorf("load SDK contracts: %w", err)
	}
	sch := byAction[action].request
	if direction == "preview response" {
		sch = byAction[action].preview
	}
	err = sch.Validate(value)
	if err == nil {
		return nil
	}
	var reason *jsonschema.ValidationError
	location := "$"
	if errors.As(err, &reason) {
		if direction != "request" {
			return &ContractError{Action: action, Field: contract.ResponsePath(value, reason)}
		}
		for len(reason.Causes) == 1 {
			reason = reason.Causes[0]
		}
		if len(reason.InstanceLocation) > 0 {
			location += "." + strings.Join(reason.InstanceLocation[:min(2, len(reason.InstanceLocation))], ".")
		}
	}
	if direction != "request" {
		return &ContractError{Action: action, Field: location}
	}
	return &ControlValidationError{action, direction, location}
}

func prepareControl(action string, request any) (controlRequest, error) {
	op := controlRoutes[action]
	p := controlRequest{action: action, path: make(map[string]string), query: make(url.Values)}
	wire, err := json.Marshal(request)
	if err != nil {
		return p, fmt.Errorf("%s: encode parameters: %w", action, err)
	}
	switch req := request.(type) {
	case ListSandboxesRequest:
		if len(req.Metadata) > 0 && (req.TemplateID != nil || req.TemplateName != nil || len(req.ResourceTags) > 0) {
			return p, &UnsupportedError{action, "Metadata cannot be combined with TemplateID, TemplateName or ResourceTags. Query separately and match by SandboxID"}
		}
		p.listQueryJSON = wire
		if req.TemplateName != nil {
			p.query.Set("templateName", *req.TemplateName)
		} else if req.TemplateID != nil {
			p.templateAnchor = *req.TemplateID
		}
	case ListSnapshotsRequest:
		p.listQueryJSON = wire
	}
	fields := map[string]any{}
	decoder := json.NewDecoder(bytes.NewReader(wire))
	decoder.UseNumber()
	if err := decoder.Decode(&fields); err != nil {
		return p, err
	}
	if req, ok := request.(CreateSandboxRequest); ok {
		for _, field := range []struct {
			name string
			null bool
		}{
			{"metadata", req.NullFields.Metadata},
			{"envVars", req.NullFields.EnvVars},
			{"network", req.NullFields.Network},
		} {
			if field.null {
				if _, present := fields[field.name]; present {
					return p, &ControlValidationError{action, "request", "$.body." + field.name}
				}
				fields[field.name] = nil
			}
		}
	}
	pathValues, queryValues := map[string]any{}, map[string]any{}
	if op.teamContext {
		team, ok := fields["teamId"].(string)
		if !ok || team == "" {
			return p, &ControlValidationError{action, "request", "$.context.teamId"}
		}
		p.path["teamId"] = team // Used for Team key selection, never substituted into this gateway URL.
		delete(fields, "teamId")
	}
	for _, k := range op.path {
		id, ok := fields[k].(string)
		if !ok && op.optionalTeam && k == "teamId" {
			continue
		}
		if !ok || id == "" {
			return p, &ControlValidationError{action, "request", "$.path." + k}
		}
		p.path[k] = id
		pathValues[k] = id
		delete(fields, k)
	}
	for k, style := range op.query {
		v, ok := fields[k]
		if !ok {
			continue
		}
		delete(fields, k)
		if v == nil && k == "nextToken" {
			continue
		}
		queryValues[k] = v
		switch style {
		case "repeat":
			items, ok := v.([]any)
			if !ok {
				return p, &ControlValidationError{action, "request", "$.query." + k}
			}
			p.query[k] = []string{}
			for _, i := range items {
				v, ok := i.(string)
				if !ok {
					return p, &ControlValidationError{action, "request", "$.query." + k}
				}
				p.query.Add(k, v)
			}
		case "form-map":
			pairs := url.Values{}
			for name, value := range obj(v) {
				text, ok := value.(string)
				if !ok {
					return p, &ControlValidationError{action, "request", "$.query." + k}
				}
				pairs.Set(name, text)
			}
			p.query.Set(k, pairs.Encode())
		case "json":
			var encoded bytes.Buffer
			encoder := json.NewEncoder(&encoded)
			encoder.SetEscapeHTML(false)
			if err := encoder.Encode(v); err != nil {
				return p, err
			}
			p.query.Set(k, strings.TrimSuffix(encoded.String(), "\n"))
		default:
			p.query.Set(k, fmt.Sprint(v))
		}
	}
	value := map[string]any{"path": pathValues, "query": queryValues}
	if len(fields) > 0 || op.bodyRequired {
		p.body = fields
		value["body"] = fields
	}
	if err := validateControl(action, "request", value); err != nil {
		return p, err
	}
	if action == "ListSandboxes" && p.query.Get("templateName") != "" && !p.query.Has("templateId") {
		if err := p.restoreTemplateCursor(); err != nil {
			return p, err
		}
	}
	return p, nil
}

// controlContext applies the per-call transport timeout to every control entry.
func (c *Client) controlContext(ctx context.Context) (*Client, context.Context, context.CancelFunc, error) {
	if ctx == nil {
		return nil, nil, nil, errors.New("sandbox: nil context")
	}
	if limit := envd.Timeout(ctx, nil); limit != nil {
		view, err := c.connectionView(&DataConnection{RequestTimeout: limit}, nil)
		if err != nil {
			return nil, nil, nil, err
		}
		if *limit > 0 {
			timed, cancel := context.WithTimeout(ctx, *limit)
			return view, timed, cancel, nil
		}
		return view, ctx, func() {}, nil
	}
	return c, ctx, func() {}, nil
}

func (p controlRequest) execute(ctx context.Context, c *Client) (receipt wireResponse, failure error) {
	if p.idempotencyKey != nil {
		key := *p.idempotencyKey
		// An intermediary can drop an empty header, and net/http trims outer
		// optional whitespace. Reject values that could change the supplied key.
		if key == "" || strings.Trim(key, " \t") != key || !httpguts.ValidHeaderFieldValue(key) {
			return wireResponse{}, &ControlValidationError{p.action, "request", "$.header.Idempotency-Key"}
		}
	}
	c, ctx, cancel, err := c.controlContext(ctx)
	if err != nil {
		return wireResponse{}, err
	}
	defer cancel()
	defer func() {
		failure = p.receiptError(receipt, failure)
	}()
	if err := ctx.Err(); err != nil {
		return wireResponse{}, err
	}
	if r, handled, err := c.nativeProfileControl(ctx, p); handled {
		return r, err
	}
	return p.physical(ctx, c)
}

// Some failures are detected after an instance has already been created.
// Preserve only identities that agree with the same request and its receipt.
func (p controlRequest) receiptError(r wireResponse, err error) error {
	var invalid *ContractError
	if !errors.As(err, &invalid) {
		return err
	}
	// A nested read can have an HTTP status but no request ID of its own.
	if invalid.RequestID == "" && invalid.StatusCode == 0 {
		invalid.RequestID = r.Metadata.RequestID
		invalid.StatusCode = r.Metadata.StatusCode
	}
	if p.action == "CreateSandbox" {
		row := obj(r.Body["sandbox"])
		id, team := stringField(row, "sandboxId"), stringField(row, "teamId")
		requested := stringField(p.body, "sandboxId")
		if id != "" && (requested == "" || id == requested) && (team == "" || team == p.path["teamId"]) {
			invalid.SandboxID = id
			if invalid.TemplateID == "" {
				invalid.TemplateID = r.sourceTemplateID
				if invalid.TemplateID == "" {
					invalid.TemplateID = stringField(row, "templateId")
				}
			}
		}
	}
	return err
}

func (p controlRequest) physical(ctx context.Context, c *Client) (wireResponse, error) {
	r, err := c.call(ctx, p)
	if err != nil {
		return r, err
	}
	// Adapters may construct slices or numeric values in native Go types. Normalize once
	// before JSON Schema validation; json.Number preserves integral values beyond 2^53.
	b, err := json.Marshal(r.Body)
	if err != nil {
		return r, &ContractError{Action: p.action, Field: "$"}
	}
	var canonical map[string]any
	parser := json.NewDecoder(bytes.NewReader(b))
	parser.UseNumber()
	if err := parser.Decode(&canonical); err != nil {
		return r, &ContractError{Action: p.action, Field: "$"}
	}
	if controlRoutes[p.action].items != "" && canonical["nextToken"] == nil {
		delete(canonical, "nextToken")
	}
	if _, present := canonical["requestId"]; present && r.Metadata.RequestID != "" {
		canonical["requestId"] = r.Metadata.RequestID
	}
	if err := validateControl(p.action, "preview response", canonical); err != nil {
		return r, err
	}
	r.Body = canonical
	return r, nil
}

func decodeControl[T any](r wireResponse, field string) (*T, error) {
	var payload any = r.Body
	if field != "" {
		value, ok := r.Body[field]
		if !ok || value == nil {
			return nil, fmt.Errorf("control response is missing %s", field)
		}
		payload = value
	}
	if payload == nil {
		return nil, errors.New("control response has no result object")
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var result T
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("invalid control result for %T", result)
	}
	annotateControl(reflect.ValueOf(&result), payload, r.Metadata, r.regionalSandboxItems)
	if len(r.sandboxExtensions) > 0 {
		switch value := any(&result).(type) {
		case *SandboxInfo:
			value.ExtraFields = maps.Clone(r.sandboxExtensions[0])
		case *SandboxConnectionResult:
			value.Sandbox.ExtraFields = maps.Clone(r.sandboxExtensions[0])
		case *SandboxPage:
			for i := range value.Sandboxes {
				value.Sandboxes[i].ExtraFields = maps.Clone(r.sandboxExtensions[i])
			}
		}
	}
	if ack, ok := any(&result).(*OperationSuccessResult); ok {
		_, hasID := r.Body["requestId"]
		ack.headerOnlyID = !hasID && r.Metadata.RequestID != ""
	}
	if field != "" {
		extras := map[string]any{}
		for k, v := range r.Body {
			if k != field {
				extras[k] = v
			}
		}
		r.Metadata.EnvelopeFields = extras
	}
	any(&result).(interface{ attachControlMetadata(ResponseMetadata) }).attachControlMetadata(r.Metadata)
	attachTemplateProfiles(any(&result), r)
	return &result, nil
}

func (c *Client) decodeConnection(r wireResponse) (*SandboxConnectionResult, error) {
	return decodeControl[SandboxConnectionResult](r, "")
}

func fetchControlPage[T any](ctx context.Context, c *Client, p controlRequest, field string) (*T, error) {
	r, err := p.execute(ctx, c)
	if err != nil {
		return nil, err
	}
	return decodeControl[T](r, field)
}

func obj(x any) map[string]any { m, _ := x.(map[string]any); return m }

// Every typed control result, including list entries and nested configurations, carries
// the originating request's metadata and additional fields allowed by its response schema.
type controlResultFields struct {
	ResponseMetadata ResponseMetadata `json:"-"`
	ExtraFields      map[string]any   `json:"-"`
}

func (f *controlResultFields) attachControlMetadata(meta ResponseMetadata) {
	f.ResponseMetadata = meta
}

func (r *controlResultFields) controlFields() *controlResultFields { return r }
func (o Optional[T]) controlValue() any                            { return o.value }

func annotateControl(v reflect.Value, raw any, meta ResponseMetadata, regionalSandboxItems bool) {
	if !v.IsValid() || raw == nil {
		return
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Slice:
		if items, ok := raw.([]any); ok {
			for i, item := range items {
				annotateControl(v.Index(i), item, meta, regionalSandboxItems)
			}
		}
	case reflect.Struct:
		if opt, ok := v.Interface().(interface{ controlValue() any }); ok {
			annotateControl(reflect.ValueOf(opt.controlValue()), raw, meta, regionalSandboxItems)
			return
		}
		model, ok := v.Addr().Interface().(interface{ controlFields() *controlResultFields })
		row, isObject := raw.(map[string]any)
		if !ok || !isObject {
			return
		}
		info := model.controlFields()
		info.ResponseMetadata = meta
		// Collect additional keys only where they exist. Most service responses match the model.
		extra := make(map[string]any, len(row))
		for k, val := range row {
			extra[k] = val
		}
		for field := range v.Type().NumField() {
			tag := strings.SplitN(v.Type().Field(field).Tag.Get("json"), ",", 2)[0]
			value, present := row[tag]
			if tag != "-" && tag != "" && present {
				delete(extra, tag)
				annotateControl(v.Field(field), value, meta, regionalSandboxItems)
			}
		}
		if !regionalSandboxItems && (v.Type() == reflect.TypeFor[SandboxInfo]() || v.Type() == reflect.TypeFor[SandboxConnectionInfo]()) {
			extra = gatewayExtraFields(extra)
		}
		info.ExtraFields = extra
	}
}

// MarshalJSON returns the acknowledgement body. A request ID carried only in headers
// is readable via RequestID and ResponseMetadata, while an empty body serializes to {}.
func (r OperationSuccessResult) MarshalJSON() ([]byte, error) {
	type encoded OperationSuccessResult
	body := encoded(r)
	if r.headerOnlyID {
		body.RequestID = nil
	}
	return json.Marshal(body)
}
