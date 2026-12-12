package sandbox

import (
	"encoding/json"
	"testing"
)

func TestSecretConfiguration(t *testing.T) {
	if got, err := Secret.Fill("development.reader"); err != nil || got != "${e2b.secrets.development.reader}" {
		t.Fatal(got, err)
	}
	for _, name := range []string{"", "{key}", "bad\n", "bad\u009f"} {
		if _, err := Secret.Fill(name); err == nil {
			t.Errorf("accepted placeholder name %q", name)
		}
	}
	identity := SandboxIdentity{Tokens: map[string]SandboxIAMToken{"database": Secret.IAMToken("app/a", "JWT-SVID")}}
	got, err := json.Marshal(identity)
	if err != nil || string(got) != `{"tokens":{"database":{"audience":"app/a","tokenType":"JWT-SVID"}}}` {
		t.Fatal(string(got), err)
	}
}
