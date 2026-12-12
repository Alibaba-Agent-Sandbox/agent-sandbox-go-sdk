package sandbox

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSnapshotPagesPreserveAcceptedQuerySeparatelyFromReceipt(t *testing.T) {
	var calls int
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if r.Header.Get("x-acs-action") != "ListSnapshots" || q.Get("name") != "daily" || q.Get("sandboxID") != "instance" || q.Get("maxResults") != "7" {
			t.Errorf("unexpected snapshot query %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		payload := map[string]any{"snapshots": []any{}, "maxResults": 3, "requestId": "page-one"}
		if calls == 1 {
			payload["nextToken"] = "resume"
		} else {
			if q.Get("nextToken") != "resume" {
				t.Error("lost snapshot cursor")
			}
			payload["requestId"] = "page-two"
		}
		json.NewEncoder(w).Encode(payload)
	}))
	defer svc.Close()
	client, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	name, id := "daily", "instance"
	req := ListSnapshotsRequest{TeamID: Ptr("team"), Name: &name, SandboxID: &id, MaxResults: Ptr(int32(7))}
	page, err := client.Snapshot.List(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if pointerValue(page.Query.Name) != "daily" || pointerValue(page.Query.SandboxID) != "instance" || pointerValue(page.Query.MaxResults) != 7 || pointerValue(page.MaxResults) != 3 || page.ResponseMetadata.RequestID != "page-one" {
		t.Fatal("first page request or receipt changed")
	}
	name = "changed"
	*page.Query.SandboxID = "changed"
	*page.Query.MaxResults = 2
	next, err := page.NextPage(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || pointerValue(next.Query.Name) != "daily" || pointerValue(next.Query.SandboxID) != "instance" || pointerValue(next.Query.MaxResults) != 7 || next.Query.NextToken.IsSet() || next.ResponseMetadata.RequestID != "page-two" {
		t.Fatal("original query changed on continuation")
	}
}
