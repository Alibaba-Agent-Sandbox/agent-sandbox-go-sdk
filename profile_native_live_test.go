package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func liveProfileReady(actual, expected, state string) (bool, error) {
	if actual != "" && actual != expected {
		return false, errors.New("physical ID changed after Template.Create")
	}
	if state == "error" {
		return false, errors.New("template build failed")
	}
	return actual == expected && state == "ready", nil
}

// A temporarily incomplete list is retryable only when it still matches this
// creation receipt. Conflicting IDs, failed writes, or cloud errors end the wait.
func isPendingLiveProfileRead(err error, defaultID string, accepted map[TemplateSize]string) bool {
	var partial *TemplateOperationError
	if !errors.As(err, &partial) {
		var api *APIError
		return errors.As(err, &api) && api.StatusCode == 404 && api.Code == "TemplateNotFound"
	}
	if !errors.Is(err, errProfileSizeNotVisible) || partial.TemplateID != defaultID ||
		len(partial.MissingSizes) == 0 || len(partial.MissingSizes) >= len(accepted) ||
		partial.FailedTemplateID != "" || len(partial.TemplateWrites) != 0 {
		return false
	}
	visible := maps.Clone(accepted)
	for _, size := range partial.MissingSizes {
		if visible[size] == "" || visible[size] == defaultID {
			return false
		}
		delete(visible, size)
	}
	expectedIDs := make(map[string]bool, len(visible))
	for _, id := range visible {
		expectedIDs[id] = true
	}
	for _, id := range partial.RemainingTemplateIDs {
		if !expectedIDs[id] {
			return false
		}
		delete(expectedIDs, id)
	}
	return len(expectedIDs) == 0
}

func TestPendingLiveProfileReadMatchesCreate(t *testing.T) {
	sizes := map[TemplateSize]string{{2, 4096}: "default", {4, 8192}: "large"}
	partial := &TemplateOperationError{TemplateID: "default", RemainingTemplateIDs: []string{"default"}, MissingSizes: []TemplateSize{{4, 8192}}, Cause: errProfileSizeNotVisible}
	if !isPendingLiveProfileRead(partial, "default", sizes) || !isPendingLiveProfileRead(&APIError{StatusCode: 404, Code: "TemplateNotFound"}, "default", sizes) {
		t.Fatal("lost temporary visibility")
	}
	for _, change := range []func(*TemplateOperationError){
		func(p *TemplateOperationError) { p.TemplateID = "replacement" },
		func(p *TemplateOperationError) { p.RemainingTemplateIDs = []string{"different"} },
		func(p *TemplateOperationError) { p.MissingSizes = []TemplateSize{{1, 2048}} },
		func(p *TemplateOperationError) { p.MissingSizes = []TemplateSize{{2, 4096}} },
		func(p *TemplateOperationError) { p.FailedTemplateID = "failed" },
		func(p *TemplateOperationError) { p.TemplateWrites = []TemplateWriteReceipt{{}} },
		func(p *TemplateOperationError) { p.Cause = errors.New("name conflict") },
	} {
		candidate := *partial
		change(&candidate)
		if isPendingLiveProfileRead(&candidate, "default", sizes) {
			t.Fatal("retrying a different template or error")
		}
	}
}

func TestProfileReadinessChecksCreationReceipt(t *testing.T) {
	for _, tc := range []struct {
		id, state      string
		ready, invalid bool
	}{
		{"", "ready", false, false}, {"accepted", "building", false, false}, {"accepted", "ready", true, false},
		{"replacement", "building", false, true}, {"accepted", "error", false, true},
	} {
		ready, err := liveProfileReady(tc.id, "accepted", tc.state)
		if ready != tc.ready || (err != nil) != tc.invalid {
			t.Errorf("id=%q state=%q: ready=%t, err=%v", tc.id, tc.state, ready, err)
		}
	}
}

func logHostedProfileResult(t *testing.T, method string, result any, meta ResponseMetadata, code *string, fields map[string]any) {
	t.Helper()
	fields["method"], fields["return_type"], fields["http"], fields["code"] = method, fmt.Sprintf("%T", result), meta.StatusCode, code
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("PROFILE_RESULT %s", data)
}

// Enumerate actual resources. A unique tag, expected physical name and Team must all match.
func ownedLiveProfiles(ctx context.Context, c *Client, team, tag, marker string, names map[string]bool) (map[string]string, error) {
	found := map[string]string{}
	query := url.Values{"resourceTags": {fmt.Sprintf(`[{"tagKey":%q,"tagValue":%q}]`, tag, marker)}, "maxResults": {"100"}}
	request := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: query}
	for {
		r, err := request.physical(ctx, c)
		if err != nil {
			return nil, err
		}
		for _, item := range r.Body["templates"].([]any) {
			row := obj(item)
			id, _ := row["templateId"].(string)
			name, _ := row["name"].(string)
			if row["teamId"] != team || id == "" || !names[name] {
				continue
			}
			tags, _ := row["resourceTags"].([]any)
			for _, item := range tags {
				if entry := obj(item); entry["tagKey"] == tag && entry["tagValue"] == marker {
					found[id] = name
				}
			}
		}
		next, _ := r.Body["nextToken"].(string)
		if next == "" {
			return found, nil
		}
		query.Set("nextToken", next)
	}
}

// Runs against an existing Team and image. Only this test's marked resources are modified.
func TestHostedNativeTemplateProfiles(t *testing.T) {
	if os.Getenv("SDK_LIVE_TEMPLATE_PROFILES") != "1" {
		t.Skip("set SDK_LIVE_TEMPLATE_PROFILES=1 to exercise hosted multi-size templates")
	}
	cfg, team := liveConfig(t)
	image := os.Getenv("SDK_ACCEPTANCE_TEMPLATE_IMAGE")
	if image == "" {
		t.Fatal("set SDK_ACCEPTANCE_TEMPLATE_IMAGE to an image accessible to this Team")
	}
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES", `[{"cpu":4,"memory_size":12288},{"cpu":2,"memory_size":4096}]`)
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var nonce [6]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	marker, tag := hex.EncodeToString(nonce[:]), "sdk-go-profile-test"
	name := "gp" + marker
	names := map[string]bool{"abx_" + name + "_2_4096_d": true, "abx_" + name + "_4_12288": true}
	query := ListTemplatesRequest{TeamID: team, MaxResults: Ptr(int32(1)), ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: &tag, TagValue: &marker}}}
	ctx, cancel := context.WithTimeout(t.Context(), 7*time.Minute)
	defer cancel()
	ids := map[string]string{} // Physical IDs and names from the create receipts.
	defaultID, selected := "", ""
	member := func(action, id string) controlRequest {
		return controlRequest{action: action, path: map[string]string{"teamId": team, "templateId": id}}
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if defaultID != "" {
			deleted, err := reader.Template.Delete(cleanup, DeleteTemplateRequest{TeamID: team, TemplateID: defaultID})
			if err != nil {
				t.Errorf("Template.Delete: %v", popLiveError(err))
			} else {
				logHostedProfileResult(t, "Template.Delete", deleted, deleted.ResponseMetadata, deleted.Code,
					map[string]any{"request_id_present": pointerValue(deleted.RequestID) != ""})
			}
		}
		left, err := ownedLiveProfiles(cleanup, reader, team, tag, marker, names)
		if err != nil {
			t.Errorf("could not enumerate remaining test resources: %v", popLiveError(err))
		}
		if left == nil {
			left = map[string]string{}
		}
		for id, cloudName := range ids {
			left[id] = cloudName
		}
		for _, defaultMember := range []bool{false, true} {
			for id, cloudName := range left {
				if strings.HasSuffix(cloudName, "_d") != defaultMember {
					continue
				}
				ids[id] = cloudName
				actual, err := member("GetTemplate", id).physical(cleanup, reader)
				var api *APIError
				if errors.As(err, &api) && api.StatusCode == 404 && api.Code == "TemplateNotFound" {
					continue // The list still showed a template that is already gone.
				}
				if err != nil {
					t.Errorf("checking physical cleanup: %v", popLiveError(err))
					continue
				}
				row := obj(actual.Body["template"])
				if row["templateId"] != id || row["teamId"] != team || row["name"] != cloudName {
					t.Error("physical template identity changed; individual deletion skipped")
					continue
				}
				t.Error("a test-owned template required individual cleanup")
				if _, err := member("DeleteTemplate", id).physical(cleanup, reader); err != nil {
					t.Errorf("physical cleanup: %v", popLiveError(err))
				}
			}
		}
		verified := 0
		for id := range ids {
			_, err := member("GetTemplate", id).physical(cleanup, reader)
			var api *APIError
			if !errors.As(err, &api) || api.StatusCode != 404 || api.Code != "TemplateNotFound" {
				t.Errorf("could not verify physical template deletion: %v", popLiveError(err))
			} else {
				verified++
			}
		}
		t.Logf("TEMPLATE_CLEANUP verified HTTP 404 TemplateNotFound for %d/%d physical IDs", verified, len(ids))
	})

	res, err := client.Template.Create(ctx, CreateTemplateRequest{
		TeamID: Ptr(team), Name: name, ResourceTags: []CreateTemplateResourceTagsItem{{TagKey: &tag, TagValue: &marker}},
		BuildConfig:   TemplateBuildConfig{Image: image},
		RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(float64(2)), MemorySize: Ptr(int32(4096)), AllowInternetAccess: Ptr(true)}),
	})
	if err != nil {
		var partial *TemplateOperationError
		if errors.As(err, &partial) {
			if partial.TemplateID != "" {
				ids[partial.TemplateID] = "abx_" + name + "_2_4096_d"
			}
		}
		t.Fatalf("Template.Create: %v", popLiveError(err))
	}
	for _, p := range res.Template.Profiles {
		if p.TemplateID != "" {
			ids[p.TemplateID] = p.CloudName
		}
	}
	defaultID = res.Template.TemplateID
	if defaultID == "" {
		t.Fatal("Template.Create returned an empty template ID")
	}
	ids[defaultID] = "abx_" + name + "_2_4096_d"
	received := map[TemplateSize]string{}
	labels := map[string]string{}
	var createdProfiles []map[string]any
	for i, profile := range res.Template.Profiles {
		if profile.TemplateID == "" || profile.Status != nil {
			t.Fatal("Template.Create did not return an accepted ID for each size without a build state")
		}
		received[profile.TemplateSize] = profile.TemplateID
		labels[profile.TemplateID] = fmt.Sprintf("<T%d>", i+1)
		createdProfiles = append(createdProfiles, map[string]any{"cpu": profile.CPU, "memory_size": profile.MemorySize,
			"template_id": labels[profile.TemplateID]})
	}
	if len(res.Template.Profiles) != len(names) || len(received) != len(names) || len(ids) != len(names) || received[TemplateSize{2, 4096}] != defaultID || labels[defaultID] != "<T1>" {
		t.Fatal("Template.Create must return a distinct ID for each expected size, including the default")
	}
	logHostedProfileResult(t, "Template.Create", res, res.ResponseMetadata, res.Code,
		map[string]any{"template": map[string]any{"template_id": labels[defaultID], "profiles": createdProfiles}})
	if err := os.Unsetenv("AGENT_SANDBOX_TEMPLATE_PROFILES"); err != nil {
		t.Fatal(err)
	}

	// The accepted IDs can take time to appear in the Team's template list.
	readiness, stopWaiting := context.WithTimeout(ctx, 5*time.Minute)
	defer stopWaiting()
	waitReady := func(lookup string) *TemplateGetResult {
		t.Helper()
		for {
			info, err := reader.Template.GetInfo(readiness, GetTemplateRequest{TeamID: team, TemplateID: lookup})
			if err != nil {
				if !isPendingLiveProfileRead(err, defaultID, received) {
					t.Fatalf("Template.GetInfo: %v", popLiveError(err))
				}
			} else {
				if info.Template.TemplateID != defaultID || pointerValue(info.Template.Name) != name || len(info.Template.Profiles) != len(names) {
					t.Fatal("Template.GetInfo did not return the public name, default ID and expected sizes")
				}
				ready := true
				seen := map[string]bool{}
				for _, p := range info.Template.Profiles {
					expected := fmt.Sprintf("abx_%s_%g_%d", name, p.CPU, p.MemorySize)
					if p.TemplateSize == (TemplateSize{2, 4096}) {
						expected += "_d"
					}
					if !names[expected] || p.CloudName != expected || seen[p.CloudName] {
						t.Fatal("unexpected or duplicated physical profile name or size")
					}
					seen[p.CloudName] = true
					state := ""
					if p.Status != nil && p.Status.State != nil {
						state = *p.Status.State
					}
					built, err := liveProfileReady(p.TemplateID, received[p.TemplateSize], state)
					if err != nil {
						t.Fatalf("%s: %v", p.CloudName, err)
					}
					ready = ready && built
				}
				if ready {
					return info
				}
			}
			select {
			case <-readiness.Done():
				t.Fatal("template visibility or readiness deadline: ", readiness.Err())
			case <-time.After(2 * time.Second):
			}
		}
	}
	waitReady(defaultID)
	selected = received[TemplateSize{4, 12288}]
	if selected == "" || selected == defaultID {
		t.Fatal("the selected size lacks its own ID")
	}
	info := waitReady(selected)
	var observedProfiles []map[string]any
	for _, p := range info.Template.Profiles {
		if p.Status == nil || pointerValue(p.Status.State) != "ready" || p.TemplateID != received[p.TemplateSize] {
			t.Fatal("member lookup did not return the same ready sizes and IDs")
		}
		observedProfiles = append(observedProfiles, map[string]any{"cpu": p.CPU, "memory_size": p.MemorySize, "template_id": labels[p.TemplateID], "state": p.Status.State})
	}
	logHostedProfileResult(t, "Template.GetInfo", info, info.ResponseMetadata, info.Code,
		map[string]any{"ids_match_create": true, "template": map[string]any{"template_id": labels[info.Template.TemplateID], "profiles": observedProfiles}})
	listed := 0
	for {
		page, err := reader.Template.List(ctx, query)
		if err != nil {
			t.Fatalf("Template.List: %v", popLiveError(err))
		}
		templateRows := []map[string]string{}
		for _, item := range page.Templates {
			if item.TemplateID != defaultID || pointerValue(item.Name) != name {
				t.Fatal("Template.List returned an unexpected template")
			}
			templateRows = append(templateRows, map[string]string{"template_id": labels[item.TemplateID]})
			listed++
		}
		logHostedProfileResult(t, "Template.List", page, page.ResponseMetadata, page.Code,
			map[string]any{"templates": templateRows, "has_next": pointerValue(page.NextToken) != ""})
		if pointerValue(page.NextToken) == "" {
			break
		}
		query.NextToken = Some(*page.NextToken)
	}
	if listed != 1 {
		t.Fatalf("Template.List returned %d templates for the test tag; expected one", listed)
	}

	sb, err := client.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: &defaultID, CPU: Ptr(float64(4)), MemorySize: Ptr(int32(12288)),
		Timeout: Ptr(int32(300)), Network: &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)}, Metadata: map[string]string{"go-sdk-test": marker}})
	if err != nil {
		var ce *ContractError
		switch {
		case errors.As(err, &ce) && ce.SandboxID != "":
			releaseLiveSandbox(t, reader, team, ce.SandboxID, marker)
		case ambiguousLiveCreate(err):
			recoverLiveSandbox(t, reader, team, marker)
		}
		t.Fatalf("Sandbox.Create: %v", popLiveError(err))
	}
	t.Cleanup(func() { releaseLiveSandbox(t, reader, team, sb.SandboxID, marker) })
	if pointerValue(sb.Result.Sandbox.TemplateID) != defaultID {
		t.Fatal("Sandbox.Create did not return the default template ID")
	}
	logHostedProfileResult(t, "Sandbox.Create", sb, sb.Result.ResponseMetadata, sb.Result.Code,
		map[string]any{"sandbox": map[string]string{"sandbox_id": "<S1>", "template_id": labels[pointerValue(sb.Result.Sandbox.TemplateID)]}})
	connected, err := reader.Sandbox.Connect(ctx, ConnectSandboxRequest{TeamID: team, SandboxID: sb.SandboxID})
	if err != nil || connected.SandboxID != sb.SandboxID {
		t.Fatalf("Sandbox.Connect: %v", popLiveError(err))
	}
	detail, err := connected.GetInfo(ctx)
	if err != nil {
		t.Fatalf("Sandbox.GetInfo: %v", popLiveError(err))
	}
	memory, ok := numberAsInt(detail.ExtraFields["memoryMB"])
	if !matchesLiveSandbox(detail, team, sb.SandboxID, marker) || pointerValue(detail.CPU) != 4 || !ok || memory != 12288 {
		t.Fatalf("wrong live instance, CPU or memory; got %g vCPU and %d MiB", pointerValue(detail.CPU), memory)
	}
	if _, injected := detail.Metadata["abx:profile-physical"]; injected {
		t.Fatal("launching a specific size added a private key to user metadata")
	}
	out, err := connected.Commands.Run(ctx, "printf ready", nil)
	if err != nil || out.Stdout != "ready" || out.ExitCode != 0 {
		t.Fatalf("command output: %v", popLiveError(err))
	}

	visible, done := context.WithTimeout(ctx, 30*time.Second)
	defer done()
	found := false
	for !found {
		// The instance runs on the alternative size. An exact one-ID query would miss it.
		page, err := reader.Sandbox.List(visible, ListSandboxesRequest{TeamID: team, TemplateID: &defaultID, State: []string{"running"}, MaxResults: Ptr(10)})
		for ; !errors.Is(err, io.EOF); page, err = page.NextPage(visible) {
			if err != nil {
				t.Fatalf("Sandbox.List: %v", popLiveError(err))
			}
			for _, item := range page.Sandboxes {
				returnedName, _ := item.TemplateName.Get()
				if pointerValue(item.TemplateID) != defaultID || returnedName != name {
					t.Fatal("filtered list contained an unrelated template")
				}
				if pointerValue(item.SandboxID) == sb.SandboxID {
					if page.ResponseMetadata.RequestID == "" {
						t.Fatal("missing list request ID")
					}
					found = true
					logHostedProfileResult(t, "Sandbox.List", page, page.ResponseMetadata, page.Code,
						map[string]any{"page_count": len(page.Sandboxes), "has_next": pointerValue(page.NextToken) != "",
							"item": map[string]string{"sandbox_id": "<S1>", "template_id": labels[pointerValue(item.TemplateID)], "state": pointerValue(item.State)}})
				}
			}
		}
		if !found {
			select {
			case <-visible.Done():
				t.Fatal("instance absent from filtered list")
			case <-time.After(2 * time.Second):
			}
		}
	}
	updated, err := client.Template.Update(ctx, UpdateTemplateRequest{TeamID: team, TemplateID: selected,
		RuntimeConfig: Some(TemplateRuntimeUpdateConfig{AllowInternetAccess: Some(false)})})
	if err != nil || updated.Template.TemplateID != defaultID {
		t.Fatalf("Template.Update: %v", popLiveError(err))
	}
	logHostedProfileResult(t, "Template.Update", updated, updated.ResponseMetadata, updated.Code,
		map[string]any{"template": map[string]string{"template_id": labels[updated.Template.TemplateID]}})
	for id := range ids {
		result, err := member("GetTemplate", id).physical(ctx, reader)
		if err != nil {
			t.Fatalf("physical GetTemplate: %v", popLiveError(err))
		}
		row := obj(result.Body["template"])
		if row["templateId"] != id || obj(row["runtimeConfig"])["allowInternetAccess"] != false {
			t.Fatal("updated option did not reach a physical template")
		}
	}
	var sizes []TemplateSize
	for _, p := range info.Template.Profiles {
		sizes = append(sizes, p.TemplateSize)
	}
	t.Logf("Template.GetInfo sizes=%v; Template.List count=%d; Sandbox.GetInfo cpu=%g memoryMB=%d; commands.Run stdout=%q exitCode=%d; %d updated templates returned allowInternetAccess=false",
		sizes, listed, pointerValue(detail.CPU), memory, out.Stdout, out.ExitCode, len(ids))
}
