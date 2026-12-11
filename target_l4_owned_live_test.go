package sandbox

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The runner must have a route into the fixture VPC.
func (s targetWrites) privateL4(t *testing.T) {
	vpc, sw, sg := os.Getenv("SANDBOX_GO_L4_VPC_ID"), os.Getenv("SANDBOX_GO_L4_VSWITCH_ID"), os.Getenv("SANDBOX_GO_L4_SECURITY_GROUP_ID")
	if vpc == "" && sw == "" && sg == "" {
		t.Skip("set SANDBOX_GO_L4_VPC_ID, SANDBOX_GO_L4_VSWITCH_ID and SANDBOX_GO_L4_SECURITY_GROUP_ID to test a private port")
	}
	if vpc == "" || sw == "" || sg == "" {
		t.Fatal("all three private L4 network identifiers are required")
	}
	template := os.Getenv("SANDBOX_TEMPLATE_ID")
	if s.team == "" || template == "" {
		t.Fatal("set SANDBOX_TEAM_ID and SANDBOX_TEMPLATE_ID")
	}
	sb := s.readySource(t, template, &VPCConfig{VPCID: &vpc, SecurityGroupID: &sg, VSwitchIDs: []string{sw}})
	nonce := rand.Text()
	script, portFile := "/tmp/go-sdk-l4-"+nonce+".py", "/tmp/go-sdk-l4-"+nonce+".port"
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	if _, err := sb.Files.Write(ctx, script, l4Server, nil); err != nil {
		t.Fatalf("write test server: %v", safeTargetError(err))
	}
	handleOutput, err := sb.Commands.Run(ctx, "exec python3 "+script+" "+nonce+" "+portFile, &CommandOptions{Background: true})
	if err != nil {
		t.Fatalf("start test server: %v", safeTargetError(err))
	}
	handle := handleOutput.Handle
	if handle == nil {
		t.Fatal("the test command did not return a process handle")
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		if _, e := handle.Kill(cleanup); e != nil {
			t.Errorf("stop test server: %v", safeTargetError(e))
		}
		if e := handle.Disconnect(); e != nil {
			t.Errorf("close test command stream: %v", safeTargetError(e))
		}
	}()
	var port int64
	waitTarget(t, 20*time.Second, func() (bool, error) {
		valueOutput, err := sb.Files.Read(ctx, portFile, nil)
		value := valueOutput.Text
		var e *EnvdHTTPError
		if errors.As(err, &e) && e.StatusCode == 404 {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		port, err = strconv.ParseInt(strings.TrimSpace(value), 10, 32)
		if err != nil || port < 1 || port > 65535 {
			return false, errors.New("invalid internal port from the test server")
		}
		return true, nil
	})
	verifyTargetEndpoint(t, ctx, sb, int32(port), nonce)
}

func verifyTargetEndpoint(t *testing.T, ctx context.Context, sb *Sandbox, port int32, nonce string) {
	t.Helper()
	dst, err := sb.AllocateL4Endpoint(ctx, port, Ptr("tcp"))
	if err != nil {
		t.Fatalf("allocate private endpoint: %v", safeTargetError(err))
	}
	if dst.InternalPort != int32(port) || dst.Host == "" || dst.Port < 1 || dst.Port > 65535 || dst.Protocol != "tcp" {
		t.Fatal("invalid endpoint allocation for the test TCP port")
	}
	probeCtx, stop := context.WithTimeout(ctx, 20*time.Second)
	defer stop()
	address := net.JoinHostPort(dst.Host, strconv.FormatInt(int64(dst.Port), 10))
	if err := checkL4Marker(probeCtx, address, nonce); err != nil {
		t.Fatal(err)
	}
	checkTargetRead(t, dst, nil)
	t.Log("the runner read the test server's exact response through the allocated private endpoint")
}

const l4Server = `import pathlib, socketserver, sys
token = sys.argv[1].encode()
class Probe(socketserver.StreamRequestHandler):
    def handle(self):
        self.connection.settimeout(2)
        if self.rfile.readline(128) == token + b"\n":
            self.wfile.write(b"go-sdk-l4 " + token + b"\n")
with socketserver.TCPServer(("0.0.0.0", 0), Probe) as server:
    port_file = pathlib.Path(sys.argv[2])
    temp = port_file.with_suffix(".tmp")
    temp.write_text(str(server.server_address[1]))
    temp.replace(port_file)
    server.serve_forever()
`

// Retry connection setup while the forwarding route becomes ready. A reached
// service must answer this run's challenge exactly; never accept a TCP handshake alone.
func checkL4Marker(ctx context.Context, address, marker string) error {
	var dial net.Dialer
	dial.Timeout = time.Second
	for {
		conn, err := dial.DialContext(ctx, "tcp", address)
		if err == nil {
			defer conn.Close()
			deadline := time.Now().Add(3 * time.Second)
			if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
				deadline = d
			}
			if err := conn.SetDeadline(deadline); err != nil {
				return errors.New("cannot set the private port read deadline")
			}
			if _, err := fmt.Fprintln(conn, marker); err != nil {
				return errors.New("private port did not accept the test challenge")
			}
			want := "go-sdk-l4 " + marker + "\n"
			// The test server closes after answering one challenge. Read one extra
			// byte so a correct prefix of another response cannot pass.
			got, err := io.ReadAll(io.LimitReader(conn, int64(len(want)+1)))
			if err != nil || string(got) != want {
				return errors.New("private port did not return the test instance marker")
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("runner could not reach the allocated private port: %w", ctx.Err())
		case <-time.After(300 * time.Millisecond):
		}
	}
}
