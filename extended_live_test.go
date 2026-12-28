package sandbox

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Share one temporary source instance between enabled scenarios. The target
// worker receives only this instance's data connection through stdin.
func TestLiveExtendedSandbox(t *testing.T) {
	restore := os.Getenv("SANDBOX_GO_LIVE_SNAPSHOT_RESTORE") == "1"
	mount := os.Getenv("SANDBOX_GO_LIVE_APPEND_MOUNTS") == "1"
	target := os.Getenv("SANDBOX_GO_TARGET_TEST_BIN")
	if !restore && !mount && target == "" {
		t.Skip("enable snapshot recovery, a read-only named mount or the target data worker")
	}
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	// Register the volume cleanup before the instance, so testing releases the
	// instance first even if an assertion fails after submitting a mount.
	var ownedVolume string
	var scope popLive
	t.Cleanup(func() {
		if ownedVolume == "" {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		key := GetVolumeRequest{TeamID: scope.team, VolumeID: ownedVolume}
		actual, err := scope.client.Volume.GetInfo(ctx, key)
		if popNotFound("Volume", err) {
			return
		}
		if err != nil || val(actual.Volume.VolumeID) != ownedVolume || val(actual.Volume.TeamID) != scope.team || val(actual.Volume.Name) != scope.marker {
			t.Error("could not verify the owned volume before deletion")
			return
		}
		if _, err = scope.client.Volume.Delete(ctx, DeleteVolumeRequest{TeamID: scope.team, VolumeID: ownedVolume}); err != nil {
			t.Errorf("owned volume cleanup: %v", popLiveError(err))
			return
		}
		popUntil(t, 45*time.Second, func() (bool, error) {
			_, err := scope.client.Volume.GetInfo(ctx, key)
			if popNotFound("Volume", err) {
				return true, nil
			}
			return false, err
		})
	})
	role := os.Getenv("SDK_ACCEPTANCE_MOUNT_ROLE_ARN")
	sharedRole := ""
	if mount && !restore && target == "" {
		sharedRole = role
	}
	c, sb := ownedLiveSandboxWithConfig(t, nil, sharedRole)
	scope = popLive{client: c, team: sb.TeamID, marker: "goe" + hex.EncodeToString(nonce[:])}
	if target != "" {
		t.Run("PreviewData", func(t *testing.T) { exerciseLiveEnvd(t, sb) })
		t.Run("TargetData", func(t *testing.T) { runTargetData(t, target, c, sb) })
	}
	if restore {
		t.Run("SnapshotIDAndName", func(t *testing.T) { scope.checkSnapshotRestores(t, sb) })
	}
	if mount {
		t.Run("NamedVolumeRead", func(t *testing.T) {
			mountSource := sb
			if role != sharedRole {
				_, mountSource = ownedLiveSandboxWithConfig(t, nil, role)
			}
			scope.checkMountedObject(t, mountSource, &ownedVolume)
		})
	}
}

func runTargetData(t *testing.T, executable string, c *Client, sb *Sandbox) {
	t.Helper()
	info := sb.Result.Sandbox
	version, _ := info.ExtraFields["envdVersion"].(string)
	url, err := sb.EnvdAPIURL()
	if err != nil || version == "" || val(info.AccessToken) == "" {
		t.Fatal("instance did not return a usable data connection")
	}
	direct, err := sb.EnvdDirectURL()
	if err != nil {
		t.Fatal("instance did not return a direct URL")
	}
	receipt, err := json.Marshal(map[string]string{"Endpoint": c.endpoint, "ID": sb.SandboxID, "Team": sb.TeamID, "Domain": val(info.Domain), "Token": val(info.AccessToken), "Traffic": val(info.TrafficAccessToken), "Version": version, "URL": url, "Direct": direct})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "-test.v", "-test.run", "^TestDataOnExistingInstance$")
	cmd.Env = []string{"RUN_EXISTING_SANDBOX_DATA=1"}
	for _, key := range []string{"SSL_CERT_FILE", "SSL_CERT_DIR"} {
		if value := os.Getenv(key); value != "" {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	cmd.Stdin = bytes.NewReader(receipt)
	output, err := cmd.Output()
	// Only case names and statuses leave the worker. Keep raw child output and
	// the instance receipt out of test logs, including when the worker fails.
	pattern := regexp.MustCompile(`(?m)--- (PASS|FAIL|SKIP): TestDataOnExistingInstance/([A-Za-z0-9_/.-]+) `)
	passed := map[string]bool{}
	for _, m := range pattern.FindAllSubmatch(output, -1) {
		name, status := string(m[2]), string(m[1])
		t.Logf("target_data_case %s %s", name, status)
		if status != "PASS" {
			t.Errorf("target data case %s: %s", name, status)
		}
		passed[name] = status == "PASS"
	}
	for _, name := range []string{"IsRunning", "GetHost", "DownloadURL", "UploadURL", "Commands/Run", "Commands/Connect", "Commands/List", "Commands/Kill", "Commands/SendStdin", "Commands/CloseStdin", "PTY/Create", "PTY/Connect", "PTY/Resize", "PTY/SendStdin", "PTY/Kill", "Files/Read", "Files/Write", "Files/WriteFiles", "Files/List", "Files/GetInfo", "Files/Exists", "Files/MakeDir", "Files/Rename", "Files/Remove", "Files/WatchDir", "CommandHandle/Wait", "WatchHandle/GetNewEvents"} {
		if !passed[name] {
			t.Errorf("missing passing target data case %s", name)
		}
	}
	if err != nil {
		t.Fatal("target data worker failed")
	}
}

func (s popLive) checkSnapshotRestores(t *testing.T, sb *Sandbox) {
	ctx := t.Context()
	payload := []byte("Go snapshot " + s.marker + "\x00\xff")
	file := path.Join("/tmp", s.marker)
	if _, err := sb.Files.Write(ctx, file, payload, nil); err != nil {
		t.Fatal("could not write snapshot source")
	}
	filter := liveObject{"teamId": s.team, "name": s.marker, "sandboxId": sb.SandboxID}
	match := func(row liveObject) bool {
		return row["name"] == s.marker && row["sourceSandboxId"] == sb.SandboxID && row["teamId"] == s.team
	}
	id := s.createOwned(t, "Snapshot", "snapshot", "snapshotId", filter, filter, match)
	if id == "" {
		return
	}
	key := liveObject{"teamId": s.team, "snapshotId": id}
	defer s.erase(t, "Snapshot", key)
	popUntil(t, 2*time.Minute, func() (bool, error) {
		res, err := s.client.Snapshot.GetInfo(ctx, GetSnapshotRequest{TeamID: s.team, SnapshotID: id})
		if err != nil {
			return false, err
		}
		if strings.EqualFold(val(res.Snapshot.Status), "Failed") {
			return false, errors.New("snapshot creation failed")
		}
		return val(res.Snapshot.Name) == s.marker && val(res.Snapshot.SourceSandboxID) == sb.SandboxID && strings.EqualFold(val(res.Snapshot.Status), "Available"), nil
	})
	team, err := s.client.Team.GetInfo(ctx, GetTeamRequest{TeamID: s.team})
	if err != nil || val(team.Team.Name) == "" {
		t.Fatal("could not resolve the Team name for this snapshot")
	}
	fullName := val(team.Team.Name) + "/" + s.marker
	for _, source := range []string{"snapshot_id", "snapshot_name"} {
		t.Run(source, func(t *testing.T) {
			marker := s.marker + source
			req := CreateSandboxRequest{TeamID: s.team, Timeout: Ptr(int32(240)), Metadata: map[string]string{"go-sdk-test": marker}}
			if source == "snapshot_id" {
				req.SnapshotID = &id
			} else {
				req.SnapshotName = &fullName
			}
			fresh, err := s.client.Sandbox.Create(t.Context(), req)
			if err != nil {
				var contract *ContractError
				if errors.As(err, &contract) && contract.SandboxID != "" {
					releaseLiveSandbox(t, s.client, s.team, contract.SandboxID, marker)
				} else if ambiguousLiveCreate(err) {
					recoverLiveSandbox(t, s.client, s.team, marker)
				}
				t.Fatalf("restore: %v", popLiveError(err))
			}
			if fresh.SandboxID == "" || fresh.SandboxID == sb.SandboxID {
				t.Fatal("restore returned an invalid instance identity")
			}
			defer releaseLiveSandbox(t, s.client, s.team, fresh.SandboxID, marker)
			actual, err := fresh.Files.Read(t.Context(), file, &ReadOptions{Format: ReadBinary})
			if err != nil || !bytes.Equal(actual.Bytes, payload) || fresh.Result.ResponseMetadata.RequestID == "" {
				t.Fatal("restored bytes or request ID did not match")
			}
		})
	}
}

func (s popLive) checkMountedObject(t *testing.T, sb *Sandbox, ownedID *string) {
	bucket := popEnv("SANDBOX_GO_OSS_BUCKET", "SDK_ACCEPTANCE_OSS_BUCKET")
	endpoint := popEnv("SANDBOX_GO_OSS_ENDPOINT", "SDK_ACCEPTANCE_OSS_ENDPOINT")
	object := strings.TrimPrefix(os.Getenv("SANDBOX_GO_OSS_OBJECT"), "/")
	want, err := hex.DecodeString(os.Getenv("SANDBOX_GO_OSS_OBJECT_SHA256"))
	if bucket == "" || endpoint == "" || object == "" || path.Clean(object) != object || strings.HasPrefix(object, "../") || object == ".." || err != nil || len(want) != sha256.Size {
		t.Fatal("supply the fixture bucket, endpoint, object key and its SHA-256")
	}
	folder := strings.TrimRight(path.Dir("/"+object), "/") + "/"
	cfg := liveObject{"bucketName": bucket, "endpoint": endpoint, "bucketPath": folder, "readOnly": true}
	filter := liveObject{"teamId": s.team, "name": s.marker}
	match := func(row liveObject) bool {
		return row["teamId"] == s.team && row["name"] == s.marker && popChild(row, "ossVolumeConfig")["bucketName"] == bucket
	}
	*ownedID = s.createOwned(t, "Volume", "volume", "volumeId", liveObject{"teamId": s.team, "name": s.marker, "ossVolumeConfig": cfg}, filter, match)
	if *ownedID == "" {
		return
	}
	ctx := t.Context()
	popUntil(t, time.Minute, func() (bool, error) {
		info, err := s.client.Volume.GetInfo(ctx, GetVolumeRequest{TeamID: s.team, VolumeID: *ownedID})
		if err != nil {
			return false, err
		}
		return val(info.Volume.Name) == s.marker && val(info.Volume.VolumeID) == *ownedID && strings.EqualFold(val(info.Volume.Status), "Available"), nil
	})
	dir := "/mnt/" + s.marker
	ack, err := sb.AppendMounts(ctx, AppendSandboxMountsRequest{NamedVolumeMounts: []SandboxVolumeMount{{Name: s.marker, Path: dir}}})
	if err != nil {
		t.Fatalf("append mount: %v", popLiveError(err))
	}
	if ack.ResponseMetadata.StatusCode < 200 || ack.ResponseMetadata.StatusCode > 299 || ack.ResponseMetadata.RequestID == "" {
		t.Fatal("incomplete append receipt")
	}
	popUntil(t, time.Minute, func() (bool, error) {
		info, err := sb.GetInfo(ctx)
		if err != nil {
			return false, err
		}
		for _, m := range info.VolumeMounts {
			if m.Name == s.marker && m.Path == dir {
				return true, nil
			}
		}
		return false, nil
	})
	popUntil(t, time.Minute, func() (bool, error) {
		actual, err := sb.Files.Read(ctx, path.Join(dir, path.Base(object)), &ReadOptions{Format: ReadBinary})
		if err != nil {
			var service *EnvdHTTPError
			if errors.As(err, &service) && service.StatusCode == 404 {
				return false, nil
			}
			return false, err
		}
		digest := sha256.Sum256(actual.Bytes)
		if !bytes.Equal(digest[:], want) {
			return false, errors.New("mounted bytes differ from the independently supplied object digest")
		}
		return true, nil
	})
}
