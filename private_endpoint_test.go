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

func TestPrivateControlOptionsKeepRegionalGatewaysScoped(t *testing.T) {
	const publicPOP = "https://sandbox.cn-hangzhou.aliyuncs.com"
	const privatePOP = "https://sandbox-vpc.cn-hangzhou.aliyuncs.com"
	const privateGateway = "https://api.cn-hangzhou-vpc.sandbox.aliyuncs.com"
	const customGateway = "https://api.team-gateway.example"
	ram := exampleRAM{}

	for _, tc := range []struct {
		name, pop, gateway string
		options            CallOptions
		want               string
	}{
		{"private-gateway", publicPOP, privateGateway, CallOptions{APIURL: privatePOP, Credential: ram}, privateGateway},
		{"custom-gateway", privatePOP, customGateway, CallOptions{APIURL: publicPOP, Credential: ram}, customGateway},
		{"default-gateway", publicPOP, "", CallOptions{APIURL: privatePOP, Credential: ram}, ""},
		{"ram-only", publicPOP, "", CallOptions{SandboxEndpoint: privateGateway}, privateGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, err := NewClient(Config{Endpoint: tc.pop, SandboxEndpoint: tc.gateway, Credential: ram, APIHeaders: http.Header{"X-Original": {"trace"}}})
			if err != nil {
				t.Fatal(err)
			}
			view, err := base.WithOptions(tc.options)
			if err != nil {
				t.Fatal(err)
			}
			if view.sandboxEndpoint != tc.want || !sameCredentialProvider(view.credential, ram) || view.apiKey != "" || len(view.headers) != 0 || base.headers.Get("X-Original") != "trace" {
				t.Fatalf("incorrect endpoint or credential scope %q", view.sandboxEndpoint)
			}
		})
	}

	base, err := NewClient(Config{Endpoint: publicPOP, APIKey: "old-key", APIKeyTeamID: "team"})
	if err != nil {
		t.Fatal(err)
	}
	for _, opts := range []CallOptions{
		{SandboxEndpoint: privateGateway},
		{SandboxEndpoint: customGateway, Credential: ram},
		{APIURL: "https://sandbox.cn-beijing.aliyuncs.com", SandboxEndpoint: "https://api.cn-beijing-vpc.sandbox.aliyuncs.com", Credential: ram},
	} {
		if _, err := base.WithOptions(opts); err == nil {
			t.Fatal("accepted an unprovisioned gateway or credential scope")
		}
	}
	view, err := base.WithOptions(CallOptions{SandboxEndpoint: privateGateway, Credential: ram})
	if err != nil {
		t.Fatal(err)
	}
	if view.apiKey != "" || view.keyTeam != "" || base.apiKey != "old-key" {
		t.Fatal("changed or inherited a key from another gateway scope")
	}
}

func TestPrivateGatewayRoutesByReceiptAndSelectedRegion(t *testing.T) {
	const private = "cn-hangzhou-vpc.sandbox.aliyuncs.com"
	const public = "cn-hangzhou.sandbox.aliyuncs.com"
	for _, tc := range []struct {
		gateway, domain string
		want            string
	}{
		{private, public, private},
		{private, strings.ToUpper(public), private},
		{private, "CN-HANGZHOU-VPC.e2b.fc.aliyuncs.com", "CN-HANGZHOU-VPC.e2b.fc.aliyuncs.com"},
		{private, "CN-BEIJING-VPC.e2b.fc.aliyuncs.com", ""},
		{private, "cn-beijing.e2b.fc.aliyuncs.com", ""},
		{private, "cn-hangzhou.e2b.fc.aliyuncs.com", private},
		{private, private, private},
		{private, private + ".", ""},
		{public, private, private},
		{"example.test", "example.test", "example.test"},
		{"EXAMPLE.TEST:443", "example.test", "example.test"},
		{"example.test:8443", "example.test", ""},
		{"example.test:8443", "example.test:8443", ""},
	} {
		t.Run(tc.gateway+"/"+tc.domain, func(t *testing.T) {
			hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if !strings.EqualFold(req.URL.Host, "api."+tc.gateway) || req.Header.Get("X-API-Key") != "test" {
					t.Fatal("unexpected request")
				}
				body := `{"sandboxID":"inst","teamID":"team","domain":"` + tc.domain + `","envdVersion":"0.6.1","envdAccessToken":"test-token"}`
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})}
			cfg := Config{Endpoint: "sandbox-vpc.cn-hangzhou.aliyuncs.com", APIKey: "test", APIKeyTeamID: "team", HTTPClient: hc}
			if strings.Contains(tc.gateway, ":") {
				cfg.Domain = tc.gateway
			} else {
				cfg.SandboxEndpoint = "https://api." + tc.gateway
			}
			c, err := NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			sb, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "inst"})
			if err != nil || sb.SandboxDomain() != tc.domain {
				t.Fatalf("control receipt: %v", err)
			}
			if strings.Contains(tc.domain, ":") {
				if _, err := sb.WithOptions(CallOptions{SandboxURL: Ptr("https://49983-other." + tc.domain)}); err == nil || !strings.Contains(err.Error(), "different instance") {
					t.Errorf("unrecognized instance conflict: %v", err)
				}
				shared, err := sb.WithOptions(CallOptions{SandboxURL: Ptr("https://sandbox." + tc.domain)})
				if err != nil {
					t.Fatal(err)
				}
				if addr, err := shared.EnvdAPIURL(); err != nil || addr != "https://sandbox."+tc.domain {
					t.Error(addr, err)
				}
				if _, err := shared.EnvdDirectURL(); !errors.Is(err, ErrDataUnavailable) {
					t.Error("unexpected file origin", err)
				}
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
				if tc.want != "" {
					if hostErr != nil || mcpErr != nil || host != "8080-inst."+tc.want || mcp != "https://50005-inst."+tc.want+"/mcp" {
						t.Fatalf("lost business routes %q %q: %v %v", host, mcp, hostErr, mcpErr)
					}
				} else if !errors.Is(hostErr, ErrDataUnavailable) || !errors.Is(mcpErr, ErrDataUnavailable) {
					t.Fatalf("unconfirmed business routes %q %q", host, mcp)
				}
			}
			if tc.want != "" {
				for _, get := range []func() (string, error){sb.EnvdAPIURL, sb.EnvdDirectURL, cleared.EnvdDirectURL} {
					if url, err := get(); err != nil || url != "https://49983-inst."+tc.want {
						t.Fatalf("instance origin %q: %v", url, err)
					}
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

func TestPrivateEnvdOverrideSuppliesDefaultFileOrigin(t *testing.T) {
	const public = "cn-hangzhou.sandbox.aliyuncs.com"
	const private = "https://49983-inst.cn-hangzhou-vpc.sandbox.aliyuncs.com"
	const files = "https://files.internal.example"
	const shared = "https://shared.internal.example"
	const gateway = "api.cn-hangzhou.e2b.fc.aliyuncs.com"
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/health" {
			if req.URL.String() != private+"/health" || req.Header.Get("X-Access-Token") != "instance-token" || req.Header.Get("X-API-Key") != "" {
				t.Fatal("unexpected data route or credentials")
			}
			return &http.Response{StatusCode: 204, Body: http.NoBody, Request: req}, nil
		}
		if req.URL.Hostname() != gateway || req.Header.Get("X-API-Key") != "team-key" || req.Header.Get("X-Access-Token") != "" {
			t.Fatal("unexpected control route or credentials")
		}
		status := 200
		if req.URL.Path == "/sandboxes" {
			status = 201
		}
		body := `{"sandboxID":"inst","domain":"` + public + `","envdVersion":"0.6.1","envdAccessToken":"instance-token"}`
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	c, err := NewClient(Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com", APIKey: "team-key", APIKeyTeamID: "team", HTTPClient: httpClient})
	if err != nil {
		t.Fatal(err)
	}
	operations := map[string]func(*DataConnection) (*Sandbox, error){
		"create": func(connection *DataConnection) (*Sandbox, error) {
			return c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tpl"), Connection: connection})
		},
		"connect": func(connection *DataConnection) (*Sandbox, error) {
			return c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "inst", Connection: connection})
		},
	}
	for action, request := range operations {
		t.Run(action, func(t *testing.T) {
			for _, tc := range []struct{ envd, explicit, want string }{
				{private, "", private}, {private, files, files}, {shared, "", "https://49983-inst." + public},
			} {
				sb, err := request(&DataConnection{URL: tc.envd, DirectURL: tc.explicit})
				if err != nil {
					t.Fatal(err)
				}
				if sb.SandboxDomain() != public {
					t.Fatal("changed the control receipt domain")
				}
				if addr, err := sb.GetHost(8080); err != nil || addr != "8080-inst."+public {
					t.Fatalf("business route %s: %v", addr, err)
				}
				if addr, err := sb.EnvdAPIURL(); err != nil || addr != tc.envd {
					t.Fatalf("envd origin %s: %v", addr, err)
				}
				if addr, err := sb.DownloadURL("/notes", nil); err != nil || !strings.HasPrefix(addr, tc.want+"/files?") {
					t.Fatalf("incorrect signed file origin: %v", err)
				}
				if tc.envd == private {
					if running, err := sb.IsRunning(t.Context()); !running || err != nil {
						t.Fatal("private health request failed", err)
					}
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
		if req.URL.Path == "/health" {
			if req.URL.String() != shared+"/health" || req.Header.Get("X-Access-Token") != "test-token" || req.Header.Get("E2b-Sandbox-Id") != "inst" || req.Header.Get("X-API-Key") != "" {
				t.Fatal("unexpected envd route or credentials")
			}
			return &http.Response{StatusCode: 204, Body: http.NoBody, Request: req}, nil
		}
		if req.URL.Hostname() != "api."+private || req.URL.Path != "/sandboxes" {
			t.Fatal("unexpected request")
		}
		body := `{"sandboxID":"inst","templateID":"actual","teamID":"team","domain":"cn-hangzhou.e2b.fc.aliyuncs.com","envdVersion":"0.6.1","envdAccessToken":"test-token"}`
		return &http.Response{StatusCode: 201, Header: http.Header{"X-Request-Id": {"created"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	config := Config{Endpoint: "sandbox-vpc.cn-hangzhou.aliyuncs.com", SandboxEndpoint: "https://api." + private, APIKey: "test", APIKeyTeamID: "team", HTTPClient: hc}
	c, err := NewClient(config)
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
		if api == "" {
			if _, err := sb.IsRunning(t.Context()); !errors.Is(err, ErrDataUnavailable) {
				t.Error("unexpected RPC route", err)
			}
		}
		if files != "" {
			for _, sign := range []func(string, *FileURLOptions) (string, error){sb.DownloadURL, sb.UploadURL} {
				if addr, err := sign("/demo", nil); err != nil || !strings.HasPrefix(addr, direct+"/files?") || !strings.Contains(addr, "signature=") {
					t.Error("missing signed file route", err)
				}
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
	config.SandboxURL = shared
	c, err = NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := create(DataConnection{DirectURL: shared}); err == nil || !strings.Contains(err.Error(), "instance-specific") {
		t.Error("expected a conflict for an explicit shared file origin", err)
	}
	for _, override := range []string{"", direct} {
		sb, err := create(DataConnection{DirectURL: override})
		if err != nil {
			t.Fatal(err)
		}
		if addr, err := sb.EnvdDirectURL(); addr != override || (err == nil) != (override != "") {
			t.Error("unexpected file origin", addr, err)
		}
		if _, err := sb.GetHost(8080); !errors.Is(err, ErrDataUnavailable) {
			t.Error("unexpected business route")
		}
		if override == "" {
			if _, err := sb.DownloadURL("/demo", nil); !errors.Is(err, ErrDataUnavailable) {
				t.Error("unexpected file link", err)
			}
		}
		if ok, err := sb.IsRunning(t.Context()); err != nil || !ok {
			t.Error("envd health", err)
		}
	}
	if requests != 12 {
		t.Fatal("unexpected extra requests", requests)
	}
}
