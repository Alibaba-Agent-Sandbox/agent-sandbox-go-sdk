package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func liveConfig(t *testing.T) (Config, string) {
	t.Helper()
	if os.Getenv("SANDBOX_GO_LIVE") != "1" {
		t.Skip("set SANDBOX_GO_LIVE=1 for real service tests")
	}
	team, endpoint := os.Getenv("SANDBOX_TEAM_ID"), os.Getenv("SANDBOX_ENDPOINT")
	if team == "" || endpoint == "" {
		t.Fatal("SANDBOX_TEAM_ID and SANDBOX_ENDPOINT are required for live tests")
	}
	cfg := Config{Endpoint: endpoint}
	if k := os.Getenv("SANDBOX_API_KEY"); k != "" {
		cfg.APIKey, cfg.APIKeyTeamID = k, team
	}
	return cfg, team
}

func ownedLiveSandbox(t *testing.T) (*Client, *Sandbox) {
	t.Helper()
	cfg, team := liveConfig(t)
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	template := os.Getenv("SANDBOX_TEMPLATE_ID")
	if template == "" {
		t.Fatal("SANDBOX_TEMPLATE_ID must identify a testable template in this Team")
	}
	var nonce [8]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	marker := hex.EncodeToString(nonce[:])
	sb, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{
		TeamID: team, TemplateID: &template, Timeout: Ptr(int32(1200)),
		Metadata: map[string]string{"go-sdk-test": marker},
		Network:  &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)},
	})
	if err != nil {
		var ce *ContractError
		if errors.As(err, &ce) && ce.SandboxID != "" {
			info, e := c.Sandbox.GetInfo(t.Context(), GetSandboxRequest{TeamID: team, SandboxID: ce.SandboxID})
			if e == nil && info.Metadata["go-sdk-test"] == marker {
				releaseLiveSandbox(t, c, team, ce.SandboxID)
			}
		}
		t.Fatalf("Sandbox.Create: %v", err)
	}
	t.Cleanup(func() { releaseLiveSandbox(t, c, team, sb.SandboxID) })
	return c, sb
}

func releaseLiveSandbox(t *testing.T, c *Client, team, id string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var apiErr *APIError
	if _, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id}); errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
		return
	}
	if _, err := c.Sandbox.Kill(ctx, DeleteSandboxRequest{TeamID: team, SandboxID: id}); err != nil && !(errors.As(err, &apiErr) && apiErr.StatusCode == 404) {
		t.Errorf("release owned instance: %v", err)
		return
	}
	for {
		_, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id})
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		if err != nil {
			t.Errorf("verify release: %v", err)
			return
		}
		select {
		case <-ctx.Done():
			t.Error("released instance still visible")
			return
		case <-time.After(time.Second):
		}
	}
}

func logSandboxIO(t *testing.T, method string, input, output any, meta ResponseMetadata) {
	t.Helper()
	safe := func(v any) any {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		var decoded any
		if e = json.Unmarshal(b, &decoded); e != nil {
			t.Fatal(e)
		}
		return scrubPOP(decoded, "")
	}
	b, e := json.Marshal(map[string]any{"method": "Sandbox." + method, "input": safe(input), "output": safe(output), "http": meta.StatusCode})
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("CONTROL_RESULT %s", b)
}

// TestLiveSandboxControl checks the eight resource operations with a single owned instance.
// L4 is a distinct account entitlement; a service refusal is recorded as a failing case.
func TestLiveSandboxControl(t *testing.T) {
	c, sb := ownedLiveSandbox(t)
	t.Run("Create", func(t *testing.T) {
		logSandboxIO(t, "Create", CreateSandboxRequest{TeamID: sb.TeamID, TemplateID: Ptr(os.Getenv("SANDBOX_TEMPLATE_ID")), Timeout: Ptr(int32(1200)), Metadata: map[string]string{"go-sdk-test": "<redacted>"}, Network: &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)}}, sb.Result, sb.Result.ResponseMetadata)
		if sb.Result.Sandbox.SandboxID != sb.SandboxID {
			t.Fatal("wrong instance identity")
		}
		t.Logf("Sandbox.Create -> *Sandbox, HTTP %d; sandboxId=<redacted>", sb.Result.ResponseMetadata.StatusCode)
	})
	t.Run("GetInfo", func(t *testing.T) {
		i, e := sb.GetInfo(t.Context())
		if e != nil || val(i.SandboxID) != sb.SandboxID || val(i.State) != "running" {
			t.Fatalf("running detail: %v", e)
		}
		logSandboxIO(t, "GetInfo", GetSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, i, i.ResponseMetadata)
		t.Logf("Sandbox.GetInfo -> *SandboxInfo, state=%q", *i.State)
	})
	t.Run("List", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
		defer cancel()
		for {
			p, e := c.Sandbox.Pages(ListSandboxesRequest{TeamID: sb.TeamID, State: []string{"running"}, MaxResults: Ptr(100)})
			if e != nil {
				t.Fatal(e)
			}
			for {
				page, e := p.NextPage(ctx)
				if errors.Is(e, io.EOF) {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				for _, v := range page.Sandboxes {
					if val(v.SandboxID) == sb.SandboxID {
						logSandboxIO(t, "List", ListSandboxesRequest{TeamID: sb.TeamID, State: []string{"running"}, MaxResults: Ptr(100)}, page, page.ResponseMetadata)
						t.Logf("Sandbox.List -> %T, state=%q", page, val(v.State))
						return
					}
				}
			}
			select {
			case <-ctx.Done():
				t.Fatal("created instance did not appear in the running list")
			case <-time.After(time.Second):
			}
		}
	})
	t.Run("Update", func(t *testing.T) {
		r, e := sb.Update(t.Context(), UpdateSandboxRequest{Timeout: Ptr(1200)})
		if e != nil {
			t.Fatal(e)
		}
		logSandboxIO(t, "Update", UpdateSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID, Timeout: Ptr(1200)}, r, r.ResponseMetadata)
		t.Logf("Sandbox.Update -> *SandboxInfo, HTTP %d", r.ResponseMetadata.StatusCode)
	})
	t.Run("Pause", func(t *testing.T) {
		r, e := sb.Pause(t.Context(), nil)
		if e != nil {
			t.Fatal(e)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
		defer cancel()
		for {
			d, e := sb.GetInfo(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if val(d.State) == "paused" {
				logSandboxIO(t, "Pause", PauseSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, r, r.ResponseMetadata)
				t.Logf("Sandbox.Pause -> *OperationSuccessResult, HTTP %d; state=paused", r.ResponseMetadata.StatusCode)
				return
			}
			select {
			case <-ctx.Done():
				t.Fatal("pause did not reach paused")
			case <-time.After(time.Second):
			}
		}
	})
	t.Run("Connect", func(t *testing.T) {
		reconnected, e := sb.Connect(t.Context(), ConnectSandboxRequest{})
		if e != nil {
			t.Fatal(e)
		}
		if sb != reconnected {
			t.Fatal("wrong handle")
		}
		r, e := sb.Commands.Run(t.Context(), "printf reconnected", nil)
		if e != nil || r.Stdout != "reconnected" {
			t.Fatalf("cannot use connected command handle: %v", e)
		}
		logSandboxIO(t, "Connect", ConnectSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, reconnected.Result, reconnected.Result.ResponseMetadata)
		t.Logf("Sandbox.Connect -> *Sandbox, stdout=%q", r.Stdout)
	})
	t.Run("AllocateL4Endpoint", func(t *testing.T) {
		r, e := sb.AllocateL4Endpoint(t.Context(), 8080, nil)
		if e != nil {
			var api *APIError
			if errors.As(e, &api) {
				t.Fatalf("HTTP %d %s", api.StatusCode, api.Code)
			}
			t.Fatal(e)
		}
		if r.InternalPort != 8080 || r.Host == "" || r.Port <= 0 {
			t.Fatal("incomplete endpoint")
		}
		t.Log("Sandbox.AllocateL4Endpoint -> *L4EndpointInfo, internalPort=8080")
	})
	t.Run("Kill", func(t *testing.T) {
		result, e := sb.Kill(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		_, e = sb.GetInfo(t.Context())
		var api *APIError
		if !errors.As(e, &api) || api.StatusCode != 404 {
			t.Fatal("deletion not yet visible")
		}
		logSandboxIO(t, "Kill", DeleteSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, result, result.ResponseMetadata)
		t.Logf("Sandbox.Kill -> *OperationSuccessResult, HTTP %d; subsequent lookup=404", result.ResponseMetadata.StatusCode)
	})
}
