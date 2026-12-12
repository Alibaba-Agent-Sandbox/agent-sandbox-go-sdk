package sandbox

import (
	"encoding/json"
	"fmt"
)

// ReadyCmd holds a template readiness command.
type ReadyCmd string

// GetCmd returns the command to pass to SetReadyCmd or SetStartCmd.
func (cmd ReadyCmd) GetCmd() string { return string(cmd) }

func rawFileFields(payload map[string]any, extra ...string) (map[string]json.RawMessage, error) {
	raw := make(map[string]json.RawMessage)
	for _, name := range append([]string{"name", "path", "type", "metadata"}, extra...) {
		if value, ok := payload[name]; ok {
			data, err := json.Marshal(value)
			if err != nil {
				return nil, fmt.Errorf("decode file field %s: %w", name, err)
			}
			raw[name] = data
		}
	}
	return raw, nil
}

// EntryInfoFromMap decodes a filesystem entry, including metadata and symbolic links.
func EntryInfoFromMap(payload map[string]any) (EntryInfo, error) {
	for _, field := range []string{"name", "path"} {
		if _, ok := payload[field].(string); !ok {
			return EntryInfo{}, fmt.Errorf("%s must be a string", field)
		}
	}
	raw, err := rawFileFields(payload, "size", "mode", "permissions", "owner", "group",
		"modified_time", "modifiedTime", "symlink_target", "symlinkTarget")
	if err != nil {
		return EntryInfo{}, err
	}
	basic, err := parseWriteInfo(raw, false)
	if err != nil {
		return EntryInfo{}, err
	}
	if metadata := raw["metadata"]; len(metadata) > 0 && string(metadata) != "null" {
		var values map[string]*string
		if err := json.Unmarshal(metadata, &values); err != nil {
			return EntryInfo{}, fmt.Errorf("decode metadata: %w", err)
		}
		for key, value := range values {
			if value == nil {
				return EntryInfo{}, fmt.Errorf("metadata value for %q must be a string", key)
			}
		}
	}
	entry := EntryInfo{WriteInfo: basic}
	if kind, ok := payload["type"].(string); ok && kind == string(FileSymlink) {
		t := FileSymlink
		entry.Type = &t
	}
	if raw["modified_time"] == nil {
		raw["modified_time"] = raw["modifiedTime"]
	}
	for _, field := range []struct {
		name string
		dest any
	}{
		{"size", &entry.Size}, {"mode", &entry.Mode}, {"permissions", &entry.Permissions},
		{"owner", &entry.Owner}, {"group", &entry.Group}, {"modified_time", &entry.ModifiedTime},
	} {
		value := raw[field.name]
		if len(value) == 0 || string(value) == "null" {
			return EntryInfo{}, fmt.Errorf("missing filesystem entry field %s", field.name)
		}
		if err := json.Unmarshal(value, field.dest); err != nil {
			return EntryInfo{}, fmt.Errorf("decode filesystem entry %s: %w", field.name, err)
		}
	}
	target := raw["symlink_target"]
	if target == nil {
		target = raw["symlinkTarget"]
	}
	if target != nil {
		if err := json.Unmarshal(target, &entry.SymlinkTarget); err != nil {
			return EntryInfo{}, err
		}
	}
	return entry, nil
}
