package sandbox

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Size selection reads the existing template identity; it never creates a size
// or changes the physical ID returned by CreateSandbox.
type templateSelectionSize struct {
	cpu    float64
	memory int64
}

func (s templateSelectionSize) label(separator string) string {
	cpu := strconv.FormatFloat(s.cpu, 'f', -1, 64)
	if s.cpu == 0 {
		cpu = "0"
	}
	return strings.Replace(cpu, ".", "p", 1) + separator + strconv.FormatInt(s.memory, 10)
}

func (s templateSelectionSize) matches(row map[string]any) bool {
	runtime := obj(row["runtimeConfig"])
	cpu, ok := new(big.Rat).SetString(fmt.Sprint(runtime["cpu"]))
	want, valid := new(big.Rat).SetString(strconv.FormatFloat(s.cpu, 'f', -1, 64))
	memory, mok := new(big.Rat).SetString(fmt.Sprint(runtime["memorySize"]))
	return ok && valid && mok && cpu.Cmp(want) == 0 && memory.Cmp(new(big.Rat).SetInt64(s.memory)) == 0
}

type templateSelectionFamily struct {
	id, manifest, name string
	sizes              []templateSelectionSize
}

var selectionName = regexp.MustCompile(`(?s)^abx_(.+)_(-?[0-9]+(?:p[0-9]+)?)_(-?[0-9]+)(_d)?$`)
var selectionSetID = regexp.MustCompile(`^[0-9a-f]{32}$`)

func hasSelectionMarker(row map[string]any) bool {
	for _, raw := range sliceValue(row["resourceTags"]) {
		tag := obj(raw)
		if tag["tagKey"] == "abx-profile-set" && selectionSetID.MatchString(stringField(tag, "tagValue")) {
			return true
		}
	}
	return false
}

func selectionFamily(row map[string]any) *templateSelectionFamily {
	name := stringField(row, "name")
	match := selectionName.FindStringSubmatch(name)
	if len(match) == 0 || (row["templateType"] != nil && row["templateType"] != "" && row["templateType"] != "default") {
		return nil
	}
	tags := map[string]string{}
	for _, raw := range sliceValue(row["resourceTags"]) {
		tag := obj(raw)
		key := stringField(tag, "tagKey")
		if key != "abx-profile-set" && key != "abx-profile-sizes" {
			continue
		}
		if _, duplicate := tags[key]; duplicate {
			return nil
		}
		tags[key] = stringField(tag, "tagValue")
	}
	if !selectionSetID.MatchString(tags["abx-profile-set"]) || tags["abx-profile-sizes"] == "" {
		return nil
	}
	family := &templateSelectionFamily{id: tags["abx-profile-set"], manifest: tags["abx-profile-sizes"], name: match[1]}
	seen := map[templateSelectionSize]bool{}
	member := false
	for i, entry := range strings.Split(family.manifest, ".") {
		c, m, found := strings.Cut(entry, "x")
		cpu, ce := strconv.ParseFloat(strings.Replace(c, "p", ".", 1), 64)
		memory, me := strconv.ParseInt(m, 10, 64)
		size := templateSelectionSize{cpu, memory}
		if !found || ce != nil || me != nil || math.IsNaN(cpu) || math.IsInf(cpu, 0) || seen[size] || size.label("x") != entry {
			return nil
		}
		if i > 1 {
			previous := family.sizes[i-1]
			if previous.cpu > cpu || previous.cpu == cpu && previous.memory > memory {
				return nil
			}
		}
		seen[size] = true
		family.sizes = append(family.sizes, size)
		if family.cloudName(i) == name {
			member = size.matches(row)
		}
	}
	if !member {
		return nil
	}
	return family
}

func sliceValue(value any) []any { rows, _ := value.([]any); return rows }

func (f *templateSelectionFamily) cloudName(index int) string {
	name := "abx_" + f.name + "_" + f.sizes[index].label("_")
	if index == 0 {
		name += "_d"
	}
	return name
}

func selectionIdentity(row map[string]any, team, action string, metadata ResponseMetadata) error {
	if row["teamId"] != team || stringField(row, "templateId") == "" {
		field := "$.template"
		if action == "ListTemplates" {
			field = "$.templates"
		}
		return &ContractError{Action: action, Field: field, RequestID: metadata.RequestID, StatusCode: metadata.StatusCode}
	}
	return nil
}

func readSelectionTemplate(ctx context.Context, c *Client, team, id string) (map[string]any, ResponseMetadata, error) {
	p := controlRequest{action: "GetTemplate", path: map[string]string{"teamId": team, "templateId": id}}
	r, err := p.execute(ctx, c)
	if err != nil {
		return nil, r.Metadata, err
	}
	row := obj(r.Body["template"])
	return row, r.Metadata, selectionIdentity(row, team, p.action, r.Metadata)
}

func selectionDetails(ctx context.Context, c *Client, team string, row map[string]any, metadata ResponseMetadata) (map[string]any, error) {
	if err := selectionIdentity(row, team, "ListTemplates", metadata); err != nil {
		return nil, err
	}
	runtime := obj(row["runtimeConfig"])
	if runtime["cpu"] != nil && runtime["memorySize"] != nil {
		return row, nil
	}
	detail, meta, err := readSelectionTemplate(ctx, c, team, stringField(row, "templateId"))
	if err != nil {
		return nil, err
	}
	if detail["name"] != row["name"] || detail["templateId"] != row["templateId"] {
		return nil, &ContractError{Action: "GetTemplate", Field: "$.template", RequestID: meta.RequestID, StatusCode: meta.StatusCode}
	}
	return detail, nil
}

func eachSelectionTemplate(ctx context.Context, c *Client, team string, query url.Values, visit func(map[string]any, ResponseMetadata) error) error {
	p := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: query}
	seen := map[string]bool{}
	for {
		r, err := p.execute(ctx, c)
		if err != nil {
			return err
		}
		for _, raw := range sliceValue(r.Body["templates"]) {
			if err := visit(obj(raw), r.Metadata); err != nil {
				return err
			}
		}
		next := stringField(r.Body, "nextToken")
		if next == "" {
			return nil
		}
		if seen[next] {
			return &ContractError{Action: p.action, Field: "$.nextToken", RequestID: r.Metadata.RequestID, StatusCode: r.Metadata.StatusCode}
		}
		seen[next] = true
		p.query.Set("nextToken", next)
	}
}

func (p controlRequest) selectTemplateSize(ctx context.Context, c *Client, cpu *float64, memory *int32) (controlRequest, error) {
	if cpu == nil && memory == nil {
		return p, nil
	}
	if cpu == nil || memory == nil {
		return p, errors.New("sandbox: CPU and MemorySize must be supplied together")
	}
	if math.IsNaN(*cpu) || math.IsInf(*cpu, 0) {
		return p, errors.New("sandbox: CPU must be a JSON number")
	}
	if p.body["snapshotId"] != nil || p.body["snapshotName"] != nil {
		return p, errors.New("sandbox: snapshot recovery does not select a template size")
	}
	wanted := templateSelectionSize{*cpu, int64(*memory)}
	team := p.path["teamId"]
	id, name := stringField(p.body, "templateId"), stringField(p.body, "templateName")
	var seed map[string]any
	var err error
	if _, nameSupplied := p.body["templateName"]; nameSupplied {
		candidates := map[string]map[string]any{}
		err = eachSelectionTemplate(ctx, c, team, url.Values{}, func(row map[string]any, metadata ResponseMetadata) error {
			actual := stringField(row, "name")
			match := selectionName.FindStringSubmatch(actual)
			if actual != name && (len(match) == 0 || match[1] != name || match[4] != "_d" || !hasSelectionMarker(row)) {
				return nil
			}
			row, err = selectionDetails(ctx, c, team, row, metadata)
			if err != nil {
				return err
			}
			family := selectionFamily(row)
			if actual == name || family != nil && family.name == name {
				candidates[stringField(row, "templateId")] = row
			}
			return nil
		})
		if err == nil && len(candidates) != 1 {
			err = errors.New("sandbox: template name must match exactly one template in the specified Team")
		}
		for _, row := range candidates {
			seed = row
		}
	} else {
		seed, _, err = readSelectionTemplate(ctx, c, team, id)
	}
	if err != nil {
		return p, err
	}
	id = stringField(seed, "templateId")
	if !wanted.matches(seed) {
		family := selectionFamily(seed)
		if family == nil {
			return p, errors.New("sandbox: no matching template size")
		}
		chosenName := ""
		for index, size := range family.sizes {
			if size == wanted {
				chosenName = family.cloudName(index)
			}
		}
		if chosenName == "" {
			return p, errors.New("sandbox: no matching template size")
		}
		matches := map[string]bool{}
		query := url.Values{"resourceTags": {fmt.Sprintf(`[{"tagKey":"abx-profile-set","tagValue":"%s"}]`, family.id)}}
		err = eachSelectionTemplate(ctx, c, team, query, func(row map[string]any, metadata ResponseMetadata) error {
			if stringField(row, "name") != chosenName {
				return nil
			}
			row, err = selectionDetails(ctx, c, team, row, metadata)
			if err != nil {
				return err
			}
			other := selectionFamily(row)
			if other != nil && other.id == family.id && other.manifest == family.manifest && other.name == family.name && stringField(row, "name") == chosenName && wanted.matches(row) {
				matches[stringField(row, "templateId")] = true
			}
			return nil
		})
		if err != nil {
			return p, err
		}
		if len(matches) != 1 {
			return p, errors.New("sandbox: the requested template size must identify one physical template")
		}
		for selected := range matches {
			id = selected
		}
	}
	if id == "" {
		return p, errors.New("sandbox: the selected template has no physical ID")
	}
	p.body = maps.Clone(p.body)
	delete(p.body, "templateName")
	p.body["templateId"] = id
	return p, nil
}
