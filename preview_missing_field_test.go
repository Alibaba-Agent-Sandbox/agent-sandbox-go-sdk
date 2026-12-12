package sandbox

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPreviewCreatedVolumeMissingResponseField(t *testing.T) {
	for _, tc := range []struct {
		name    string
		include bool
	}{{"missing", false}, {"null", true}} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Header.Get("x-acs-action") != "CreateVolume" {
					t.Error("unexpected native operation")
				}
				body := map[string]any{"requestId": "volume-receipt"}
				if tc.include {
					body["volume"] = nil
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusCreated)
				_ = json.NewEncoder(w).Encode(body)
			}))
			defer svc.Close()
			client, err := NewClient(Config{Endpoint: svc.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Volume.Create(t.Context(), CreateVolumeRequest{TeamID: "team", Name: "test", OSSVolumeConfig: &OSSVolumeConfig{BucketName: Ptr("bucket"), Endpoint: Ptr("oss.example.test")}})
			var contract *ContractError
			if calls != 1 || got != nil || !errors.As(err, &contract) || contract.Field != "$.volume" || contract.Action != "CreateVolume" || contract.RequestID != "volume-receipt" || contract.StatusCode != 201 {
				t.Fatalf("missing or null volume: calls=%d, error=%v", calls, err)
			}
		})
	}
}
