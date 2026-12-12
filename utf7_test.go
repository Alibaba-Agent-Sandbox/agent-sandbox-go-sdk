package sandbox

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUTF7FileText(t *testing.T) {
	for _, tc := range []struct{ wire, text string }{
		{"plain+-text", "plain+text"}, {"+IKw-", "€"}, {"+IKw.", "€."},
		{"+U/Bufg", "台湾"}, {"+2D3eAA-", "😀"},
	} {
		result, err := decodeEnvdText(strings.NewReader(tc.wire), "text/plain; charset=UTF-7")
		if err != nil || string(result) != tc.text {
			t.Errorf("remote %q = %q, %v", tc.wire, result, err)
		}
		value, err := FileContent.FromBase64(base64.StdEncoding.EncodeToString([]byte(tc.wire)), "utf_7")
		if err != nil || value != tc.text {
			t.Errorf("local %q = %q, %v", tc.wire, value, err)
		}
	}
	path := filepath.Join(t.TempDir(), "utf7")
	if err := os.WriteFile(path, []byte("+a-"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := FileContent.FromPath(path, "utf-7"); err == nil {
		t.Error("local text accepted a partial UTF-16 unit")
	}
	result, err := decodeEnvdText(strings.NewReader("+a-"), "text/plain; charset=u7")
	if err != nil || string(result) != "�" {
		t.Errorf("replacement = %q, %v", result, err)
	}
}
