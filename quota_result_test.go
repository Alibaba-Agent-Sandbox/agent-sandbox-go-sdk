package sandbox

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdateQuotaRequiresUsage(t *testing.T) {
	for _, tc := range []struct {
		name    string
		include bool
		usage   any
		valid   bool
	}{
		{"missing", false, nil, false}, {"several missing", false, nil, false}, {"null", true, nil, false}, {"empty", true, map[string]any{}, true}, {"values", true, map[string]any{"cpu": 1.25, "instanceCount": 0}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "PUT" || r.Header.Get("x-acs-action") != "UpdateTeamQuota" {
					t.Error("wrong quota operation")
				}
				result := map[string]any{"requestId": "quota-update", "code": "200", "message": "ok", "quota": map[string]any{"tagValue": "team"}}
				if tc.name == "several missing" {
					delete(result, "quota")
				}
				if tc.include {
					result["usage"] = tc.usage
				}
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(result)
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Quota.Update(t.Context(), UpdateTeamQuotaRequest{TeamID: "team", CPU: Ptr(float32(2)), MemorySize: Ptr(int32(4096))})
			if calls != 1 {
				t.Fatalf("made %d cloud requests", calls)
			}
			if !tc.valid {
				var contract *ContractError
				field := "$.usage"
				if tc.name == "several missing" {
					field = "$.quota"
				}
				if got != nil || !errors.As(err, &contract) || contract.Field != field || contract.Action != "UpdateTeamQuota" || contract.RequestID != "quota-update" || contract.StatusCode != 200 {
					t.Fatal("an invalid quota usage response was not reported with its actual request ID")
				}
				return
			}
			if err != nil || got == nil || got.ResponseMetadata.RequestID != "quota-update" {
				t.Fatal("valid quota response lost its receipt", err)
			}
			if tc.name == "values" && (got.Usage.CPU == nil || *got.Usage.CPU != 1.25 || got.Usage.InstanceCount == nil || *got.Usage.InstanceCount != 0) {
				t.Fatal("quota usage values were not preserved")
			}
		})
	}
}
