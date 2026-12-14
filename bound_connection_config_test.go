package sandbox

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestConnectionConfigGeneratedEnvdPort(t *testing.T) {
	t.Setenv("E2B_SANDBOX_URL", "")
	for _, tc := range []struct {
		debug   bool
		port    int
		wantURL string
	}{{false, 0, "https://49983-box.example.test"}, {false, 43123, "https://43123-box.example.test"},
		{false, 65536, "https://65536-box.example.test"}, {true, 43123, "http://localhost:43123"}} {
		cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{Debug: &tc.debug}, EnvdPort: tc.port})
		if err != nil {
			t.Fatal(err)
		}
		if direct, api := cfg.GetSandboxDirectURL("box", "example.test"), cfg.GetSandboxURL("box", "example.test"); direct != tc.wantURL || api != direct {
			t.Fatalf("port %d: direct %q, API %q", tc.port, direct, api)
		}
	}
	cfg, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{SandboxURL: Ptr("https://explicit.example")}, EnvdPort: 43000})
	if err != nil || cfg.GetSandboxDirectURL("box", "example.test") != "https://explicit.example" {
		t.Fatalf("explicit URL with custom port: %v", err)
	}
}

func TestBoundConnectionConfig(t *testing.T) {
	t.Setenv("E2B_API_KEY", "ambient-team-key")
	t.Setenv("E2B_API_URL", "https://unrelated.example")
	t.Setenv("E2B_SANDBOX_URL", "https://unrelated.example")
	t.Setenv("E2B_DOMAIN", "unrelated.example")
	client, err := NewClient(Config{Endpoint: "https://sandbox.cn-hangzhou.aliyuncs.com", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{
		SandboxID: "test-instance", TeamID: Ptr("example"), Domain: Ptr("sandbox.example"),
		AccessToken: Ptr("instance-token"), TrafficAccessToken: Ptr("port-token"),
	}}
	data := DataConnection{
		URL: "https://envd.example", DirectURL: "https://files.example", Version: "0.6.1",
		RequestTimeout: Ptr(7 * time.Second), APIHeaders: http.Header{"User-Agent": {"instance-example"}, "X-Control-Only": {"control"}},
	}
	sb, err := client.Sandbox.FromConnection(receipt, data)
	if err != nil {
		t.Fatal(err)
	}
	// An application's copy of the public receipt may be edited after binding.
	sb.Result.Sandbox.Domain = Ptr("other.example")
	cfg, err := sb.ConnectionConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GetSandboxURL(sb.SandboxID, sb.SandboxDomain()) != data.URL || cfg.GetSandboxDirectURL(sb.SandboxID, sb.SandboxDomain()) != data.DirectURL {
		t.Fatal("the read and direct file origins must retain their separate bindings")
	}
	p := cfg.GetAPIParams(APIParams{})
	if p.RequestTimeout == nil || *p.RequestTimeout != *data.RequestTimeout || p.APIKey != nil || p.APIURL != data.URL || p.Domain != "sandbox.example" {
		t.Fatal("the bound configuration must expose the instance and configured timeout")
	}
	if len(p.Headers) != 1 || p.Headers.Get("User-Agent") != "instance-example" {
		t.Fatal("only the selected user agent belongs in the ordinary request headers")
	}
	h := cfg.SandboxHeaders()
	if len(h) != 4 || h.Get("X-Access-Token") != "instance-token" || h.Get("E2b-Sandbox-Id") != sb.SandboxID || h.Get("E2b-Sandbox-Port") != "49983" || h.Get("User-Agent") != "instance-example" {
		t.Fatal("the envd request headers must come from the bound instance")
	}
	h.Del("X-Access-Token")
	if cfg.SandboxHeaders().Get("X-Access-Token") == "" || strings.Contains(fmt.Sprintf("%+v %#v", *cfg, cfg), "instance-token") {
		t.Fatal("the header copy and ordinary config formatting must keep the bound credential separate")
	}
	data.DirectURL = ""
	noDirect, err := client.Sandbox.FromConnection(receipt, data)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err = noDirect.ConnectionConfig()
	if err != nil || cfg.GetSandboxURL(sb.SandboxID, noDirect.SandboxDomain()) != data.URL || cfg.GetSandboxDirectURL(sb.SandboxID, noDirect.SandboxDomain()) != "" {
		t.Fatal("an absent direct file origin must stay absent", err)
	}
	receipt.Sandbox.AccessToken = nil
	incomplete, err := client.Sandbox.FromConnection(receipt, data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := incomplete.ConnectionConfig(); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal("a handle with missing instance authentication must report ErrDataUnavailable", err)
	}
	if _, err := (&Sandbox{}).ConnectionConfig(); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal("an unbound handle must report ErrDataUnavailable", err)
	}
}
