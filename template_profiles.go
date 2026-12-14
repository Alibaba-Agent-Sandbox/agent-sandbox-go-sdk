package sandbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// TemplateSize identifies one physical template size in vCPUs and MB.
type TemplateSize struct {
	CPU        float64 `json:"cpu"`
	MemorySize int32   `json:"memory_size"`
}

// TemplateProfile is the cloud state of one size of a managed template.
type TemplateProfile struct {
	TemplateSize
	CloudName  string                    `json:"cloud_name,omitempty"`
	TemplateID string                    `json:"template_id"`
	Status     *PublicTemplateStatusInfo `json:"status,omitempty"`
}

func (s TemplateSize) String() string {
	return s.cpuText() + "/" + strconv.FormatInt(int64(s.MemorySize), 10)
}

func (s TemplateSize) cpuText() string {
	if s.CPU == 0 {
		return "0"
	}
	if math.Trunc(s.CPU) == s.CPU {
		return strconv.FormatFloat(s.CPU, 'f', 0, 64)
	}
	return strconv.FormatFloat(s.CPU, 'f', -1, 64)
}

// A dot separates sizes in the tag. Keep existing integer names and tags unchanged.
func (s TemplateSize) encoded(separator string) string {
	return strings.Replace(s.cpuText(), ".", "p", 1) + separator + strconv.FormatInt(int64(s.MemorySize), 10)
}

func (s TemplateSize) matchesCPU(raw string) bool {
	actual, ok := new(big.Rat).SetString(raw)
	expected, _ := new(big.Rat).SetString(s.cpuText())
	return ok && actual.Cmp(expected) == 0
}

const templateProfilesEnv = "AGENT_SANDBOX_TEMPLATE_PROFILES"

var physicalProfileName = regexp.MustCompile(`(?s)^abx_(.+)_(-?[0-9]+(?:p[0-9]+)?)_(-?[0-9]+)(_d)?$`)

func profileName(name string, size TemplateSize, defaultSize bool) string {
	physical := "abx_" + name + "_" + size.encoded("_")
	if defaultSize {
		physical += "_d"
	}
	return physical
}

func wholeProfileCPU(v any) (int64, bool) {
	if i, ok := numberAsInt(v); ok {
		return i, true
	}
	n, ok := v.(json.Number)
	if !ok {
		return 0, false
	}
	x, ok := new(big.Rat).SetString(n.String())
	if !ok || !x.IsInt() || !x.Num().IsInt64() {
		return 0, false
	}
	return x.Num().Int64(), true
}

func creationSizes(name string, declared TemplateSize, profilesJSON string) ([]TemplateSize, error) {
	if name == "" {
		return nil, errors.New("sandbox: multi-size templates require a nonempty name")
	}
	all := []TemplateSize{declared}
	if profilesJSON == "" {
		all = append(all, TemplateSize{2, 4096}, TemplateSize{4, 8192}, TemplateSize{8, 16384})
	} else {
		var configured []json.RawMessage
		if err := json.Unmarshal([]byte(profilesJSON), &configured); err != nil || configured == nil {
			return nil, fmt.Errorf("sandbox: %s must be a JSON array of sizes", templateProfilesEnv)
		}
		for i, raw := range configured {
			row, err := profileFields(raw)
			if err != nil {
				return nil, fmt.Errorf("sandbox: %s[%d]: %w", templateProfilesEnv, i, err)
			}
			cpu, mem := row["cpu"], row["memory_size"]
			var size TemplateSize
			if len(row) != 2 || cpu == nil || mem == nil || bytes.Equal(cpu, []byte("null")) || bytes.Equal(mem, []byte("null")) ||
				json.Unmarshal(cpu, &size.CPU) != nil || json.Unmarshal(mem, &size.MemorySize) != nil {
				return nil, fmt.Errorf("sandbox: %s[%d] must contain numeric cpu and integer memory_size", templateProfilesEnv, i)
			}
			if !size.matchesCPU(string(cpu)) {
				return nil, fmt.Errorf("sandbox: %s[%d]: cpu would be rounded to %s", templateProfilesEnv, i, size.cpuText())
			}
			all = append(all, size)
		}
	}
	sizes := make([]TemplateSize, 0, len(all))
	seen := make(map[TemplateSize]bool, len(all))
	for _, size := range all {
		if seen[size] {
			continue
		}
		seen[size] = true
		sizes = append(sizes, size)
	}
	rest := sizes[1:]
	sort.Slice(rest, func(i, j int) bool {
		if rest[i].CPU == rest[j].CPU {
			return rest[i].MemorySize < rest[j].MemorySize
		}
		return rest[i].CPU < rest[j].CPU
	})
	return sizes, nil
}

// json.Unmarshal into a map silently replaces earlier values of the same key.
func profileFields(raw []byte) (map[string]json.RawMessage, error) {
	parser := json.NewDecoder(bytes.NewReader(raw))
	first, err := parser.Token()
	if err != nil || first != json.Delim('{') {
		return nil, errors.New("expected a size object")
	}
	fields := make(map[string]json.RawMessage, 2)
	for parser.More() {
		k, err := parser.Token()
		if err != nil {
			return nil, err
		}
		key := k.(string)
		if _, ok := fields[key]; ok {
			return nil, fmt.Errorf("duplicate key %q", key)
		}
		var value json.RawMessage
		if err := parser.Decode(&value); err != nil {
			return nil, err
		}
		fields[key] = value
	}
	return fields, nil
}

func templateProfileIndex(profiles []TemplateProfile, cpu float64, memory int32) (int, error) {
	var available []string
	for i, p := range profiles {
		if p.CPU == cpu && p.MemorySize == memory {
			return i, nil
		}
		available = append(available, p.TemplateSize.String())
	}
	return -1, fmt.Errorf("sandbox: no matching template size for CPU=%g, MemorySize=%d; available (vCPU/MB): %s", cpu, memory, strings.Join(available, ", "))
}
