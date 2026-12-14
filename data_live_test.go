package sandbox

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestLiveEnvd is opt-in. ownedLiveSandbox creates a dedicated instance through the
// public client and registers independent cleanup. Keep tokens and signed URLs out of logs.
func TestLiveEnvd(t *testing.T) {
	_, sb := ownedLiveSandbox(t)
	exerciseLiveEnvd(t, sb)
}

func exerciseLiveEnvd(t *testing.T, sb *Sandbox) {
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	dir := "/tmp/go-sdk-" + hex.EncodeToString(nonce[:])
	textPath := dir + "/payload"
	moved := dir + "/moved"
	payload := []byte{'G', 'o', 0, 255, '\r', '\n'}
	var output any
	call := func(name string, op func(context.Context) error) bool {
		return t.Run(name, func(t *testing.T) {
			output = nil
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			if err := op(ctx); err != nil {
				t.Fatal(err)
			}
			if b, err := json.Marshal(output); err == nil {
				t.Logf("result: %s", strings.ReplaceAll(strings.ReplaceAll(string(b), dir, "/tmp/<test-dir>"), sb.SandboxID, "<instance>"))
			}
		})
	}
	blocked := func(reason string, names ...string) {
		for _, name := range names {
			t.Run(name, func(t *testing.T) { t.Skip(reason) })
		}
	}
	boolResult := func(value bool, err error) error {
		if err != nil {
			return err
		}
		output = value
		if !value {
			return errors.New("expected true")
		}
		return nil
	}
	call("IsRunning", func(ctx context.Context) error { return boolResult(sb.IsRunning(ctx)) })
	call("GetHost", func(ctx context.Context) error {
		host, err := sb.GetHost(8080)
		if err != nil {
			return err
		}
		output = host
		if !strings.HasPrefix(host, "8080-"+sb.SandboxID+".") {
			return errors.New("wrong port or instance")
		}
		return nil
	})
	var made bool
	call("Files/MakeDir", func(ctx context.Context) error {
		var err error
		made, err = sb.Files.MakeDir(ctx, dir, nil)
		return boolResult(made, err)
	})
	if made {
		t.Cleanup(func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := sb.Files.Remove(ctx, dir, nil); err != nil {
				t.Errorf("remove test directory: %v", err)
			}
		})
	}
	var watcher *WatchHandle
	call("Files/WatchDir", func(ctx context.Context) error {
		var err error
		watcher, err = sb.Files.WatchDir(ctx, dir, nil)
		if watcher != nil {
			output = "*sandbox.WatchHandle"
		}
		return err
	})
	if watcher != nil {
		t.Cleanup(func() {
			if watcher.stopped {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := watcher.Stop(ctx); err != nil {
				t.Errorf("release watcher: %v", err)
			}
		})
	}
	call("Files/Write", func(ctx context.Context) error {
		v, err := sb.Files.Write(ctx, textPath, bytes.NewReader(payload), nil)
		output = v
		if err == nil && v.Path != textPath {
			return errors.New("unexpected receipt path")
		}
		return err
	})
	call("Files/WriteFiles", func(ctx context.Context) error {
		v, err := sb.Files.WriteFiles(ctx, []WriteEntry{{Path: dir + "/a", Data: strings.NewReader("a")}, {Path: dir + "/b", Data: strings.NewReader("b")}}, nil)
		if err != nil {
			return err
		}
		output = v
		if len(v) != 2 || v[0].Path != dir+"/a" || v[1].Path != dir+"/b" {
			return errors.New("incorrect batch receipt")
		}
		for _, name := range []string{"a", "b"} {
			bOutput, err := sb.Files.Read(ctx, dir+"/"+name, nil)
			b := bOutput.Text
			if err != nil {
				return err
			}
			if string(b) != name {
				return errors.New("incorrect batch contents")
			}
		}
		return nil
	})
	call("Files/Read", func(ctx context.Context) error {
		vOutput, err := sb.Files.Read(ctx, dir+"/a", nil)
		v := vOutput.Text
		output = v
		if err == nil && v != "a" {
			return errors.New("decoded text differs")
		}
		return err
	})
	call("Files/Read/bytes", func(ctx context.Context) error {
		vOutput, err := sb.Files.Read(ctx, textPath, &ReadOptions{Format: ReadBinary})
		v := vOutput.Bytes
		output = hex.EncodeToString(v)
		if err == nil && !bytes.Equal(v, payload) {
			return errors.New("file bytes differ")
		}
		return err
	})
	call("Files/Read/missing", func(ctx context.Context) error {
		_, err := sb.Files.Read(ctx, dir+"/does-not-exist", nil)
		var failure *EnvdHTTPError
		if !errors.As(err, &failure) || failure.StatusCode != http.StatusNotFound || failure.Message == "" {
			return errors.New("missing file did not provide the service status and reason")
		}
		output = map[string]any{"http": failure.StatusCode, "service_message_present": true}
		return nil
	})
	call("Files/Read/stream", func(ctx context.Context) error {
		vOutput, err := sb.Files.Read(ctx, textPath, &ReadOptions{Format: ReadStreaming, Gzip: true})
		v := vOutput.Stream
		if err != nil {
			return err
		}
		defer v.Close()
		raw, err := io.ReadAll(v)
		output = hex.EncodeToString(raw)
		if err == nil && !bytes.Equal(raw, payload) {
			return errors.New("downloaded stream bytes differ")
		}
		return err
	})
	call("Files/GetInfo", func(ctx context.Context) error {
		v, err := sb.Files.GetInfo(ctx, textPath, nil)
		output = v
		if err == nil && (v.Path != textPath || v.Size != int64(len(payload))) {
			return errors.New("file metadata differs")
		}
		return err
	})
	call("Files/Exists", func(ctx context.Context) error { return boolResult(sb.Files.Exists(ctx, textPath, nil)) })
	call("Files/List", func(ctx context.Context) error {
		v, err := sb.Files.List(ctx, dir, nil)
		output = v
		if err == nil && !slices.ContainsFunc(v, func(e EntryInfo) bool { return e.Path == textPath }) {
			return errors.New("file missing from list")
		}
		return err
	})
	if watcher != nil {
		call("WatchHandle/GetNewEvents", func(ctx context.Context) error {
			for {
				events, err := watcher.GetNewEvents(ctx)
				if err != nil {
					return err
				}
				for _, e := range events {
					if path.Base(e.Name) == "payload" && (e.Type == "create" || e.Type == "write") {
						output = events
						return nil
					}
				}
				select {
				case <-ctx.Done():
					return errors.New("no matching file event before deadline")
				case <-time.After(200 * time.Millisecond):
				}
			}
		})
		call("WatchHandle/Stop", watcher.Stop)
	} else {
		blocked("watcher creation did not return a handle", "WatchHandle/GetNewEvents", "WatchHandle/Stop")
	}
	sendSigned := func(ctx context.Context, addr, method string, body io.Reader, ct string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, method, addr, body)
		if err != nil {
			return nil, errors.New("invalid generated file URL")
		}
		req.Header.Set("X-Access-Token", sb.Runtime.token)
		if ct != "" {
			req.Header.Set("Content-Type", ct)
		}
		r, err := sb.Runtime.http.Do(req)
		if err != nil {
			return nil, errors.New("signed file request failed")
		}
		defer r.Body.Close()
		output = map[string]any{"method": method, "status": r.StatusCode}
		if r.StatusCode/100 != 2 {
			return nil, fmt.Errorf("signed file request returned HTTP %d", r.StatusCode)
		}
		return io.ReadAll(r.Body)
	}
	call("DownloadURL", func(ctx context.Context) error {
		addr, err := sb.DownloadURL(textPath, nil)
		if err != nil {
			return err
		}
		data, err := sendSigned(ctx, addr, "GET", nil, "")
		if err == nil && !bytes.Equal(data, payload) {
			return errors.New("signed download bytes differ")
		}
		return err
	})
	call("UploadURL", func(ctx context.Context) error {
		addr, err := sb.UploadURL(dir+"/signed", nil)
		if err != nil {
			return err
		}
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		w, err := mw.CreateFormFile("file", "signed")
		if err != nil {
			return err
		}
		if _, err = w.Write(payload); err != nil {
			return err
		}
		if err = mw.Close(); err != nil {
			return err
		}
		if _, err = sendSigned(ctx, addr, "POST", &body, mw.FormDataContentType()); err != nil {
			return err
		}
		rawOutput, err := sb.Files.Read(ctx, dir+"/signed", &ReadOptions{Format: ReadBinary})
		raw := rawOutput.Bytes
		if err == nil && !bytes.Equal(raw, payload) {
			return errors.New("signed upload bytes differ")
		}
		return err
	})
	call("Files/Rename", func(ctx context.Context) error {
		v, err := sb.Files.Rename(ctx, textPath, moved, nil)
		output = v
		if err == nil && v.Path != moved {
			return errors.New("wrong destination")
		}
		return err
	})
	call("Files/Remove", func(ctx context.Context) error {
		if err := sb.Files.Remove(ctx, moved, nil); err != nil {
			return err
		}
		found, err := sb.Files.Exists(ctx, moved, nil)
		if err == nil && found {
			return errors.New("entry still exists")
		}
		return err
	})
	var pushed *WatchHandle
	events := make(chan FilesystemEvent, 16)
	exits := make(chan error, 1)
	call("Files/WatchDir/callback", func(ctx context.Context) error {
		var err error
		life := 40 * time.Second
		open := 10 * time.Second
		pushed, err = sb.Files.WatchDir(t.Context(), dir, &WatchOptions{Timeout: &life, RequestTimeout: &open,
			OnEvent: func(e FilesystemEvent) error {
				select {
				case events <- e:
					return nil
				case <-t.Context().Done():
					return t.Context().Err()
				}
			},
			OnExit: func(err error) { exits <- err }})
		if pushed != nil {
			output = "*sandbox.WatchHandle"
		}
		return err
	})
	if pushed != nil {
		defer pushed.Stop(t.Context())
		call("WatchHandle/OnEvent", func(ctx context.Context) error {
			if _, err := sb.Files.Write(ctx, dir+"/push", "push", nil); err != nil {
				return err
			}
			for {
				var event FilesystemEvent
				select {
				case event = <-events:
				case err := <-exits:
					if err == nil {
						return io.ErrUnexpectedEOF
					}
					return err
				case <-ctx.Done():
					return ctx.Err()
				}
				if path.Base(event.Name) == "push" && (event.Type == "write" || event.Type == "create") {
					output = event
					return nil
				}
			}
		})
		call("WatchHandle/StopCallback", func(context.Context) error { return pushed.Stop(t.Context()) })
	} else {
		blocked("watch stream did not confirm start", "WatchHandle/OnEvent", "WatchHandle/StopCallback")
	}
	call("Commands/Run", func(ctx context.Context) error {
		v, err := sb.Commands.Run(ctx, "printf go-stdout; printf go-stderr >&2; exit 7", nil)
		output = v
		var ex *CommandExitError
		if !errors.As(err, &ex) {
			if err != nil {
				return err
			}
			return errors.New("missing nonzero exit error")
		}
		if v.ExitCode != 7 || v.Stdout != "go-stdout" || v.Stderr != "go-stderr" {
			return errors.New("unexpected output or exit code")
		}
		return nil
	})
	// Keep the originating context live while other subtests use a returned stream.
	live, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	open := true
	var command *CommandHandle
	call("Commands/Run/background", func(ctx context.Context) error {
		var err error
		var commandOutput RunResult
		commandOutput, err = sb.Commands.Run(live, "cat", &CommandOptions{Background: true, Stdin: &open})
		command = commandOutput.Handle
		if command != nil {
			output = map[string]any{"PID": command.PID}
		}
		return err
	})
	if command != nil {
		defer command.Disconnect()
		call("Commands/List", func(ctx context.Context) error {
			ps, err := sb.Commands.List(ctx)
			for _, p := range ps {
				if p.PID == command.PID {
					output = map[string]any{"PID": p.PID, "Cmd": p.Cmd, "Args": p.Args}
					break
				}
			}
			if err == nil && !slices.ContainsFunc(ps, func(p ProcessInfo) bool { return p.PID == command.PID }) {
				return errors.New("running PID not listed")
			}
			return err
		})
		call("Commands/Connect", func(ctx context.Context) error {
			h, err := sb.Commands.Connect(ctx, command.PID, nil)
			if err == nil {
				output = map[string]any{"PID": h.PID}
				err = h.Disconnect()
			}
			return err
		})
		call("Commands/SendStdin", func(ctx context.Context) error { return sb.Commands.SendStdin(ctx, command.PID, []byte("go-stdin")) })
		call("Commands/CloseStdin", func(ctx context.Context) error { return sb.Commands.CloseStdin(ctx, command.PID) })
		call("CommandHandle/Wait", func(ctx context.Context) error {
			r, err := command.Wait(ctx)
			output = r
			if err == nil && (r.Stdout != "go-stdin" || r.ExitCode != 0) {
				return errors.New("stdin round-trip differs")
			}
			return err
		})
	} else {
		blocked("command start did not return a PID", "Commands/List", "Commands/Connect", "Commands/SendStdin", "Commands/CloseStdin", "CommandHandle/Wait")
	}
	call("Commands/Kill", func(ctx context.Context) error {
		hOutput, err := sb.Commands.Run(ctx, "sleep 60", &CommandOptions{Background: true})
		h := hOutput.Handle
		if err != nil {
			return err
		}
		defer h.Disconnect()
		return boolResult(sb.Commands.Kill(ctx, h.PID))
	})
	var piped *CommandHandle
	call("CommandHandle/Open", func(ctx context.Context) error {
		var err error
		var pipedOutput RunResult
		pipedOutput, err = sb.Commands.Run(live, "cat", &CommandOptions{Background: true, Stdin: &open})
		piped = pipedOutput.Handle
		if piped != nil {
			output = map[string]any{"PID": piped.PID}
		}
		return err
	})
	if piped != nil {
		defer piped.Disconnect()
		call("CommandHandle/SendStdin", func(ctx context.Context) error { return piped.SendStdin(ctx, []byte("handle-input")) })
		call("CommandHandle/CloseStdin", func(ctx context.Context) error {
			if err := piped.CloseStdin(ctx); err != nil {
				return err
			}
			res, err := piped.Wait(ctx)
			output = res
			if err == nil && res.Stdout != "handle-input" {
				return errors.New("handle input round-trip differs")
			}
			return err
		})
	} else {
		blocked("command start did not return a handle", "CommandHandle/SendStdin", "CommandHandle/CloseStdin")
	}
	var detached *CommandHandle
	call("CommandHandle/Disconnect", func(ctx context.Context) error {
		var err error
		var detachedOutput RunResult
		detachedOutput, err = sb.Commands.Run(ctx, "sleep 60", &CommandOptions{Background: true})
		detached = detachedOutput.Handle
		if err != nil {
			return err
		}
		if err = detached.Disconnect(); err != nil {
			return err
		}
		procs, err := sb.Commands.List(ctx)
		if err == nil && !slices.ContainsFunc(procs, func(p ProcessInfo) bool { return p.PID == detached.PID }) {
			return errors.New("process disappeared after disconnect")
		}
		return err
	})
	if detached != nil {
		call("CommandHandle/Kill", func(ctx context.Context) error { return boolResult(detached.Kill(ctx)) })
	} else {
		blocked("command start did not return a handle", "CommandHandle/Kill")
	}
	var terminal *CommandHandle
	var terminalData bytes.Buffer
	call("PTY/Create", func(ctx context.Context) error {
		var err error
		terminal, err = sb.PTY.Create(live, PTYSize{Rows: 24, Cols: 80}, &PTYOptions{Output: &terminalData})
		if terminal != nil {
			output = map[string]any{"PID": terminal.PID}
		}
		return err
	})
	if terminal != nil {
		defer terminal.Disconnect()
		call("PTY/Resize", func(ctx context.Context) error { return sb.PTY.Resize(ctx, terminal.PID, PTYSize{Rows: 28, Cols: 90}) })
		call("PTY/Connect", func(ctx context.Context) error {
			h, err := sb.PTY.Connect(ctx, terminal.PID, nil)
			if err == nil {
				output = map[string]any{"PID": h.PID}
				err = h.Disconnect()
			}
			return err
		})
		call("PTY/SendStdin", func(ctx context.Context) error {
			if err := sb.PTY.SendStdin(ctx, terminal.PID, []byte("printf '%s' terminal-result > "+dir+"/pty; exit\r")); err != nil {
				return err
			}
			if _, err := terminal.Wait(ctx); err != nil {
				return err
			}
			bOutput, err := sb.Files.Read(ctx, dir+"/pty", nil)
			b := bOutput.Text
			output = map[string]any{"file": b, "terminalBytes": terminalData.Len()}
			if err == nil && (string(b) != "terminal-result" || terminalData.Len() == 0) {
				return errors.New("terminal produced unexpected bytes")
			}
			return err
		})
	} else {
		blocked("PTY creation did not return a PID", "PTY/Resize", "PTY/Connect", "PTY/SendStdin")
	}
	call("PTY/Kill", func(ctx context.Context) error {
		h, err := sb.PTY.Create(ctx, PTYSize{Rows: 24, Cols: 80}, nil)
		if err != nil {
			return err
		}
		defer h.Disconnect()
		return boolResult(sb.PTY.Kill(ctx, h.PID))
	})
}
