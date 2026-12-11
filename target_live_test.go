package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// TestLiveTargetReadOnly exercises regional reads with the configured RAM identity.
func TestLiveTargetReadOnly(t *testing.T) {
	if os.Getenv("SANDBOX_GO_LIVE") != "1" {
		t.Skip("set SANDBOX_GO_LIVE=1 for regional reads")
	}
	endpoint := os.Getenv("SANDBOX_ENDPOINT")
	if endpoint == "" {
		t.Fatal("set SANDBOX_ENDPOINT")
	}
	client, err := NewClient(Config{Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{
		"Template": os.Getenv("SANDBOX_TEMPLATE_ID"),
		"Sandbox":  os.Getenv("SANDBOX_GO_FIXTURE_SANDBOX_ID"),
		"APIKey":   os.Getenv("SANDBOX_GO_FIXTURE_KEY_ID"),
		"Snapshot": os.Getenv("SANDBOX_GO_FIXTURE_SNAPSHOT_ID"),
		"Volume":   os.Getenv("SANDBOX_GO_FIXTURE_VOLUME_ID"),
	}
	runTargetReads(t, client, os.Getenv("SANDBOX_TEAM_ID"), ids)
}

func runTargetReads(t *testing.T, client *Client, team string, ids map[string]string) {
	t.Helper()
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	nonce[6] = (nonce[6] & 0x0f) | 0x40
	nonce[8] = (nonce[8] & 0x3f) | 0x80
	// A read probe without a fixture must still reach a deployment that rejects
	// this API version. A not-found response never passes a positive detail test.
	unknown := fmt.Sprintf("%x-%x-%x-%x-%x", nonce[:4], nonce[4:6], nonce[6:8], nonce[8:10], nonce[10:])
	run := func(name string, needsTeam bool, read func(*testing.T, context.Context)) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			if needsTeam && team == "" {
				t.Skip("set SANDBOX_TEAM_ID")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			read(t, ctx)
		})
	}
	fixture := func(t *testing.T, resource string) string {
		t.Helper()
		if resource == "Team" || resource == "Quota" {
			return team
		}
		if id := ids[resource]; id != "" {
			return id
		}
		t.Log("no designated or listed fixture; probing with a random ID")
		return unknown
	}
	limit := Ptr(int32(1))

	run("Team.List", false, func(t *testing.T, ctx context.Context) {
		r, err := client.Team.List(ctx, ListTeamsRequest{MaxResults: limit})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.Teams))
	})
	run("Team.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "Team")
		r, err := client.Team.GetInfo(ctx, GetTeamRequest{TeamID: id})
		checkTargetRead(t, r, err)
		if pointerValue(r.Team.TeamID) != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})

	run("Quota.List", false, func(t *testing.T, ctx context.Context) {
		r, err := client.Quota.List(ctx, ListQuotaRequest{MaxResults: limit})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.Quotas))
	})
	run("Quota.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "Quota")
		r, err := client.Quota.GetInfo(ctx, GetTeamQuotaRequest{TeamID: id})
		checkTargetRead(t, r, err)
		if r.Quota.TagValue != nil && *r.Quota.TagValue != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})

	run("APIKey.List", true, func(t *testing.T, ctx context.Context) {
		r, err := client.APIKey.List(ctx, ListAPIKeysRequest{TeamID: team, MaxResults: limit})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.APIKeys))
		if ids["APIKey"] == "" && len(r.APIKeys) > 0 {
			row := r.APIKeys[0]
			ids["APIKey"] = pointerValue(row.APIKeyID)
		}
	})
	run("APIKey.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "APIKey")
		r, err := client.APIKey.GetInfo(ctx, DescribeAPIKeyRequest{TeamID: team, APIKeyID: id})
		checkTargetRead(t, r, err)
		if pointerValue(r.APIKey.APIKeyID) != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})

	run("Template.List", true, func(t *testing.T, ctx context.Context) {
		r, err := client.Template.List(ctx, ListTemplatesRequest{TeamID: team, MaxResults: limit})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.Templates))
		if ids["Template"] == "" && len(r.Templates) > 0 {
			row := r.Templates[0]
			ids["Template"] = row.TemplateID
		}
	})
	run("Template.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "Template")
		r, err := client.Template.GetInfo(ctx, GetTemplateRequest{TeamID: team, TemplateID: id})
		checkTargetRead(t, r, err)
		if r.Template.TemplateID != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})

	run("Sandbox.List", true, func(t *testing.T, ctx context.Context) {
		r, err := client.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, MaxResults: Ptr(1)})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.Sandboxes))
		if ids["Sandbox"] == "" && len(r.Sandboxes) > 0 {
			row := r.Sandboxes[0]
			ids["Sandbox"] = pointerValue(row.SandboxID)
		}
	})
	run("Sandbox.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "Sandbox")
		r, err := client.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: team, SandboxID: id})
		checkTargetRead(t, r, err)
		if pointerValue(r.SandboxID) != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})

	run("Snapshot.List", true, func(t *testing.T, ctx context.Context) {
		r, err := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: team, MaxResults: limit})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.Snapshots))
		if ids["Snapshot"] == "" && len(r.Snapshots) > 0 {
			row := r.Snapshots[0]
			ids["Snapshot"] = row.SnapshotID
		}
	})
	run("Snapshot.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "Snapshot")
		r, err := client.Snapshot.GetInfo(ctx, GetSnapshotRequest{TeamID: team, SnapshotID: id})
		checkTargetRead(t, r, err)
		if r.Snapshot.SnapshotID != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})

	run("Volume.List", true, func(t *testing.T, ctx context.Context) {
		r, err := client.Volume.List(ctx, ListVolumesRequest{TeamID: team, MaxResults: limit})
		checkTargetRead(t, r, err)
		t.Logf("items=%d", len(r.Volumes))
		if ids["Volume"] == "" && len(r.Volumes) > 0 {
			row := r.Volumes[0]
			ids["Volume"] = pointerValue(row.VolumeID)
		}
	})
	run("Volume.GetInfo", true, func(t *testing.T, ctx context.Context) {
		id := fixture(t, "Volume")
		r, err := client.Volume.GetInfo(ctx, GetVolumeRequest{TeamID: team, VolumeID: id})
		checkTargetRead(t, r, err)
		if pointerValue(r.Volume.VolumeID) != id {
			t.Fatal("detail response did not confirm the requested identity")
		}
	})
}

// Every result exposes the same ResponseMetadata field to the caller.
func checkTargetRead(t *testing.T, result interface{ controlFields() *controlResultFields }, err error) {
	t.Helper()
	if err != nil {
		var api *APIError
		if errors.As(err, &api) {
			t.Fatalf("service returned HTTP %d, code %s, request_id_present=%t", api.StatusCode, api.Code, api.RequestID != "")
		}
		t.Fatalf("regional read failed (%T)", err)
	}
	meta := result.controlFields().ResponseMetadata
	if meta.StatusCode < 200 || meta.StatusCode >= 300 || meta.RequestID == "" {
		t.Fatalf("incomplete read receipt: HTTP %d, request_id_present=%t", meta.StatusCode, meta.RequestID != "")
	}
	t.Logf("HTTP %d, request_id_present=true", meta.StatusCode)
}

// Exercise the regional runner itself against independent response fixtures. The
// service records the public method reached, including every individual detail call.
func TestTargetReadRunnerCoversPublicReads(t *testing.T) {
	expected := map[string]controlExample{}
	for _, ex := range examplesByOperation(t) {
		if ex.Verb == http.MethodGet {
			expected[ex.Action] = ex
		}
	}
	observed := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		action := r.Header.Get("X-Acs-Action")
		ex, ok := expected[action]
		if !ok || r.Method != http.MethodGet || ex.Path != r.URL.EscapedPath() {
			t.Errorf("unexpected read %s for %s", r.Method, action)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		observed[action]++
		w.Header().Set("X-Acs-Request-Id", "read-"+action)
		_ = json.NewEncoder(w).Encode(ex.Payload)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	runTargetReads(t, client, "t", map[string]string{})
	for action := range expected {
		if observed[action] != 1 {
			t.Errorf("%s reached %d times", action, observed[action])
		}
	}
}

// ownedLiveSandbox creates the instance used by both live envd suites.
// It records the returned ID and checks the Team and test marker before deletion.
func ownedLiveSandbox(t *testing.T) (*Client, *Sandbox) {
	t.Helper()
	if os.Getenv("SANDBOX_GO_LIVE") != "1" {
		t.Skip("set SANDBOX_GO_LIVE=1 to exercise a regional sandbox")
	}
	team, template, endpoint := os.Getenv("SANDBOX_TEAM_ID"), os.Getenv("SANDBOX_TEMPLATE_ID"), os.Getenv("SANDBOX_ENDPOINT")
	if team == "" || template == "" || endpoint == "" {
		t.Fatal("SANDBOX_TEAM_ID, SANDBOX_TEMPLATE_ID and SANDBOX_ENDPOINT are required")
	}
	c, err := NewClient(Config{Endpoint: endpoint})
	if err != nil {
		t.Fatal(err)
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	marker := hex.EncodeToString(nonce[:])
	sb, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{
		TeamID: team, TemplateID: Ptr(template), Timeout: Ptr(int32(1200)),
		Metadata: map[string]string{"go-sdk-test": marker},
		Network:  &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)},
	})
	cleanup := func(id string) {
		releaseCtx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		if err := releaseOwnedTargetSandbox(releaseCtx, c, team, id, marker); err != nil {
			t.Errorf("release owned sandbox: %v", err)
		}
	}
	if err != nil {
		var contract *ContractError
		if errors.As(err, &contract) && contract.SandboxID != "" {
			cleanup(contract.SandboxID)
		}
		t.Fatalf("Sandbox.Create: %v", err)
	}
	t.Cleanup(func() { cleanup(sb.SandboxID) })
	return c, sb
}

// A terminated record can remain visible after a successful release.
func targetReleased(info *SandboxInfo, err error) bool {
	var api *APIError
	return (errors.As(err, &api) && api.StatusCode == http.StatusNotFound) ||
		(err == nil && info != nil && pointerValue(info.State) == "terminated")
}

func releaseOwnedTargetSandbox(ctx context.Context, c *Client, team, id, marker string) error {
	ref := GetSandboxRequest{TeamID: team, SandboxID: id}
	info, err := c.Sandbox.GetInfo(ctx, ref)
	// A create with an incomplete receipt may precede the first visible projection.
	if err != nil && targetReleased(nil, err) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		info, err = c.Sandbox.GetInfo(ctx, ref)
	}
	if targetReleased(info, err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("check original instance: %w", err)
	}
	if pointerValue(info.SandboxID) != id || pointerValue(info.TeamID) != team || info.Metadata["go-sdk-test"] != marker {
		return errors.New("cannot confirm instance ID, Team and test marker")
	}
	if _, err := c.Sandbox.Kill(ctx, DeleteSandboxRequest{TeamID: team, SandboxID: id}); err != nil && !targetReleased(nil, err) {
		return err
	}
	for {
		info, err = c.Sandbox.GetInfo(ctx, ref)
		if targetReleased(info, err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("verify released instance: %w", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}
