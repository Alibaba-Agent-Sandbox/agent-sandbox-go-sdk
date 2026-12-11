package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCloudErrorPreservesBusinessCode(t *testing.T) {
	for _, tc := range []struct {
		name, body, code string
		raw              any
	}{
		{"numeric", `{"code":409,"details":{"retry":false}}`, "409", json.Number("409")},
		{"large", `{"Code":9007199254740993}`, "9007199254740993", json.Number("9007199254740993")},
		{"text", `{"code":"not-ready"}`, "not-ready", "not-ready"},
		{"absent", `{"message":"denied"}`, "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("x-acs-request-id", "failure-id")
				w.WriteHeader(403)
				_, _ = fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			client, e := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if e != nil {
				t.Fatal(e)
			}
			_, err := client.Team.List(t.Context(), ListTeamsRequest{})
			var api *APIError
			if !errors.As(err, &api) || api.StatusCode != 403 || api.Code != tc.code || api.RawCode != tc.raw || api.RequestID != "failure-id" {
				t.Fatalf("unexpected service error: %#v", api)
			}
			if tc.name == "numeric" {
				detail, ok := api.Details.(map[string]any)
				if !ok || detail["retry"] != false {
					t.Fatal("numeric code displaced error details")
				}
			}
		})
	}
}

func TestPublicFormattingAndOptionalValues(t *testing.T) {
	var omitted Optional[bool]
	explicit := Some(false)
	cleared := Null[bool]()
	if omitted.IsSet() || !explicit.IsSet() || !cleared.IsSet() || !cleared.IsNull() {
		t.Fatal("omitted, false and null must remain distinct")
	}
	values := []struct {
		err  error
		text string
	}{
		{&ContractError{Action: "GetSandbox", Field: "state"}, "state"},
		{&CommandExitError{Result: CommandResult{ExitCode: 7}}, "7"},
		{&ControlValidationError{Operation: "GetSandbox", Direction: "response", Field: "state"}, "state"},
		{&EnvdVersionError{Option: "metadata", Required: "1.0", Actual: "0.6"}, "metadata"},
		{&EnvdHTTPError{StatusCode: 403, Operation: "health"}, "403"},
		{&PaginationError{Action: "List", Reason: "repeated cursor"}, "repeated cursor"},
	}
	for _, item := range values {
		if !strings.Contains(item.err.Error(), item.text) {
			t.Errorf("missing diagnostic %q for %T", item.text, item.err)
		}
	}
	runtime := &Runtime{instanceID: "test-id", token: "private-token"}
	sb := &Sandbox{SandboxID: "test-id", Runtime: runtime}
	for _, v := range []fmt.Stringer{sb, runtime} {
		for _, msg := range []string{v.String(), fmt.Sprintf("%#v", v)} {
			if !strings.Contains(msg, "test-id") || strings.Contains(msg, "private-token") {
				t.Fatal("unexpected printable handle")
			}
		}
	}
}

func TestTeamKeyDiagnostic(t *testing.T) {
	if got := (&TeamKeyError{Reason: "ambiguous Team key"}).Error(); !strings.Contains(got, "ambiguous Team key") {
		t.Errorf("missing diagnostic: %s", got)
	}
}
