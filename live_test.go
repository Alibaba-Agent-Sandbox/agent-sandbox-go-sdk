package sandbox

import (
	"compress/gzip"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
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
	return ownedLiveSandboxWithConfig(t, nil, "")
}

func ownedLiveSandboxWithConfig(t *testing.T, ingress *VPCConfig, storageRole string) (*Client, *Sandbox) {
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
	sb, err := c.Sandbox.Create(t.Context(), liveSandboxRequest(team, template, marker, ingress, storageRole))
	if err != nil {
		var ce *ContractError
		if errors.As(err, &ce) && ce.SandboxID != "" {
			releaseLiveSandbox(t, c, team, ce.SandboxID, marker)
		} else if (ingress != nil || storageRole != "") && ambiguousLiveCreate(err) {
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

func liveSandboxRequest(team, template, marker string, ingress *VPCConfig, storageRole string) CreateSandboxRequest {
	metadata := map[string]string{"go-sdk-test": marker}
	if storageRole != "" {
		metadata["fc.sandbox.auth.role"] = storageRole
	}
	return CreateSandboxRequest{
		TeamID: team, TemplateID: &template, Timeout: Ptr(int32(1200)), Metadata: metadata,
		IngressVPCConfig: ingress, Network: &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)},
	}
}

func TestLiveFixtureStorageRoleOnWire(t *testing.T) {
	for name, role := range map[string]string{"ordinary": "", "mount-role": "acs:ram::1234567890123456:role/test-fixture"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				var create struct {
					Metadata map[string]string `json:"metadata"`
				}
				if err := json.NewDecoder(r.Body).Decode(&create); err != nil {
					t.Error(err)
				}
				actual, present := create.Metadata["fc.sandbox.auth.role"]
				if r.Method != http.MethodPost || r.URL.Path != "/sandboxes" || create.Metadata["go-sdk-test"] != "mark" || actual != role || present != (role != "") {
					t.Error("incorrect mount role or ownership marker on create")
				}
				w.Header().Set("X-Request-Id", "case-id")
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprint(w, `{"code":"Forbidden"}`)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "test-key", APIKeyTeamID: "t"})
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Sandbox.Create(t.Context(), liveSandboxRequest("t", "fixture-template", "mark", nil, role))
			var api *APIError
			if !errors.As(err, &api) || api.StatusCode != 403 || api.RequestID != "case-id" || calls != 1 {
				t.Fatal("expected one create and its refusal")
			}
		})
	}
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
		page, e := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, MaxResults: Ptr(100)})
		found := ""
		for ; !errors.Is(e, io.EOF); page, e = page.NextPage(ctx) {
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
	info, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id})
	if popNotFound("Sandbox", err) {
		return
	}
	if err != nil {
		t.Errorf("check test instance before cleanup: %v", popLiveError(err))
		return
	}
	if !matchesLiveSandbox(info, team, id, marker) {
		t.Error("cannot confirm the test instance identity before cleanup")
		return
	}
	if _, err := c.Sandbox.Kill(ctx, DeleteSandboxRequest{TeamID: team, SandboxID: id}); err != nil && !popNotFound("Sandbox", err) {
		t.Errorf("release owned instance: %v", popLiveError(err))
	}
	for {
		_, err := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id})
		if popNotFound("Sandbox", err) {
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

func liveStateMatches(info *SandboxInfo, id, state string) bool {
	return info != nil && val(info.SandboxID) == id && val(info.State) == state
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
		if e != nil || !liveStateMatches(i, sb.SandboxID, "running") {
			t.Fatalf("running detail: %v", e)
		}
		logSandboxIO(t, "GetInfo", GetSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, i, i.ResponseMetadata)
		t.Logf("Sandbox.GetInfo -> *SandboxInfo, state=%q", *i.State)
	})
	checkList := func(t *testing.T, state string) {
		t.Helper()
		req := ListSandboxesRequest{TeamID: sb.TeamID, State: []string{state}, MaxResults: Ptr(100)}
		ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
		defer cancel()
		for {
			page, e := c.Sandbox.List(ctx, req)
			for ; !errors.Is(e, io.EOF); page, e = page.NextPage(ctx) {
				if e != nil {
					t.Fatal(e)
				}
				for _, v := range page.Sandboxes {
					if liveStateMatches(&v, sb.SandboxID, state) {
						logSandboxIO(t, "List", req, page, page.ResponseMetadata)
						t.Logf("Sandbox.List -> %T, state=%q", page, val(v.State))
						return
					}
				}
			}
			select {
			case <-ctx.Done():
				t.Fatalf("instance did not appear with state %q in the filtered list", state)
			case <-time.After(time.Second):
			}
		}
	}
	t.Run("List", func(t *testing.T) { checkList(t, "running") })
	t.Run("Update", func(t *testing.T) {
		expiry := func() time.Time {
			t.Helper()
			info, err := sb.GetInfo(t.Context())
			if err != nil {
				t.Fatalf("read timeout: %v", popLiveError(err))
			}
			end, err := time.Parse(time.RFC3339, val(info.EndAt))
			if err != nil || val(info.SandboxID) != sb.SandboxID {
				t.Fatal("missing expiry or incorrect sandbox identity")
			}
			return end
		}
		before := expiry()
		start := time.Now()
		request := UpdateSandboxRequest{Timeout: Ptr(600)}
		r, err := sb.Update(t.Context(), request)
		if err != nil {
			t.Fatal(popLiveError(err))
		}
		finish := time.Now()
		after := expiry()
		if r.ResponseMetadata.StatusCode != http.StatusNoContent || !updatedExpiry(before, after, start, finish) {
			t.Fatal("expected HTTP 204 and a shorter lifetime of 600 seconds")
		}
		logSandboxIO(t, "Update", request, r, r.ResponseMetadata)
		t.Logf("Sandbox.Update -> *SandboxInfo, HTTP %d; expiry change=%s", r.ResponseMetadata.StatusCode, after.Sub(before))
	})
	waitForState := func(t *testing.T, state string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
		defer cancel()
		for {
			d, e := sb.GetInfo(ctx)
			if e != nil {
				t.Fatal(e)
			}
			if liveStateMatches(d, sb.SandboxID, state) {
				return
			}
			select {
			case <-ctx.Done():
				t.Fatalf("instance did not reach %q", state)
			case <-time.After(time.Second):
			}
		}
	}
	t.Run("Pause", func(t *testing.T) {
		r, e := sb.Pause(t.Context(), nil)
		if e != nil {
			t.Fatal(e)
		}
		waitForState(t, "paused")
		checkList(t, "paused")
		logSandboxIO(t, "Pause", PauseSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, r, r.ResponseMetadata)
		t.Logf("Sandbox.Pause -> *OperationSuccessResult, HTTP %d; state=paused", r.ResponseMetadata.StatusCode)
	})
	t.Run("Connect", func(t *testing.T) {
		reconnected, e := sb.Connect(t.Context(), ConnectSandboxRequest{})
		if e != nil {
			t.Fatal(e)
		}
		if sb != reconnected {
			t.Fatal("wrong handle")
		}
		waitForState(t, "running")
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
		if !popNotFound("Sandbox", e) {
			t.Fatalf("deletion unconfirmed: %v", popLiveError(e))
		}
		logSandboxIO(t, "Kill", DeleteSandboxRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID}, result, result.ResponseMetadata)
		t.Logf("Sandbox.Kill -> *OperationSuccessResult, HTTP %d; subsequent lookup=404", result.ResponseMetadata.StatusCode)
	})
}

// Compare both server observations and the requested lifetime. Allow for
// request latency, clock skew and the service's timestamp precision.
func updatedExpiry(before, after, start, finish time.Time) bool {
	return after.Before(before) && !after.Before(start.Add(585*time.Second)) && !after.After(finish.Add(615*time.Second))
}

func TestUpdatedExpiry(t *testing.T) {
	now := time.Now()
	before := now.Add(1200 * time.Second)
	for _, seconds := range []int{1200, 0, 120, 900, 600} {
		after := now.Add(time.Duration(seconds) * time.Second)
		if updatedExpiry(before, after, now, now.Add(time.Second)) != (seconds == 600) {
			t.Errorf("incorrect verdict for %d seconds remaining", seconds)
		}
	}
}
