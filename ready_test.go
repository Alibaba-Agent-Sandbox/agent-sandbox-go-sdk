package sandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadyCommandsEnterTemplateRecipe(t *testing.T) {
	name := filepath.Join(t.TempDir(), "output 'ready'")
	if err := os.WriteFile(name, []byte("ready"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("sh", "-c", WaitForFile(name).GetCmd()).Run(); err != nil {
		t.Fatal(err)
	}
	commands := map[ReadyCmd]string{
		WaitForTimeout(999): "sleep 1", WaitForTimeout(2500): "sleep 2",
		WaitForPort(8080):                                   `[ -n "$(ss -Htuln sport = :8080)" ]`,
		WaitForProcess("worker server"):                     "pgrep 'worker server' > /dev/null",
		WaitForURL("http://localhost:8080", nil):            `curl -s -o /dev/null -w "%{http_code}" http://localhost:8080 | grep -q "200"`,
		WaitForURL("http://localhost:8080/ready", Ptr(204)): `curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/ready | grep -q "204"`,
	}
	base, err := FromImage("image")
	if err != nil {
		t.Fatal(err)
	}
	for command, want := range commands {
		final, err := base.SetStartCmd("serve", command)
		if err != nil || command.GetCmd() != want || pointerValue(final.ReadyCommand) != want {
			t.Fatalf("unexpected ready command %q: %v", command, err)
		}
	}
}

func TestPublicFileSignature(t *testing.T) {
	for op, want := range map[string]string{
		"read":  "v1_275Y9lFLPvtwGmbOMXjcai/X8FBDa7pNodp6+qgeiNU",
		"write": "v1_jr+22O1Fmb6UQSbO/wwEvpZ4hhY8dRxpZmO1n635R30",
	} {
		result, err := GetSignature("/reports/a b", op, nil, "unit-token", nil)
		if err != nil || result.Signature != want || result.Expiration != nil {
			t.Fatalf("%s: %+v, %v", op, result, err)
		}
	}
	start := time.Now().Unix()
	result, err := GetSignature("/path", "read", Ptr("app"), "unit-token", Ptr(int64(60)))
	if err != nil || result.Expiration == nil || *result.Expiration < start+60 || *result.Expiration > time.Now().Unix()+60 || !strings.HasPrefix(result.Signature, "v1_") {
		t.Fatalf("expiration: %+v %v", result, err)
	}
	if _, err := GetSignature("/path", "read", nil, "", nil); err == nil {
		t.Fatal("signed a file URL without an instance access token")
	}
}
