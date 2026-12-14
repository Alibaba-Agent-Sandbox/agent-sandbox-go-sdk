package sandbox

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRegionalEndpointAlias(t *testing.T) {
	const endpoint = "sandbox.cn-hangzhou.aliyuncs.com"
	const private = "sandbox-vpc.cn-hangzhou.aliyuncs.com"
	const alias = "https://SANDBOX.CN-HANGZHOU.ALIYUNCS.COM:443/"
	const publicDomain = "cn-hangzhou.e2b.fc.aliyuncs.com"
	for _, other := range []string{private, "sandbox.cn-beijing.aliyuncs.com", endpoint + ":8443"} {
		if _, err := NewClient(Config{Endpoint: endpoint, APIURL: other, Credential: exampleRAM{}}); err == nil {
			t.Errorf("accepted conflicting POP alias %q", other)
		}
	}

	for _, tc := range []struct {
		name, primary, apiURL, host, domain string
		bind, metrics                       bool
	}{
		{"alias only", "", alias, endpoint, publicDomain, true, true},
		{"both", endpoint, alias, endpoint, "cn-hangzhou-vpc.sandbox.aliyuncs.com", true, true},
		{"other region", "", alias, endpoint, "cn-beijing-vpc.sandbox.aliyuncs.com", false, true},
		{"private POP", "", private, private, publicDomain, false, false},
		{"private POP, private receipt", "", private, private, "cn-hangzhou-vpc.e2b.fc.aliyuncs.com", true, false},
		{"private suffix", "", "sandbox.cn-hangzhou-vpc.aliyuncs.com", "sandbox.cn-hangzhou-vpc.aliyuncs.com", "cn-hangzhou-vpc.e2b.fc.aliyuncs.com", true, false},
		{"non-default port", "", endpoint + ":8443", endpoint, publicDomain, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("E2B_API_URL", "")
			t.Setenv("E2B_DOMAIN", "")
			var calls int
			httpClient := &http.Client{Transport: targetRoundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				var body string
				switch strings.ToLower(r.URL.Hostname()) {
				case tc.host:
					if r.Header.Get("Authorization") == "" || r.Header.Get("X-API-Key") != "" {
						t.Fatal("expected a signed POP request")
					}
					body = `{"code":"OK","message":"","requestId":"rid","sandbox":{"sandboxId":"instance","teamId":"team","state":"running","onTimeout":"kill","autoResume":false,"domain":"` + tc.domain + `","accessToken":"instance-token","envdVersion":"0.6.1"}}`
				case "api.cn-hangzhou.e2b.fc.aliyuncs.com":
					if r.Header.Get("X-API-Key") != "team-key" || r.Header.Get("Authorization") != "" {
						t.Fatal("expected a Team-key metrics request")
					}
					body = "[]"
				default:
					t.Fatalf("unexpected endpoint %s", r.URL.Host)
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})}
			c, err := NewClient(Config{Endpoint: tc.primary, APIURL: tc.apiURL, Credential: exampleRAM{}, HTTPClient: httpClient})
			if err != nil {
				t.Fatal(err)
			}
			sb, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "instance"})
			if err != nil {
				t.Fatal(err)
			}
			url, err := sb.EnvdAPIURL()
			if tc.bind {
				if err != nil || url != "https://49983-instance."+tc.domain {
					t.Fatalf("instance route %q: %v", url, err)
				}
			} else if !errors.Is(err, ErrDataUnavailable) {
				t.Fatalf("unexpected instance route %q: %v", url, err)
			}
			opts := &GetMetricsOptions{APIParams: APIParams{APIKey: Ptr("team-key")}}
			if _, err := c.Sandbox.GetMetrics(t.Context(), "instance", opts); (err == nil) != tc.metrics || (calls == 2) != tc.metrics {
				t.Fatalf("metrics: %v, %d calls", err, calls)
			}
		})
	}
}
