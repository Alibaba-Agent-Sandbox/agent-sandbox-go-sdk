package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func releaseEnv(t *testing.T, name string) string {
	t.Helper()
	v := os.Getenv(name)
	if v == "" {
		t.Fatalf("missing required fixture %s", name)
	}
	return v
}

func releaseCheck(t *testing.T, operation string, err error, ok bool) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s failed: %v", operation, popLiveError(err))
	}
	if !ok {
		t.Fatalf("%s did not produce the expected result", operation)
	}
}

func releaseReceipt(meta ResponseMetadata, status int) bool {
	return meta.StatusCode == status && meta.RequestID != ""
}

// Each selected group must run to completion, including cleanup. No prerequisite
// inside an enabled group is optional.
func TestLiveReleaseMethods(t *testing.T) {
	if os.Getenv("SANDBOX_GO_LIVE_RELEASE") != "1" {
		t.Skip("set SANDBOX_GO_LIVE_RELEASE=1 for the additional live methods")
	}
	if os.Getenv("SANDBOX_GO_LIVE") != "1" {
		t.Fatal("set SANDBOX_GO_LIVE=1 to enable live tests")
	}
	cfg, team := liveConfig(t)
	c, err := NewClient(cfg)
	releaseCheck(t, "client setup", err, c != nil)
	var nonce [10]byte
	rand.Read(nonce[:])
	run := popLive{client: c, team: team, marker: "sdk" + hex.EncodeToString(nonce[:])}

	t.Run("instance", func(t *testing.T) {
		start := time.Now().UTC().Add(-time.Minute)
		client, sb := ownedLiveSandbox(t)
		t.Run("git", func(t *testing.T) { releaseGit(t, sb) })
		t.Run("mcp", func(t *testing.T) { releaseMCP(t, sb, run.marker) })
		t.Run("sandbox-metrics", func(t *testing.T) { releaseInstanceMetrics(t, client, sb, start) })
	})
	t.Run("metrics", func(t *testing.T) {
		m, e := c.Metrics.GetInfo(t.Context(), GetMetricDataRequest{TeamID: &team, MetricNames: []string{"cpuUsedCores"}, Period: 60})
		releaseCheck(t, "Metrics.GetInfo", e, m != nil && releaseReceipt(m.ResponseMetadata, 200) && m.MetricData != nil && m.MetricData.Period == 60 && len(m.MetricData.Results) == 1 && m.MetricData.Results[0].MetricName == "cpuUsedCores")
	})
	t.Run("usage", func(t *testing.T) {
		end := time.Now().UTC().Truncate(time.Hour)
		req := GetResourceUsageRequest{TeamID: &team, UsageNames: []string{"activeVCPU"}, StartTime: end.Add(-24 * time.Hour).Format(time.RFC3339), EndTime: end.Format(time.RFC3339), Granularity: "Hour"}
		u, e := c.ResourceUsage.GetInfo(t.Context(), req)
		releaseCheck(t, "ResourceUsage.GetInfo", e, u != nil && releaseReceipt(u.ResponseMetadata, 200) && u.ResourceUsage != nil && len(u.ResourceUsage.Groups) > 0 && u.ResourceUsage.Granularity == req.Granularity && u.ResourceUsage.StartTime == req.StartTime && u.ResourceUsage.EndTime == req.EndTime)
		for _, group := range u.ResourceUsage.Groups {
			releaseCheck(t, "activeVCPU result", nil, len(group.Items) == 1 && group.Items[0].UsageName == "activeVCPU")
		}
	})
	t.Run("volume", run.releaseVolume)
	t.Run("resource-group", run.releaseGroup)
	t.Run("custom-domain", run.releaseDomain)
	t.Run("build", func(t *testing.T) { run.releaseBuild(t, false) })
	t.Run("background", func(t *testing.T) { run.releaseBuild(t, true) })
}

func (s popLive) releaseVolume(t *testing.T) {
	bucket, endpoint := releaseEnv(t, "SDK_ACCEPTANCE_OSS_BUCKET"), releaseEnv(t, "SDK_ACCEPTANCE_OSS_ENDPOINT")
	name := s.marker + "vol"
	body := liveObject{"name": name, "teamId": s.team, "ossVolumeConfig": liveObject{"bucketName": bucket, "endpoint": endpoint, "readOnly": true, "bucketPath": "/" + s.marker + "/"}}
	id := s.createOwned(t, "Volume", "volume", "volumeId", body, liveObject{"teamId": s.team, "name": name}, func(v liveObject) bool {
		return v["name"] == name && v["teamId"] == s.team && popChild(v, "ossVolumeConfig")["bucketName"] == bucket
	})
	if id == "" {
		t.Fatal("no confirmed test volume")
	}
	defer s.erase(t, "Volume", liveObject{"teamId": s.team, "volumeId": id})
	popUntil(t, time.Minute, func() (bool, error) {
		page, e := s.client.Volume.ListAvailable(t.Context(), ListAvailableVolumesRequest{TeamID: s.team})
		releaseCheck(t, "Volume.ListAvailable", e, page != nil && releaseReceipt(page.ResponseMetadata, 200))
		return slices.ContainsFunc(page.Items, func(v map[string]any) bool { return v["name"] == name && v["volumeID"] == id }), nil
	})
}

func (s popLive) releaseGroup(t *testing.T) {
	group := releaseEnv(t, "SDK_TEST_RESOURCE_GROUP_ID")
	name := s.marker + "rg"
	id := s.createOwned(t, "Team", "team", "teamId", liveObject{"name": name, "description": s.marker}, liveObject{"name": name}, func(v liveObject) bool {
		return v["name"] == name && v["description"] == s.marker
	})
	if id == "" || id == s.team {
		t.Fatal("no confirmed disposable Team")
	}
	defer s.erase(t, "Team", liveObject{"teamId": id})
	match := func() (bool, error) {
		info, e := s.client.Team.GetInfo(t.Context(), GetTeamRequest{TeamID: id})
		releaseCheck(t, "verify test Team", e, info != nil && val(info.Team.Name) == name && val(info.Team.TeamID) == id)
		return val(info.Team.ResourceGroupID) == group, nil
	}
	before, _ := match()
	if before {
		t.Fatal("a different target resource group is required")
	}
	r, e := s.client.ResourceGroup.Change(t.Context(), ChangeResourceGroupRequest{ResourceType: "Team", ResourceID: id, NewResourceGroupID: group})
	releaseCheck(t, "ResourceGroup.Change", e, r != nil && releaseReceipt(r.ResponseMetadata, 200))
	popUntil(t, time.Minute, match)
}

func releaseAbsent(err error, code string) bool {
	var api *APIError
	return errors.As(err, &api) && api.StatusCode == 404 && api.Code == code && api.RequestID != ""
}

func (s popLive) releaseDomain(t *testing.T) {
	wild := releaseEnv(t, "SDK_TEST_DOMAIN")
	if !strings.HasPrefix(wild, "*.") {
		t.Fatal("provide a dedicated unbound wildcard domain")
	}
	name := "api." + strings.TrimPrefix(wild, "*.")
	c, e := NewClient(Config{Endpoint: releaseEnv(t, "SDK_TEST_DOMAIN_ENDPOINT")})
	releaseCheck(t, "domain client", e, c != nil)
	read := func(key string) *string {
		b, e := os.ReadFile(releaseEnv(t, key))
		releaseCheck(t, key, e, len(b) > 0)
		return Ptr(string(b))
	}
	ctx := t.Context()
	d := c.CustomDomain
	get := func() (*CustomDomainGetResult, error) {
		return d.GetInfo(ctx, GetCustomDomainRequest{DomainName: wild})
	}
	_, e = get()
	if !releaseAbsent(e, "NotFound") {
		t.Fatal("could not confirm that the test domain is unbound")
	}
	list := func(want string) {
		t.Helper()
		popUntil(t, time.Minute, func() (bool, error) {
			p, e := d.List(ctx, ListCustomDomainsRequest{PageSize: Ptr(50)})
			for ; e == nil && p != nil; p, e = p.NextPage(ctx) {
				releaseCheck(t, "CustomDomain.List", nil, releaseReceipt(p.ResponseMetadata, 200))
				for _, row := range p.CustomDomains {
					if val(row.DomainName) == name {
						return want != "" && val(row.Description) == want, nil
					}
				}
			}
			if !errors.Is(e, io.EOF) {
				return false, e
			}
			return want == "", nil
		})
	}
	changed := s.marker + "-updated"
	cert := RegionalCertConfig{CertName: &s.marker, Certificate: read("SDK_TEST_CERT_FILE"), PrivateKey: read("SDK_TEST_KEY_FILE")}
	created, e := d.Create(ctx, CreateCustomDomainRequest{DomainName: &wild, Description: &s.marker, CertConfig: &cert})
	defer func() {
		row, err := get()
		if created == nil && releaseAbsent(err, "NotFound") {
			return
		}
		releaseCheck(t, "domain cleanup ownership", err, row != nil && val(row.DomainName) == name && (val(row.Description) == s.marker || val(row.Description) == changed))
		deleted, err := d.Delete(ctx, DeleteCustomDomainRequest{DomainName: wild})
		releaseCheck(t, "CustomDomain.Delete", err, deleted != nil && releaseReceipt(deleted.ResponseMetadata, 200))
		popUntil(t, time.Minute, func() (bool, error) {
			_, err := get()
			if releaseAbsent(err, "NotFound") {
				return true, nil
			}
			return false, err
		})
		list("")
	}()
	releaseCheck(t, "CustomDomain.Create", e, created != nil && releaseReceipt(created.ResponseMetadata, 200) && val(created.DomainName) == name && val(created.Description) == s.marker)
	verify := func(expected string) {
		popUntil(t, time.Minute, func() (bool, error) {
			row, e := get()
			releaseCheck(t, "CustomDomain.GetInfo", e, row != nil && releaseReceipt(row.ResponseMetadata, 200) && val(row.DomainName) == name)
			return val(row.Description) == expected, nil
		})
	}
	verify(s.marker)
	list(s.marker)
	updated, e := d.Update(ctx, UpdateCustomDomainRequest{DomainName: wild, Description: &changed})
	releaseCheck(t, "CustomDomain.Update", e, updated != nil && releaseReceipt(updated.ResponseMetadata, 200) && val(updated.DomainName) == name && val(updated.Description) == changed)
	verify(changed)
}

func releaseBuildReady(status string, background bool) (bool, error) {
	if status == "error" {
		return false, errors.New("template build failed")
	}
	if !background && status != "ready" {
		return false, errors.New("foreground build returned before ready")
	}
	return status == "ready", nil
}

func TestReleaseBuildReadiness(t *testing.T) {
	for _, tc := range []struct {
		status                    string
		background, ready, failed bool
	}{
		{"ready", false, true, false}, {"queued", false, false, true},
		{"queued", true, false, false}, {"ready", true, true, false}, {"error", true, false, true},
	} {
		ready, err := releaseBuildReady(tc.status, tc.background)
		if ready != tc.ready || (err != nil) != tc.failed {
			t.Errorf("status=%q background=%t: ready=%t, err=%v", tc.status, tc.background, ready, err)
		}
	}
}

func (s popLive) releaseBuild(t *testing.T, background bool) {
	name := "sdkv-" + s.marker[3:]
	build := s.client.Template.Build
	if background {
		name += "b"
		build = s.client.Template.BuildInBackground
	}
	ctx := t.Context()
	tpl := s.client.Template
	exists := func() bool {
		yes, e := tpl.Exists(ctx, TemplateExistsRequest{TeamID: s.team, Name: name})
		releaseCheck(t, "Template.Exists", e, true)
		return yes
	}
	occupied, e := tpl.AliasExists(ctx, TemplateAliasExistsRequest{TeamID: s.team, Alias: name})
	releaseCheck(t, "unused template alias", e, !occupied)
	if exists() {
		t.Fatal("test name already in use")
	}
	recipe, e := FromImage(releaseEnv(t, "SDK_ACCEPTANCE_TEMPLATE_IMAGE"))
	releaseCheck(t, "FromImage", e, true)
	buildCtx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	b, e := build(buildCtx, BuildTemplateRequest{TeamID: s.team, Template: recipe, Name: name})
	id := ""
	var buildErr *TemplateBuildError
	if b != nil {
		id = b.TemplateID
	} else if errors.As(e, &buildErr) {
		id = buildErr.TemplateID
	}
	if id != "" {
		defer func() {
			r, e := tpl.Delete(ctx, DeleteTemplateRequest{TeamID: s.team, TemplateID: id, PhysicalOnly: true})
			releaseCheck(t, "delete temporary template", e, r != nil && releaseReceipt(r.ResponseMetadata, 200))
			popUntil(t, time.Minute, func() (bool, error) {
				_, e := tpl.GetInfo(ctx, GetTemplateRequest{TeamID: s.team, TemplateID: id})
				if releaseAbsent(e, "TemplateNotFound") {
					return true, nil
				}
				return false, e
			})
		}()
	}
	releaseCheck(t, "template build", e, b != nil && id != "" && b.BuildID != "" && b.Name == name && releaseReceipt(b.RequestMetadata, 202) && releaseReceipt(b.ResponseMetadata, 202))
	popUntil(t, 4*time.Minute, func() (bool, error) {
		row, e := tpl.GetBuildStatus(ctx, GetTemplateBuildStatusRequest{TeamID: s.team, TemplateID: id, BuildID: b.BuildID, LogsOffset: Ptr(0)})
		releaseCheck(t, "Template.GetBuildStatus", e, row != nil && releaseReceipt(row.ResponseMetadata, 200) && row.TemplateID == id && row.BuildID == b.BuildID)
		ready, err := releaseBuildReady(row.Status, background)
		if err != nil {
			t.Fatal(err)
		}
		if ready {
			releaseCheck(t, "template build logs", nil, len(row.LogEntries) > 0)
		}
		return ready, nil
	})
	if background {
		return
	}
	alias, e := tpl.AliasExists(ctx, TemplateAliasExistsRequest{TeamID: s.team, Alias: name})
	releaseCheck(t, "Template.AliasExists", e, alias && exists())
	popUntil(t, time.Minute, func() (bool, error) {
		q := ListAvailableTemplatesRequest{TeamID: s.team, Limit: Ptr(100)}
		seen := map[string]bool{}
		for {
			p, e := tpl.ListAvailable(ctx, q)
			releaseCheck(t, "Template.ListAvailable", e, p != nil && releaseReceipt(p.ResponseMetadata, 200))
			if slices.ContainsFunc(p.Items, func(v map[string]any) bool { return v["templateID"] == id }) {
				return true, nil
			}
			token := val(p.NextToken)
			if token == "" {
				return false, nil
			}
			if seen[token] {
				t.Fatal("repeated template cursor")
			}
			seen[token] = true
			q.NextToken = p.NextToken
		}
	})
	tags := func(key string) []map[string]any {
		r, e := tpl.GetTags(ctx, GetTemplateTagsRequest{TeamID: s.team, TemplateID: key})
		releaseCheck(t, "Template.GetTags", e, r != nil && releaseReceipt(r.ResponseMetadata, 200))
		return r.Items
	}
	source := ""
	for _, v := range tags(id) {
		if v["buildID"] == b.BuildID {
			source, _ = v["tag"].(string)
			break
		}
	}
	if source == "" {
		t.Fatal("missing source build tag")
	}
	tag := "review-" + s.marker[3:]
	assigned, e := tpl.AssignTags(ctx, AssignTemplateTagsRequest{TeamID: s.team, TargetName: name + ":" + source, Tags: []string{tag}})
	releaseCheck(t, "Template.AssignTags", e, assigned != nil && releaseReceipt(assigned.ResponseMetadata, 201) && assigned.BuildID == b.BuildID && slices.Contains(assigned.Tags, tag))
	checkTag := func(want bool) {
		popUntil(t, time.Minute, func() (bool, error) {
			for _, row := range tags(name) {
				if row["tag"] == tag {
					if row["buildID"] != b.BuildID {
						t.Fatal("wrong tag target")
					}
					return want, nil
				}
			}
			return !want, nil
		})
	}
	checkTag(true)
	removed, e := tpl.RemoveTags(ctx, RemoveTemplateTagsRequest{TeamID: s.team, Name: name, Tags: []string{tag}})
	releaseCheck(t, "Template.RemoveTags", e, removed != nil && releaseReceipt(removed.ResponseMetadata, 204))
	checkTag(false)
	releaseCheck(t, "source tag preserved", nil, slices.ContainsFunc(tags(id), func(v map[string]any) bool { return v["tag"] == source && v["buildID"] == b.BuildID }))
}
