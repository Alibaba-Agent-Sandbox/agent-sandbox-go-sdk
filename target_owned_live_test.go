package sandbox

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

type targetObject = map[string]any

type targetWrites struct {
	client       *Client
	team, marker string
}

func TestLiveTargetWrites(t *testing.T) {
	if os.Getenv("SANDBOX_GO_LIVE_TARGET_WRITES") != "1" {
		t.Skip("set SANDBOX_GO_LIVE_TARGET_WRITES=1 to exercise disposable resources")
	}
	endpoint := os.Getenv("SANDBOX_ENDPOINT")
	if endpoint == "" {
		t.Fatal("set SANDBOX_ENDPOINT to the target regional POP endpoint")
	}
	c, err := NewClient(Config{Endpoint: endpoint})
	if err != nil {
		t.Fatal("invalid target endpoint")
	}
	s := targetWrites{c, os.Getenv("SANDBOX_TEAM_ID"), "sdkgo" + strings.ToLower(rand.Text()[:16])}
	t.Run("TeamAndQuota", func(t *testing.T) { s.teamAndQuota(t, false) })
	t.Run("APIKey", func(t *testing.T) {
		if os.Getenv("SANDBOX_GO_LIVE_KEY_WRITES") != "1" {
			t.Skip("requires explicit permission to create and rotate one disposable Team Key")
		}
		s.teamAndQuota(t, true)
	})
	t.Run("Template", func(t *testing.T) {
		image := os.Getenv("SANDBOX_GO_TEMPLATE_IMAGE")
		if s.team == "" || image == "" {
			t.Skip("set SANDBOX_TEAM_ID and SANDBOX_GO_TEMPLATE_IMAGE")
		}
		s.template(t, image)
	})
	t.Run("Volume", func(t *testing.T) {
		bucket, ep := os.Getenv("SANDBOX_GO_OSS_BUCKET"), os.Getenv("SANDBOX_GO_OSS_ENDPOINT")
		if s.team == "" || bucket == "" || ep == "" {
			t.Skip("set SANDBOX_TEAM_ID, SANDBOX_GO_OSS_BUCKET and SANDBOX_GO_OSS_ENDPOINT")
		}
		s.volume(t, bucket, ep)
	})
	t.Run("SandboxAndSnapshot", func(t *testing.T) {
		template := os.Getenv("SANDBOX_TEMPLATE_ID")
		if s.team == "" || template == "" {
			t.Skip("set SANDBOX_TEAM_ID and SANDBOX_TEMPLATE_ID to a ready second-generation fixture")
		}
		s.sandboxLifecycle(t, template)
	})
	t.Run("PrivateL4", func(t *testing.T) { s.privateL4(t) })
}

func child(o targetObject, k string) targetObject { v, _ := o[k].(map[string]any); return v }
func field(o targetObject, k string) string       { v, _ := o[k].(string); return v }

var targetField = regexp.MustCompile(`^[A-Za-z0-9_.$\[\]/-]{1,100}$`)
var targetCode = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,90}$`)

func safeTargetError(err error) string {
	var api *APIError
	if errors.As(err, &api) {
		code := api.Code
		if !targetCode.MatchString(code) {
			code = "<redacted>"
		}
		return fmt.Sprintf("HTTP %d %s request_id_present=%t", api.StatusCode, code, api.RequestID != "")
	}
	var contract *ContractError
	if errors.As(err, &contract) && targetField.MatchString(contract.Field) {
		return fmt.Sprintf("response contract %s request_id_present=%t", contract.Field, contract.RequestID != "")
	}
	return fmt.Sprintf("%T", err)
}
func missingTarget(err error, group string) bool {
	var a *APIError
	if !errors.As(err, &a) || a.StatusCode != 404 {
		return false
	}
	if group == "APIKey" {
		group = "ApiKey"
	}
	return a.Code == group+"NotFound" || a.Code == "ResourceNotFound."+group || group == "Sandbox" && (a.Code == "NotFound.Sandbox" || a.Code == "SandboxExpired") || group == "Quota" && a.Code == "ResourceQuotaNotFound"
}
func waitTarget(t *testing.T, duration time.Duration, f func() (bool, error)) {
	t.Helper()
	end := time.Now().Add(duration)
	for {
		ready, err := f()
		if err != nil {
			t.Fatalf("read for verification: %s", safeTargetError(err))
		}
		if ready {
			return
		}
		if time.Now().After(end) {
			t.Fatal("timed out waiting for the requested state")
		}
		time.Sleep(time.Second)
	}
}

// Invoke the same exported resource method a Go user calls. A strict decoder rejects misspelled
// test fields. Never emit parameters, model values, credentials or backend messages.
func (s targetWrites) call(t *testing.T, group, method string, params targetObject) (targetObject, error) {
	t.Helper()
	invoke := reflect.ValueOf(s.client.Resources).FieldByName(group).MethodByName(method)
	input := reflect.New(invoke.Type().In(1))
	data, err := json.Marshal(params)
	if err != nil {
		t.Fatal("invalid test input")
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(input.Interface()); err != nil {
		t.Fatalf("invalid input to %s.%s (%T)", group, method, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	vals := invoke.Call([]reflect.Value{reflect.ValueOf(ctx), input.Elem()})
	if !vals[1].IsNil() {
		err = vals[1].Interface().(error)
		t.Logf("%s.%s %s", group, method, safeTargetError(err))
		return nil, err
	}
	value := vals[0].Interface()
	receipt := value.(interface{ controlFields() *controlResultFields })
	meta := receipt.controlFields().ResponseMetadata
	if !validTargetReceipt(receipt) {
		return nil, errors.New("operation missing required success metadata")
	}
	t.Logf("%s.%s HTTP %d request_id_present=%t", group, method, meta.StatusCode, meta.RequestID != "")
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal("cannot read result")
	}
	var result targetObject
	if json.Unmarshal(raw, &result) != nil {
		t.Fatal("cannot read public model")
	}
	return result, nil
}
func (s targetWrites) require(t *testing.T, group, method string, args targetObject) targetObject {
	t.Helper()
	o, err := s.call(t, group, method, args)
	if err != nil {
		t.Fatalf("%s.%s: %s", group, method, safeTargetError(err))
	}
	return o
}

type targetResource struct {
	group, entity, idKey string
	list                 targetObject
	owns                 func(targetObject) bool
}

func (r targetResource) identity(id string) targetObject {
	q := targetObject{r.idKey: id}
	if r.group != "Team" {
		q["teamId"] = r.list["teamId"]
	}
	return q
}
func (s targetWrites) find(t *testing.T, r targetResource) (string, error) {
	q := maps.Clone(r.list)
	seen := map[string]bool{}
	id := ""
	for {
		page, err := s.call(t, r.group, "List", q)
		if err != nil {
			return "", err
		}
		name := r.entity + "s"
		if r.group == "Sandbox" {
			name = "sandboxes"
		}
		rows, ok := page[name].([]any)
		if !ok {
			return "", errors.New("missing list items")
		}
		for _, x := range rows {
			row, _ := x.(map[string]any)
			if r.owns(row) {
				if id != "" || field(row, r.idKey) == "" {
					return "", errors.New("ambiguous ownership")
				}
				id = field(row, r.idKey)
			}
		}
		token := field(page, "nextToken")
		if token == "" {
			return id, nil
		}
		if seen[token] {
			return "", errors.New("repeated list cursor")
		}
		seen[token] = true
		q["nextToken"] = token
	}
}
func (s targetWrites) detail(t *testing.T, r targetResource, id string) targetObject {
	t.Helper()
	row := child(s.require(t, r.group, "GetInfo", r.identity(id)), r.entity)
	if !r.owns(row) || field(row, r.idKey) != id {
		t.Fatalf("%s ownership or identity changed", r.group)
	}
	return row
}

func definitiveTargetRejection(err error) bool {
	var a *APIError
	return errors.As(err, &a) && a.StatusCode >= 400 && a.StatusCode < 500 && a.StatusCode != 408 && a.StatusCode != 429 && !strings.HasSuffix(a.Code, "IdempotencyInProgress") && !strings.HasSuffix(a.Code, "IdempotencyOutcomeUnknown")
}
func targetTeamMatches(o targetObject, team string) bool {
	actual, exists := o["teamId"]
	return !exists || actual == team
}

// A lost or inconsistent creation receipt is a failed test. Reconcile its effects through
// the full scoped list, then independently verify the private marker before deletion.
func (s targetWrites) create(t *testing.T, r targetResource, input targetObject, beforeDelete func(string)) (string, targetObject) {
	t.Helper()
	if previous, e := s.find(t, r); e != nil || previous != "" {
		t.Fatalf("%s preflight did not establish that the name is unused (%s)", r.group, safeTargetError(e))
	}
	result, err := s.call(t, r.group, "Create", input)
	if definitiveTargetRejection(err) {
		t.Fatalf("%s create rejected: %s", r.group, safeTargetError(err))
	}
	row := child(result, r.entity)
	id := field(row, r.idKey)
	confirmed := false
	t.Cleanup(func() {
		if !confirmed {
			// The receipt ID might identify somebody else's resource.
			waitTarget(t, time.Minute, func() (bool, error) { var e error; id, e = s.find(t, r); return id != "", e })
		}
		if r.group == "Team" && id == s.team {
			t.Fatal("returned Team ID belongs to the configured Team")
		}
		current, e := s.call(t, r.group, "GetInfo", r.identity(id))
		if !missingTarget(e, r.group) {
			if e != nil || !r.owns(child(current, r.entity)) || field(child(current, r.entity), r.idKey) != id {
				t.Fatalf("%s cleanup could not reverify ownership", r.group)
			}
			if beforeDelete != nil {
				beforeDelete(id)
			}
			_, e = s.call(t, r.group, "Delete", r.identity(id))
			if e != nil && !missingTarget(e, r.group) {
				t.Errorf("%s delete: %s", r.group, safeTargetError(e))
			}
		}
		waitTarget(t, 75*time.Second, func() (bool, error) {
			_, e := s.call(t, r.group, "GetInfo", r.identity(id))
			if e != nil && !missingTarget(e, r.group) {
				return false, e
			}
			listed, le := s.find(t, r)
			return missingTarget(e, r.group) && listed == "", le
		})
	})
	wrongScope := r.group != "Team" && !targetTeamMatches(row, field(r.list, "teamId"))
	wrongName := row["name"] != nil && row["name"] != input["name"]
	if err != nil || id == "" || r.group == "Team" && id == s.team || wrongScope || wrongName {
		t.Fatalf("%s creation could not confirm its scope or identity (%s)", r.group, safeTargetError(err))
	}
	s.detail(t, r, id)
	confirmed = true
	return id, row
}
func (s targetWrites) teamAndQuota(t *testing.T, withKey bool) {
	name := s.marker + "team"
	if withKey {
		name = s.marker + "keys"
	}
	changed := s.marker + "updated"
	r := targetResource{"Team", "team", "teamId", targetObject{"name": name}, func(o targetObject) bool {
		return o["name"] == name && (o["description"] == s.marker || o["description"] == changed)
	}}
	id, _ := s.create(t, r, targetObject{"name": name, "description": s.marker}, func(id string) {
		if !withKey {
			if _, err := s.call(t, "Quota", "GetInfo", targetObject{"teamId": id}); !missingTarget(err, "Quota") {
				t.Fatal("new Team still has a quota or the quota could not be checked")
			}
		} else {
			p := s.require(t, "APIKey", "List", targetObject{"teamId": id, "maxResults": 1})
			rows, ok := p["apiKeys"].([]any)
			if !ok || len(rows) > 0 || field(p, "nextToken") != "" {
				t.Fatal("new Team contains unverified keys")
			}
		}
	})
	if withKey {
		s.key(t, id)
		return
	}
	s.require(t, "Team", "Update", targetObject{"teamId": id, "description": changed})
	if s.detail(t, r, id)["description"] != changed {
		t.Fatal("Team update was not visible")
	}
	q := targetObject{"teamId": id}
	if _, err := s.call(t, "Quota", "GetInfo", q); !missingTarget(err, "Quota") {
		t.Fatal("new Team must have no quota before the zero-capacity test")
	}
	ownsQuota := func(result targetObject) bool {
		quota := child(result, "quota")
		return quota["tagValue"] == id && quota["cpu"] == float64(0) && quota["memorySize"] == float64(0) && quota["instanceCount"] == float64(0)
	}
	// Quotas have no unique client marker. A failed PUT cannot establish ownership
	// even if an identical quota becomes visible on this newly created Team.
	submitted := s.require(t, "Quota", "Update", targetObject{"teamId": id, "cpu": 0, "memorySize": 0, "instanceCount": 0})
	if !ownsQuota(submitted) {
		t.Fatal("quota update did not confirm the requested Team and limits")
	}
	t.Cleanup(func() {
		result, e := s.call(t, "Quota", "GetInfo", q)
		if missingTarget(e, "Quota") {
			return
		}
		if e != nil || !ownsQuota(result) {
			t.Fatal("quota ownership unconfirmed")
		}
		s.require(t, "Quota", "Delete", q)
		waitTarget(t, time.Minute, func() (bool, error) {
			_, e := s.call(t, "Quota", "GetInfo", q)
			if missingTarget(e, "Quota") {
				return true, nil
			}
			return false, e
		})
	})
	if !ownsQuota(s.require(t, "Quota", "GetInfo", q)) {
		t.Fatal("zero quota was not applied to the owned Team")
	}
}
func (s targetWrites) key(t *testing.T, team string) {
	name := s.marker + "key"
	filter := targetObject{"teamId": team, "name": name}
	r := targetResource{"APIKey", "apiKey", "apiKeyId", filter, func(o targetObject) bool { return targetTeamMatches(o, team) && o["name"] == name }}
	deactivate := func(id string) {
		row := s.detail(t, r, id)
		if row["status"] == "inactive" {
			return
		}
		if row["status"] != "active" {
			t.Fatal("unknown key state")
		}
		s.require(t, "APIKey", "Update", targetObject{"teamId": team, "apiKeyId": id, "status": "inactive"})
		waitTarget(t, 30*time.Second, func() (bool, error) { return s.detail(t, r, id)["status"] == "inactive", nil })
	}
	id, created := s.create(t, r, targetObject{"teamId": team, "name": name, "expireTime": time.Now().Add(time.Hour).UTC().Format(time.RFC3339)}, deactivate)
	first := field(created, "apiKeyValue")
	if !printableToken(first) || strings.Contains(first, "*") {
		t.Fatal("missing creation plaintext")
	}
	reset := child(s.require(t, "APIKey", "Reset", r.identity(id)), "apiKey")
	replacement := field(reset, "apiKeyValue")
	if field(reset, "apiKeyId") != id || !printableToken(replacement) || strings.Contains(replacement, "*") || subtle.ConstantTimeCompare([]byte(first), []byte(replacement)) == 1 {
		t.Fatal("reset did not return a distinct credential for the same key")
	}
	s.detail(t, r, id)
	deactivate(id)
}
func (s targetWrites) volume(t *testing.T, bucket, endpoint string) {
	name := s.marker + "volume"
	cfg := targetObject{"bucketName": bucket, "endpoint": endpoint, "bucketPath": "/" + name + "/input/", "readOnly": true}
	r := targetResource{"Volume", "volume", "volumeId", targetObject{"teamId": s.team, "name": name}, func(o targetObject) bool {
		observedBucket := child(o, "ossVolumeConfig")["bucketName"]
		return o["name"] == name && targetTeamMatches(o, s.team) && (observedBucket == nil || observedBucket == bucket)
	}}
	id, _ := s.create(t, r, targetObject{"teamId": s.team, "name": name, "ossVolumeConfig": cfg}, nil)
	cfg["bucketPath"] = "/" + name + "/output/"
	s.require(t, "Volume", "Update", targetObject{"teamId": s.team, "volumeId": id, "ossVolumeConfig": cfg})
	waitTarget(t, time.Minute, func() (bool, error) {
		v := child(s.detail(t, r, id), "ossVolumeConfig")
		return v["bucketPath"] == cfg["bucketPath"] && v["readOnly"] == true, nil
	})
}
func (s targetWrites) template(t *testing.T, image string) {
	name := s.marker + "template"
	tags := []targetObject{{"tagKey": "sdk-acceptance", "tagValue": name}}
	tagged := func(row targetObject) bool {
		a, _ := row["resourceTags"].([]any)
		for _, o := range a {
			tag, _ := o.(map[string]any)
			if tag["tagKey"] == "sdk-acceptance" && tag["tagValue"] == name {
				return true
			}
		}
		return false
	}
	r := targetResource{"Template", "template", "templateId", targetObject{"teamId": s.team, "resourceTags": tags}, func(o targetObject) bool { return o["name"] == name && o["teamId"] == s.team && tagged(o) }}
	id, _ := s.create(t, r, targetObject{"teamId": s.team, "name": name, "resourceTags": tags, "templateType": "default", "buildConfig": targetObject{"image": image, "osType": "linux-amd64"}, "runtimeConfig": targetObject{"cpu": 2, "memorySize": 2048}}, nil)
	wait := func(mb float64) {
		waitTarget(t, 4*time.Minute, func() (bool, error) {
			o := s.detail(t, r, id)
			state := field(child(o, "status"), "state")
			if strings.EqualFold(state, "error") || strings.EqualFold(state, "updateFailed") {
				return false, errors.New("template build failed")
			}
			return strings.EqualFold(state, "ready") && child(o, "runtimeConfig")["memorySize"] == mb, nil
		})
	}
	wait(2048)
	s.require(t, "Template", "Update", targetObject{"teamId": s.team, "templateId": id, "runtimeConfig": targetObject{"memorySize": 3072}})
	wait(3072)
}
