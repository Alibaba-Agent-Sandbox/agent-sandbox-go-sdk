package sandbox

import (
	"compress/gzip"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestEnvdHTTPErrorMessage(t *testing.T) {
	for _, tc := range []struct {
		name, body, want      string
		code                  int
		compressed, truncated bool
	}{
		{"json", `{"message":"permission denied","unrelated":"private marker"}`, "permission denied", 403, false, false},
		{"plaintext", "file does not exist", "file does not exist", 404, false, false},
		{"other-json", `{"error":"unavailable"}`, `{"error":"unavailable"}`, 500, false, false},
		{"gzip", `{"message":"file does not exist"}`, "file does not exist", 404, true, false},
		{"bounded", strings.Repeat("x", maxEnvdErrorBytes+100), strings.Repeat("x", maxEnvdErrorBytes), 500, false, true},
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
					reported.Message != tc.want || reported.MessageTruncated != tc.truncated {
					t.Errorf("%s: incorrect service error", operation)
					continue
				}
				if strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "private marker") {
					t.Errorf("%s: logged the response body", operation)
				}
			}
		})
	}
}
