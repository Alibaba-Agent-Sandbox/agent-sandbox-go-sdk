package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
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
	team := os.Getenv("SANDBOX_TEAM_ID")
	run := func(name string, needsTeam bool, read func(context.Context) (int, error)) {
		t.Run(name, func(t *testing.T) {
			if needsTeam && team == "" {
				t.Skip("set SANDBOX_TEAM_ID")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			n, err := read(ctx)
			if err != nil {
				var api *APIError
				if errors.As(err, &api) {
					t.Fatalf("service returned HTTP %d, code %s", api.StatusCode, api.Code)
				}
				t.Fatalf("regional read: %v", err)
			}
			t.Logf("returned %d item(s)", n)
		})
	}
	limit := Ptr(int32(1))
	run("Team.List", false, func(ctx context.Context) (int, error) {
		p, e := client.Team.List(ctx, ListTeamsRequest{MaxResults: limit})
		if e != nil {
			return 0, e
		}
		return len(p.Teams), nil
	})
	run("Template.List", true, func(ctx context.Context) (int, error) {
		p, e := client.Template.List(ctx, ListTemplatesRequest{TeamID: team, MaxResults: limit})
		if e != nil {
			return 0, e
		}
		return len(p.Templates), nil
	})
	run("Sandbox.List", true, func(ctx context.Context) (int, error) {
		p, e := client.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, MaxResults: Ptr(1)})
		if e != nil {
			return 0, e
		}
		return len(p.Sandboxes), nil
	})
	run("Snapshot.List", true, func(ctx context.Context) (int, error) {
		p, e := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: team, MaxResults: limit})
		if e != nil {
			return 0, e
		}
		return len(p.Snapshots), nil
	})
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
