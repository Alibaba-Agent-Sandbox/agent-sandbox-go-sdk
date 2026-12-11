package sandbox

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"testing"

	"connectrpc.com/connect"
	fs "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/filesystem"
	proc "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd/process"
)

func TestEnvdOptionalUser(t *testing.T) {
	for _, version := range []string{"0.3.9", "0.6.1"} {
		for _, test := range []struct {
			name string
			user *string
		}{{"omitted", nil}, {"empty", Ptr("")}, {"named", Ptr("guest")}} {
			t.Run(version+"/"+test.name, func(t *testing.T) {
				expected := ""
				if test.user != nil {
					expected = *test.user
				} else if version == "0.3.9" {
					expected = "user"
				}
				checkQuery := func(values url.Values) {
					if values.Has("username") != (expected != "") || values.Get("username") != expected {
						t.Error("username query differs")
					}
				}
				checkHeader := func(headers http.Header) {
					want := ""
					if expected != "" {
						want = "Basic " + base64.StdEncoding.EncodeToString([]byte(expected+":"))
					}
					if headers.Get("Authorization") != want || (len(headers.Values("Authorization")) != 0) != (want != "") {
						t.Error("username authorization differs")
					}
				}
				mux := http.NewServeMux()
				mux.HandleFunc("/files", func(w http.ResponseWriter, r *http.Request) {
					checkQuery(r.URL.Query())
					if r.Method == http.MethodGet {
						_, _ = io.WriteString(w, "ok")
						return
					}
					_, _ = io.Copy(io.Discard, r.Body)
					_, _ = io.WriteString(w, `[{"name":"a","path":"/a"}]`)
				})
				const start = "/process.Process/Start"
				mux.Handle(start, connect.NewServerStreamHandler(start, func(ctx context.Context, r *connect.Request[proc.StartRequest], stream *connect.ServerStream[proc.StartResponse]) error {
					checkHeader(r.Header())
					if err := stream.Send(&proc.StartResponse{Event: startEvent(17)}); err != nil {
						return err
					}
					return stream.Send(&proc.StartResponse{Event: endEvent(0)})
				}))
				addUnary(mux, "/filesystem.Filesystem/Stat", func(r *connect.Request[fs.StatRequest]) (*fs.StatResponse, error) {
					checkHeader(r.Header())
					return &fs.StatResponse{Entry: &fs.EntryInfo{Name: "a", Path: "/a"}}, nil
				})
				rt := localRuntime(t, mux, version)
				ctx := t.Context()
				for _, makeURL := range []func(string, *FileURLOptions) (string, error){rt.DownloadURL, rt.UploadURL} {
					raw, err := makeURL("/a", &FileURLOptions{User: test.user})
					if err != nil {
						t.Fatal(err)
					}
					u, err := url.Parse(raw)
					if err != nil {
						t.Fatal("invalid URL")
					}
					checkQuery(u.Query())
				}
				if _, err := rt.Files.Read(ctx, "/a", &ReadOptions{User: test.user}); err != nil {
					t.Fatal(err)
				}
				if _, err := rt.Files.Write(ctx, "/a", "ok", &WriteOptions{User: test.user}); err != nil {
					t.Fatal(err)
				}
				if _, err := rt.Files.GetInfo(ctx, "/a", &FileOptions{User: test.user}); err != nil {
					t.Fatal(err)
				}
				if _, err := rt.Commands.Run(ctx, "id", &CommandOptions{User: test.user}); err != nil {
					t.Fatal(err)
				}
				h, err := rt.PTY.Create(ctx, PTYSize{Rows: 24, Cols: 80}, &PTYOptions{User: test.user})
				if err != nil {
					t.Fatal(err)
				}
				if _, err = h.Wait(ctx); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
