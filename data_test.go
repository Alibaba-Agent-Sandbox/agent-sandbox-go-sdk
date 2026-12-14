package sandbox

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
	"google.golang.org/protobuf/proto"
)

func localRuntime(t *testing.T, handler http.Handler, version string) *Runtime {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Access-Token") != "instance-token" || r.Header.Get("E2b-Sandbox-Id") != "instance" || r.Header.Get("E2b-Sandbox-Port") != "49983" || r.Header.Get("E2b-Traffic-Access-Token") != "" || r.Header.Get("X-API-Key") != "" {
			t.Error("incorrect data-plane authentication or instance routing")
		}
		if strings.HasPrefix(r.URL.Path, "/filesystem.Filesystem/") || strings.HasPrefix(r.URL.Path, "/process.Process/") {
			ct := r.Header.Get("Content-Type")
			if ct != "application/json" && ct != "application/connect+json" {
				t.Errorf("unexpected RPC content type %q", ct)
			}
			if strings.Contains(r.Header.Get("Connect-Accept-Encoding"), "gzip") {
				t.Error("compressed RPC frames requested")
			}
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	rt := newRuntime(s.Client(), "instance", "unit.test", version, s.URL, "instance-token", "business-token")
	rt.directOrigin = s.URL
	return rt
}

func TestDataRoutesAndSignatures(t *testing.T) {
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer target.Close()
	var code atomic.Int32
	code.Store(204)
	rt := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if code.Load() == 307 {
			w.Header().Set("Location", target.URL)
		}
		w.WriteHeader(int(code.Load()))
	}), "0.6.1")
	if ok, err := rt.IsRunning(t.Context()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	code.Store(502)
	if ok, err := rt.IsRunning(t.Context()); ok || err != nil {
		t.Fatal(ok, err)
	}
	code.Store(403)
	if ok, err := rt.IsRunning(t.Context()); ok || err == nil {
		t.Fatal(ok, err)
	}
	code.Store(307)
	if _, err := rt.Files.Read(t.Context(), "/tmp/f", &ReadOptions{Format: ReadBinary}); err == nil || hits.Load() != 0 {
		t.Fatalf("redirect followed or accepted")
	}
	if host, err := rt.GetHost(8080); host != "8080-instance.unit.test" || err != nil {
		t.Fatal(host, err)
	}
	if host, err := rt.GetHost(0); host != "0-instance.unit.test" || err != nil {
		t.Fatal(host, err)
	}
	if rt.TrafficAccessToken() != "business-token" {
		t.Fatal("missing application port token")
	}
	exp := int64(60)
	for _, v := range []struct {
		op   string
		make func(string, *FileURLOptions) (string, error)
	}{{"read", rt.DownloadURL}, {"write", rt.UploadURL}} {
		s, err := v.make("/tmp/a +", &FileURLOptions{User: Ptr("guest"), SignatureExpirationSeconds: &exp})
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(s)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		h := sha256.Sum256([]byte("/tmp/a +:" + v.op + ":guest:instance-token:" + q.Get("signature_expiration")))
		if q.Get("signature") != "v1_"+base64.RawStdEncoding.EncodeToString(h[:]) || q.Get("path") != "/tmp/a +" || q.Get("username") != "guest" || strings.Contains(s, "instance-token") {
			t.Fatal("unexpected signed URL fields")
		}
	}
	unauth := newRuntime(nil, "instance", "unit.test", "", "", "", "")
	if _, err := unauth.EnvdAPIURL(); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	if origin, err := unauth.EnvdDirectURL(); origin != "https://49983-instance.unit.test" || err != nil {
		t.Fatal(origin, err)
	}
	originOnly := newRuntime(nil, "instance", "", "", "https://gateway.example.test/", "", "")
	if origin, err := originOnly.EnvdAPIURL(); origin != "https://gateway.example.test" || err != nil {
		t.Fatal(origin, err)
	}
	if _, err := originOnly.EnvdDirectURL(); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{Domain: Ptr("custom.example.test")}}
	sb := &Sandbox{Runtime: originOnly, Result: receipt}
	if got := sb.SandboxDomain(); got != "custom.example.test" {
		t.Fatal(got)
	}
	if _, err := unauth.Files.Exists(t.Context(), "/x", nil); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	if host, err := unauth.GetHost(1); err != nil || host != "1-instance.unit.test" {
		t.Fatal(host, err)
	}
	for _, bad := range []string{"0.6.-1", "0.6.01", "0.6.1-01", "0.6.1-#", "0.6.1+", "0.6.1+a+oops"} {
		if _, _, ok := envdVersionParts(bad); ok {
			t.Fatal("accepted invalid version:", bad)
		}
	}
	for input, prerelease := range map[string]bool{"v0.6.1": false, "0.6.1rc1": true, "v0.6.1b2": true} {
		parts, pre, ok := envdVersionParts(input)
		if !ok || parts != [3]int{0, 6, 1} || pre != prerelease {
			t.Errorf("envd %q = %v, pre=%v, ok=%v", input, parts, pre, ok)
		}
	}
}

func TestOfflineFileSigningWithoutRPC(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.example"})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", Domain: Ptr("sandbox.example"), AccessToken: Ptr("instance-token")}}
	const direct = "https://files.sandbox.example"
	sb, err := c.Sandbox.FromConnection(receipt, DataConnection{Version: "0.6.1", DirectURL: direct})
	if err != nil {
		t.Fatal(err)
	}
	for _, sign := range []func(string, *FileURLOptions) (string, error){sb.DownloadURL, sb.UploadURL} {
		if link, err := sign("/demo", nil); err != nil || !strings.HasPrefix(link, direct+"/files?") || !strings.Contains(link, "signature=") {
			t.Fatal("missing signed file address", err)
		}
	}
	if _, err := sb.Commands.List(t.Context()); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	empty, err := c.Sandbox.FromConnection(receipt, DataConnection{Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := empty.DownloadURL("/demo", nil); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	if _, err := empty.IsRunning(t.Context()); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	if _, err := c.Sandbox.FromConnection(receipt, DataConnection{Version: "0.6.1", DirectURL: "https://sandbox.sandbox.example"}); err == nil {
		t.Fatal("accepted shared address for file links")
	}
}

func TestOfflineInstanceOriginMatchesReceiptPort(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.example"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		receiptPort, dataPort string
		matches               bool
	}{
		{":443", "", true}, {"", ":443", true}, {":8443", ":8443", true},
		{"", ":8443", false}, {":8443", "", false}, {":8443", ":9443", false},
	} {
		domain := "customer.test" + tc.receiptPort
		receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", Domain: &domain, AccessToken: Ptr("instance-token")}}
		origin := "https://49983-instance.customer.test" + tc.dataPort
		for _, addr := range []DataConnection{{Version: "0.6.1", URL: origin}, {Version: "0.6.1", DirectURL: origin}} {
			sb, err := c.Sandbox.FromConnection(receipt, addr)
			if err != nil {
				t.Fatal(err)
			}
			read := sb.EnvdAPIURL
			if addr.DirectURL != "" {
				read = sb.EnvdDirectURL
			}
			if actual, err := read(); err != nil || actual != origin {
				t.Fatalf("explicit origin %s became %s: %v", origin, actual, err)
			}
			host, err := sb.GetHost(8080)
			if !tc.matches {
				if !errors.Is(err, ErrDataUnavailable) {
					t.Errorf("receipt %s, origin %s: unexpected business route %q, %v", domain, origin, host, err)
				}
				continue
			}
			if err != nil || host != "8080-instance."+domain {
				t.Errorf("receipt %s, origin %s: got %q, %v", domain, origin, host, err)
			}
			if address, err := sb.GetMCPURL(); err != nil || address != "https://50005-instance."+domain+"/mcp" {
				t.Error(address, err)
			}
		}
	}
}

func TestOfflineLoopbackHTTPPreservesOriginWithoutConfirmingHTTPS(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.example"})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", Domain: Ptr("localhost:443")}}
	conn := DataConnection{Version: "0.6.1", URL: "http://localhost", DirectURL: "http://127.0.0.1"}
	sb, err := c.Sandbox.FromConnection(receipt, conn)
	if err != nil {
		t.Fatal(err)
	}
	if origin, err := sb.EnvdAPIURL(); err != nil || origin != conn.URL {
		t.Fatal(origin, err)
	}
	if direct, err := sb.EnvdDirectURL(); err != nil || direct != conn.DirectURL {
		t.Fatal(direct, err)
	}
	if _, err := sb.GetHost(8080); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
}

func TestExplicitEnvdWithoutDomain(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("/files", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("data")) })
	addUnary(mux, "/process.Process/List", func(*connect.Request[proc.ListRequest]) (*proc.ListResponse, error) {
		return &proc.ListResponse{}, nil
	})
	addUnary(mux, "/process.Process/Update", func(*connect.Request[proc.UpdateRequest]) (*proc.UpdateResponse, error) {
		return &proc.UpdateResponse{}, nil
	})
	rt := localRuntime(t, mux, "0.6.1")
	client, err := NewClient(Config{Endpoint: rt.origin, HTTPClient: rt.http})
	if err != nil {
		t.Fatal(err)
	}
	info := SandboxConnectionInfo{SandboxID: "instance", AccessToken: Ptr("instance-token")}
	receipt := &SandboxConnectionResult{Sandbox: info}
	conn := DataConnection{URL: rt.origin, Version: "0.6.1"}
	sb, err := client.Sandbox.FromConnection(receipt, conn)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if ok, err := sb.IsRunning(ctx); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if data, err := sb.Files.Read(ctx, "/demo", &ReadOptions{Format: ReadBinary}); string(data.Bytes) != "data" || err != nil {
		t.Fatal(string(data.Bytes), err)
	}
	if _, err := sb.Commands.List(ctx); err != nil {
		t.Fatal(err)
	}
	if err := sb.PTY.Resize(ctx, 17, PTYSize{Rows: 24, Cols: 80}); err != nil {
		t.Fatal(err)
	}
	if _, err := sb.GetHost(8080); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	if _, err := sb.DownloadURL("/demo", nil); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	if _, err := sb.UploadURL("/demo", nil); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
	conn.DirectURL = rt.origin
	withDirect, err := client.Sandbox.FromConnection(sb.Result, conn)
	if err != nil {
		t.Fatal(err)
	}
	if link, err := withDirect.DownloadURL("/demo", nil); err != nil || !strings.HasPrefix(link, rt.origin+"/files?") {
		t.Fatal("direct download address", err)
	}
	for _, url := range []string{"https://49983-sibling.cn-test.e2b.fc.aliyuncs.com", "https://8080-instance.cn-test.sandbox.aliyuncs.com"} {
		if _, err := client.Sandbox.FromConnection(sb.Result, DataConnection{URL: url, Version: "0.6.1"}); err == nil {
			t.Fatal("accepted wrong instance or service port")
		}
	}
	conn.DirectURL = "https://sandbox.cn-test.e2b.fc.aliyuncs.com"
	if _, err := client.Sandbox.FromConnection(sb.Result, conn); err == nil {
		t.Fatal("accepted shared address for file links")
	}
	info.AccessToken = nil
	conn.DirectURL = ""
	noToken, err := client.Sandbox.FromConnection(&SandboxConnectionResult{Sandbox: info}, conn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noToken.IsRunning(ctx); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal(err)
	}
}

type deadlineTransport struct {
	http.RoundTripper
	deadlines []time.Time
}

func TestExplicitRegionalOriginsMatchReceipt(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "sandbox.cn-hangzhou.aliyuncs.com"})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", Domain: Ptr("cn-hangzhou.e2b.fc.aliyuncs.com"), AccessToken: Ptr("instance-token")}}
	current := "https://49983-instance.cn-hangzhou.sandbox.aliyuncs.com"
	foreign := "https://49983-instance.cn-shanghai.e2b.fc.aliyuncs.com"
	for _, conn := range []DataConnection{{URL: current, DirectURL: foreign, Version: "0.6.1"}, {URL: foreign, DirectURL: current, Version: "0.6.1"}} {
		if _, err := c.Sandbox.FromConnection(receipt, conn); err == nil {
			t.Fatal("accepted a different instance region")
		}
	}
	manual, err := c.Sandbox.FromConnection(receipt, DataConnection{URL: current, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manual.DownloadURL("/file", nil); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal("manual connection supplied no direct URL", err)
	}
	local, err := c.Sandbox.FromConnection(receipt, DataConnection{URL: "https://custom.example.test", DirectURL: current, Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	if addr, err := local.DownloadURL("/file", nil); err != nil || !strings.HasPrefix(addr, current+"/files?") {
		t.Fatal("same-region file origin", err)
	}
	reset, err := local.WithOptions(CallOptions{SandboxURL: Ptr("")})
	if err != nil {
		t.Fatal(err)
	}
	want := "https://49983-instance.cn-hangzhou.e2b.fc.aliyuncs.com"
	if api, err := reset.EnvdAPIURL(); err != nil || api != want {
		t.Fatal(api, err)
	}
	if direct, err := reset.EnvdDirectURL(); err != nil || direct != want {
		t.Fatal(direct, err)
	}
	receipt.Sandbox.Domain = nil
	if _, err := c.Sandbox.FromConnection(receipt, DataConnection{URL: current, DirectURL: foreign, Version: "0.6.1"}); err == nil {
		t.Fatal("accepted conflicting regional origins for one instance")
	}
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

func TestWriteReceiptStringFields(t *testing.T) {
	for _, tc := range []struct {
		receipt, name, path string
		kind                FileType
	}{
		{`{"name":"","path":"/a","type":1}`, "", "/a", FileRegular},
		{`{"name":"a","path":"","type":2}`, "a", "", FileDirectory},
		{receipt: `{"path":"/a"}`},
		{receipt: `{"name":"a"}`},
		{receipt: `{"name":null,"path":"/a"}`},
		{receipt: `{"name":"a","path":null}`},
		{receipt: `{"name":1,"path":"/a"}`},
		{receipt: `{"name":"a","path":false}`},
	} {
		rt := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/files" {
				t.Error("unexpected upload request")
			}
			_, _ = io.Copy(io.Discard, r.Body)
			_, _ = io.WriteString(w, "["+tc.receipt+"]")
		}), "0.6.1")
		row, err := rt.Files.Write(t.Context(), "/a", "content", nil)
		if tc.kind == "" {
			if err == nil {
				t.Errorf("accepted malformed receipt %s", tc.receipt)
			}
		} else if err != nil || row.Name != tc.name || row.Path != tc.path || row.Type == nil || *row.Type != tc.kind {
			t.Errorf("%s decoded as %+v, %v", tc.receipt, row, err)
		}
	}
}

func TestFileContentsEncodingsAndPartialWrite(t *testing.T) {
	type upload struct {
		path, encoding, meta string
		data                 []byte
		octet                bool
	}
	var received []upload
	rt := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files" {
			t.Error("unexpected route")
		}
		if r.Method == "GET" {
			w.Header().Set("Content-Type", "text/plain; charset=iso-8859-1")
			if r.Header.Get("Accept-Encoding") == "gzip" {
				w.Header().Set("Content-Encoding", "gzip")
				g := gzip.NewWriter(w)
				_, _ = g.Write([]byte{0xe9})
				_ = g.Close()
			} else {
				_, _ = w.Write([]byte{0xe9})
			}
			return
		}
		if r.URL.Query().Get("path") == "/bad" {
			http.Error(w, "unavailable", 500)
			return
		}
		ct, args, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Error(err)
			return
		}
		var rows []map[string]any
		capture := func(path string, reader io.Reader) {
			b, err := io.ReadAll(reader)
			if err != nil {
				t.Error(err)
			}
			received = append(received, upload{path, r.Header.Get("Content-Encoding"), r.Header.Get("X-Metadata-A"), b, ct == "application/octet-stream"})
			typ := any("file")
			if path == "/binary" {
				typ = 1
			}
			rows = append(rows, map[string]any{"name": "f", "path": path, "type": typ})
		}
		if ct == "application/octet-stream" {
			var data io.Reader = r.Body
			if r.Header.Get("Content-Encoding") == "gzip" {
				gz, err := gzip.NewReader(data)
				if err != nil {
					t.Error(err)
					return
				}
				defer gz.Close()
				data = gz
			}
			capture(r.URL.Query().Get("path"), data)
		} else {
			m := multipart.NewReader(r.Body, args["boundary"])
			for {
				p, err := m.NextPart()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Error(err)
					return
				}
				_, v, _ := mime.ParseMediaType(p.Header.Get("Content-Disposition"))
				capture(v["filename"], p)
			}
		}
		w.WriteHeader(201)
		_ = json.NewEncoder(w).Encode(rows)
	}), "0.6.2")
	if info, err := rt.Files.Write(t.Context(), "/literal", "/local/path", nil); err != nil || info.Path != "/literal" {
		t.Fatal(info, err)
	}
	if info, err := rt.Files.Write(t.Context(), "/binary", []byte{0, 255}, nil); err != nil || info.Type == nil || *info.Type != FileRegular {
		t.Fatal(info, err)
	}
	files := []WriteEntry{{"/stream", strings.NewReader("stream")}, {"/bad", []byte("masked")}}
	rows, err := rt.Files.WriteFiles(t.Context(), files, &WriteOptions{Gzip: true, Metadata: map[string]string{"a": "test"}})
	var he *EnvdHTTPError
	if !errors.As(err, &he) || he.StatusCode != 500 || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	if len(received) != 3 || received[0].octet || string(received[0].data) != "/local/path" || !bytes.Equal(received[1].data, []byte{0, 255}) || !received[2].octet || received[2].encoding != "gzip" || received[2].meta != "test" || string(received[2].data) != "stream" {
		t.Fatalf("unexpected uploads: %+v", received)
	}
	if _, err := rt.Files.Write(t.Context(), "/x", 42, nil); err == nil {
		t.Fatal("invalid file input accepted")
	}
	textOutput, err := rt.Files.Read(t.Context(), "/t", nil)
	text := textOutput.Text
	if err != nil || text != "é" {
		t.Fatal(text, err)
	}
	rawOutput, err := rt.Files.Read(t.Context(), "/t", &ReadOptions{Format: ReadBinary, Gzip: true})
	raw := rawOutput.Bytes
	if err != nil || !bytes.Equal(raw, []byte{0xe9}) {
		t.Fatal(raw, err)
	}
	old := localRuntime(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("option should be rejected before request") }), "0.6.1")
	if _, err := old.Files.Write(t.Context(), "/f", "x", &WriteOptions{Metadata: map[string]string{"a": "b"}}); err == nil {
		t.Fatal("metadata gate missing")
	}
	for _, opts := range []*WatchOptions{{IncludeEntry: true}, {AllowNetworkMounts: true}} {
		if _, err := old.Files.WatchDir(t.Context(), "/f", opts); err == nil {
			t.Fatal("watch gate missing")
		}
	}
}

func addUnary[A, B any](mux *http.ServeMux, route string, fn func(*connect.Request[A]) (*B, error)) {
	mux.Handle(route, connect.NewUnaryHandler(route, func(ctx context.Context, r *connect.Request[A]) (*connect.Response[B], error) {
		v, err := fn(r)
		if err != nil {
			return nil, err
		}
		return connect.NewResponse(v), nil
	}))
}

func TestFileOperationsAndWatcher(t *testing.T) {
	mux := http.NewServeMux()
	const base = "/filesystem.Filesystem/"
	e := &fs.EntryInfo{Name: "f", Path: "/f", Type: fs.FileType_FILE_TYPE_FILE, Size: 22}
	absent := connect.NewError(connect.CodeNotFound, errors.New("missing"))
	addUnary(mux, base+"Stat", func(q *connect.Request[fs.StatRequest]) (*fs.StatResponse, error) {
		switch q.Msg.Path {
		case "/empty":
			return &fs.StatResponse{}, nil
		case "/missing":
			return nil, absent
		case "/denied":
			return nil, connect.NewError(connect.CodePermissionDenied, errors.New("denied"))
		}
		return &fs.StatResponse{Entry: e}, nil
	})
	addUnary(mux, base+"ListDir", func(q *connect.Request[fs.ListDirRequest]) (*fs.ListDirResponse, error) {
		want := map[string]uint32{"/zero": 0, "/": 2, "/default": 1}
		if q.Msg.Depth != want[q.Msg.Path] || q.Header().Get("Authorization") != "Basic Z3Vlc3Q6" {
			t.Error("lost depth or requested user")
		}
		return &fs.ListDirResponse{Entries: []*fs.EntryInfo{e}}, nil
	})
	addUnary(mux, base+"MakeDir", func(q *connect.Request[fs.MakeDirRequest]) (*fs.MakeDirResponse, error) {
		if q.Msg.Path == "/exists" {
			return nil, connect.NewError(connect.CodeAlreadyExists, errors.New("exists"))
		}
		return &fs.MakeDirResponse{}, nil
	})
	addUnary(mux, base+"Move", func(q *connect.Request[fs.MoveRequest]) (*fs.MoveResponse, error) {
		if q.Msg.Destination == "/empty" {
			return &fs.MoveResponse{}, nil
		}
		if q.Msg.Source != "/old" || q.Msg.Destination != "/f" {
			t.Error("wrong move source/destination")
		}
		return &fs.MoveResponse{Entry: e}, nil
	})
	addUnary(mux, base+"Remove", func(q *connect.Request[fs.RemoveRequest]) (*fs.RemoveResponse, error) {
		return &fs.RemoveResponse{}, nil
	})
	addUnary(mux, base+"CreateWatcher", func(q *connect.Request[fs.CreateWatcherRequest]) (*fs.CreateWatcherResponse, error) {
		if !q.Msg.Recursive || !q.Msg.IncludeEntry || !q.Msg.AllowNetworkMounts {
			t.Error("lost watcher settings")
		}
		return &fs.CreateWatcherResponse{WatcherId: "watch"}, nil
	})
	addUnary(mux, base+"GetWatcherEvents", func(q *connect.Request[fs.GetWatcherEventsRequest]) (*fs.GetWatcherEventsResponse, error) {
		if q.Msg.WatcherId != "watch" {
			t.Error("wrong watcher")
		}
		return &fs.GetWatcherEventsResponse{Events: []*fs.FilesystemEvent{{Name: "file", Type: fs.EventType_EVENT_TYPE_WRITE, Entry: e}}}, nil
	})
	var n atomic.Int32
	addUnary(mux, base+"RemoveWatcher", func(q *connect.Request[fs.RemoveWatcherRequest]) (*fs.RemoveWatcherResponse, error) {
		switch n.Add(1) {
		case 3:
			return nil, connect.NewError(connect.CodeNotFound, errors.New("already removed"))
		case 1:
			return nil, connect.NewError(connect.CodeUnavailable, errors.New("busy"))
		}
		return &fs.RemoveWatcherResponse{}, nil
	})
	f := localRuntime(t, mux, "0.6.4").Files
	ctx := t.Context()
	if got, err := f.GetInfo(ctx, "/f", nil); err != nil || got.Size != 22 {
		t.Fatal(got, err)
	}
	if got, err := f.GetInfo(ctx, "/empty", nil); err != nil || got.Type != nil || got.ModifiedTime.Unix() != 0 {
		t.Fatal(got, err)
	}
	if ok, err := f.Exists(ctx, "/missing", nil); err != nil || ok {
		t.Fatal(ok, err)
	}
	if _, err := f.Exists(ctx, "/denied", nil); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatal(err)
	}
	depth := uint32(2)
	if rows, err := f.List(ctx, "/", &ListOptions{User: Ptr("guest"), Depth: Some(depth)}); err != nil || len(rows) != 1 || rows[0].Name != "f" {
		t.Fatal(rows, err)
	}
	if rows, err := f.List(ctx, "/default", &ListOptions{User: Ptr("guest")}); err != nil || len(rows) != 1 || rows[0].Name != "f" {
		t.Fatal(rows, err)
	}
	for _, zero := range []Optional[uint32]{Some(uint32(0)), Null[uint32]()} {
		if rows, err := f.List(ctx, "/zero", &ListOptions{User: Ptr("guest"), Depth: zero}); err != nil || len(rows) != 1 || rows[0].Name != "f" {
			t.Fatal(rows, err)
		}
	}
	if ok, err := f.MakeDir(ctx, "/new", nil); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if ok, err := f.MakeDir(ctx, "/exists", nil); err != nil || ok {
		t.Fatal(ok, err)
	}
	if moved, err := f.Rename(ctx, "/old", "/f", nil); err != nil || moved.Path != "/f" {
		t.Fatal(moved, err)
	}
	if moved, err := f.Rename(ctx, "/old", "/empty", nil); err != nil || moved.Type != nil || moved.Path != "" {
		t.Fatal(moved, err)
	}
	if err := f.Remove(ctx, "/f", nil); err != nil {
		t.Fatal(err)
	}
	h, err := f.WatchDir(ctx, "/", &WatchOptions{Recursive: true, IncludeEntry: true, AllowNetworkMounts: true})
	if err != nil {
		t.Fatal(err)
	}
	events, err := h.GetNewEvents(ctx)
	if err != nil || len(events) != 1 || events[0].Type != "write" || events[0].Entry.Size != 22 {
		t.Fatal(events, err)
	}
	if err := h.Stop(ctx); err == nil {
		t.Fatal("ignored watcher deletion failure")
	}
	if err := h.Stop(ctx); err != nil {
		t.Fatal(err)
	}
	if err := h.Stop(ctx); connect.CodeOf(err) != connect.CodeNotFound || n.Load() != 3 {
		t.Fatal(err, n.Load())
	}
	if _, err := h.GetNewEvents(ctx); err == nil {
		t.Fatal("closed watcher allowed polling")
	}
}

func TestLocalDataProtocolDescriptors(t *testing.T) {
	m := &proc.SendSignalRequest{Process: processSelector(123), Signal: proc.Signal_SIGNAL_SIGKILL}
	raw, err := proto.Marshal(m)
	if err != nil || !bytes.Equal(raw, []byte{0x0a, 0x02, 0x08, 0x7b, 0x10, 0x09}) {
		t.Fatalf("process wire encoding: %x %v", raw, err)
	}
	v := &fs.CreateWatcherRequest{Path: "/x", Recursive: true, IncludeEntry: true, AllowNetworkMounts: true}
	raw, err = proto.Marshal(v)
	if err != nil || !bytes.Equal(raw, []byte{0x0a, 0x02, '/', 'x', 0x10, 0x01, 0x18, 0x01, 0x20, 0x01}) {
		t.Fatalf("watcher wire encoding: %x %v", raw, err)
	}
}

func TestGatewayRPCErrors(t *testing.T) {
	var code atomic.Int32
	code.Store(404)
	rt := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if code.Load() == 404 {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"code":403,"message":"permission denied"}`)
	}), "0.6.1")
	if found, err := rt.Files.Exists(t.Context(), "/missing", nil); found || err != nil {
		t.Fatal(found, err)
	}
	if _, err := rt.Commands.Connect(t.Context(), 99, nil); connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatal(err)
	}
	code.Store(400)
	if found, err := rt.Files.Exists(t.Context(), "/private", nil); found || connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Fatal(found, err)
	}
}

// The TLS peers communicate in-memory so transparent host proxies never
// participate in the protocol negotiation under test.
type dataPipeListener struct {
	accept    chan net.Conn
	done      chan struct{}
	closeOnce sync.Once
}

func (l *dataPipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.accept:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func (l *dataPipeListener) Close() error { l.closeOnce.Do(func() { close(l.done) }); return nil }
func (l *dataPipeListener) Addr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 443}
}
func (l *dataPipeListener) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case l.accept <- server:
		return client, nil
	case <-ctx.Done():
		_ = client.Close()
		_ = server.Close()
		return nil, ctx.Err()
	}
}

func TestOutputStreamPoolNegotiatesHTTP1AfterHTTP2(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.Proto) }))
	pipe := &dataPipeListener{accept: make(chan net.Conn), done: make(chan struct{})}
	_ = srv.Listener.Close()
	srv.Listener = pipe
	srv.EnableHTTP2 = true
	srv.TLS = &tls.Config{NextProtos: []string{"h2", "http/1.1"}}
	srv.StartTLS()
	defer srv.Close()
	transport := srv.Client().Transport.(*http.Transport)
	transport.DialContext = pipe.dial
	request := func(client *http.Client) string {
		t.Helper()
		resp, err := client.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}
	if got := request(srv.Client()); got != "HTTP/2.0" {
		t.Fatalf("test setup negotiated %s", got)
	}
	pool := http1StreamPool(transport)
	defer pool.CloseIdleConnections()
	if got := request(&http.Client{Transport: pool}); got != "HTTP/1.1" {
		t.Fatalf("command stream negotiated %s", got)
	}
	if got := request(srv.Client()); got != "HTTP/2.0" {
		t.Fatalf("shared base transport changed to %s", got)
	}
}

func TestRebindUsesReceiptVersionAndMatchingIdentity(t *testing.T) {
	c, err := NewClient(Config{Endpoint: "https://example.invalid", Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	receipt := &SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "one", TeamID: Ptr("team"), AccessToken: Ptr("first")}}
	data := DataConnection{URL: "https://envd.example", Version: "0.5.2"}
	original, err := c.Sandbox.FromConnection(receipt, data)
	if err != nil {
		t.Fatal(err)
	}
	data.Version = "0.6.1"
	receipt.Sandbox.AccessToken = Ptr("renewed")
	updated, err := c.Sandbox.FromConnection(receipt, data)
	if err != nil || updated.Files.r.version != "0.6.1" || updated.Files.r.token != "renewed" ||
		original.Files.r.version != "0.5.2" || original.Files.r.token != "first" {
		t.Fatalf("independent local binding: %v", err)
	}
	receipt.Sandbox.ExtraFields = map[string]any{"envdVersion": "0.5.2"}
	if _, err := original.bindData(data, false); err == nil {
		t.Fatal("bound to a different version than the receipt")
	}
	data.Version = "0.5.2"
	receipt.Sandbox.TeamID = Ptr("other")
	if _, err := original.bindData(data, false); err == nil {
		t.Fatal("accepted a receipt from another Team")
	}
	receipt.Sandbox.TeamID, receipt.Sandbox.SandboxID = Ptr("team"), "two"
	if _, err := original.bindData(data, false); err == nil {
		t.Fatal("accepted a receipt for another instance")
	}
}

func TestKnownDataOriginAndUnusableToken(t *testing.T) {
	badHTTP := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("attempted data IO without a usable token")
		return nil, errors.New("unexpected request")
	})}
	client, err := NewClient(Config{Endpoint: "https://example.invalid", HTTPClient: badHTTP})
	if err != nil {
		t.Fatal(err)
	}
	conn := DataConnection{URL: "https://envd.example", DirectURL: "https://direct.example", Version: "0.5.2"}
	for _, token := range []*string{nil, Ptr("token with space")} {
		sb, err := client.Sandbox.FromConnection(&SandboxConnectionResult{Sandbox: SandboxConnectionInfo{
			SandboxID: "instance", AccessToken: token,
		}}, conn)
		if err != nil {
			t.Fatal(err)
		}
		if address, err := sb.EnvdAPIURL(); address != conn.URL || err != nil {
			t.Fatal(address, err)
		}
		if address, err := sb.EnvdDirectURL(); address != conn.DirectURL || err != nil {
			t.Fatal(address, err)
		}
		if _, err := sb.IsRunning(t.Context()); !errors.Is(err, ErrDataUnavailable) {
			t.Fatal(err)
		}
		if _, err := sb.Files.Read(t.Context(), "/demo", &ReadOptions{Format: ReadBinary}); !errors.Is(err, ErrDataUnavailable) {
			t.Fatal(err)
		}
		if _, err := sb.Commands.List(t.Context()); !errors.Is(err, ErrDataUnavailable) {
			t.Fatal(err)
		}
	}
}

func TestMultipartLineBreakPathsAndPartialReceipts(t *testing.T) {
	var paths []string
	runtime := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Query().Get("path")
		reader, err := r.MultipartReader()
		if err != nil {
			t.Error(err)
			return
		}
		part, err := reader.NextPart()
		if err != nil {
			t.Error(err)
			return
		}
		_, attrs, err := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		if err != nil || strings.ContainsAny(attrs["filename"], "\r\n") || attrs["filename"] == "" {
			t.Errorf("invalid multipart name %q: %v", attrs["filename"], err)
		}
		contents, err := io.ReadAll(part)
		if err != nil || string(contents) != path {
			t.Errorf("path or contents changed %q %q: %v", path, contents, err)
		}
		if _, err := reader.NextPart(); err != io.EOF {
			t.Errorf("unexpected part: %v", err)
		}
		paths = append(paths, path)
		if path == "/last" {
			http.Error(w, "unavailable", 500)
			return
		}
		_ = json.NewEncoder(w).Encode([]WriteInfo{{Path: path, Name: "item"}})
	}), "0.5.2")
	first, second := "/one\rline", "/two\nline"
	files := []WriteEntry{{first, first}, {second, strings.NewReader(second)}, {"/last", "/last"}}
	rows, err := runtime.Files.WriteFiles(t.Context(), files, nil)
	var unavailable *EnvdHTTPError
	if !errors.As(err, &unavailable) || unavailable.StatusCode != 500 || len(rows) != 2 ||
		rows[0].Path != first || rows[1].Path != second || len(paths) != 3 || paths[2] != "/last" {
		t.Fatalf("multipart results %+v %v, paths %q", rows, err, paths)
	}
}

func TestFileUploadsPreservePathsMetadataAndReturnedRows(t *testing.T) {
	type receipt struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	var responses [][]receipt
	var calls []url.Values
	var metadata [][]string
	runtime := localRuntime(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		calls = append(calls, r.URL.Query())
		metadata = append(metadata, r.Header.Values("X-Metadata-Color"))
		if len(responses) == 0 {
			t.Error("unexpected upload")
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(responses[0])
		responses = responses[1:]
	}), "0.6.3")
	for _, octet := range []bool{false, true} {
		responses = [][]receipt{{{"/actual", "ok"}}}
		v, err := runtime.Files.Write(t.Context(), "", "content", &WriteOptions{
			OctetStream: Ptr(octet), Metadata: map[string]string{"color": "second", "Color": "first"},
		})
		i := len(calls) - 1
		if err != nil || i < 0 || !calls[i].Has("path") || calls[i].Get("path") != "" ||
			!slices.Equal(metadata[i], []string{"first", "second"}) || v.Path != "/actual" {
			t.Fatalf("path, metadata or receipt changed: %v %v %+v %v", calls, metadata, v, err)
		}
	}
	responses = [][]receipt{{{"/one", "one"}}, {{"/one", "one"}, {"/two", "two"}}, {}}
	entries := []WriteEntry{{"/one", "1"}, {"/two", "2"}}
	got, err := runtime.Files.WriteFiles(t.Context(), entries, nil)
	if err != nil || len(got) != 1 || got[0].Path != "/one" || calls[len(calls)-1].Has("path") {
		t.Fatalf("unexpected multipart receipt: %+v %v", got, err)
	}
	if _, err := runtime.Files.Write(t.Context(), "/one", "1", nil); err == nil {
		t.Fatal("single-file upload with two receipts reported success")
	}
	if _, err := runtime.Files.WriteFiles(t.Context(), entries, nil); err == nil {
		t.Fatal("empty batch response reported success")
	}
}
