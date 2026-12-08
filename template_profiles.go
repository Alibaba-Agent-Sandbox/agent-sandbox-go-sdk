package sandbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// TemplateSize identifies one physical template size. CPU is a whole number
// of vCPUs, and MemorySize is the memory size in MB.
type TemplateSize struct {
	CPU        float32 `json:"cpu"`
	MemorySize int32   `json:"memory_size"`
}

// TemplateProfile is the cloud state of one size of a managed template.
type TemplateProfile struct {
	TemplateSize
	unavailable    bool
	TemplateID     string                    `json:"template_id"`
	Status         *PublicTemplateStatusInfo `json:"status,omitempty"`
	OperationState string                    `json:"operation_state,omitempty"`
	Error          *TemplateProfileError     `json:"error,omitempty"`
}

// TemplateProfileError contains the fields returned for a failed physical operation.
type TemplateProfileError struct {
	Code      *string `json:"code,omitempty"`
	RequestID *string `json:"request_id,omitempty"`
}

func (s TemplateSize) String() string {
	return strconv.FormatInt(int64(s.CPU), 10) + "/" + strconv.FormatInt(int64(s.MemorySize), 10)
}

var physicalProfileName = regexp.MustCompile(`^abx_([A-Za-z0-9][A-Za-z0-9_-]*)_([1-9][0-9]*)_([1-9][0-9]*)(_d)?$`)
var logicalName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,35}$`)

func profileName(name string, size TemplateSize, defaultSize bool) (string, error) {
	physical := "abx_" + name + "_" + strings.Replace(size.String(), "/", "_", 1)
	if defaultSize {
		physical += "_d"
	}
	if !logicalName.MatchString(name) || len(physical) > 36 {
		return "", fmt.Errorf("sandbox: invalid template name %q for size %s (physical names must be 1–36 ASCII letters, digits, hyphens or underscores)", name, size)
	}
	return physical, nil
}

func validateSelector(cpu *float32, memory *int32) error {
	if cpu != nil {
		n := float64(*cpu)
		if !(n > 0) || math.IsInf(n, 0) || math.Trunc(n) != n {
			return errors.New("sandbox: CPU must be a positive whole number of vCPUs")
		}
	}
	if memory != nil && *memory < 1 {
		return errors.New("sandbox: MemorySize must be a positive integer in MB")
	}
	return nil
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

func creationSizes(name string, declared TemplateSize, file string) ([]TemplateSize, error) {
	if err := validateSelector(&declared.CPU, &declared.MemorySize); err != nil {
		return nil, err
	}
	if float64(declared.CPU) >= math.Exp2(63) {
		return nil, errors.New("sandbox: CPU must be less than 2^63 for a multi-size template")
	}
	all := []TemplateSize{declared, {2, 4096}, {4, 8192}, {8, 16384}}
	if file != "" {
		input, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("sandbox: read template profiles file: %w", err)
		}
		if !utf8.Valid(input) {
			return nil, errors.New("sandbox: expected UTF-8 in template profiles file")
		}
		var extra []json.RawMessage
		if err := json.Unmarshal(input, &extra); err != nil || extra == nil {
			return nil, errors.New("sandbox: template profiles file must contain a JSON array of sizes")
		}
		for i, raw := range extra {
			row, err := profileFields(raw)
			if err != nil {
				return nil, fmt.Errorf("template profile %d: %w", i, err)
			}
			cpu, mem := row["cpu"], row["memory_size"]
			var size TemplateSize
			if len(row) != 2 || cpu == nil || mem == nil || bytes.Equal(cpu, []byte("null")) || bytes.Equal(mem, []byte("null")) ||
				json.Unmarshal(cpu, &size.CPU) != nil || json.Unmarshal(mem, &size.MemorySize) != nil {
				return nil, fmt.Errorf("sandbox: template profile %d must contain numeric cpu and integer memory_size", i)
			}
			// Decode validates that cpu was a JSON number. Check its original
			// decimal value as well: a conversion to the POP float32 field can
			// otherwise silently turn a fractional or larger integer into another size.
			exact, ok := new(big.Rat).SetString(string(cpu))
			if !ok || !exact.IsInt() || !exact.Num().IsInt64() || exact.Cmp(new(big.Rat).SetFloat64(float64(size.CPU))) != 0 {
				return nil, fmt.Errorf("template profile %d: cpu must be a whole number exactly representable by the template API", i)
			}
			if err := validateSelector(&size.CPU, &size.MemorySize); err != nil {
				return nil, fmt.Errorf("template profile %d: %w", i, err)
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
		if _, err := profileName(name, size, size == declared); err != nil {
			return nil, err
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

func selectTemplateProfile(profiles []TemplateProfile, cpu *float32, memory *int32) (TemplateProfile, error) {
	if err := validateSelector(cpu, memory); err != nil {
		return TemplateProfile{}, err
	}
	if len(profiles) == 0 {
		return TemplateProfile{}, errors.New("sandbox: template has no recorded sizes")
	}
	if cpu == nil && memory == nil {
		return profiles[0], nil
	}
	var selected TemplateProfile
	var available, matches []string
	for _, p := range profiles {
		available = append(available, p.TemplateSize.String())
		if cpu != nil && *cpu != p.CPU || memory != nil && *memory != p.MemorySize {
			continue
		}
		selected = p
		matches = append(matches, p.TemplateSize.String())
	}
	if len(matches) > 1 {
		return TemplateProfile{}, fmt.Errorf("sandbox: multiple template sizes match: %s; supply both CPU and MemorySize", strings.Join(matches, ", "))
	}
	if len(matches) == 0 {
		var request []string
		if cpu != nil {
			request = append(request, fmt.Sprintf("CPU=%g", *cpu))
		}
		if memory != nil {
			request = append(request, fmt.Sprintf("MemorySize=%d", *memory))
		}
		return TemplateProfile{}, fmt.Errorf("sandbox: no matching template size for %s; available (vCPU/MB): %s", strings.Join(request, ", "), strings.Join(available, ", "))
	}
	return selected, nil
}

// ResolveTemplateIDRequest selects a physical template by its vCPUs, memory, or both.
type ResolveTemplateIDRequest struct {
	TeamID     string
	TemplateID string
	CPU        *float32
	MemorySize *int32
}

// ResolveID returns the physical template ID to use for the selected size (for
// example when managing that size's warm pool). It does not start an instance.
func (s TemplateService) ResolveID(ctx context.Context, req ResolveTemplateIDRequest) (string, error) {
	profile, _, err := s.resolveSize(ctx, req, false)
	return profile.TemplateID, err
}

func (s TemplateService) resolveSize(ctx context.Context, req ResolveTemplateIDRequest, forLaunch bool) (TemplateProfile, string, error) {
	if err := validateSelector(req.CPU, req.MemorySize); err != nil {
		return TemplateProfile{}, "", err
	}
	r, err := s.GetInfo(ctx, GetTemplateRequest{TeamID: req.TeamID, TemplateID: req.TemplateID})
	if err != nil {
		return TemplateProfile{}, "", err
	}
	t := r.Template
	if t.TemplateType == nil || *t.TemplateType != "default" {
		return TemplateProfile{}, "", errors.New("sandbox: size selection requires an ordinary template")
	}
	if t.Management != nil && t.Management.State != "active" && (forLaunch || t.Management.State != "updating") {
		return TemplateProfile{}, "", fmt.Errorf("sandbox: template is %s", t.Management.State)
	}
	if len(t.Profiles) == 0 && t.Name != nil {
		if err := s.c.guardUncertainProfile(ctx, req.TeamID, t.TemplateID, *t.Name); err != nil {
			return TemplateProfile{}, "", err
		}
	}
	profiles := t.Profiles
	if len(profiles) == 0 {
		if req.CPU == nil && req.MemorySize == nil {
			return TemplateProfile{TemplateID: t.TemplateID}, t.TemplateID, nil
		}
		rt := t.RuntimeConfig
		if rt == nil || req.CPU != nil && rt.CPU == nil || req.MemorySize != nil && rt.MemorySize == nil {
			return TemplateProfile{}, "", errors.New("sandbox: template details did not return the requested size fields")
		}
		profiles = []TemplateProfile{{TemplateID: t.TemplateID, TemplateSize: TemplateSize{pointerValue(rt.CPU), pointerValue(rt.MemorySize)}}}
	} else if forLaunch {
		for _, p := range profiles {
			if p.Status == nil || p.Status.State != "ready" || p.OperationState != "done" {
				state := "unknown"
				if p.Status != nil {
					state = p.Status.State
				}
				return TemplateProfile{}, "", fmt.Errorf("sandbox: template size %s cannot start (build %s, operation %s)", p.TemplateSize, state, p.OperationState)
			}
		}
	}
	p, err := selectTemplateProfile(profiles, req.CPU, req.MemorySize)
	if err == nil && p.unavailable {
		return TemplateProfile{}, "", errors.New("sandbox: the selected physical template is no longer visible")
	}
	return p, t.TemplateID, err
}
