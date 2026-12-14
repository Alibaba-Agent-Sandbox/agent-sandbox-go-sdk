package sandbox

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
)

func TestExplicitCredentialSignsSnapshotList(t *testing.T) {
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_ID", "other-id")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "other-secret")
	t.Setenv("ALIBABA_CLOUD_SECURITY_TOKEN", "other-token")
	for _, token := range []string{"", "session-token"} {
		svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-acs-action") != "ListSnapshots" || r.Header.Get("X-API-Key") != "" ||
				!strings.Contains(r.Header.Get("Authorization"), "Credential=test-id,") ||
				r.Header.Get("x-acs-security-token") != token {
				t.Error("unexpected snapshot credentials")
			}
			w.Header().Set("x-acs-request-id", "snapshot-list")
			fmt.Fprint(w, `{"snapshots":[]}`)
		}))
		defer svc.Close()
		kind := "access_key"
		if token != "" {
			kind = "sts"
		}
		cred, err := credentials.NewCredential(&credentials.Config{
			Type: &kind, AccessKeyId: Ptr("test-id"), AccessKeySecret: Ptr("test-secret"), SecurityToken: &token,
		})
		if err != nil {
			t.Fatal(err)
		}
		client, err := NewClient(Config{
			Endpoint: svc.URL, Credential: cred,
			SandboxEndpoint: svc.URL, APIKey: "fixture-team-key", APIKeyTeamID: "t",
		})
		if err != nil {
			t.Fatal(err)
		}
		page, err := client.Snapshot.List(t.Context(), ListSnapshotsRequest{TeamID: Ptr("t")})
		if err != nil || page.ResponseMetadata.RequestID != "snapshot-list" {
			t.Fatalf("missing signed snapshot response: %v", err)
		}
	}
}
