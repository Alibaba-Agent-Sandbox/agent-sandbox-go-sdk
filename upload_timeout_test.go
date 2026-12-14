package sandbox

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type deadlineTransport struct {
	http.RoundTripper
	deadlines []time.Time
}

func (tr *deadlineTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	deadline, _ := req.Context().Deadline()
	tr.deadlines = append(tr.deadlines, deadline)
	return tr.RoundTripper.RoundTrip(req)
}

func TestUploadDeadlinePerRequest(t *testing.T) {
	const version = "0.6.1"
	rt := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			_, _ = io.WriteString(w, `[{"name":"a","path":"/a"},{"name":"b","path":"/b"}]`)
		} else {
			_ = json.NewEncoder(w).Encode([]map[string]string{{"name": "f", "path": r.URL.Query().Get("path")}})
		}
	}), version)
	observer := &deadlineTransport{RoundTripper: rt.http.Transport}
	rt.http.Transport = observer
	mixed := []WriteEntry{{"/a", strings.NewReader("a")}, {"/b", "b"}}
	buffered := []WriteEntry{{"/a", "a"}, {"/b", []byte("b")}}
	upload := func(ctx context.Context, entries []WriteEntry, octet bool) []time.Time {
		t.Helper()
		observer.deadlines = nil
		out, err := rt.Files.WriteFiles(ctx, entries, &WriteOptions{OctetStream: &octet})
		if err != nil || len(out) != len(entries) {
			t.Fatal(out, err)
		}
		return observer.deadlines
	}
	ctx := context.Background()
	got := upload(ctx, mixed, true)
	if len(got) != 2 || !got[0].IsZero() || got[1].IsZero() {
		t.Fatalf("mixed octet deadlines: %v", got)
	}
	got = upload(ctx, buffered, true)
	if len(got) != 2 || got[0].IsZero() || !got[1].After(got[0]) {
		t.Fatalf("buffered octet deadlines: %v", got)
	}
	got = upload(ctx, mixed, false)
	if len(got) != 1 || !got[0].IsZero() {
		t.Fatalf("mixed multipart deadlines: %v", got)
	}
	limited, err := WithRequestTimeout(ctx, 10*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got = upload(limited, mixed, true)
	if len(got) != 2 || !got[0].IsZero() || got[1].IsZero() || time.Until(got[1]) > 10*time.Second {
		t.Fatalf("per-call timeout on a reader and buffered bytes: %v", got)
	}
	got = upload(limited, mixed, false)
	if len(got) != 1 || !got[0].IsZero() {
		t.Fatalf("per-call timeout on mixed multipart: %v", got)
	}
	got = upload(ctx, buffered, false)
	if len(got) != 1 || got[0].IsZero() {
		t.Fatalf("buffered multipart deadlines: %v", got)
	}
	userDeadline := time.Now().Add(5 * time.Minute)
	caller, cancel := context.WithDeadline(ctx, userDeadline)
	defer cancel()
	got = upload(caller, mixed, true)
	if len(got) != 2 || !got[0].Equal(userDeadline) || !got[1].Equal(userDeadline) {
		t.Fatalf("caller-supplied deadlines: %v", got)
	}
	rt.http.Timeout = time.Second
	got = upload(ctx, mixed, true)
	for _, d := range got {
		if d.IsZero() || time.Until(d) > time.Second {
			t.Fatalf("HTTP client timeout not honored: %v", got)
		}
	}
}
