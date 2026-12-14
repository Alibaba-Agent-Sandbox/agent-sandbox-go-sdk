package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTeamKeyCatalogAndSnapshotRoutes(t *testing.T) {
	const team = "team"
	const snapshotID = "56c52038-095e-4b0a-965b-cbddb99bf060"
	deleted := 0
	calls := 0
	denied := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("X-Api-Key") != "fixture" || r.Header.Get("Authorization") != "" || r.Header.Get("X-Scope") != "view" {
			t.Error("incorrect identity or headers")
		}
		w.Header().Set("X-Request-Id", "observed")
		item := map[string]any{"snapshotID": snapshotID, "names": []string{"team/snap"}}
		switch r.Method + " " + r.URL.Path {
		case "GET /templates":
			q := r.URL.Query()
			if q.Get("teamID") != team || q.Get("limit") != "1" || q.Get("nextToken") != "before/&" {
				t.Error("template query", q)
			}
			w.Header().Set("X-Next-Token", "opaque/+")
			fmt.Fprint(w, `[{"templateID":"tpl","extra":[false,0]}]`)
		case "GET /volumes":
			fmt.Fprint(w, `[{"volumeID":"vol","name":"src"}]`)
		case "POST /sandboxes/s1/snapshots":
			var data map[string]any
			if json.NewDecoder(r.Body).Decode(&data) != nil || len(data) != 1 || data["name"] != "snap" {
				t.Error("create body")
			}
			w.WriteHeader(201)
			_ = json.NewEncoder(w).Encode(item)
		case "GET /snapshots":
			q := r.URL.Query()
			if q.Get("name") != "snap" || q.Get("sandboxID") != "s1" || q.Get("limit") != "1" {
				t.Error("snapshot query", q)
			}
			_ = json.NewEncoder(w).Encode([]any{item})
		case "DELETE /templates/missing-id":
			w.WriteHeader(404)
			fmt.Fprint(w, `{"code":"NotFound"}`)
		case "DELETE /templates/" + snapshotID:
			if denied {
				w.WriteHeader(403)
				fmt.Fprint(w, `{"message":"denied"}`)
				return
			}
			deleted++
			w.WriteHeader(204)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	base, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: team})
	if err != nil {
		t.Fatal(err)
	}
	c, err := base.WithAPIHeaders(http.Header{"X-Scope": {"view"}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	tpl, err := c.Template.ListAvailable(ctx, ListAvailableTemplatesRequest{TeamID: team, Limit: Ptr(1), NextToken: Ptr("before/&")})
	if err != nil || len(tpl.Items) != 1 || tpl.Items[0]["extra"] == nil || val(tpl.NextToken) != "opaque/+" || tpl.ResponseMetadata.RequestID != "observed" {
		t.Fatal(tpl, err)
	}
	vol, err := c.Volume.ListAvailable(ctx, ListAvailableVolumesRequest{TeamID: team})
	if err != nil || vol.Items[0]["name"] != "src" {
		t.Fatal(vol, err)
	}
	receipt, err := c.Snapshot.Create(ctx, CreateSnapshotRequest{TeamID: team, SandboxID: "s1", Name: Ptr("snap")})
	if err != nil || receipt.Snapshot.SnapshotID != snapshotID || receipt.Snapshot.TeamID != nil || val(receipt.RequestID) != "observed" {
		t.Fatal(receipt, err)
	}
	page, err := c.Snapshot.List(ctx, ListSnapshotsRequest{SandboxID: Ptr("s1"), Name: Ptr("snap"), MaxResults: Ptr(int32(1))})
	if err != nil || len(page.Snapshots) != 1 || page.Snapshots[0].SnapshotID != snapshotID {
		t.Fatal(page, err)
	}
	beforeDelete := calls
	_, err = c.Snapshot.Delete(ctx, DeleteSnapshotRequest{TeamID: team, SnapshotID: "missing-id"})
	if api, ok := err.(*APIError); !ok || api.StatusCode != 404 || api.RequestID != "observed" || calls != beforeDelete+1 {
		t.Fatal("missing snapshot must report its own DELETE receipt", err)
	}
	ack, err := c.Snapshot.Delete(ctx, DeleteSnapshotRequest{TeamID: team, SnapshotID: snapshotID})
	if err != nil || ack.ResponseMetadata.StatusCode != 204 || calls != beforeDelete+2 || deleted != 1 {
		t.Fatal(ack, err)
	}
	before := calls
	if _, err = c.Snapshot.List(ctx, ListSnapshotsRequest{ResourceGroupID: Ptr("g")}); err == nil {
		t.Fatal("resource group accepted")
	}
	if _, err = c.Volume.ListAvailable(ctx, ListAvailableVolumesRequest{TeamID: "other"}); err == nil {
		t.Fatal("team mismatch accepted")
	}
	if calls != before {
		t.Fatal("sent an unsupported request")
	}
	denied = true
	_, err = c.Snapshot.Delete(ctx, DeleteSnapshotRequest{TeamID: team, SnapshotID: snapshotID})
	if api, ok := err.(*APIError); !ok || api.RequestID != "observed" || deleted != 1 {
		t.Fatal("unexpected error or delete", err)
	}
}

func TestTeamCatalogHonorsCallTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	outer, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ctx, err := WithRequestTimeout(outer, 20*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Volume.ListAvailable(ctx, ListAvailableVolumesRequest{TeamID: "team"})
	if !errors.Is(err, context.DeadlineExceeded) || outer.Err() != nil {
		t.Fatal("call deadline", err)
	}
}

func TestAvailableTemplatePagePassesTheSuppliedLimit(t *testing.T) {
	var limits []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/templates" || q.Get("teamID") != "team" || r.Header.Get("X-API-Key") != "fixture" {
			t.Error("unexpected catalog request")
		}
		if q.Has("limit") {
			limits = append(limits, q.Get("limit"))
		} else {
			limits = append(limits, "omitted")
		}
		w.Header().Set("X-Request-Id", "catalog")
		_, _ = io.WriteString(w, "[]")
	}))
	defer server.Close()
	client, err := NewClient(Config{APIURL: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []*int{nil, Ptr(0), Ptr(-1), Ptr(1)} {
		page, err := client.Template.ListAvailable(t.Context(), ListAvailableTemplatesRequest{TeamID: "team", Limit: limit})
		if err != nil || page.ResponseMetadata.RequestID != "catalog" {
			t.Fatalf("catalog limit: %v", err)
		}
	}
	if strings.Join(limits, ",") != "omitted,0,-1,1" {
		t.Fatalf("limits: %v", limits)
	}
}

func TestGatewayIDsAreOneEscapedSegment(t *testing.T) {
	paths := []string{"/sandboxes/%2E%2E", "/sandboxes/%2E/snapshots", "/templates/%2E%2E", "/templates/%2E/tags"}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", r.RequestURI)
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"InvalidId"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "fixture", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	_, read := c.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "team", SandboxID: ".."})
	_, create := c.Snapshot.Create(ctx, CreateSnapshotRequest{TeamID: "team", SandboxID: "."})
	_, remove := c.Snapshot.Delete(ctx, DeleteSnapshotRequest{TeamID: "team", SnapshotID: ".."})
	_, tags := c.Template.GetTags(ctx, GetTemplateTagsRequest{TeamID: "team", TemplateID: "."})
	for i, err := range []error{read, create, remove, tags} {
		var api *APIError
		if !errors.As(err, &api) || api.RequestID != paths[i] {
			t.Errorf("want %s, got %v", paths[i], err)
		}
	}
}
