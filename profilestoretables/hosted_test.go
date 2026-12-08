package profilestoretables_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"testing"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/profilestoretables"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
	"github.com/aliyun/credentials-go/credentials"
)

// Uses an existing Team, accessible image and dedicated table. Only the new
// template and the Sandbox started from its own receipt are deleted.
func TestHostedTemplateProfiles(t *testing.T) {
	if os.Getenv("SDK_LIVE_PROFILE_TABLESTORE") != "1" {
		t.Skip("requires hosted Sandbox and Tablestore")
	}
	required := func(name string) string {
		t.Helper()
		value := os.Getenv(name)
		if value == "" {
			t.Fatalf("missing %s", name)
		}
		return value
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	defer cancel()
	team, endpoint, image := required("SANDBOX_TEAM_ID"), required("SANDBOX_ENDPOINT"), required("SDK_ACCEPTANCE_TEMPLATE_IMAGE")
	provider, e := credentials.NewCredential(nil)
	if e != nil {
		t.Fatal(e)
	}
	c, e := provider.GetCredential()
	if e != nil {
		t.Fatal(e)
	}
	if c == nil || c.AccessKeyId == nil || c.AccessKeySecret == nil {
		t.Fatal("missing RAM credentials")
	}
	var token string
	if c.SecurityToken != nil {
		token = *c.SecurityToken
	}
	ots := tablestore.NewClientWithConfig(required("OTS_ENDPOINT"), required("OTS_INSTANCE"), *c.AccessKeyId, *c.AccessKeySecret, token, nil)
	config := sandbox.Config{Endpoint: endpoint, Credential: provider, TemplateProfileStore: profilestoretables.New(ots, required("OTS_TABLE"))}
	if key := os.Getenv("SANDBOX_API_KEY"); key != "" {
		config.APIKey = key
		config.APIKeyTeamID = team
	}
	client, e := sandbox.NewClient(config)
	if e != nil {
		t.Fatal(e)
	}
	reader, e := sandbox.NewClient(config)
	if e != nil {
		t.Fatal(e)
	}
	var idBytes [6]byte
	if _, e := rand.Read(idBytes[:]); e != nil {
		t.Fatal(e)
	}
	run := hex.EncodeToString(idBytes[:])
	req := sandbox.CreateTemplateRequest{TeamID: team, Name: "ms" + run, ClientToken: &run, BuildConfig: sandbox.TemplateBuildConfig{Image: image}, RuntimeConfig: sandbox.Some(sandbox.TemplateRuntimeConfig{CPU: sandbox.Ptr(float32(1)), MemorySize: sandbox.Ptr(int32(2048))})}
	receipt, e := client.Template.Create(ctx, req)
	if e != nil {
		var partial *sandbox.TemplateOperationIncomplete
		if errors.As(e, &partial) {
			op, lookup := reader.Template.GetOperation(ctx, sandbox.GetTemplateOperationRequest{TeamID: team, OperationID: partial.OperationID})
			if lookup != nil {
				t.Error(lookup)
			} else if _, undo := op.Cancel(ctx); undo != nil {
				t.Error(undo)
			}
		}
		t.Fatal(e)
	}
	defaultID := receipt.Template.TemplateID
	var ids []string
	t.Cleanup(func() {
		cleanup, done := context.WithTimeout(context.Background(), 2*time.Minute)
		defer done()
		_, err := reader.Template.Delete(cleanup, sandbox.DeleteTemplateRequest{TeamID: team, TemplateID: defaultID})
		if err != nil {
			t.Fatal(err)
		}
		raw, err := sandbox.NewClient(sandbox.Config{Endpoint: endpoint, Credential: provider})
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			_, err := raw.Template.GetInfo(cleanup, sandbox.GetTemplateRequest{TeamID: team, TemplateID: id})
			var api *sandbox.APIError
			if !errors.As(err, &api) || api.StatusCode != 404 {
				t.Fatalf("physical member still visible or deletion could not be verified: %v", err)
			}
		}
	})
	again, e := reader.Template.Create(ctx, req)
	if e != nil || again.Template.TemplateID != defaultID {
		t.Fatalf("different create receipt: %v", e)
	}
	op, err := reader.Template.GetOperation(ctx, sandbox.GetTemplateOperationRequest{TeamID: team, ClientToken: run})
	if err != nil || len(op.Members) == 0 || op.Members[0].TemplateID != defaultID || op.Members[0].Error != nil {
		t.Fatal("default size in the completed operation", err)
	}
	wait := time.Now().Add(5 * time.Minute)
	for {
		v, e := reader.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: team, TemplateID: defaultID})
		if e != nil {
			t.Fatal(e)
		}
		if len(v.Template.Profiles) < 4 {
			t.Fatal("missing expected sizes")
		}
		ids = nil
		ready := true
		for _, p := range v.Template.Profiles {
			ids = append(ids, p.TemplateID)
			if p.Status != nil && p.Status.State == "error" {
				t.Fatal("cloud build failed")
			}
			ready = ready && p.Status != nil && p.Status.State == "ready"
		}
		if ready {
			break
		}
		if time.Now().After(wait) {
			t.Fatal("timed out waiting for cloud builds")
		}
		time.Sleep(2 * time.Second)
	}
	selected, e := reader.Template.ResolveID(ctx, sandbox.ResolveTemplateIDRequest{TeamID: team, TemplateID: defaultID, CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(8192))})
	if e != nil || selected == defaultID {
		t.Fatalf("select size: %v", e)
	}
	var sandboxID string
	t.Cleanup(func() {
		cleanup, done := context.WithTimeout(context.Background(), time.Minute)
		defer done()
		if sandboxID == "" {
			return
		}
		if _, err := reader.Sandbox.Kill(cleanup, sandbox.DeleteSandboxRequest{TeamID: team, SandboxID: sandboxID}); err != nil {
			t.Fatal(err)
		}
		_, err := reader.Sandbox.GetInfo(cleanup, sandbox.GetSandboxRequest{TeamID: team, SandboxID: sandboxID})
		var api *sandbox.APIError
		if !errors.As(err, &api) || api.StatusCode != 404 {
			t.Fatalf("instance deletion not confirmed: %v", err)
		}
	})
	sb, e := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{TeamID: team, TemplateID: &selected, CPU: sandbox.Ptr(float32(4)), MemorySize: sandbox.Ptr(int32(8192)), Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)}, Timeout: sandbox.Ptr(int32(120))})
	if e != nil {
		var partial *sandbox.TemplateOperationIncomplete
		var invalid *sandbox.ContractError
		if errors.As(e, &partial) {
			sandboxID = partial.SandboxID
		} else if errors.As(e, &invalid) {
			sandboxID = invalid.SandboxID
		}
		t.Fatal(e)
	}
	sandboxID = sb.SandboxID
	if sb.Result.Sandbox.TemplateID == nil || *sb.Result.Sandbox.TemplateID != defaultID {
		t.Fatal("wrong public template ID")
	}
	handle, e := reader.Sandbox.Connect(ctx, sandbox.ConnectSandboxRequest{TeamID: team, SandboxID: sb.SandboxID})
	if e != nil {
		t.Fatal(e)
	}
	info, e := handle.GetInfo(ctx)
	if e != nil || info.TemplateID == nil || *info.TemplateID != defaultID || info.CPU == nil || *info.CPU != 4 || info.MemorySize == nil || *info.MemorySize != 8192 {
		t.Fatalf("wrong runtime size or template source: %v", e)
	}
	out, e := handle.Commands.Run(ctx, "printf ready", nil)
	if e != nil || out.ExitCode != 0 || out.Stdout != "ready" {
		t.Fatalf("command did not produce ready: %v", e)
	}
}
