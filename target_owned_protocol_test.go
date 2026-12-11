package sandbox

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// An independent stateful peer backs the *same* driver used against a regional POP service.
// Each create/patch affects later Get/List/Delete. The IP endpoint answers an actual TCP challenge.
func TestTargetOwnedWritesReachEveryOperation(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	tcpDone := make(chan error, 1)
	go func() {
		conn, e := listener.Accept()
		if e != nil {
			tcpDone <- e
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		line, e := bufio.NewReader(conn).ReadString('\n')
		if e == nil && line == "owned-marker\n" {
			_, e = fmt.Fprint(conn, "go-sdk-l4 "+line)
		}
		tcpDone <- e
	}()
	cases := map[string]controlExample{}
	for _, operation := range examplesByOperation(t) {
		cases[operation.Action] = operation
	}
	store := map[string]map[string]targetObject{}
	for _, g := range []string{"Team", "Quota", "APIKey", "Template", "Volume", "Sandbox", "Snapshot", "CustomDomain"} {
		store[g] = map[string]targetObject{}
	}
	store["Template"]["fixture"] = targetObject{"templateId": "fixture", "teamId": "t", "name": "fixture", "qos": "default", "resourceTags": []any{}, "status": targetObject{"state": "ready"}}
	requests := map[string]int{}
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		act := r.Header.Get("x-acs-action")
		ex, ok := cases[act]
		if !ok || r.Header.Get("x-acs-version") != strings.Split(ex.Path, "/")[2] || r.Method != ex.Verb || !strings.HasPrefix(r.Header.Get("authorization"), "ACS3-HMAC-SHA256 ") {
			t.Error("unexpected method, signing or API version")
			w.WriteHeader(400)
			return
		}
		requests[act]++
		idHeader := "wire-" + strconv.Itoa(requests[act])
		w.Header().Set("x-acs-request-id", idHeader)
		w.Header().Set("Content-Type", "application/json")
		group := ex.Service
		entity := strings.ToLower(group[:1]) + group[1:]
		idKey := entity + "Id"
		if group == "APIKey" {
			entity = "apiKey"
			idKey = "apiKeyId"
		}
		if group == "Quota" {
			idKey = "tagValue"
		}
		objects := store[group]
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		team := ""
		if len(parts) > 3 && parts[2] == "teams" {
			team = parts[3]
		}
		id := ""
		if len(parts) > 5 {
			id = parts[5]
		}
		if group == "Team" || group == "Quota" {
			id = team
		}
		row := objects[id]
		req := targetObject{}
		if r.ContentLength > 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error("invalid request body")
				w.WriteHeader(400)
				return
			}
		}
		response := targetObject{"code": "200", "message": "ok", "requestId": idHeader}
		if strings.HasPrefix(ex.Path, "/pop/2026-08-20/") {
			switch act {
			case "CreateCustomDomain":
				name := field(req, "domainName")
				if name == "" || objects[name] != nil {
					t.Error("invalid or duplicate domain")
					w.WriteHeader(400)
					return
				}
				objects[name] = maps.Clone(req)
				response = objects[name]
			case "GetCustomDomain", "UpdateCustomDomain", "DeleteCustomDomain":
				name := parts[len(parts)-1]
				domain := objects[name]
				if domain == nil {
					w.WriteHeader(404)
					json.NewEncoder(w).Encode(targetObject{"code": "NotFound", "requestId": idHeader})
					return
				}
				switch act {
				case "UpdateCustomDomain":
					maps.Copy(domain, req)
					response = domain
				case "GetCustomDomain":
					response = domain
				case "DeleteCustomDomain":
					delete(objects, name)
				}
			case "ChangeResourceGroup":
				owner := store["Team"][field(req, "resourceId")]
				if owner == nil || field(req, "resourceType") != "Team" || field(req, "newResourceGroupId") == "" {
					t.Error("incorrect resource-group target")
					w.WriteHeader(400)
					return
				}
				owner["resourceGroupId"] = req["newResourceGroupId"]
			default:
				t.Errorf("unexpected regional operation %s", act)
				w.WriteHeader(400)
				return
			}
			w.WriteHeader(ex.Status)
			json.NewEncoder(w).Encode(response)
			return
		}
		if ex.Method != "Create" && ex.Method != "List" && row == nil && act != "UpdateTeamQuota" {
			w.WriteHeader(404)
			name := group
			if name == "APIKey" {
				name = "ApiKey"
			}
			json.NewEncoder(w).Encode(targetObject{"code": name + "NotFound", "message": "absent", "requestId": idHeader})
			return
		}
		switch ex.Method {
		case "List":
			rows := []targetObject{}
			for _, o := range objects {
				if team != "" && o["teamId"] != team {
					continue
				}
				if v := r.URL.Query().Get("name"); v != "" && o["name"] != v {
					continue
				}
				rows = append(rows, o)
			}
			list := entity + "s"
			if group == "Sandbox" {
				list = "sandboxes"
			}
			response[list] = rows
			response["maxResults"] = 10
		case "Create":
			id = entity + "-" + strconv.Itoa(requests[act])
			row = targetObject{}
			maps.Copy(row, req)
			row[idKey] = id
			if group != "Team" {
				row["teamId"] = team
			}
			switch group {
			case "APIKey":
				row["apiKeyValue"] = "fixture-plaintext-original"
				row["status"] = "active"
			case "Template":
				row["qos"] = "default"
				row["status"] = targetObject{"state": "ready"}
			case "Snapshot":
				row["sourceSandboxId"] = req["sandboxId"]
				delete(row, "sandboxId")
				row["status"] = "Available"
			case "Sandbox":
				delete(row, "ingressVpcConfig")
				row["state"] = "running"
				row["autoResume"] = false
				row["onTimeout"] = "kill"
				row["domain"] = "example.test"
				row["accessToken"] = "synthetic"
				row["envdVersion"] = "0.6.1"
			}
			objects[id] = row
			response[entity] = row
		case "Update":
			if group == "Quota" {
				row = targetObject{"tagValue": id}
				objects[id] = row
			}
			maps.Copy(row, req)
			response[entity] = row
		case "Reset":
			row["apiKeyValue"] = "fixture-plaintext-replacement"
			response[entity] = row
		case "GetInfo":
			response[entity] = row
		case "Pause":
			row["state"] = "paused"
		case "Connect":
			row["state"] = "running"
			response[entity] = row
		case "AllocateL4Endpoint":
			response["endpoint"] = targetObject{"host": "127.0.0.1", "port": listener.Addr().(*net.TCPAddr).Port, "internalPort": req["internalPort"], "protocol": req["protocol"]}
		case "Delete", "Kill":
			if group == "APIKey" && row["status"] != "inactive" {
				t.Error("deleted an active key")
			}
			delete(objects, id)
		default:
			t.Errorf("unexpected fixture action %s", act)
		}
		if group == "Volume" || group == "APIKey" || group == "Snapshot" {
			if ex.Method == "Create" {
				sparse := targetObject{idKey: row[idKey]}
				if group == "APIKey" {
					sparse["apiKeyValue"] = row["apiKeyValue"]
				}
				response[entity] = sparse
			}
			if ex.Method == "GetInfo" {
				sparse := maps.Clone(row)
				delete(sparse, "teamId")
				response[entity] = sparse
			}
			if ex.Method == "List" {
				rows := response[entity+"s"].([]targetObject)
				for i, o := range rows {
					sparse := maps.Clone(o)
					delete(sparse, "teamId")
					rows[i] = sparse
				}
			}
		}
		if group == "Sandbox" && (ex.Method == "GetInfo" || ex.Method == "Update") {
			detail := maps.Clone(row)
			delete(detail, "accessToken")
			delete(detail, "domain")
			delete(detail, "envdVersion")
			response[entity] = detail
		}
		if group == "Quota" && (ex.Method == "Update" || ex.Method == "GetInfo") {
			response["usage"] = targetObject{}
		}
		w.WriteHeader(ex.Status)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Error(err)
		}
	}))
	defer srv.Close()
	sdk, err := NewClient(Config{Endpoint: srv.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	s := targetWrites{sdk, "t", "sdk-contract"}
	t.Run("Team", func(t *testing.T) { s.teamAndQuota(t, false) })
	t.Run("APIKey", func(t *testing.T) { s.teamAndQuota(t, true) })
	t.Run("Template", func(t *testing.T) { s.template(t, "registry.example.test/image:fixture") })
	t.Run("Volume", func(t *testing.T) { s.volume(t, "fixture-bucket", "https://bucket.example.test") })
	t.Run("SandboxAndSnapshot", func(t *testing.T) { s.sandboxLifecycle(t, "fixture") })

	t.Run("RegionalDomain", func(t *testing.T) {
		const name = "*.owned.example"
		args := targetObject{"domainName": name}
		create := targetObject{"domainName": name, "description": "initial", "certConfig": targetObject{"certificate": "test", "privateKey": "test"}}
		s.require(t, "CustomDomain", "Create", create)
		row := s.require(t, "CustomDomain", "GetInfo", args)
		if field(row, "domainName") != name || field(row, "description") != "initial" {
			t.Fatal("domain read did not confirm creation")
		}
		s.require(t, "CustomDomain", "Update", targetObject{"domainName": name, "description": "updated"})
		if field(s.require(t, "CustomDomain", "GetInfo", args), "description") != "updated" {
			t.Fatal("domain read did not confirm update")
		}
		s.require(t, "CustomDomain", "Delete", args)
		_, err := s.call(t, "CustomDomain", "GetInfo", args)
		var missing *APIError
		if !errors.As(err, &missing) || missing.StatusCode != 404 || missing.Code != "NotFound" {
			t.Fatal("domain remained after deletion")
		}
	})
	t.Run("RegionalResourceGroup", func(t *testing.T) {
		team := child(s.require(t, "Team", "Create", targetObject{"name": "move-regional-team"}), "team")
		id := field(team, "teamId")
		s.require(t, "ResourceGroup", "Change", targetObject{"resourceType": "Team", "resourceId": id, "newResourceGroupId": "rg-owned"})
		updated := child(s.require(t, "Team", "GetInfo", targetObject{"teamId": id}), "team")
		if field(updated, "resourceGroupId") != "rg-owned" {
			t.Fatal("team read did not confirm the resource-group move")
		}
		s.require(t, "Team", "Delete", targetObject{"teamId": id})
	})
	t.Run("L4", func(t *testing.T) {
		sb := s.readySource(t, "fixture", &VPCConfig{VPCID: Ptr("vpc-fixture"), SecurityGroupID: Ptr("sg-fixture"), VSwitchIDs: []string{"vsw-fixture"}})
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		verifyTargetEndpoint(t, ctx, sb, 8080, "owned-marker")
	})
	mu.Lock()
	defer mu.Unlock()
	if requests["AllocateSandboxL4Endpoint"] > 0 {
		select {
		case err := <-tcpDone:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("private endpoint was not reached")
		}
	}
	for action, op := range cases {
		if op.Verb != "GET" && requests[action] == 0 {
			t.Errorf("regional driver omitted %s", action)
		}
	}
	for group, rows := range store {
		if group == "Template" {
			if len(rows) != 1 || rows["fixture"] == nil {
				t.Error("changed pre-existing template")
			}
			continue
		}
		if len(rows) != 0 {
			t.Errorf("%s leaked %d owned resource(s)", group, len(rows))
		}
	}
}

// A service without the target API version must see only the read preflight of each scenario.
func TestTargetWritePreflightsDoNotWriteOnInvalidVersion(t *testing.T) {
	calls := map[string]int{}
	var mu sync.Mutex
	peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls[r.Header.Get("x-acs-action")]++
		mu.Unlock()
		if r.Method != http.MethodGet {
			t.Errorf("unexpected %s before successful preflight", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":"InvalidVersion","message":"unavailable","requestId":"fixture-version-error"}`)
	}))
	defer peer.Close()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), bin, "-test.run=^TestLiveTargetWrites$", "-test.v")
	cmd.Env = []string{
		"SANDBOX_ENDPOINT=" + peer.URL, "SANDBOX_GO_LIVE_TARGET_WRITES=1", "SANDBOX_GO_LIVE_KEY_WRITES=1",
		"SANDBOX_TEAM_ID=t", "SANDBOX_TEMPLATE_ID=template-fixture", "SANDBOX_GO_TEMPLATE_IMAGE=registry.example/image",
		"SANDBOX_GO_OSS_BUCKET=fixture", "SANDBOX_GO_OSS_ENDPOINT=https://oss.example", "SANDBOX_GO_L4_VPC_ID=vpc-fixture",
		"SANDBOX_GO_L4_VSWITCH_ID=vsw-fixture", "SANDBOX_GO_L4_SECURITY_GROUP_ID=sg-fixture",
		"ALIBABA_CLOUD_ACCESS_KEY_ID=fixture", "ALIBABA_CLOUD_ACCESS_KEY_SECRET=fixture", "HOME=" + t.TempDir(),
	}
	combined, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("unavailable target did not fail the live test (%T)", err)
	}
	if !bytes.Contains(combined, []byte("InvalidVersion")) {
		t.Fatal("missing regional rejection")
	}
	mu.Lock()
	defer mu.Unlock()
	want := map[string]int{"ListTeams": 2, "ListTemplates": 1, "ListVolumes": 1, "GetTemplate": 2}
	if !maps.Equal(calls, want) {
		t.Fatalf("unexpected preflights: %v", calls)
	}
}

func TestTargetReleaseRequiresTheOwnedTerminatedInstanceOrItsMissingCode(t *testing.T) {
	info := &SandboxInfo{SandboxID: Ptr("owned"), TeamID: Ptr("team"), State: Ptr("terminated"), Metadata: map[string]string{"go-sdk-test": "marker"}}
	if !targetReleased(info, nil, "team", "owned", "marker") {
		t.Fatal("matching terminated instance was not recognized")
	}
	for _, target := range [][3]string{{"other", "owned", "marker"}, {"team", "other", "marker"}, {"team", "owned", "other"}} {
		if targetReleased(info, nil, target[0], target[1], target[2]) {
			t.Fatal("foreign terminal record was accepted")
		}
	}
	if targetReleased(nil, &APIError{StatusCode: 404, Code: "InvalidAction"}, "team", "owned", "marker") {
		t.Fatal("gateway-level 404 was accepted as release")
	}
	if !targetReleased(nil, &APIError{StatusCode: 404, Code: "ResourceNotFound.Sandbox"}, "team", "owned", "marker") {
		t.Fatal("missing instance was not recognized")
	}
}

// The live driver must fail an uncertain or wrong receipt while releasing only the marked
// resource found by an independent list and detail. Drive it as a subprocess to test its exit.
func TestTargetVolumeReconcilesUncertainAndForeignCreateReceipts(t *testing.T) {
	for _, mode := range []string{"wrong-receipt", "IdempotencyInProgress", "IdempotencyOutcomeUnknown"} {
		t.Run(mode, func(t *testing.T) {
			var mu sync.Mutex
			var row targetObject
			creates, removed := 0, 0
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("x-acs-request-id", "fixture-request")
				reply := targetObject{"code": "200", "message": "ok", "requestId": "fixture-request"}
				switch act := r.Header.Get("x-acs-action"); act {
				case "ListVolumes":
					items := []targetObject{}
					if row != nil {
						items = append(items, row)
					}
					reply["volumes"] = items
					reply["maxResults"] = 1
				case "CreateVolume":
					creates++
					if e := json.NewDecoder(r.Body).Decode(&row); e != nil {
						t.Error(e)
					}
					row["volumeId"] = "owned"
					row["teamId"] = "t"
					if mode == "wrong-receipt" {
						spoof := maps.Clone(row)
						spoof["volumeId"] = "foreign"
						reply["volume"] = spoof
					} else {
						if mode == "IdempotencyInProgress" {
							w.WriteHeader(409)
						} else {
							w.WriteHeader(422)
						}
						reply["code"] = mode
					}
				case "GetVolume":
					if strings.HasSuffix(r.URL.Path, "/foreign") {
						reply["volume"] = targetObject{"volumeId": "foreign", "name": "someone-else", "teamId": "t"}
					} else if row != nil {
						reply["volume"] = row
					} else {
						w.WriteHeader(404)
						reply["code"] = "VolumeNotFound"
					}
				case "DeleteVolume":
					if !strings.HasSuffix(r.URL.Path, "/owned") {
						t.Errorf("attempted to delete somebody else's descriptor")
					} else {
						row = nil
						removed++
					}
				default:
					t.Errorf("unexpected method after bad receipt: %s", act)
				}
				json.NewEncoder(w).Encode(reply)
			}))
			defer peer.Close()
			bin, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			cmd := exec.CommandContext(t.Context(), bin, "-test.run=^TestLiveTargetWrites$/^Volume$", "-test.v")
			cmd.Env = []string{"SANDBOX_ENDPOINT=" + peer.URL, "SANDBOX_GO_LIVE_TARGET_WRITES=1", "SANDBOX_TEAM_ID=t", "SANDBOX_GO_OSS_BUCKET=fixture", "SANDBOX_GO_OSS_ENDPOINT=https://oss.example", "ALIBABA_CLOUD_ACCESS_KEY_ID=fixture", "ALIBABA_CLOUD_ACCESS_KEY_SECRET=fixture", "HOME=" + t.TempDir()}
			_, e = cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(e, &exit) || exit.ExitCode() != 1 {
				t.Fatalf("uncertain receipt did not fail the scenario (%T)", e)
			}
			mu.Lock()
			defer mu.Unlock()
			if creates != 1 || removed != 1 || row != nil {
				t.Fatalf("create attempts=%d owned deletes=%d residual=%t", creates, removed, row != nil)
			}
		})
	}
}

func TestTargetRegionalListReceiptsWithoutRequestIDs(t *testing.T) {
	for _, op := range examplesByOperation(t) {
		if op.Method != "List" {
			continue
		}
		t.Run(op.Service, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				reply := maps.Clone(op.Payload)
				delete(reply, "requestId")
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(reply); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			client, e := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if e != nil {
				t.Fatal(e)
			}
			scope := targetWrites{client, "t", "local"}
			var args targetObject
			if err := json.Unmarshal(op.Input, &args); err != nil {
				t.Fatal(err)
			}
			_, err := scope.call(t, op.Service, "List", args)
			if op.Service == "Sandbox" {
				var contract *ContractError
				if !errors.As(err, &contract) {
					t.Fatal("missing required Sandbox request ID was accepted")
				}
			} else if err != nil {
				t.Fatalf("an otherwise valid optional-ID page was rejected (%T)", err)
			}
		})
	}
}

func TestTargetOwnershipAcceptsOmittedTeamOnlyInScopedRequests(t *testing.T) {
	for _, fixture := range []struct {
		row  targetObject
		want bool
	}{{targetObject{}, true}, {targetObject{"teamId": "ours"}, true}, {targetObject{"teamId": "other"}, false}, {targetObject{"teamId": nil}, false}} {
		if targetTeamMatches(fixture.row, "ours") != fixture.want {
			t.Fatal("incorrect Team scope decision")
		}
	}
}

// Quota has no client-owned marker. Even a matching zero quota does not prove that an
// ambiguous or explicitly rejected PUT created it. Replacing a confirmed quota also ends ownership.
func TestTargetQuotaPreservesConcurrentAndUnconfirmedWrites(t *testing.T) {
	for _, tc := range []struct {
		name, code       string
		status           int
		publish, replace bool
		wantTeamDeletes  int
	}{
		{"definitive conflict leaves matching quota", "AlreadyExists", 409, true, false, 0},
		{"unknown outcome leaves matching quota", "IdempotencyOutcomeUnknown", 422, true, false, 0},
		{"empty after a rejection releases owned Team", "AlreadyExists", 409, false, false, 1},
		{"confirmed quota independently replaced", "", 200, true, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			var team, quota targetObject
			writes, subs, teamDeletes, quotaDeletes, readsAfter := 0, 0, 0, 0, 0
			peer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("x-acs-request-id", "fixture-id")
				result := targetObject{"code": "200", "requestId": "fixture-id", "message": "ok"}
				status := 200
				switch action := r.Header.Get("x-acs-action"); action {
				case "ListTeams":
					rows := []targetObject{}
					if team != nil {
						rows = append(rows, team)
					}
					result["teams"] = rows
					result["maxResults"] = 1
				case "CreateTeam":
					if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
						t.Error(err)
					}
					team["teamId"] = "new"
					result["team"] = team
				case "GetTeam":
					if team == nil {
						status = 404
						result["code"] = "TeamNotFound"
					} else {
						result["team"] = team
					}
				case "UpdateTeam":
					var fields targetObject
					if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
						t.Error(err)
					}
					maps.Copy(team, fields)
					result["team"] = team
				case "DeleteTeam":
					teamDeletes++
					team = nil
				case "GetTeamQuota":
					if writes > 0 {
						readsAfter++
						if tc.replace && readsAfter > 1 && quota != nil {
							quota["instanceCount"] = 5
							subs++
						}
					}
					if quota == nil {
						status = 404
						result["code"] = "QuotaNotFound"
					} else {
						result["quota"] = quota
						result["usage"] = targetObject{}
					}
				case "UpdateTeamQuota":
					writes++
					var fields targetObject
					if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
						t.Error(err)
					}
					if tc.publish {
						quota = fields
						quota["tagValue"] = "new"
					}
					status = tc.status
					if status != 200 {
						result["code"] = tc.code
					} else {
						result["quota"] = quota
						result["usage"] = targetObject{}
					}
				case "DeleteTeamQuota":
					quotaDeletes++
					quota = nil
				default:
					t.Errorf("unexpected call %s", action)
				}
				w.WriteHeader(status)
				json.NewEncoder(w).Encode(result)
			}))
			defer peer.Close()
			bin, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, bin, "-test.run=^TestLiveTargetWrites$/^TeamAndQuota$", "-test.v")
			cmd.Env = []string{"SANDBOX_ENDPOINT=" + peer.URL, "SANDBOX_GO_LIVE_TARGET_WRITES=1", "SANDBOX_TEAM_ID=t", "ALIBABA_CLOUD_ACCESS_KEY_ID=fixture", "ALIBABA_CLOUD_ACCESS_KEY_SECRET=fixture", "HOME=" + t.TempDir()}
			_, e = cmd.CombinedOutput()
			var failed *exec.ExitError
			if !errors.As(e, &failed) || failed.ExitCode() != 1 {
				t.Fatalf("scenario must report its failure (%T)", e)
			}
			mu.Lock()
			defer mu.Unlock()
			if writes != 1 || quotaDeletes != 0 || teamDeletes != tc.wantTeamDeletes || tc.publish != (quota != nil) || tc.replace && subs == 0 {
				t.Fatalf("writes=%d quota deletes=%d Team deletes=%d quota present=%t", writes, quotaDeletes, teamDeletes, quota != nil)
			}
		})
	}
}
