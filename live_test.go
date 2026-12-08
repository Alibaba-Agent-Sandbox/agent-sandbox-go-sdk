package sandbox

import (
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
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
	return ownedLiveSandboxWithIngress(t, nil)
}

func ownedLiveSandboxWithIngress(t *testing.T, ingress *VPCConfig) (*Client, *Sandbox) {
	t.Helper()
	cfg, team := liveConfig(t)
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("configure test client: %v", popLiveError(err))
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
		Metadata: map[string]string{"go-sdk-test": marker}, IngressVPCConfig: ingress,
		Network: &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)},
	})
	if err != nil {
		var ce *ContractError
		if errors.As(err, &ce) && ce.SandboxID != "" {
			releaseLiveSandbox(t, c, team, ce.SandboxID, marker)
		} else if ingress != nil && ambiguousLiveCreate(err) {
			recoverLiveSandbox(t, c, team, marker)
		}
		t.Fatalf("Sandbox.Create: %v", popLiveError(err))
	}
	t.Cleanup(func() { releaseLiveSandbox(t, c, team, sb.SandboxID, marker) })
	if ingress != nil {
		info, getErr := sb.GetInfo(t.Context())
		if getErr != nil || !matchesLiveSandbox(info, team, sb.SandboxID, marker) {
			t.Fatal("the private test instance identity was not confirmed")
		}
	}
	return c, sb
}

func matchesLiveSandbox(info *SandboxInfo, team, id, marker string) bool {
	return info != nil && id != "" && team != "" && marker != "" && val(info.SandboxID) == id && (info.TeamID == nil || val(info.TeamID) == team) && info.Metadata["go-sdk-test"] == marker
}

func ambiguousLiveCreate(err error) bool {
	var api *APIError
	var network net.Error
	var contract *ContractError
	if errors.As(err, &api) {
		return api.StatusCode == 408 || api.StatusCode >= 500
	}
	return errors.As(err, &network) || errors.As(err, &contract) || errors.Is(err, context.Canceled) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) || errors.Is(err, gzip.ErrHeader) || errors.Is(err, gzip.ErrChecksum)
}

// A lost create reply must not trigger another create. Only one unique marker
// across the Team's pages and an independent detail can authorize cleanup.
func recoverLiveSandbox(t *testing.T, c *Client, team, marker string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		pages, err := c.Sandbox.Pages(ListSandboxesRequest{TeamID: team, MaxResults: Ptr(100)})
		if err != nil {
			break
		}
		found := ""
		for {
			page, e := pages.NextPage(ctx)
			if errors.Is(e, io.EOF) {
				break
			}
			if e != nil {
				t.Errorf("cannot reconcile private instance after lost create reply; requested TTL is 1200s: %v", popLiveError(e))
				return
			}
			for i := range page.Sandboxes {
				row := &page.Sandboxes[i]
				if row.Metadata["go-sdk-test"] != marker {
					continue
				}
				id := val(row.SandboxID)
				if !matchesLiveSandbox(row, team, id, marker) || found != "" && found != id {
					t.Error("private instance identity is ambiguous; cleanup unconfirmed, requested TTL is 1200s")
					return
				}
				found = id
			}
		}
		if found != "" {
			releaseLiveSandbox(t, c, team, found, marker)
			return
		}
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	t.Error("no unique private instance identified after lost create reply; cleanup unconfirmed, requested TTL is 1200s")
}

func releaseLiveSandbox(t *testing.T, c *Client, team, id, marker string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	var apiErr *APIError
	info, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id})
	if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
		return
	}
	if err != nil || !matchesLiveSandbox(info, team, id, marker) {
		t.Error("cannot confirm the test instance identity before cleanup")
		return
	}
	if _, err := c.Sandbox.Kill(ctx, DeleteSandboxRequest{TeamID: team, SandboxID: id}); err != nil && !(errors.As(err, &apiErr) && apiErr.StatusCode == 404) {
		t.Errorf("release owned instance: %v", popLiveError(err))
	}
	for {
		_, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id})
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return
		}
		if err != nil {
			t.Errorf("verify release: %v", popLiveError(err))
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
