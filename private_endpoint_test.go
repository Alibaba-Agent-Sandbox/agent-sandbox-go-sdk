package sandbox

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPrivatePOPRequiresAnExplicitSameRegionGateway(t *testing.T) {
	const pop = "https://SANDBOX-VPC.CN-HANGZHOU.ALIYUNCS.COM:443/"
	c, err := NewClient(Config{APIURL: pop, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	if c.sandboxEndpoint != "" {
		t.Fatal("private POP derived a gateway")
	}
	if _, err := NewClient(Config{Endpoint: pop, APIKey: "test", APIKeyTeamID: "team"}); err == nil {
		t.Fatal("private POP accepted a Team key without a gateway")
	}
	if _, err := NewClient(Config{Endpoint: "sandbox.cn-hangzhou-vpc.aliyuncs.com", Domain: "cn-hangzhou-vpc.sandbox.aliyuncs.com", Credential: exampleRAM{}}); err != nil {
		t.Fatal(err)
	}
	for _, domain := range []string{"cn-beijing-vpc.sandbox.aliyuncs.com", "cn-beijing.e2b.fc.aliyuncs.com"} {
		if _, err := NewClient(Config{Endpoint: pop, Domain: domain, Credential: exampleRAM{}}); err == nil {
			t.Errorf("accepted cross-region gateway %s", domain)
		}
	}
}

func TestPrivateGatewayDoesNotBindPublicData(t *testing.T) {
	const private = "cn-hangzhou-vpc.sandbox.aliyuncs.com"
	const public = "cn-hangzhou.sandbox.aliyuncs.com"
	for _, tc := range []struct {
		gateway, domain string
		bind            bool
	}{
		{private, public, false},
		{private, "cn-beijing.e2b.fc.aliyuncs.com", false},
		{private, "cn-hangzhou.e2b.fc.aliyuncs.com", false},
		{private, private, true},
		{private, private + ".", false},
		{public, private, true},
		{"example.test", "example.test", true},
		{"EXAMPLE.TEST:443", "example.test", true},
		{"example.test:8443", "example.test", false},
	} {
		t.Run(tc.gateway+"/"+tc.domain, func(t *testing.T) {
			hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if !strings.EqualFold(req.URL.Host, "api."+tc.gateway) || req.Header.Get("X-API-Key") != "test" {
					t.Fatal("unexpected request")
				}
				body := `{"sandboxID":"inst","teamID":"team","domain":"` + tc.domain + `","envdVersion":"0.6.1","envdAccessToken":"test-token"}`
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})}
			c, err := NewClient(Config{Endpoint: "sandbox-vpc.cn-hangzhou.aliyuncs.com", SandboxEndpoint: "https://api." + tc.gateway, APIKey: "test", APIKeyTeamID: "team", HTTPClient: hc})
			if err != nil {
				t.Fatal(err)
			}
			sb, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "inst"})
			if err != nil || sb.SandboxDomain() != tc.domain {
				t.Fatalf("control receipt: %v", err)
			}
			custom, err := sb.WithOptions(CallOptions{SandboxURL: Ptr("https://envd.example.test")})
			if err != nil {
				t.Fatal(err)
			}
			if addr, err := custom.EnvdAPIURL(); err != nil || addr != "https://envd.example.test" {
				t.Fatalf("custom envd %s: %v", addr, err)
			}
			exact, err := custom.WithOptions(CallOptions{SandboxURL: Ptr("https://49983-inst." + tc.domain)})
			if err != nil {
				t.Fatal(err)
			}
			cleared, err := exact.WithOptions(CallOptions{SandboxURL: Ptr("")})
			if err != nil {
				t.Fatal(err)
			}
			for _, view := range []*Sandbox{sb, custom, exact, cleared} {
				host, hostErr := view.GetHost(8080)
				mcp, mcpErr := view.GetMCPURL()
				if tc.bind {
					if hostErr != nil || mcpErr != nil || host != "8080-inst."+tc.domain || mcp != "https://50005-inst."+tc.domain+"/mcp" {
						t.Fatalf("lost business routes %q %q: %v %v", host, mcp, hostErr, mcpErr)
					}
				} else if !errors.Is(hostErr, ErrDataUnavailable) || !errors.Is(mcpErr, ErrDataUnavailable) {
					t.Fatalf("unconfirmed business routes %q %q", host, mcp)
				}
			}
			if tc.bind {
				if url, err := sb.EnvdAPIURL(); err != nil || url != "https://49983-inst."+tc.domain {
					t.Fatalf("instance origin %q: %v", url, err)
				}
				return
			}
			for _, get := range []func() (string, error){sb.EnvdAPIURL, sb.EnvdDirectURL, func() (string, error) { return sb.GetHost(8080) }} {
				if url, err := get(); !errors.Is(err, ErrDataUnavailable) {
					t.Fatalf("exposed an automatic public route %q: %v", url, err)
				}
			}
		})
	}
}

func TestPrivateEnvdAndFileOriginsAreIndependent(t *testing.T) {
	const private = "cn-hangzhou-vpc.e2b.fc.aliyuncs.com"
	const shared = "https://sandbox." + private
	const direct = "https://49983-inst." + private
	requests := 0
	hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.URL.Hostname() != "api."+private || req.URL.Path != "/sandboxes" {
			t.Fatal("unexpected request")
		}
		body := `{"sandboxID":"inst","templateID":"actual","teamID":"team","domain":"cn-hangzhou.e2b.fc.aliyuncs.com","envdVersion":"0.6.1","envdAccessToken":"test-token"}`
		return &http.Response{StatusCode: 201, Header: http.Header{"X-Request-Id": {"created"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	c, err := NewClient(Config{Endpoint: "sandbox-vpc.cn-hangzhou.aliyuncs.com", SandboxEndpoint: "https://api." + private, APIKey: "test", APIKeyTeamID: "team", HTTPClient: hc})
	if err != nil {
		t.Fatal(err)
	}
	create := func(conn DataConnection) (*Sandbox, error) {
		return c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("actual"), Connection: &conn})
	}
	for _, conn := range []DataConnection{{URL: shared}, {DirectURL: direct}, {URL: shared, DirectURL: direct}} {
		sb, err := create(conn)
		if err != nil {
			t.Error(err)
			continue
		}
		api, apiErr := sb.EnvdAPIURL()
		files, filesErr := sb.EnvdDirectURL()
		if api != conn.URL || files != conn.DirectURL || (apiErr == nil) != (api != "") || (filesErr == nil) != (files != "") {
			t.Errorf("unexpected origins %q %q: %v %v", api, files, apiErr, filesErr)
		}
		if _, err := sb.GetHost(8080); !errors.Is(err, ErrDataUnavailable) {
			t.Error("unexpected business route")
		}
		if api != "" && files != "" {
			if addr, err := sb.DownloadURL("/demo", nil); err != nil || !strings.HasPrefix(addr, direct+"/files?") {
				t.Error("missing file route", err)
			}
		}
	}
	for addr, reason := range map[string]string{
		"https://49983-inst.cn-beijing-vpc.e2b.fc.aliyuncs.com": "region",
		"https://49983-other." + private:                        "instance",
		"https://8080-inst." + private:                          "port",
		shared:                                                  "instance-specific",
	} {
		_, err := create(DataConnection{DirectURL: addr})
		var ce *ContractError
		if !errors.As(err, &ce) || ce.SandboxID != "inst" || ce.RequestID != "created" || ce.StatusCode != 201 || ce.TemplateID != "actual" {
			t.Errorf("lost receipt: %v", err)
		} else if !strings.Contains(err.Error(), reason) || strings.Contains(err.Error(), addr) || strings.Contains(err.Error(), "invalid CreateSandbox response") {
			t.Errorf("bad connection diagnostic: %v", err)
		}
	}
	if requests != 7 {
		t.Fatal("unexpected extra requests", requests)
	}
}
