package sandbox

import (
	"compress/gzip"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestEnvdHTTPErrorMessage(t *testing.T) {
	longMessage := strings.Repeat("服务原因", 8200) + "尾"
	for _, tc := range []struct {
		name, body, want string
		code             int
		compressed       bool
	}{
		{"json", `{"message":"permission denied","unrelated":"private marker"}`, "permission denied", 403, false},
		{"plaintext", "file does not exist", "file does not exist", 404, false},
		{"other-json", `{"error":"unavailable"}`, `{"error":"unavailable"}`, 500, false},
		{"gzip", `{"message":"file does not exist"}`, "file does not exist", 404, true},
		{"long-text", longMessage, longMessage, 500, false},
		{"long-json", `{"message":"` + longMessage + `"}`, longMessage, 500, false},
		{"empty", "", "", 404, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rt := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.compressed {
					w.Header().Set("Content-Encoding", "gzip")
				}
				w.WriteHeader(tc.code)
				if tc.compressed {
					gz := gzip.NewWriter(w)
					_, _ = gz.Write([]byte(tc.body))
					_ = gz.Close()
					return
				}
				_, _ = w.Write([]byte(tc.body))
			}), "0.6.1")
			_, readErr := rt.Files.Read(t.Context(), "/sample", nil)
			_, writeErr := rt.Files.Write(t.Context(), "/sample", []byte("data"), nil)
			_, healthErr := rt.IsRunning(t.Context())
			for operation, err := range map[string]error{"download": readErr, "upload": writeErr, "health": healthErr} {
				var reported *EnvdHTTPError
				if !errors.As(err, &reported) || reported.StatusCode != tc.code || reported.Operation != operation ||
					reported.Message != tc.want {
					t.Errorf("%s: incorrect service error", operation)
					continue
				}
				if tc.want != "" && strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private marker") {
					t.Errorf("%s: logged the response body", operation)
				}
			}
		})
	}
}
