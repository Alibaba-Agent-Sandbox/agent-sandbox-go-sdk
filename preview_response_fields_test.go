package sandbox

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestPreviewReadReturnedFields(t *testing.T) {
	var variant string
	names := []string{"team/alpha:v2", "team/beta:v2"}
	svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body any
		record := map[string]any{}
		switch r.Header.Get("x-acs-action") {
		case "CreateSnapshot", "GetSnapshot", "ListSnapshots":
			record["snapshotID"] = "snap"
			if variant != "omit" {
				record["names"] = names
			}
			if variant == "null" {
				record["names"] = nil
			}
			if variant == "empty" {
				record["names"] = []string{}
			}
			if r.Header.Get("x-acs-action") == "ListSnapshots" {
				body = map[string]any{"snapshots": []any{record}}
			} else {
				body = map[string]any{"snapshot": record}
			}
		case "CreateVolume", "GetVolume":
			record["volumeID"] = "vol"
			if variant != "omit" {
				record["domain"] = "files.test"
				record["token"] = "test-marker"
			}
			if variant == "null" {
				record["token"] = nil
			}
			if variant == "empty" {
				record["token"] = ""
			}
			body = map[string]any{"volume": record}
		default:
			if r.URL.Path != "/sandboxes/instance" {
				t.Error("unexpected route", r.URL.Path)
			}
			network := map[string]any{}
			record = map[string]any{"sandboxID": "instance", "state": "running", "network": network}
			if variant != "omit" {
				record["domain"] = "actual.test"
				network["httpsPorts"] = []int{443, 8443}
				network["egressProxy"] = map[string]any{"address": "proxy.test", "username": "test-user", "password": "discard-this-marker"}
			}
			if variant == "null" {
				record["domain"] = nil
				network["httpsPorts"] = nil
				network["egressProxy"] = nil
			}
			if variant == "empty" {
				record["domain"] = ""
				network["httpsPorts"] = []int{}
				network["egressProxy"] = map[string]any{}
			}
			body = record
		}
		json.NewEncoder(w).Encode(body)
	}))
	defer svc.Close()
	client, err := NewClient(Config{Endpoint: svc.URL, SandboxEndpoint: svc.URL, APIKey: "test", APIKeyTeamID: "team", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, variant = range []string{"value", "omit", "null", "empty"} {
		info, err := client.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: "team", SandboxID: "instance"})
		if err != nil {
			t.Fatal(err)
		}
		made, err := client.Snapshot.Create(ctx, CreateSnapshotRequest{TeamID: "team", SandboxID: "instance"})
		if err != nil {
			t.Fatal(err)
		}
		listed, err := client.Snapshot.List(ctx, ListSnapshotsRequest{TeamID: Ptr("team")})
		if err != nil {
			t.Fatal(err)
		}
		vol, err := client.Volume.Create(ctx, CreateVolumeRequest{TeamID: "team", Name: "vol", OSSVolumeConfig: &OSSVolumeConfig{BucketName: Ptr("bucket"), Endpoint: Ptr("oss.test")}})
		if err != nil {
			t.Fatal(err)
		}
		read, err := client.Volume.GetInfo(ctx, GetVolumeRequest{TeamID: "team", VolumeID: "vol"})
		if err != nil {
			t.Fatal(err)
		}
		for _, field := range []Optional[string]{info.SandboxDomain, vol.Volume.Token, read.Volume.Token} {
			if field.IsSet() != (variant != "omit") || field.IsNull() != (variant == "null") {
				t.Fatalf("%s: wrong field presence", variant)
			}
		}
		for _, field := range []Optional[[]string]{made.Snapshot.Names, listed.Snapshots[0].Names} {
			value, ok := field.Get()
			if field.IsSet() != (variant != "omit") || field.IsNull() != (variant == "null") || variant == "value" && (!ok || !slices.Equal(value, names)) || variant == "empty" && (!ok || len(value) != 0) {
				t.Fatalf("%s: lost snapshot names", variant)
			}
		}
		if variant == "value" {
			dom, _ := info.SandboxDomain.Get()
			ports, _ := info.Network.HTTPSPorts.Get()
			proxy, _ := info.Network.EgressProxy.Get()
			addr, _ := proxy.Address.Get()
			user, _ := proxy.Username.Get()
			token, _ := vol.Volume.Token.Get()
			volumeDomain, _ := read.Volume.Domain.Get()
			if dom != "actual.test" || !slices.Equal(ports, []int{443, 8443}) || addr != "proxy.test" || user != "test-user" || len(proxy.ExtraFields) != 0 || token != "test-marker" || volumeDomain != "files.test" {
				t.Fatal("lost service fields")
			}
			bytes, _ := json.Marshal(info)
			if strings.Contains(string(bytes), "discard-this-marker") {
				t.Error("proxy password retained")
			}
		}
		if variant == "null" && (!info.Network.EgressProxy.IsNull() || !info.Network.HTTPSPorts.IsNull()) {
			t.Error("lost explicit network null")
		}
		if variant == "omit" && info.Network != nil {
			t.Error("invented network information")
		}
		if variant == "empty" {
			proxy, ok := info.Network.EgressProxy.Get()
			ports, hasPorts := info.Network.HTTPSPorts.Get()
			tok, set := vol.Volume.Token.Get()
			if !ok || proxy.Address.IsSet() || !hasPorts || len(ports) != 0 || !set || tok != "" {
				t.Error("lost empty value")
			}
		}
	}
}

func TestPreviewCreateContractErrorRetainsVerifiedSource(t *testing.T) {
	reply := map[string]any{"sandboxID": "instance", "teamID": "scope", "templateID": "actual", "domain": "host.test", "envdVersion": "0.6.1"}
	var srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/sandboxes" {
			w.Header().Set("X-Request-Id", "this-create")
			w.WriteHeader(http.StatusCreated)
		} else {
			w.Header().Set("X-Request-Id", "this-connect")
		}
		json.NewEncoder(w).Encode(reply)
	}))
	defer srv.Close()
	c, err := NewClient(Config{Endpoint: srv.URL, SandboxEndpoint: srv.URL, APIKey: "test", APIKeyTeamID: "scope", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, team := range []string{"scope", "other"} {
		reply["teamID"] = team
		_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("actual")})
		var ce *ContractError
		if !errors.As(err, &ce) || ce.RequestID != "this-create" || ce.StatusCode != 201 {
			t.Fatal(err)
		}
		if team == "scope" && (ce.TemplateID != "actual" || ce.SandboxID != "instance") || team == "other" && (ce.TemplateID != "" || ce.SandboxID != "") {
			t.Fatal("incorrect recovery identifiers")
		}
	}
	reply["teamID"], reply["envdAccessToken"] = "scope", "instance-token"
	for _, test := range []struct {
		version string
		conn    DataConnection
	}{
		{"0.6.1", DataConnection{Version: "0.5.2"}},
		{"0.6.1", DataConnection{URL: "https://49983-other.host.test"}},
		{"0.6.1", DataConnection{URL: srv.URL, DirectURL: "https://49983-other.host.test"}},
		{"unknown-version", DataConnection{URL: srv.URL}},
	} {
		reply["envdVersion"] = test.version
		var binding *ContractError
		_, err = c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "scope", TemplateID: Ptr("actual"), Connection: &test.conn})
		if !errors.As(err, &binding) || binding.StatusCode != 201 || binding.RequestID != "this-create" || binding.TemplateID != "actual" || binding.SandboxID != "instance" {
			t.Errorf("missing create receipt for %v: %v", test, err)
		} else if test.conn.Version != "" && binding.Field != "envdVersion" {
			t.Error("expected the mismatched version field", err)
		}
		_, err = c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "scope", SandboxID: "instance", Connection: &test.conn})
		if !errors.As(err, &binding) || binding.StatusCode != 200 || binding.RequestID != "this-connect" {
			t.Errorf("missing connect receipt for %v: %v", test, err)
		}
	}
}

func TestNetworkFieldsOnCreateAndConnectReceipts(t *testing.T) {
	for _, variant := range []string{"absent", "null", "empty", "value"} {
		t.Run(variant, func(t *testing.T) {
			svc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				record := map[string]any{"sandboxID": "instance", "templateID": "tpl", "domain": "receipt.test",
					"envdVersion": "0.6.1", "envdAccessToken": "fixture-token"}
				switch variant {
				case "null":
					record["network"] = map[string]any{"httpsPorts": nil, "egressProxy": nil}
				case "empty":
					record["network"] = map[string]any{"httpsPorts": []int{}, "egressProxy": map[string]any{}}
				case "value":
					record["network"] = map[string]any{"httpsPorts": []int{443, 8443},
						"egressProxy": map[string]any{"address": "proxy.test", "username": "fixture-user", "password": "not-in-receipt"}}
				}
				w.Header().Set("x-request-id", r.URL.Path)
				if r.URL.Path == "/sandboxes" {
					w.WriteHeader(http.StatusCreated)
				} else if r.URL.Path != "/sandboxes/instance/connect" {
					t.Errorf("unexpected route %s", r.URL.Path)
				}
				json.NewEncoder(w).Encode(record)
			}))
			defer svc.Close()
			c, err := NewClient(Config{Endpoint: svc.URL, SandboxEndpoint: svc.URL, APIKey: "fixture", APIKeyTeamID: "t"})
			if err != nil {
				t.Fatal(err)
			}
			created, err := c.Sandbox.Create(t.Context(), CreateSandboxRequest{TeamID: "t", TemplateID: Ptr("tpl")})
			if err != nil {
				t.Fatal(err)
			}
			connected, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "t", SandboxID: "instance"})
			if err != nil {
				t.Fatal(err)
			}
			for path, sb := range map[string]*Sandbox{"/sandboxes": created, "/sandboxes/instance/connect": connected} {
				if sb.Result.ResponseMetadata.RequestID != path || pointerValue(sb.Result.Sandbox.Domain) != "receipt.test" {
					t.Fatalf("lost %s receipt domain or request ID", path)
				}
				network := sb.Result.Sandbox.Network
				if variant == "absent" {
					if network != nil {
						t.Fatal("invented a network object")
					}
					continue
				}
				if network == nil || !network.HTTPSPorts.IsSet() || !network.EgressProxy.IsSet() {
					t.Fatal("network fields not visible")
				}
				if variant == "null" {
					if !network.HTTPSPorts.IsNull() || !network.EgressProxy.IsNull() {
						t.Fatal("explicit network null lost")
					}
					continue
				}
				ports, havePorts := network.HTTPSPorts.Get()
				proxy, haveProxy := network.EgressProxy.Get()
				if !havePorts || !haveProxy {
					t.Fatal("network fields lack values")
				}
				if variant == "empty" && (ports == nil || len(ports) != 0 || proxy.Address.IsSet() || proxy.Username.IsSet()) {
					t.Fatal("empty values changed")
				}
				if variant == "value" {
					address, _ := proxy.Address.Get()
					username, _ := proxy.Username.Get()
					raw, err := json.Marshal(sb.Result)
					if !slices.Equal(ports, []int{443, 8443}) || address != "proxy.test" || username != "fixture-user" ||
						len(proxy.ExtraFields) != 0 || err != nil || strings.Contains(string(raw), "not-in-receipt") {
						t.Fatal("proxy fields or ports differ from the public response")
					}
				}
			}
		})
	}
}
