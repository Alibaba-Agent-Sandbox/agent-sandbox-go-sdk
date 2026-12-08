package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"
)

// Runs against an existing Team and image. No profile store or new credentials are required.
func TestHostedNativeTemplateProfiles(t *testing.T) {
	if os.Getenv("SDK_LIVE_TEMPLATE_PROFILES") != "1" {
		t.Skip("set SDK_LIVE_TEMPLATE_PROFILES=1 to exercise hosted multi-size templates")
	}
	cfg, team := liveConfig(t)
	image := os.Getenv("SDK_ACCEPTANCE_TEMPLATE_IMAGE")
	if image == "" {
		t.Fatal("set SDK_ACCEPTANCE_TEMPLATE_IMAGE to an image accessible to this Team")
	}
	t.Setenv("AGENT_SANDBOX_TEMPLATE_PROFILES_FILE", "")
	client, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	other, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var nonce [6]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	marker := hex.EncodeToString(nonce[:])
	name := "gp" + marker
	ctx, cancel := context.WithTimeout(t.Context(), 7*time.Minute)
	defer cancel()
	// The random business tag lets the cleanup find test-owned resources
	// even if a creation response was lost before a physical ID was known.
	tagKey := "sdk-go-profile-test"
	query := ListTemplatesRequest{TeamID: team, ResourceTags: []ListTemplatesResourceTagsItem{{TagKey: &tagKey, TagValue: &marker}}}
	ids := map[string]bool{}
	cleanupID := ""
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if cleanupID == "" {
			// Check physical rows: the public list deliberately hides a batch with a missing default.
			raw := controlRequest{action: "ListTemplates", path: map[string]string{"teamId": team}, query: map[string][]string{"resourceTags": {`[{"tagKey":"` + tagKey + `","tagValue":"` + marker + `"}]`}, "maxResults": {"100"}}}
			r, e := raw.profileRead(cleanup, other)
			if e != nil {
				t.Errorf("could not verify template cleanup: %v", popLiveError(e))
				return
			}
			for _, v := range r.Body["templates"].([]any) {
				row := obj(v)
				m, i, e := nativeMember(row)
				if e != nil || m == nil || m.name != name {
					continue
				}
				tags, _ := row["resourceTags"].([]any)
				if !matchesProfileTags(tags, []map[string]string{{"tagKey": tagKey, "tagValue": marker}}) {
					continue
				}
				id := m.members[i].TemplateID
				ids[id] = true
				if i == 0 {
					cleanupID = id
				}
			}
			if cleanupID == "" && len(ids) > 0 {
				t.Error("detected test member IDs without a visible default; cleanup unconfirmed")
				return
			}
		}
		if cleanupID != "" {
			if _, err := other.Template.Delete(cleanup, DeleteTemplateRequest{TeamID: team, TemplateID: cleanupID}); err != nil {
				t.Errorf("delete test template: %v", popLiveError(err))
				return
			}
		}
		for id := range ids {
			_, e := other.Template.GetInfo(cleanup, GetTemplateRequest{TeamID: team, TemplateID: id})
			var api *APIError
			if !errors.As(e, &api) || api.StatusCode != 404 {
				t.Errorf("physical template deletion could not be verified: %v", popLiveError(e))
			}
		}
		page, e := other.Template.List(cleanup, query)
		if e != nil || len(page.Templates) != 0 {
			t.Errorf("test-tagged template still visible or list failed: %v", popLiveError(e))
		} else {
			t.Logf("checked %d original template IDs for HTTP 404; final tagged list empty", len(ids))
		}
	})
	res, err := client.Template.Create(ctx, CreateTemplateRequest{TeamID: team, Name: name, ResourceTags: []CreateTemplateResourceTagsItem{{TagKey: &tagKey, TagValue: &marker}}, BuildConfig: TemplateBuildConfig{Image: image}, RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(float32(2)), MemorySize: Ptr(int32(4096))})})
	if err != nil {
		var partial *TemplateOperationIncomplete
		if errors.As(err, &partial) {
			cleanupID = partial.TemplateID
			for _, m := range partial.Members {
				if m.TemplateID != "" {
					ids[m.TemplateID] = true
				}
			}
		}
		t.Fatalf("Template.Create: %v", popLiveError(err))
	}
	cleanupID = res.Template.TemplateID
	ids[cleanupID] = true
	for {
		info, e := other.Template.GetInfo(ctx, GetTemplateRequest{TeamID: team, TemplateID: cleanupID})
		if e != nil || len(info.Template.Profiles) != 3 {
			t.Fatalf("template profiles: %v", popLiveError(e))
		}
		ready := true
		for _, m := range info.Template.Profiles {
			if m.TemplateID != "" {
				ids[m.TemplateID] = true
			}
			if m.Status != nil && m.Status.State == "error" {
				t.Fatal("template build failed")
			}
			ready = ready && m.Status != nil && m.Status.State == "ready"
		}
		if ready {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("template readiness: ", ctx.Err())
		case <-time.After(2 * time.Second):
		}
	}
	physical, e := other.Template.ResolveID(ctx, ResolveTemplateIDRequest{TeamID: team, TemplateID: cleanupID, CPU: Ptr(float32(4)), MemorySize: Ptr(int32(8192))})
	if e != nil || physical == cleanupID || !ids[physical] {
		t.Fatalf("actual selected template not found: %v", popLiveError(e))
	}
	page, e := other.Template.List(ctx, query)
	if e != nil || len(page.Templates) != 1 || page.Templates[0].TemplateID != cleanupID || pointerValue(page.Templates[0].Name) != name {
		t.Fatalf("template list: %v", popLiveError(e))
	}
	sb, e := client.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: team, TemplateID: &physical, CPU: Ptr(float32(4)), MemorySize: Ptr(int32(8192)), Timeout: Ptr(int32(300)), Network: &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)}, Metadata: map[string]string{"go-sdk-test": marker}})
	if e != nil {
		var partial *TemplateOperationIncomplete
		var ce *ContractError
		switch {
		case errors.As(e, &partial) && partial.SandboxID != "":
			releaseLiveSandbox(t, other, team, partial.SandboxID, marker)
		case errors.As(e, &ce) && ce.SandboxID != "":
			releaseLiveSandbox(t, other, team, ce.SandboxID, marker)
		case ambiguousLiveCreate(e):
			recoverLiveSandbox(t, other, team, marker)
		}
		t.Fatalf("Sandbox.Create: %v", popLiveError(e))
	}
	t.Cleanup(func() {
		releaseLiveSandbox(t, other, team, sb.SandboxID, marker)
		_, e := other.Sandbox.GetInfo(context.Background(), GetSandboxRequest{TeamID: team, SandboxID: sb.SandboxID})
		var api *APIError
		if !errors.As(e, &api) || api.StatusCode != 404 {
			t.Errorf("independent sandbox lookup after release: %v", popLiveError(e))
		} else {
			t.Log("released instance returned HTTP 404")
		}
	})
	if pointerValue(sb.Result.Sandbox.TemplateID) != cleanupID {
		t.Fatal("wrong source on Sandbox.Create")
	}
	connected, e := other.Sandbox.Connect(ctx, ConnectSandboxRequest{TeamID: team, SandboxID: sb.SandboxID})
	if e != nil || connected.SandboxID != sb.SandboxID || pointerValue(connected.Result.Sandbox.TemplateID) != cleanupID {
		t.Fatalf("Sandbox.Connect: %v", popLiveError(e))
	}
	detail, e := connected.GetInfo(ctx)
	if e != nil {
		t.Fatalf("instance detail: %v", popLiveError(e))
	}
	memoryMiB, hasMemory := numberAsInt(detail.ExtraFields["memoryMB"])
	if pointerValue(detail.TemplateID) != cleanupID || pointerValue(detail.CPU) != 4 || !hasMemory || memoryMiB != 8192 || detail.Metadata["go-sdk-test"] != marker {
		t.Fatalf("default ID matches=%t, CPU=%g, raw memory MiB=%d, marker matches=%t", pointerValue(detail.TemplateID) == cleanupID, pointerValue(detail.CPU), memoryMiB, detail.Metadata["go-sdk-test"] == marker)
	}
	t.Logf("created %d physical templates, one public List item, selected 4 vCPU, 8192 MiB; independent connection and detail returned the default ID", len(ids))
	result, e := connected.Commands.Run(ctx, "printf ready", nil)
	if e != nil || result.Stdout != "ready" || result.ExitCode != 0 {
		t.Fatalf("unexpected command response: %v", popLiveError(e))
	}
	t.Logf("command exit=%d stdout=%q", result.ExitCode, result.Stdout)
}
