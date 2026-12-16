package sandbox

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestConnectKeepsExplicitTransportAndRefreshesCredentials(t *testing.T) {
	var connects atomic.Int32
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := connects.Add(1)
		if r.Method != "POST" || r.Header.Get("X-Client") != "global" || r.Header.Get("X-Instance") != "bound" || r.Header.Get("User-Agent") != "test-sdk" {
			t.Errorf("missing connection options, attempt %d", n)
		}
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			fmt.Fprint(w, `{"code":"Busy","message":"limited"}`)
			return
		}
		if got := r.Header.Get("X-Once"); (n == 3) != (got == "yes") {
			t.Errorf("unexpected headers at attempt %d", n)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"sandboxID":"instance","teamID":"team","envdVersion":"0.6.1","domain":"cn-test.sandbox.aliyuncs.com","envdAccessToken":"data-%d"}`, n)
	}))
	defer control.Close()
	data := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" || r.Header.Get("User-Agent") != "test-sdk" || r.Header.Get("X-Client") != "" || r.Header.Get("X-Instance") != "" || r.Header.Get("X-API-Key") != "" {
			t.Error("incorrect data headers")
		}
		if r.Header.Get("X-Access-Token") != fmt.Sprint("data-", connects.Load()) {
			t.Error("stale envd credential")
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer data.Close()
	client, err := NewClient(Config{Endpoint: control.URL, Credential: exampleRAM{}, SandboxEndpoint: control.URL, APIKey: "fixture-key", APIKeyTeamID: "team",
		APIHeaders: http.Header{"X-Client": {"global"}}, RequestTimeout: Ptr(2 * time.Second), Retries: Ptr(1)})
	if err != nil {
		t.Fatal(err)
	}
	opts := &DataConnection{URL: data.URL, DirectURL: data.URL, Version: "0.6.1", RequestTimeout: Ptr(time.Second), Logger: logger,
		APIHeaders: http.Header{"X-Instance": {"bound"}, "User-Agent": {"test-sdk"}}}
	sb, err := client.Sandbox.Connect(t.Context(), ConnectSandboxRequest{SandboxID: "instance", TeamID: "team", Connection: opts})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := sb.IsRunning(t.Context()); err != nil || !ok {
		t.Fatal(ok, err)
	}
	sb2, err := sb.Connect(t.Context(), ConnectSandboxRequest{Connection: &DataConnection{
		APIHeaders: http.Header{"X-Once": {"yes"}}, RequestTimeout: Ptr(700 * time.Millisecond)}})
	if err != nil || sb != sb2 {
		t.Fatal(err)
	}
	if ok, err := sb.IsRunning(t.Context()); err != nil || !ok {
		t.Fatal(ok, err)
	}
	if sb.requestTimeout == nil || *sb.requestTimeout != time.Second {
		t.Fatal("control timeout replaced handle default")
	}
	// The loopback control gateway cannot vouch for a regional business domain.
	if _, err := sb.GetHost(8080); !errors.Is(err, ErrDataUnavailable) {
		t.Fatal("unconfirmed business route", err)
	}
	if url, err := sb.DownloadURL("/file", nil); err != nil || !strings.HasPrefix(url, data.URL+"/files?") {
		t.Fatal("lost direct URL", err)
	}
	if connects.Load() != 3 || !strings.Contains(log.String(), "status=429") || !strings.Contains(log.String(), "status=204") || strings.Contains(log.String(), "data-3") {
		t.Fatal("incorrect attempts or log destination")
	}
}

func TestRequestTimeoutAcrossControlAndData(t *testing.T) {
	observed := make(chan time.Duration, 6)
	hc := &http.Client{Transport: roundTripFuncForTimeout(func(r *http.Request) (*http.Response, error) {
		var rem time.Duration
		if d, ok := r.Context().Deadline(); ok {
			rem = time.Until(d)
		}
		observed <- rem
		body := `{"teams":[],"pageNumber":1,"pageSize":10,"total":0}`
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})}
	client, err := NewClient(Config{Endpoint: "https://control.test", Credential: exampleRAM{}, HTTPClient: hc, RequestTimeout: Ptr(3 * time.Second)})
	if err != nil {
		t.Fatal(err)
	}
	sb, err := client.Sandbox.FromConnection(&SandboxConnectionResult{Sandbox: SandboxConnectionInfo{SandboxID: "instance", AccessToken: Ptr("data-token")}},
		DataConnection{URL: "https://envd.test", Version: "0.6.1"})
	if err != nil {
		t.Fatal(err)
	}
	parent, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	if bounded, err := WithRequestTimeout(parent, time.Second); err != nil {
		t.Fatal(err)
	} else {
		if _, err := sb.IsRunning(bounded); err != nil {
			t.Fatal(err)
		}
		if remaining := <-observed; remaining <= 0 || remaining > time.Second {
			t.Fatal("explicit data-call deadline under parent", remaining)
		}
	}
	for _, d := range []time.Duration{time.Second, 0} {
		ctx, err := WithRequestTimeout(t.Context(), d)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = client.listTeams(ctx, listTeamsRequest{})
		if _, err := sb.IsRunning(ctx); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			got := <-observed
			if d == 0 && got != 0 || d > 0 && (got <= 0 || got > d) {
				t.Fatalf("deadline got %v for %v", got, d)
			}
		}
	}
	if _, err := WithRequestTimeout(context.Background(), -1); err == nil {
		t.Fatal("negative deadline accepted")
	}
}

type roundTripFuncForTimeout func(*http.Request) (*http.Response, error)

func (f roundTripFuncForTimeout) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLocalFileContentInputs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "example")
	if err := os.WriteFile(path, []byte{0xe9, '\n'}, 0600); err != nil {
		t.Fatal(err)
	}
	content, err := FileContent.FromPath(path, "ISO-8859-1")
	if err != nil || content != "é\n" {
		t.Fatal(content, err)
	}
	binary, err := FileContent.FromBase64([]byte("6Qo="))
	if err != nil || !bytes.Equal(binary.([]byte), []byte{0xe9, '\n'}) {
		t.Fatal(err)
	}
	if _, err := FileContent.FromBase64("6Qo=", "UTF-8"); err == nil {
		t.Fatal("invalid UTF-8 decoded")
	}
	stream, err := FileContent.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	read, err := io.ReadAll(stream)
	if err = errors.Join(err, stream.Close()); err != nil || !bytes.Equal(read, binary.([]byte)) {
		t.Fatal(err)
	}
}

func TestExplicitProxyTransportsControlAndData(t *testing.T) {
	var controlCalls, dataCalls atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "close")
		switch r.Method {
		case "POST":
			controlCalls.Add(1)
			fmt.Fprint(w, `{"sandboxID":"instance","teamID":"team","envdVersion":"0.6.1","domain":"unit.test","envdAccessToken":"fixture"}`)
		case "GET":
			dataCalls.Add(1)
			if r.Header.Get("X-Access-Token") != "fixture" {
				t.Error("missing instance token")
			}
			w.WriteHeader(204)
		}
	}))
	defer proxy.Close()
	url := proxy.URL
	proxyURL, accepted := localSOCKS(t, strings.TrimPrefix(url, "http://"))
	conf, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &url}})
	if err != nil {
		t.Fatal(err)
	}
	api, err := NewAPIClient(conf)
	if err != nil {
		t.Fatal(err)
	}
	for _, injected := range []*APIClient{nil, api} {
		before := accepted.Load()
		c, err := NewClient(Config{Endpoint: url, Credential: exampleRAM{}, SandboxEndpoint: url, APIKey: "test", APIKeyTeamID: "team", APIClient: injected})
		if err != nil {
			t.Fatal(err)
		}
		sb, err := c.Sandbox.Connect(t.Context(), ConnectSandboxRequest{TeamID: "team", SandboxID: "instance", Connection: &DataConnection{
			URL: url, DirectURL: url, Version: "0.6.1", Proxy: proxyURL}})
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := sb.IsRunning(t.Context()); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if count := accepted.Load() - before; count != 2 {
			t.Errorf("with APIClient=%t, expected both requests through proxy, got %d", injected != nil, count)
		}
	}
	if controlCalls.Load() != 2 || dataCalls.Load() != 2 {
		t.Fatal(controlCalls.Load(), dataCalls.Load())
	}
}

func TestHTTPProxyCarriesBothRequests(t *testing.T) {
	for _, mode := range []string{"plain", "client", "connection"} {
		t.Run(mode, func(t *testing.T) {
			origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("direct request bypassed the selected proxy")
				w.WriteHeader(http.StatusForbidden)
			}))
			defer origin.Close()
			var calls atomic.Int32
			proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch calls.Add(1) {
				case 1:
					if r.Method != "POST" || r.RequestURI != origin.URL+"/sandboxes/instance/connect" {
						t.Error("expected connect through the proxy")
					}
					fmt.Fprint(w, `{"sandboxID":"instance","teamID":"team","envdVersion":"0.6.1","domain":"unit.test","envdAccessToken":"fixture"}`)
				case 2:
					if r.Method != "GET" || r.RequestURI != origin.URL+"/health" || r.Header.Get("X-Access-Token") != "fixture" {
						t.Error("expected authenticated health through the proxy")
					}
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Error("unexpected extra proxy request")
				}
			}))
			defer proxy.Close()
			cfg := Config{Endpoint: origin.URL, SandboxEndpoint: origin.URL, APIKey: "test", APIKeyTeamID: "team", SandboxURL: origin.URL}
			if mode != "plain" {
				cc, err := NewConnectionConfig(ConnectionConfigOptions{APIParams: APIParams{APIURL: &origin.URL}})
				if err != nil {
					t.Fatal(err)
				}
				cfg.APIClient, err = NewAPIClient(cc)
				if err != nil {
					t.Fatal(err)
				}
			}
			c, err := NewClient(cfg)
			if err != nil {
				t.Fatal(err)
			}
			req := ConnectSandboxRequest{TeamID: "team", SandboxID: "instance"}
			if mode == "client" {
				c, err = c.WithOptions(CallOptions{Proxy: &proxy.URL})
				if err != nil {
					t.Fatal(err)
				}
			} else {
				req.Connection = &DataConnection{Proxy: proxy.URL}
			}
			sb, err := c.Sandbox.Connect(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if ok, err := sb.IsRunning(t.Context()); err != nil || !ok || calls.Load() != 2 {
				t.Fatal(ok, err, calls.Load())
			}
		})
	}
}

// The test proxy accepts only the fixture's own HTTP address.
func localSOCKS(t *testing.T, address string) (string, *atomic.Int32) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	accepted := new(atomic.Int32)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
				read := func(n int) []byte {
					data := make([]byte, n)
					if _, err := io.ReadFull(conn, data); err != nil {
						return nil
					}
					return data
				}
				hello := read(2)
				if len(hello) != 2 || hello[0] != 5 || !bytes.Contains(read(int(hello[1])), []byte{0}) {
					return
				}
				if _, err := conn.Write([]byte{5, 0}); err != nil {
					return
				}
				request := read(4)
				if len(request) != 4 || request[0] != 5 || request[1] != 1 {
					return
				}
				var host string
				switch request[3] {
				case 1:
					host = net.IP(read(4)).String()
				case 3:
					n := read(1)
					if n == nil {
						return
					}
					host = string(read(int(n[0])))
				default:
					return
				}
				port := read(2)
				if len(port) != 2 || net.JoinHostPort(host, strconv.Itoa(int(binary.BigEndian.Uint16(port)))) != address {
					return
				}
				upstream, err := net.Dial("tcp", address)
				if err != nil {
					return
				}
				defer upstream.Close()
				accepted.Add(1)
				if _, err = conn.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 0, 0}); err != nil {
					return
				}
				go func() { _, _ = io.Copy(upstream, conn); _ = upstream.(*net.TCPConn).CloseWrite() }()
				_, _ = io.Copy(conn, upstream)
			}()
		}
	}()
	return "socks5://" + listener.Addr().String(), accepted
}

func TestFileContentNamedAndCustomEncodings(t *testing.T) {
	for _, example := range []struct {
		input string
		enc   any
		want  string
	}{
		{"77u/QQ==", "utf_8_sig", "A"}, {"QQA=", "utf_16_le", "A"}, {"AAAAQQ==", "utf_32_be", "A"},
		{"6Q==", "latin-1", "é"}, {"gA==", charmap.Windows1252, "€"}, {"YQ==", "ascii", "a"},
	} {
		got, err := FileContent.FromBase64(example.input, example.enc)
		if err != nil || got != example.want {
			t.Fatalf("%v: %v, %v", example.enc, got, err)
		}
	}
}

func TestWriteInfoFromMapMatchesFileReceipts(t *testing.T) {
	for _, kind := range []any{"file", "dir", "symlink", 1, nil} {
		row, err := WriteInfoFromMap(map[string]any{"path": "/a", "name": "a", "type": kind, "metadata": map[string]string{"k": "v"}})
		known := kind == "file" || kind == "dir"
		if err != nil || row.Metadata["k"] != "v" || (row.Type != nil) != known || known && string(*row.Type) != kind {
			t.Fatalf("kind %v: %#v %v", kind, row, err)
		}
	}
	if _, err := WriteInfoFromMap(map[string]any{"name": "a"}); err == nil {
		t.Fatal("missing path")
	}
}

func TestBoundedConnectRetryRejections(t *testing.T) {
	for _, value := range []string{"", "-1", "1.5", "tomorrow", "2147483648", "10"} {
		attempts := 0
		c := Client{retries: 3, connection: DataConnection{RequestTimeout: Ptr(time.Millisecond)}}
		_, _ = c.readAttempts(t.Context(), c.endpoint, func(context.Context) (wireResponse, error) {
			attempts++
			return wireResponse{Metadata: ResponseMetadata{StatusCode: 429, Headers: http.Header{"Retry-After": {value}}}}, errors.New("limited")
		})
		if attempts != 1 {
			t.Fatalf("Retry-After %q repeated %d times", value, attempts)
		}
	}
}

func TestFileContentEncodingPresenceAndUnicodeByteOrder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		data     []byte
		encoding any
		want     any
	}{
		{"explicit nil", []byte{0, 255}, nil, []byte{0, 255}},
		{"cp65001 text", []byte("你好"), "cp65001", "你好"},
		{"uppercase CP65001 with BOM", []byte("\ufeffA"), "CP65001", "\ufeffA"},
		{"cp65001 invalid UTF-8", []byte{0xff}, "cp65001", nil},
		{"UTF-16 BOM", []byte{0xfe, 0xff, 0xff, 0xfd}, "utf-16", "�"},
		{"UTF-16 little endian BOM", []byte{0xff, 0xfe, 0xfd, 0xff}, "utf-16", "�"},
		{"UTF-32 BOM", []byte{0, 0, 0xfe, 0xff, 0, 0, 0xff, 0xfd}, "utf-32", "�"},
		{"UTF-32 little endian BOM", []byte{0xff, 0xfe, 0, 0, 0xfd, 0xff, 0, 0}, "utf-32", "�"},
		{"UTF-16 native without BOM", binary.NativeEndian.AppendUint16(nil, 0xfffd), "utf-16", "�"},
		{"UTF-32 native without BOM", binary.NativeEndian.AppendUint32(nil, 0xfffd), "utf-32", "�"},
		{"cp1252 malformed", []byte{0x81}, "cp1252", nil},
		{"cp1252 alias", []byte{0x80}, "cp1252", "€"},
		{"Windows 1255 undefined byte", []byte{0xca}, "windows-1255", nil},
		{"cp1255 undefined byte", []byte{0xca}, "CP1255", nil},
		{"1255 numeric alias", []byte{0xcb}, "1255", "ֻ"},
		{"custom Windows1255 mapping", []byte{0xca}, charmap.Windows1255, "ֺ"},
		{"custom decoder replacement policy", []byte{0x81}, charmap.Windows1252, "�"},
		{"custom decoder error policy", []byte{0xfd, 0xff}, unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM), nil},
		{"custom UTF-16 decoder", []byte{0xfd, 0xff}, unicode.UTF16(unicode.LittleEndian, unicode.UseBOM), "�"},
		{"invalid UTF-16 surrogate", []byte{0xfe, 0xff, 0xd8, 0}, "utf-16", nil},
		{"truncated UTF-32", []byte{0, 0, 0xfe, 0xff, 0, 0}, "utf-32", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "input")
			if err := os.WriteFile(path, tc.data, 0600); err != nil {
				t.Fatal(err)
			}
			for name, run := range map[string]func() (any, error){
				"path": func() (any, error) { return FileContent.FromPath(path, tc.encoding) },
				"base64": func() (any, error) {
					return FileContent.FromBase64(base64.StdEncoding.EncodeToString(tc.data), tc.encoding)
				},
			} {
				got, err := run()
				if tc.want == nil {
					if err == nil {
						t.Errorf("%s accepted malformed data", name)
					}
				} else if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("%s: got %#v, err %v, want %#v", name, got, err, tc.want)
				}
			}
		})
	}
}
