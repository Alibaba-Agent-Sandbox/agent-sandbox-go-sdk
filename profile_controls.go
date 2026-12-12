package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/url"
	"os"
	"slices"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/native"
)

// TemplateOperationError reports one failed operation. Its fields can be
// inspected to reconcile known resources. RemainingTemplateIDs excludes confirmed updates and deletions.
type TemplateOperationError struct {
	TemplateWrites                               []TemplateWriteReceipt
	TemplateID, FailedTemplateID, CreationMarker string
	RemainingTemplateIDs, RequestIDs             []string
	MissingSizes                                 []TemplateSize
	Cause                                        error
}

func (e *TemplateOperationError) Error() string {
	return "sandbox: template operation failed"
}
func (e *TemplateOperationError) Unwrap() error { return e.Cause }

func withTemplateWrites(e *TemplateOperationError, writes []TemplateWriteReceipt) *TemplateOperationError {
	e.TemplateWrites = writes
	for _, w := range writes {
		if w.RequestID != "" && !slices.Contains(e.RequestIDs, w.RequestID) {
			e.RequestIDs = append(e.RequestIDs, w.RequestID)
		}
	}
	return e
}

func addTemplateWrite(writes []TemplateWriteReceipt, action, id string, r wireResponse) []TemplateWriteReceipt {
	if r.Metadata.StatusCode == 0 {
		return writes
	}
	return append(writes, TemplateWriteReceipt{Action: action, TemplateID: id, RequestID: r.Metadata.RequestID, StatusCode: r.Metadata.StatusCode})
}

func profileOperationError(members []TemplateProfile, cause error) *TemplateOperationError {
	e := &TemplateOperationError{TemplateID: members[0].TemplateID, Cause: cause}
	for _, member := range members {
		if member.TemplateID != "" {
			e.RemainingTemplateIDs = append(e.RemainingTemplateIDs, member.TemplateID)
		} else {
			e.MissingSizes = append(e.MissingSizes, member.TemplateSize)
		}
	}
	return e
}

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
	size := TemplateSize{float32(cpu), int32(memory)}
	if int64(size.CPU) != cpu {
		return wireResponse{}, errors.New("sandbox: multi-size template CPU must be exactly representable without rounding")
	}
	sizes, err := creationSizes(name, size, os.Getenv(templateProfilesEnv))
	if err != nil {
		return wireResponse{}, err
	}
	return c.createNativeProfiles(ctx, p, sizes)
}
func definiteProfileRejection(err error) bool {
	switch cause := err.(type) {
	case *APIError:
		switch cause.StatusCode {
		case 400, 401, 403, 404, 409, 413, 422, 429:
			return true
		}
	case *ControlValidationError:
		return cause.Direction == "request"
	case *unsentControlError, *UnsupportedError:
		return true
	}
	return false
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
