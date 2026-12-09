package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

// TemplateOperationIncomplete describes the outcome of each size when a
// template operation could not finish. Cause retains the underlying errors.
type TemplateOperationIncomplete struct {
	TemplateID  string
	TeamID      string
	Endpoint    string
	Name        string
	CreationTag string
	Members     []TemplateProfile
	Cause       error
}

func (e *TemplateOperationIncomplete) Error() string {
	return fmt.Sprintf("sandbox: template operation incomplete: %v", e.Cause)
}
func (e *TemplateOperationIncomplete) Unwrap() error { return e.Cause }

func attachTemplateProfiles(result any, r wireResponse) {
	var info *TemplateInfo
	switch value := result.(type) {
	case *TemplateGetResult:
		info = &value.Template
	case *TemplateCreateResult:
		info = &value.Template
	default:
		return
	}
	info.Profiles = r.profiles
}

func (c *Client) checkProfileNames(ctx context.Context, team, name string, members []TemplateProfile) error {
	taken := map[string]bool{name: true}
	for _, m := range members {
		taken[m.CloudName] = true
	}
	p := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: url.Values{"maxResults": {"100"}}}
	seen := map[string]bool{}
	for {
		r, err := p.profileRead(ctx, c)
		if err != nil {
			return err
		}
		for _, item := range r.Body["templates"].([]any) {
			row := obj(item)
			if match := physicalProfileName.FindStringSubmatch(stringField(row, "name")); len(match) > 0 && match[1] == name {
				set, _, err := nativeMember(row)
				if err != nil {
					return err
				}
				if set != nil && set.name == name {
					return errors.New("sandbox: a multi-size template already uses this name")
				}
			}
			if taken[stringField(row, "name")] {
				return errors.New("sandbox: a template already uses this name or one of the generated names")
			}
		}
		next := stringField(r.Body, "nextToken")
		if next == "" {
			return nil
		}
		if seen[next] {
			return &ContractError{Action: p.action, Field: "nextToken"}
		}
		seen[next] = true
		p.query.Set("nextToken", next)
	}
}

func validateProfileRequest(p controlRequest) error {
	body, err := previewTemplateBody(p.action, p.path["teamId"], p.body)
	if err != nil {
		return err
	}
	if field, err := native.Validate("body_"+p.action, body); err != nil {
		return &ControlValidationError{Operation: p.action, Direction: "request", Field: "$.body" + field}
	}
	return nil
}
func (c *Client) createTemplateProfiles(ctx context.Context, p controlRequest) (wireResponse, error) {
	name := stringField(p.body, "name")
	conf := obj(p.body["runtimeConfig"])
	cpu, ok := wholeProfileCPU(conf["cpu"])
	memory, mok := numberAsInt(conf["memorySize"])
	if !ok || cpu <= 0 || !mok || memory <= 0 || memory > math.MaxInt32 {
		return wireResponse{}, errors.New("sandbox: invalid default CPU or MemorySize")
	}
	sizes, err := creationSizes(name, TemplateSize{float32(cpu), int32(memory)}, os.Getenv("AGENT_SANDBOX_TEMPLATE_PROFILES_FILE"))
	if err != nil {
		return wireResponse{}, err
	}
	return c.createNativeProfiles(ctx, p, sizes)
}
func definiteProfileRejection(err error) bool {
	var v *APIError
	if errors.As(err, &v) {
		switch v.StatusCode {
		case 400, 401, 403, 404, 409, 413, 422, 429:
			return true
		}
	}
	var input *ControlValidationError
	var unsupported *UnsupportedError
	return errors.Is(err, errRAMCredential) || errors.As(err, &input) && input.Direction == "request" || errors.As(err, &unsupported)
}
func decodeTemplateStatus(row map[string]any) (*PublicTemplateStatusInfo, error) {
	raw, err := json.Marshal(row)
	if err != nil {
		return nil, err
	}
	var status PublicTemplateStatusInfo
	if err = json.Unmarshal(raw, &status); err != nil {
		return nil, err
	}
	return &status, nil
}
