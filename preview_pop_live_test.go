package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

type liveObject = map[string]any

// TestLivePreviewPOP only changes private resources created by this run.
// The only calls on an existing key are List and GetInfo. A readable key
// value is always removed before emitting a result.
func TestLivePreviewPOP(t *testing.T) {
	if os.Getenv("AGENT_SANDBOX_GO_LIVE_POP") != "1" {
		t.Skip("set AGENT_SANDBOX_GO_LIVE_POP=1 for live POP acceptance")
	}
	cfg, team := liveConfig(t)
	cfg.CreateAPIKeyIfMissing = false
	c, err := NewClient(cfg)
	if err != nil {
		t.Fatal("could not configure SDK client")
	}
	var nonce [6]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	s := popLive{client: c, team: team, marker: "gop" + hex.EncodeToString(nonce[:])}
	t.Run("read", s.read)
	t.Run("owned-team", s.teamLifecycle)
	t.Run("owned-volume", s.volume)
	t.Run("owned-template", s.templates)
	t.Run("owned-snapshot", s.snapshot)
	for _, name := range []string{"Create", "Update", "Reset", "Delete"} {
		t.Run("APIKey."+name, func(t *testing.T) { t.Skip("long-lived Team key writes require separate authorization") })
	}
}

type popLive struct {
	client       *Client
	team, marker string
}

var safePOPErrorCode = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,80}$`)

func popLiveError(err error) liveObject {
	o := liveObject{"errorType": fmt.Sprintf("%T", err)}
	var api *APIError
	if errors.As(err, &api) {
		o["http"] = api.StatusCode
		if safePOPErrorCode.MatchString(api.Code) {
			o["code"] = api.Code
		}
	}
	var c *ContractError
	if errors.As(err, &c) {
		o["action"] = c.Action
		o["field"] = c.Field
	}
	return o
}

func scrubPOP(value any, k string) any {
	switch v := value.(type) {
	case map[string]any:
		out := liveObject{}
		for field, x := range v {
			out[field] = scrubPOP(x, field)
		}
		return out
	case []any:
		a := make([]any, len(v))
		for i, x := range v {
			a[i] = scrubPOP(x, k)
		}
		return a
	case string:
		if v == "" {
			return ""
		}
		switch k {
		case "code", "status", "state", "storageClass", "templateType", "onTimeout", "type":
			if safePOPErrorCode.MatchString(v) {
				return v
			}
		case "message":
			if v == "success" || v == "OK" {
				return v
			}
		}
		return "<redacted>"
	default:
		return v
	}
}

func (s popLive) call(t *testing.T, method string, input liveObject) (liveObject, error) {
	t.Helper()
	names := strings.Split(method, ".")
	pub := reflect.ValueOf(s.client.Resources).FieldByName(names[0]).MethodByName(names[1])
	arg := reflect.New(pub.Type().In(1))
	raw, err := json.Marshal(input)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, arg.Interface()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	values := pub.Call([]reflect.Value{reflect.ValueOf(ctx), arg.Elem()})
	event := liveObject{"method": method, "input": scrubPOP(input, "")}
	var output liveObject
	if !values[1].IsNil() {
		err = values[1].Interface().(error)
		event["error"] = popLiveError(err)
	} else {
		value := values[0].Elem()
		metadata := value.FieldByName("ResponseMetadata").Interface().(ResponseMetadata)
		event["http"] = metadata.StatusCode
		event["returnType"] = value.Type().Name()
		b, e := json.Marshal(value.Interface())
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, &output); e != nil {
			t.Fatal(e)
		}
		event["output"] = scrubPOP(output, "")
	}
	entry, _ := json.Marshal(event)
	t.Logf("POP_RESULT %s", entry)
	return output, err
}

func (s popLive) step(t *testing.T, label, method string, input liveObject, check func(liveObject) bool) liveObject {
	t.Helper()
	var out liveObject
	t.Run(label, func(t *testing.T) {
		value, err := s.call(t, method, input)
		if err != nil {
			t.Fatalf("service call: %v", popLiveError(err))
		}
		if check != nil && !check(value) {
			t.Fatal("returned values did not match the resource or requested change")
		}
		out = value
	})
	return out
}
func popChild(o liveObject, key string) liveObject { v, _ := o[key].(map[string]any); return v }
func popStr(o liveObject, key string) string       { v, _ := o[key].(string); return v }
func popFirst(o liveObject, key string) liveObject {
	a, _ := o[key].([]any)
	if len(a) > 0 {
		v, _ := a[0].(map[string]any)
		return v
	}
	return nil
}
func popNotFound(err error) bool { var x *APIError; return errors.As(err, &x) && x.StatusCode == 404 }
func popRejected(err error) bool {
	var x *APIError
	return errors.As(err, &x) && x.StatusCode >= 400 && x.StatusCode < 500 && x.StatusCode != 408 && x.StatusCode != 429
}
func popEnv(names ...string) string {
	for _, name := range names {
		if s := os.Getenv(name); s != "" {
			return s
		}
	}
	return ""
}
func popSkip(t *testing.T, name, why string) { t.Run(name, func(t *testing.T) { t.Skip(why) }) }
func popUntil(t *testing.T, wait time.Duration, read func() (bool, error)) {
	t.Helper()
	end := time.Now().Add(wait)
	for {
		ready, err := read()
		if err != nil {
			t.Fatalf("verification: %v", popLiveError(err))
		}
		if ready {
			return
		}
		if time.Now().After(end) {
			t.Fatal("timed out waiting for observable state")
		}
		time.Sleep(2 * time.Second)
	}
}
func (s popLive) absent(t *testing.T, get string, identity liveObject) {
	t.Helper()
	popUntil(t, 75*time.Second, func() (bool, error) {
		_, e := s.call(t, get, identity)
		if popNotFound(e) {
			return true, nil
		}
		return false, e
	})
}

// listMatch scans every page. Only the exact marker from this run can recover
// a lost creation receipt; duplicate candidates never authorize a deletion.
func (s popLive) listMatch(t *testing.T, method, rows string, input liveObject, match func(liveObject) bool) (liveObject, error) {
	query := liveObject{}
	for k, v := range input {
		query[k] = v
	}
	seen := map[string]bool{}
	var found liveObject
	for {
		page, err := s.call(t, method, query)
		if err != nil {
			return nil, err
		}
		items, ok := page[rows].([]any)
		if !ok {
			return nil, errors.New("missing page items")
		}
		for _, v := range items {
			row, ok := v.(map[string]any)
			if ok && match(row) {
				if found != nil {
					return nil, errors.New("multiple resources match this run")
				}
				found = row
			}
		}
		token := popStr(page, "nextToken")
		if token == "" {
			return found, nil
		}
		if seen[token] {
			return nil, errors.New("repeated page token")
		}
		seen[token] = true
		query["nextToken"] = token
	}
}

func (s popLive) read(t *testing.T) {
	s.step(t, "Team.GetInfo", "Team.GetInfo", liveObject{"teamId": s.team}, func(o liveObject) bool { return popStr(popChild(o, "team"), "teamId") == s.team })
	s.step(t, "Quota.List", "Quota.List", liveObject{"maxResults": 1}, nil)
	s.step(t, "Quota.GetInfo", "Quota.GetInfo", liveObject{"teamId": s.team}, nil)
	for _, p := range []struct{ resource, array, id string }{
		{"Team", "teams", "teamId"}, {"APIKey", "apiKeys", "apiKeyId"}, {"Template", "templates", "templateId"},
		{"TemplateCache", "templateCaches", "templateId"}, {"WarmPool", "warmPools", "templateId"},
		{"Volume", "volumes", "volumeId"}, {"Snapshot", "snapshots", "snapshotId"},
	} {
		query := liveObject{"teamId": s.team, "maxResults": 1}
		if p.resource == "Team" {
			delete(query, "teamId")
		}
		page := s.step(t, p.resource+".List", p.resource+".List", query, nil)
		if p.resource == "Team" {
			continue
		}
		id := popStr(popFirst(page, p.array), p.id)
		if id == "" {
			popSkip(t, p.resource+".GetInfo", "list returned no usable entry")
			continue
		}
		s.step(t, p.resource+".GetInfo", p.resource+".GetInfo", liveObject{"teamId": s.team, p.id: id}, nil)
	}
}

func (s popLive) teamLifecycle(t *testing.T) {
	// The Team itself is the authorization boundary for all quota mutations here.
	name := s.marker + "team"
	id := s.createOwned(t, "Team", "team", "teamId", liveObject{"name": name, "description": s.marker}, liveObject{"name": name}, func(o liveObject) bool { return o["name"] == name && o["description"] == s.marker })
	if id == "" {
		return
	}
	req := liveObject{"teamId": id}
	defer s.erase(t, "Team", req)
	desc := s.marker + "updated"
	s.step(t, "Team.Update", "Team.Update", liveObject{"teamId": id, "description": desc}, func(o liveObject) bool { return popStr(popChild(o, "team"), "teamId") == id })
	s.step(t, "Team.GetInfo", "Team.GetInfo", req, func(o liveObject) bool { return popChild(o, "team")["description"] == desc })
	o := s.step(t, "Quota.Update", "Quota.Update", liveObject{"teamId": id, "instanceCount": 1}, func(o liveObject) bool {
		r := popChild(o, "quota")
		return r["tagValue"] == id && r["instanceCount"] == float64(1)
	})
	if o == nil {
		// The response may have been lost after the service applied the quota.
		// Only adopt an exact tag from the Team this run just created.
		row, e := s.listMatch(t, "Quota.List", "quotas", liveObject{"maxResults": 100}, func(r liveObject) bool { return r["tagValue"] == id })
		if e != nil {
			t.Errorf("cannot verify submitted quota: %v", popLiveError(e))
			return
		}
		if row == nil {
			return
		}
	}
	defer func() {
		s.step(t, "Quota.Delete", "Quota.Delete", req, nil)
		t.Run("Quota.verify-removal", func(t *testing.T) {
			popUntil(t, time.Minute, func() (bool, error) {
				row, e := s.listMatch(t, "Quota.List", "quotas", liveObject{"maxResults": 100}, func(v liveObject) bool { return v["tagValue"] == id })
				return row == nil, e
			})
		})
	}()
	if o == nil {
		return
	}

	s.step(t, "Quota.GetInfo", "Quota.GetInfo", req, func(o liveObject) bool { return popChild(o, "quota")["instanceCount"] == float64(1) })
}

func (s popLive) createOwned(t *testing.T, group, entity, idField string, body, filters liveObject, match func(liveObject) bool) string {
	t.Helper()
	id := ""
	t.Run(group+".Create", func(t *testing.T) {
		value, err := s.call(t, group+".Create", body)
		receiptID := ""
		if err == nil {
			id = popStr(popChild(value, entity), idField)
			if id != "" {
				receiptID = id
				id = ""
				key := liveObject{idField: receiptID}
				if group != "Team" {
					key["teamId"] = s.team
				}
				detail, verifyErr := s.call(t, group+".GetInfo", key)
				if verifyErr == nil && match(popChild(detail, entity)) {
					id = receiptID
					return
				}
				// Search using the private marker. A foreign or empty detail
				// must never become a deletion target.
			}
			err = errors.New("resource identity could not be confirmed from the receipt and detail")
		}
		if !popRejected(err) {
			// A timed-out write may already have created the resource. Verify its
			// unique name in the requested Team; never replay its POST.
			why := err
			popUntil(t, 45*time.Second, func() (bool, error) {
				row, e := s.listMatch(t, group+".List", entity+"s", filters, match)
				if e != nil {
					return false, e
				}
				id = popStr(row, idField)
				return id != "", nil
			})
			if id != "" && id == receiptID {
				return
			}
			err = why
		}
		t.Fatalf("creation receipt: %v", popLiveError(err))
	})
	return id
}

func (s popLive) erase(t *testing.T, group string, key liveObject) {
	t.Helper()
	s.step(t, group+".Delete", group+".Delete", key, nil)
	t.Run(group+".verify-removal", func(t *testing.T) { s.absent(t, group+".GetInfo", key) })
}

func (s popLive) volume(t *testing.T) {
	bucket := popEnv("SANDBOX_GO_OSS_BUCKET", "SDK_ACCEPTANCE_OSS_BUCKET")
	endpoint := popEnv("SANDBOX_GO_OSS_ENDPOINT", "SDK_ACCEPTANCE_OSS_ENDPOINT")
	if fixture := os.Getenv("SANDBOX_GO_FIXTURE_VOLUME_ID"); (bucket == "" || endpoint == "") && fixture != "" {
		// Only read the named fixture. Create/Update/Delete below always use a
		// newly generated Volume name and the corresponding returned ID.
		detail, e := s.call(t, "Volume.GetInfo", liveObject{"teamId": s.team, "volumeId": fixture})
		row := popChild(detail, "volume")
		v := popChild(row, "ossVolumeConfig")
		if e == nil && row["volumeId"] == fixture && row["teamId"] == s.team {
			bucket = popStr(v, "bucketName")
			endpoint = popStr(v, "endpoint")
		}
	}
	if bucket == "" || endpoint == "" {
		t.Skip("set SANDBOX_GO_OSS_BUCKET and SANDBOX_GO_OSS_ENDPOINT for an existing bucket")
	}
	name := s.marker + "volume"
	cfg := liveObject{"bucketName": bucket, "endpoint": endpoint, "readOnly": true, "bucketPath": "/" + s.marker + "/input/"}
	identity := func(o liveObject) bool {
		return o["name"] == name && o["teamId"] == s.team && popChild(o, "ossVolumeConfig")["bucketName"] == bucket
	}
	filters := liveObject{"teamId": s.team, "name": name}
	id := s.createOwned(t, "Volume", "volume", "volumeId", liveObject{"teamId": s.team, "name": name, "ossVolumeConfig": cfg}, filters, identity)
	if id == "" {
		return
	}
	q := liveObject{"teamId": s.team, "volumeId": id}
	defer s.erase(t, "Volume", q)
	if s.step(t, "Volume.GetInfo", "Volume.GetInfo", q, func(o liveObject) bool { return identity(popChild(o, "volume")) }) == nil {
		return
	}
	cfg["bucketPath"] = "/" + s.marker + "/output/"
	s.step(t, "Volume.Update", "Volume.Update", liveObject{"teamId": s.team, "volumeId": id, "ossVolumeConfig": cfg}, nil)
	s.step(t, "Volume.verify-update", "Volume.GetInfo", q, func(o liveObject) bool {
		return popChild(popChild(o, "volume"), "ossVolumeConfig")["bucketPath"] == cfg["bucketPath"]
	})
	t.Run("Volume.List", func(t *testing.T) {
		popUntil(t, 45*time.Second, func() (bool, error) {
			r, e := s.listMatch(t, "Volume.List", "volumes", filters, identity)
			return popStr(r, "volumeId") == id, e
		})
	})
}

func (s popLive) templates(t *testing.T) {
	image := popEnv("SANDBOX_GO_TEMPLATE_IMAGE", "SDK_ACCEPTANCE_TEMPLATE_IMAGE")
	if fixture := os.Getenv("SANDBOX_TEMPLATE_ID"); image == "" && fixture != "" {
		detail, e := s.call(t, "Template.GetInfo", liveObject{"teamId": s.team, "templateId": fixture})
		row := popChild(detail, "template")
		if e == nil && row["templateId"] == fixture && row["teamId"] == s.team {
			image = popStr(popChild(row, "buildConfig"), "image")
		}
	}
	if image == "" {
		t.Skip("set SANDBOX_GO_TEMPLATE_IMAGE to a regional image available to this Team")
	}
	name := s.marker + "template"
	filters := liveObject{"teamId": s.team, "maxResults": 100}
	match := func(o liveObject) bool {
		return o["name"] == name && o["teamId"] == s.team && popChild(o, "buildConfig")["image"] == image
	}
	// A unique tag keeps listing independent of other Team members' templates.
	tag := []any{liveObject{"tagKey": "sdk-acceptance", "tagValue": s.marker}}
	filters["resourceTags"] = tag
	create := liveObject{"teamId": s.team, "name": name, "resourceTags": tag, "buildConfig": liveObject{"image": image}, "runtimeConfig": liveObject{"cpu": 1, "memorySize": 2048}}
	id := s.createOwned(t, "Template", "template", "templateId", create, filters, match)
	if id == "" {
		return
	}
	q := liveObject{"teamId": s.team, "templateId": id}
	defer s.erase(t, "Template", q)
	wait := func(t *testing.T, memory float64) {
		popUntil(t, 4*time.Minute, func() (bool, error) {
			r, e := s.call(t, "Template.GetInfo", q)
			if e != nil {
				return false, e
			}
			v := popChild(r, "template")
			if !match(v) {
				return false, errors.New("template identity mismatch")
			}
			state := popStr(popChild(v, "status"), "state")
			if strings.EqualFold(state, "error") {
				return false, errors.New("template build returned error")
			}
			return strings.EqualFold(state, "ready") && popChild(v, "runtimeConfig")["memorySize"] == memory, nil
		})
	}
	if !t.Run("Template.GetInfo", func(t *testing.T) { wait(t, 2048) }) {
		return
	}
	t.Run("Template.List", func(t *testing.T) {
		popUntil(t, time.Minute, func() (bool, error) {
			r, e := s.listMatch(t, "Template.List", "templates", filters, match)
			return popStr(r, "templateId") == id, e
		})
	})
	if s.step(t, "Template.Update", "Template.Update", liveObject{"teamId": s.team, "templateId": id, "runtimeConfig": liveObject{"memorySize": 3072}}, nil) == nil {
		return
	}
	if !t.Run("Template.verify-update", func(t *testing.T) { wait(t, 3072) }) {
		return
	}
	t.Run("template-cache", func(t *testing.T) { s.templateChild(t, "TemplateCache", id) })
	t.Run("warm-pool", func(t *testing.T) { s.templateChild(t, "WarmPool", id) })
	// This template is still owned and ready at this point.
	if os.Getenv("SANDBOX_TEMPLATE_ID") == "" {
		t.Run("owned-snapshot", func(t *testing.T) { s.fromTemplate(t, id) })
	}
}

func (s popLive) templateChild(t *testing.T, group, id string) {
	q := liveObject{"teamId": s.team, "templateId": id}
	_, err := s.call(t, group+".GetInfo", q)
	if !popNotFound(err) {
		t.Fatal("exclusive template does not have a verified empty slot")
	}
	args := liveObject{"teamId": s.team, "templateId": id}
	if group == "WarmPool" {
		args["capacityPolicy"] = liveObject{"minReadySandboxes": 0}
	}
	owned := false
	defer func() {
		if owned {
			s.erase(t, group, q)
		}
	}()
	if !t.Run(group+".Create", func(t *testing.T) {
		value, e := s.call(t, group+".Create", args)
		if e != nil {
			if !popRejected(e) {
				popUntil(t, 45*time.Second, func() (bool, error) {
					r, e := s.call(t, group+".GetInfo", q)
					if popNotFound(e) {
						return false, nil
					}
					record := popChild(r, map[string]string{"WarmPool": "warmPool", "TemplateCache": "templateCache"}[group])
					owned = record["templateId"] == id && record["teamId"] == s.team
					return owned, e
				})
			}
			t.Fatalf("service response: %v", popLiveError(e))
		}
		entity := map[string]string{"WarmPool": "warmPool", "TemplateCache": "templateCache"}[group]
		r := popChild(value, entity)
		owned = r["templateId"] == id && r["teamId"] == s.team
		if !owned {
			t.Fatal("receipt does not identify the newly created resource")
		}
	}) {
		return
	}
	if group == "TemplateCache" {
		t.Run("TemplateCache.GetInfo", func(t *testing.T) {
			popUntil(t, 3*time.Minute, func() (bool, error) {
				r, e := s.call(t, "TemplateCache.GetInfo", q)
				return strings.EqualFold(popStr(popChild(r, "templateCache"), "status"), "ready"), e
			})
		})
		s.step(t, "TemplateCache.List", "TemplateCache.List", q, func(o liveObject) bool { return popFirst(o, "templateCaches")["templateId"] == id })
		return
	}
	s.step(t, "WarmPool.GetInfo", "WarmPool.GetInfo", q, func(o liveObject) bool {
		return popChild(popChild(o, "warmPool"), "capacityPolicy")["minReadySandboxes"] == float64(0)
	})
	t.Run("WarmPool.List", func(t *testing.T) {
		r, e := s.listMatch(t, "WarmPool.List", "warmPools", liveObject{"teamId": s.team, "maxResults": 100}, func(r liveObject) bool { return r["templateId"] == id && r["teamId"] == s.team })
		if e != nil || r == nil {
			t.Fatal("owned warm pool missing from list")
		}
	})
	args["capacityPolicy"] = liveObject{"minReadySandboxes": 1}
	if s.step(t, "WarmPool.Update", "WarmPool.Update", args, nil) != nil {
		t.Run("WarmPool.verify-update", func(t *testing.T) {
			popUntil(t, 4*time.Minute, func() (bool, error) {
				r, e := s.call(t, "WarmPool.GetInfo", q)
				pool := popChild(r, "warmPool")
				return pool["targetCapacity"] == float64(1) && pool["ready"] == float64(1), e
			})
		})
	}
}

func (s popLive) snapshot(t *testing.T) {
	id := os.Getenv("SANDBOX_TEMPLATE_ID")
	if id == "" {
		t.Skip("using the newly created Template if available, or set SANDBOX_TEMPLATE_ID")
	}
	s.fromTemplate(t, id)
}

func (s popLive) fromTemplate(t *testing.T, template string) {
	ctx := context.Background()
	sb, err := s.client.Sandbox.Create(ctx, CreateSandboxRequest{TeamID: s.team, TemplateID: Ptr(template), Timeout: Ptr(int32(480)), Metadata: map[string]string{"acceptance": s.marker}})
	if err != nil {
		var contract *ContractError
		if errors.As(err, &contract) && contract.SandboxID != "" {
			info, readErr := s.client.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: s.team, SandboxID: contract.SandboxID})
			if readErr == nil && info.Metadata["acceptance"] == s.marker {
				req := liveObject{"teamId": s.team, "sandboxId": contract.SandboxID}
				s.step(t, "source-cleanup", "Sandbox.Kill", req, nil)
				t.Run("source.verify-removal", func(t *testing.T) { s.absent(t, "Sandbox.GetInfo", req) })
			} else {
				t.Errorf("could not confirm ownership of the returned sandbox ID")
			}
		}
		t.Fatalf("create owned snapshot source: %v", popLiveError(err))
	}
	if sb.SandboxID == "" {
		t.Fatal("missing new sandbox ID")
	}
	key := liveObject{"teamId": s.team, "sandboxId": sb.SandboxID}
	info, readErr := s.client.Sandbox.GetInfo(ctx, GetSandboxRequest{TeamID: s.team, SandboxID: sb.SandboxID})
	if readErr != nil || info.Metadata["acceptance"] != s.marker {
		t.Fatal("unable to verify ownership of the newly created snapshot source")
	}

	defer func() {
		s.step(t, "source-cleanup", "Sandbox.Kill", key, nil)
		t.Run("source.verify-removal", func(t *testing.T) { s.absent(t, "Sandbox.GetInfo", key) })
	}()
	name := s.marker + "snapshot"
	match := func(o liveObject) bool {
		return o["sourceSandboxId"] == sb.SandboxID && o["name"] == name && o["teamId"] == s.team
	}
	filters := liveObject{"teamId": s.team, "sandboxId": sb.SandboxID, "name": name}
	id := s.createOwned(t, "Snapshot", "snapshot", "snapshotId", filters, filters, match)
	if id == "" {
		return
	}
	q := liveObject{"teamId": s.team, "snapshotId": id}
	defer s.erase(t, "Snapshot", q)
	t.Run("Snapshot.GetInfo", func(t *testing.T) {
		popUntil(t, 3*time.Minute, func() (bool, error) {
			r, e := s.call(t, "Snapshot.GetInfo", q)
			v := popChild(r, "snapshot")
			if v["status"] == "Failed" {
				return false, errors.New("snapshot failed")
			}
			return match(v) && strings.EqualFold(popStr(v, "status"), "Available"), e
		})
	})
	t.Run("Snapshot.List", func(t *testing.T) {
		popUntil(t, 45*time.Second, func() (bool, error) {
			r, e := s.listMatch(t, "Snapshot.List", "snapshots", filters, match)
			return popStr(r, "snapshotId") == id, e
		})
	})
}
