package sandbox

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func TestPOPServiceDecidesBusinessValues(t *testing.T) {
	type received struct {
		query url.Values
		body  any
	}
	sent := make(chan received, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err != io.EOF {
			t.Error(err)
		}
		sent <- received{r.URL.Query(), body}
		w.Header().Set("X-Acs-Request-Id", "wire")
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"code":"Rejected","message":"from server"}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	check := func(err error, want string) {
		t.Helper()
		var failure *APIError
		if !errors.As(err, &failure) || failure.RequestID != "wire" || failure.Code != "Rejected" {
			t.Fatalf("missing service rejection: %v", err)
		}
		got := <-sent
		if want == "" {
			if got.query.Get("sandboxPlan") != "future" || got.query.Has("qos") {
				t.Fatalf("plan on wire: %v", got.query)
			}
			return
		}
		var expected any
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.body, expected) {
			t.Errorf("body: %#v; want %s", got.body, want)
		}
	}
	ctx := t.Context()
	_, err = c.Template.Create(ctx, CreateTemplateRequest{TeamID: "team", Name: "", TemplateType: Ptr("future"), RuntimeConfig: Some(TemplateRuntimeConfig{CPU: Ptr(1.5)}), BuildConfig: TemplateBuildConfig{Image: "", OSType: Ptr("other"), Steps: []TemplateBuildStep{{Type: "future", Args: []string{}}}}})
	check(err, `{"name":"","templateType":"future","runtimeConfig":{"cpu":1.5},"buildConfig":{"image":"","osType":"other","steps":[{"type":"future","args":[]}]}}`)
	_, err = c.Template.Update(ctx, UpdateTemplateRequest{TeamID: "team", TemplateID: "tpl", RuntimeConfig: Some(TemplateRuntimeUpdateConfig{CPU: Some(0.1)})})
	check(err, `{"runtimeConfig":{"cpu":0.1}}`)
	_, err = c.Template.Create(ctx, CreateTemplateRequest{TeamID: "team", Name: "layer", TemplateType: Ptr("layer"), RuntimeConfig: Null[TemplateRuntimeConfig](), BuildConfig: TemplateBuildConfig{Image: "image", RegistryConfig: &CreateTemplateRegistryConfig{AuthConfig: &CreateTemplateRegistryAuthConfig{UserName: Ptr("builder"), Password: Ptr("fixture")}}}})
	check(err, `{"name":"layer","templateType":"layer","runtimeConfig":null,"buildConfig":{"image":"image","registryConfig":{"authConfig":{"userName":"builder","password":"fixture"}}}}`)
	for _, tc := range []struct {
		auth CreateTemplateRegistryAuthConfig
		want string
	}{
		{CreateTemplateRegistryAuthConfig{UserName: Ptr("reader")}, `{"userName":"reader"}`},
		{CreateTemplateRegistryAuthConfig{Password: Ptr("fixture")}, `{"password":"fixture"}`},
		{CreateTemplateRegistryAuthConfig{UserName: Ptr(""), Password: Ptr("")}, `{"userName":"","password":""}`},
	} {
		cfg, err := FromImage("im", tc.auth)
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Template.Create(ctx, CreateTemplateRequest{TeamID: "team", Name: "layer", TemplateType: Ptr("layer"), RuntimeConfig: Null[TemplateRuntimeConfig](), BuildConfig: cfg})
		check(err, `{"name":"layer","templateType":"layer","runtimeConfig":null,"buildConfig":{"image":"im","registryConfig":{"authConfig":`+tc.want+`}}}`)
	}
	oss := &OSSVolumeConfig{BucketName: "b", Endpoint: "ep"}
	_, err = c.Volume.Create(ctx, CreateVolumeRequest{TeamID: "team", Name: "v"})
	check(err, `{"name":"v"}`)
	_, err = c.Volume.Create(ctx, CreateVolumeRequest{TeamID: "team", Name: "v", OSSVolumeConfig: oss, AgenticFSVolumeConfig: &CreateVolumeAgenticFSVolumeConfig{ServerAddr: "s"}})
	check(err, `{"name":"v","ossVolumeConfig":{"bucketName":"b","endpoint":"ep"},"agenticFsVolumeConfig":{"serverAddr":"s"}}`)
	_, err = c.Volume.Update(ctx, UpdateVolumeRequest{TeamID: "team", VolumeID: "v", OSSVolumeConfig: oss, AgenticFSVolumeConfig: &UpdateVolumeAgenticFSVolumeConfig{ServerAddr: "s"}})
	check(err, `{"ossVolumeConfig":{"bucketName":"b","endpoint":"ep"},"agenticFsVolumeConfig":{"serverAddr":"s"}}`)
	_, err = c.Sandbox.Update(ctx, UpdateSandboxRequest{TeamID: "team", SandboxID: "s"})
	check(err, `{}`)
	_, err = c.Quota.Update(ctx, UpdateTeamQuotaRequest{TeamID: "team", CPU: Ptr(16777217.0), MemorySize: Ptr(int32(-1)), ScalingCPUPerMinute: Some(int64(-2))})
	check(err, `{"cpu":16777217,"memorySize":-1,"scalingCpuPerMinute":-2}`)
	_, err = c.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: "team", SnapshotID: Ptr("not-a-uuid"), OnTimeout: Ptr("pause_filesystem"), AutoResume: Ptr(true), Timeout: Ptr(int32(30)), IdleTimeout: Ptr(int64(60)), Metadata: map[string]string{"fc.sandbox.id": "opaque"}, VolumeMounts: []SandboxVolumeMount{{Name: "vol", Path: "/opt"}}})
	check(err, `{"snapshotId":"not-a-uuid","onTimeout":"pause_filesystem","autoResume":true,"timeout":30,"idleTimeout":60,"metadata":{"fc.sandbox.id":"opaque"},"volumeMounts":[{"name":"vol","path":"/opt"}]}`)
	_, err = c.Sandbox.AllocateL4Endpoint(ctx, AllocateSandboxL4EndpointRequest{TeamID: "team", SandboxID: "s", InternalPort: 49983, Protocol: Ptr("udp")})
	check(err, `{"internalPort":49983,"protocol":"udp"}`)
	_, err = c.Metrics.GetInfo(ctx, GetMetricDataRequest{MetricNames: []string{"cpu"}, Period: 60, QoS: Ptr("future")})
	check(err, "")
	_, err = c.ResourceUsage.GetInfo(ctx, GetResourceUsageRequest{UsageNames: []string{"memory"}, SandboxPlan: Ptr("future"), QoS: Ptr("future")})
	check(err, "")
	_, err = c.ResourceUsage.GetInfo(ctx, GetResourceUsageRequest{UsageNames: []string{"memory"}, SandboxPlan: Ptr("foo"), QoS: Ptr("bar")})
	var conflict *ControlValidationError
	if !errors.As(err, &conflict) || conflict.Field != "$.qos" || len(sent) != 0 {
		t.Fatalf("conflicting aliases: %v", err)
	}
}

func TestPOPCreateRetainsReceiptIdentityOnBindingFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("x-acs-request-id", "created")
		w.WriteHeader(201)
		_, _ = io.WriteString(w, `{"requestId":"created","code":"OK","message":"","sandbox":{"sandboxId":"actual","state":"running","teamId":"team","onTimeout":"future","autoResume":false,"domain":"example.test","accessToken":"instance-token"}}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tpl"), Connection: &DataConnection{URL: "https://49983-other.example.test", Version: "0.6.1"}})
	var conflict *ContractError
	if !errors.As(err, &conflict) || conflict.Field != "data connection" || conflict.SandboxID != "actual" || conflict.StatusCode != 201 || conflict.RequestID != "created" {
		t.Fatalf("missing identity: %#v", err)
	}
}

func TestSandboxOpaqueIDsAndUnrecognizedEnvdVersion(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			if r.Header.Get("E2b-Sandbox-Id") != "owned_123" || r.Header.Get("X-Access-Token") != "instance-token" {
				t.Error("wrong instance routing")
			}
			w.Header().Set("X-Envd-Version", "0.6.1")
			w.WriteHeader(204)
		default:
			_, _ = io.WriteString(w, `{"requestId":"created","code":"OK","message":"","sandbox":{"sandboxId":"owned_123","state":"running","teamId":"team","onTimeout":"future","autoResume":false,"domain":"example.test","accessToken":"instance-token","envdVersion":"not-version"}}`)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	req := CreateSandboxRequest{TeamID: "team", TemplateID: Ptr("tpl")}
	bare, err := c.Sandbox.Create(t.Context(), req)
	if err != nil || bare.SandboxID != "owned_123" {
		t.Fatalf("bare handle: %v", err)
	}
	if _, err := bare.GetHost(8080); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal("inferred an unverified data route")
	}
	req.Connection = &DataConnection{URL: server.URL}
	connected, err := c.Sandbox.Create(t.Context(), req)
	if err != nil || connected.version != "0.6.1" {
		t.Fatalf("discovery: %v", err)
	}
	if _, err := c.Sandbox.FromConnection(connected.Result, DataConnection{URL: server.URL, Version: "0.6.1"}); err != nil {
		t.Fatalf("offline handle: %v", err)
	}
	req.SandboxID = Ptr("")
	_, err = c.Sandbox.Create(t.Context(), req)
	var conflict *ContractError
	if !errors.As(err, &conflict) || conflict.SandboxID != "" {
		t.Fatalf("accepted mismatched explicit ID: %v", err)
	}
}
