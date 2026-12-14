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
		{private, "cn-hangzhou.e2b.fc.aliyuncs.com", false},
		{private, private, true},
		{public, private, true},
		{"example.test", "example.test", true},
	} {
		t.Run(tc.gateway+"/"+tc.domain, func(t *testing.T) {
			hc := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.URL.Hostname() != "api."+tc.gateway || req.Header.Get("X-API-Key") != "test" {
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
