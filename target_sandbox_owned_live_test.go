package sandbox

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func (s targetWrites) readySource(t *testing.T, template string, ingress *VPCConfig) *Sandbox {
	t.Helper()
	result, err := s.client.Template.GetInfo(t.Context(), GetTemplateRequest{TeamID: s.team, TemplateID: template})
	checkTargetRead(t, result, err)
	if result.Template.TemplateID != template || pointerValue(result.Template.TeamID) != s.team || result.Template.Status == nil || !strings.EqualFold(result.Template.Status.State, "ready") {
		t.Fatal("could not confirm the designated ready template in this Team")
	}
	return s.createSource(t, template, ingress)
}

func (s targetWrites) createSource(t *testing.T, template string, ingress *VPCConfig) *Sandbox {
	t.Helper()
	sb, err := s.client.Sandbox.Create(t.Context(), CreateSandboxRequest{
		TeamID: s.team, TemplateID: Ptr(template), Timeout: Ptr(int32(1200)), Metadata: map[string]string{"go-sdk-test": s.marker}, Network: &SandboxNetworkCreate{AllowPublicTraffic: Ptr(false)}, IngressVPCConfig: ingress,
	})
	id := ""
	if sb != nil {
		id = sb.SandboxID
	}
	if definitiveTargetRejection(err) {
		t.Fatalf("Sandbox.Create: %s", safeTargetError(err))
	}
	confirmed := false
	t.Cleanup(func() {
		if !confirmed {
			r := targetResource{"Sandbox", "sandbox", "sandboxId", targetObject{"teamId": s.team, "templateId": template, "maxResults": 100}, func(o targetObject) bool {
				return o["teamId"] == s.team && child(o, "metadata")["go-sdk-test"] == s.marker
			}}
			waitTarget(t, time.Minute, func() (bool, error) { var e error; id, e = s.find(t, r); return id != "", e })
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if e := releaseOwnedTargetSandbox(ctx, s.client, s.team, id, s.marker); e != nil {
			t.Fatalf("release owned instance: %s", safeTargetError(e))
		}
	})
	if err != nil || id == "" {
		t.Fatalf("Sandbox.Create: %s", safeTargetError(err))
	}
	checkTargetRead(t, sb.Result, nil)
	waitTarget(t, 45*time.Second, func() (bool, error) {
		info, e := sb.GetInfo(t.Context())
		if missingTarget(e, "Sandbox") {
			return false, nil
		}
		if e != nil {
			return false, e
		}
		if info.Metadata["go-sdk-test"] != s.marker || pointerValue(info.TeamID) != s.team || pointerValue(info.SandboxID) != id {
			return false, errors.New("creation receipt identifies an unowned instance")
		}
		return true, nil
	})
	confirmed = true
	return sb
}

func (s targetWrites) sandboxLifecycle(t *testing.T, template string) {
	sb := s.readySource(t, template, nil)
	state := func(handle *Sandbox, expected string) {
		waitTarget(t, 90*time.Second, func() (bool, error) {
			i, e := handle.GetInfo(t.Context())
			if e != nil {
				return false, e
			}
			if pointerValue(i.SandboxID) != sb.SandboxID || pointerValue(i.TeamID) != s.team || i.Metadata["go-sdk-test"] != s.marker {
				return false, errors.New("instance ownership changed")
			}
			return pointerValue(i.State) == expected, nil
		})
	}
	state(sb, "running")
	updateStarted := time.Now()
	updated, e := sb.Update(t.Context(), UpdateSandboxRequest{Timeout: Ptr(600)})
	checkTargetRead(t, updated, e)
	waitTarget(t, time.Minute, func() (bool, error) {
		i, e := sb.GetInfo(t.Context())
		if e != nil {
			return false, e
		}
		if pointerValue(i.SandboxID) != sb.SandboxID || i.Metadata["go-sdk-test"] != s.marker {
			return false, errors.New("instance ownership changed")
		}
		if i.Timeout != nil {
			return *i.Timeout == 600, nil
		}
		expiry, parseErr := time.Parse(time.RFC3339Nano, pointerValue(i.EndAt))
		return parseErr == nil && !expiry.Before(updateStarted.Add(585*time.Second)) && !expiry.After(time.Now().Add(615*time.Second)), nil
	})
	t.Run("Snapshot", func(t *testing.T) {
		name := s.marker + "snap"
		q := targetObject{"teamId": s.team, "sandboxId": sb.SandboxID, "name": name}
		r := targetResource{"Snapshot", "snapshot", "snapshotId", q, func(o targetObject) bool {
			return o["name"] == name && o["sourceSandboxId"] == sb.SandboxID && targetTeamMatches(o, s.team)
		}}
		id, _ := s.create(t, r, q, nil)
		waitTarget(t, 4*time.Minute, func() (bool, error) {
			v := field(s.detail(t, r, id), "status")
			if strings.EqualFold(v, "failed") {
				return false, errors.New("snapshot creation failed")
			}
			return strings.EqualFold(v, "available"), nil
		})
	})
	paused, e := sb.Pause(t.Context(), nil)
	checkTargetRead(t, paused, e)
	state(sb, "paused")
	connected, e := sb.Connect(t.Context(), ConnectSandboxRequest{Timeout: Ptr(600)})
	if e != nil {
		t.Fatalf("Sandbox.Connect: %s", safeTargetError(e))
	}
	checkTargetRead(t, connected.Result, nil)
	if connected.SandboxID != sb.SandboxID || connected.TeamID != s.team {
		t.Fatal("connect returned a different instance")
	}
	state(connected, "running")
	killed, e := connected.Kill(t.Context())
	checkTargetRead(t, killed, e)
	waitTarget(t, time.Minute, func() (bool, error) {
		i, e := connected.GetInfo(t.Context())
		if targetReleased(i, e, s.team, sb.SandboxID, s.marker) {
			return true, nil
		}
		return false, e
	})
}
