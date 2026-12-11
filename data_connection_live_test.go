package sandbox

import (
	"encoding/json"
	"os"
	"testing"
)

// A preview live test supplies one actual instance connection over stdin when
// the target control API is unavailable. This worker does not make control calls.
func TestDataOnExistingInstance(t *testing.T) {
	if os.Getenv("RUN_EXISTING_SANDBOX_DATA") != "1" {
		t.Skip("requires an existing test instance receipt on stdin")
	}
	var in struct{ Endpoint, ID, Team, Domain, Token, Traffic, Version, URL, Direct string }
	if json.NewDecoder(os.Stdin).Decode(&in) != nil || in.Endpoint == "" || in.ID == "" || in.Team == "" || in.Version == "" || in.Token == "" || in.URL == "" {
		t.Fatal("incomplete instance data connection")
	}
	client, err := NewClient(Config{Endpoint: in.Endpoint})
	if err != nil {
		t.Fatal("invalid regional endpoint")
	}
	receipt := SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: in.ID, TeamID: &in.Team, Domain: &in.Domain, AccessToken: &in.Token, TrafficAccessToken: &in.Traffic}}
	sb, err := client.Sandbox.FromConnection(&receipt, DataConnection{URL: in.URL, DirectURL: in.Direct, Version: in.Version})
	if err != nil {
		t.Fatal("could not bind instance data")
	}
	exerciseLiveEnvd(t, sb)
}
