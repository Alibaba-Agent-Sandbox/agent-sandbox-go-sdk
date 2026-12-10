package sandbox

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

// TestLiveEnvdRegional runs the same checks through the public HTTPS hostname
// from a dedicated in-region sandbox. Its worker receives this instance's data
// token only; RAM and Team credentials stay on the workstation.
func TestLiveEnvdRegional(t *testing.T) {
	if os.Getenv("SANDBOX_GO_LIVE_REGION") != "1" {
		t.Skip("set SANDBOX_GO_LIVE_REGION=1 and supply a Linux/amd64 test binary for the regional run")
	}
	binary, err := os.Open(os.Getenv("SANDBOX_GO_LINUX_TEST_BINARY"))
	if err != nil {
		t.Fatal("set SANDBOX_GO_LINUX_TEST_BINARY to the test binary built with CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go test -c")
	}
	defer binary.Close()
	_, sb := ownedLiveSandbox(t)
	t.Run("Workstation", func(t *testing.T) { exerciseLiveEnvd(t, sb) })
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Minute)
	defer cancel()
	var nonce [8]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	dir := "/tmp/go-envd-region-" + hex.EncodeToString(nonce[:])
	if _, err = sb.Files.MakeDir(ctx, dir, nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := sb.Files.Remove(c, dir, nil); err != nil {
			t.Errorf("release regional test directory: %v", err)
		}
	})
	if _, err = sb.Files.Write(ctx, dir+"/worker", binary, &WriteOptions{Gzip: true}); err != nil {
		t.Fatal(err)
	}
	// Only the worker process needs the envd token. Never print these variables,
	// write them to a file, pass them on the command line, or export Team credentials.
	env := map[string]string{"SBX_GO_WORKER_INSTANCE": sb.SandboxID, "SBX_GO_WORKER_DOMAIN": sb.Runtime.domain, "SBX_GO_WORKER_VERSION": sb.Runtime.version, "SBX_GO_WORKER_TOKEN": sb.Runtime.token}
	cmd := fmt.Sprintf("chmod 700 %[1]s/worker && ( ( %[1]s/worker -test.v -test.run '^TestRegionalEnvdWorker$' -test.timeout 6m; printf '%%d' $? > %[1]s/status ) </dev/null >%[1]s/log 2>&1 & )", dir)
	if _, err = sb.Commands.Run(ctx, cmd, &CommandOptions{Envs: env}); err != nil {
		t.Fatal(err)
	}
	for {
		statusOutput, err := sb.Files.Read(ctx, dir+"/status", nil)
		status := statusOutput.Text
		if err == nil && status != "" {
			reportOutput, err := sb.Files.Read(ctx, dir+"/log", nil)
			report := reportOutput.Text
			if err != nil {
				t.Fatal(err)
			}
			report = strings.ReplaceAll(strings.ReplaceAll(report, sb.Runtime.token, "<redacted>"), sb.SandboxID, "<instance>")
			t.Log("regional worker results\n" + report)
			if status != "0" {
				t.Fatalf("worker exit code %s", status)
			}
			return
		}
		if err != nil {
			var he *EnvdHTTPError
			if !errors.As(err, &he) || he.StatusCode != http.StatusNotFound {
				t.Fatal(err)
			}
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(time.Second):
		}
	}
}

// TestRegionalEnvdWorker is selected by the in-region runner alone. The data
// route is derived from the trusted instance receipt. It cannot operate on the
// control plane and never creates or deletes a sandbox.
func TestRegionalEnvdWorker(t *testing.T) {
	token := os.Getenv("SBX_GO_WORKER_TOKEN")
	if token == "" {
		t.Skip("regional worker only")
	}
	id := os.Getenv("SBX_GO_WORKER_INSTANCE")
	domain := os.Getenv("SBX_GO_WORKER_DOMAIN")
	v := os.Getenv("SBX_GO_WORKER_VERSION")
	if !instanceID.MatchString(id) || !instanceDomain.MatchString(domain) || v == "" {
		t.Fatal("invalid worker instance receipt")
	}
	if err := os.Unsetenv("SBX_GO_WORKER_TOKEN"); err != nil {
		t.Fatal(err)
	}
	sb := &Sandbox{SandboxID: id, Runtime: newRuntime(nil, id, domain, v, "https://49983-"+id+"."+domain, token, "")}
	exerciseLiveEnvd(t, sb)
}
