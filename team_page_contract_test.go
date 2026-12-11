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
		_, _ = io.WriteString(w, `{"requestId":"teams-receipt","code":"200","message":"ok","teams":[{"teamId":"t","name":["private-test-value"],"readOnly":false}],"maxResults":3}`)
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	page, err := client.Team.List(t.Context(), ListTeamsRequest{})
	var contract *ContractError
	if calls != 1 || page != nil || !errors.As(err, &contract) || contract.Action != "ListTeams" || contract.Field != "$.teams[0].name" || contract.RequestID != "teams-receipt" || contract.StatusCode != 200 || strings.Contains(err.Error(), "private-test-value") {
		t.Fatalf("invalid team list item: calls=%d, error=%v", calls, err)
	}
}
