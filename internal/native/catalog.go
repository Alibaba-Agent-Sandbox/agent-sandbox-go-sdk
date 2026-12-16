// Package native contains the current Alibaba Cloud POP wire projection used by preview.
package native

import (
	_ "embed"
	"encoding/json"
	"math"
	"math/big"
	"strconv"
	"strings"
)

//go:embed contract.json
var encoded []byte

// Operation is private to the SDK module. Locations are the service field names.
type Operation struct {
	Action, Method, Path, ReceiptCode, Items string
	Locations                                map[string]string
	Statuses                                 []int
	Response                                 shape
}

type shape struct {
	Ref, Type  string
	Fields     map[string]shape
	Items      *shape
	Identities []string
	Nullable   bool
}

var catalog struct {
	Operations map[string]Operation
	Schemas    map[string]shape
}

func init() {
	if err := json.Unmarshal(encoded, &catalog); err != nil {
		panic(err)
	}
}

func Lookup(publicAction string) (Operation, bool) {
	op, ok := catalog.Operations[publicAction]
	return op, ok
}

var oldNames = map[string]string{
	"teamId": "teamID", "apiKeyId": "apiKeyID", "userId": "userID", "groupId": "groupID",
	"resourceGroupId": "resourceGroupID", "templateId": "templateID", "sandboxId": "sandboxID",
	"snapshotId": "snapshotID", "volumeId": "volumeID", "sourceSandboxId": "sourceSandboxID",
	"accessPointId": "accessPointID", "agenticSpaceId": "agenticSpaceID", "fileSystemId": "fileSystemID",
	"agenticFsVolumeConfig": "agenticFSVolumeConfig", "juiceFsVolumeConfig": "juiceFSVolumeConfig",
	"baseUrl": "baseURL", "allowedVpcs": "vpcBindings",
	"qos": "plan", "teamQos": "teamPlan",
}

func WireName(name string) string {
	if old := oldNames[name]; old != "" {
		return old
	}
	return name
}

func numeric(value any) (string, bool) {
	switch v := value.(type) {
	case json.Number:
		return v.String(), true
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64), !math.IsInf(v, 0) && !math.IsNaN(v)
	case int:
		return strconv.Itoa(v), true
	case int32:
		return strconv.FormatInt(int64(v), 10), true
	case int64:
		return strconv.FormatInt(v, 10), true
	default:
		return "", false
	}
}

// Int reads a JSON integer without converting it through floating point.
func Int(value any) (int64, bool) {
	s, ok := numeric(value)
	if !ok {
		return 0, false
	}
	i, err := strconv.ParseInt(s, 10, 64)
	if err == nil {
		return i, true
	}
	v, ok := new(big.Rat).SetString(s)
	if !ok || !v.IsInt() || !v.Num().IsInt64() {
		return 0, false
	}
	return v.Num().Int64(), true
}

var oldNameByEntity = map[string]string{"E2BTeam": "teamName", "ApiKey": "apiKeyName", "E2BVolume": "volumeName", "JuiceFSVolumeConfig": "volumeName"}

func sourceField(obj map[string]any, entity, key string) (any, bool) {
	source := obj
	legacy := WireName(key)
	if key == "name" && oldNameByEntity[entity] != "" {
		legacy = oldNameByEntity[entity]
	}
	if entity == "E2BVolume" && (key == "role" || key == "vpcConfig") {
		source, _ = obj["mountConfig"].(map[string]any)
	}
	v, ok := source[legacy]
	return v, ok
}

// FieldError identifies a malformed field in a successful native receipt.
type FieldError string

func (e FieldError) Error() string { return string(e) }

func (s shape) project(v any, path string) (any, error) {
	if v == nil && s.Nullable {
		return nil, nil
	}
	entity := s.Ref
	identities := s.Identities
	if entity != "" {
		s = catalog.Schemas[entity]
	}
	switch s.Type {
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			break
		}
		out := make(map[string]any)
		for k, field := range s.Fields {
			raw, exists := sourceField(obj, entity, k)
			if !exists {
				if len(field.Identities) > 0 {
					return nil, FieldError(path + "." + k)
				}
				continue
			}
			item, err := field.project(raw, path+"."+k)
			if err != nil {
				return nil, err
			}
			out[k] = item
		}
		for _, k := range identities {
			if id, _ := out[k].(string); strings.TrimSpace(id) == "" {
				return nil, FieldError(path + "." + k)
			}
		}
		return out, nil
	case "array":
		rows, ok := v.([]any)
		if !ok {
			break
		}
		items := make([]any, len(rows))
		for i, el := range rows {
			var err error
			items[i], err = s.Items.project(el, path+"[]")
			if err != nil {
				return nil, err
			}
		}
		return items, nil
	case "integer":
		if n, ok := Int(v); ok {
			return n, nil
		}
	case "number":
		if _, ok := numeric(v); ok {
			return v, nil
		}
	case "string":
		if _, ok := v.(string); ok {
			return v, nil
		}
	case "boolean":
		if _, ok := v.(bool); ok {
			return v, nil
		}
	}
	return nil, FieldError(path)
}

// Project copies just the documented output fields. Unknown legacy fields and
// write-only data stay private; a native JuiceFS token is read only if returned.
func (op Operation) Project(body map[string]any) (map[string]any, error) {
	v, err := op.Response.project(body, "$")
	if err != nil {
		return nil, err
	}
	out := v.(map[string]any)
	if op.Items != "" {
		if _, ok := out[op.Items].([]any); !ok {
			return nil, FieldError("$." + op.Items)
		}
	}
	return out, nil
}
