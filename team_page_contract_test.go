package sandbox

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTeamListInvalidItemReportsArrayIndexAndField(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "GET" || r.Header.Get("x-acs-action") != "ListTeams" {
			t.Error("unexpected team list request")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"requestId":"teams-receipt","code":"200","pageNumber":1,"pageSize":3,"total":1,"teams":[{"teamID":"t","teamName":["private-test-value"],"readOnly":false}]}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := client.Team.List(t.Context(), ListTeamsRequest{})
	var contract *ContractError
	if calls != 1 || page != nil || !errors.As(err, &contract) || contract.Action != "ListTeams" || contract.Field != "$.teams[0].teamName" || contract.RequestID != "teams-receipt" || contract.StatusCode != 200 || strings.Contains(err.Error(), "private-test-value") {
		t.Fatalf("invalid team list item: calls=%d, error=%v", calls, err)
	}
}

func TestSandboxGetInfoInvalidMapValueOmitsCallerKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/sandboxes/test-instance" {
			t.Error("unexpected sandbox request")
		}
		w.Header().Set("X-Request-Id", "sandbox-receipt")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"sandboxID":"test-instance","state":"running","metadata":{"caller-key":["private-test-value"]}}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, SandboxEndpoint: server.URL, APIKey: "test-fixture", APIKeyTeamID: "test-team"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.Sandbox.GetInfo(t.Context(), GetSandboxRequest{SandboxID: "test-instance", TeamID: "test-team"})
	var failure *ContractError
	if result != nil || !errors.As(err, &failure) || failure.Field != "$.sandbox.metadata.*" || failure.StatusCode != 200 || failure.RequestID != "sandbox-receipt" || strings.Contains(err.Error(), "caller-key") || strings.Contains(err.Error(), "private-test-value") {
		t.Fatalf("invalid sandbox metadata: %v", err)
	}
}
