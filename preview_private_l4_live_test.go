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

// TestLivePrivateL4 requires an existing ingress VPC and a runner with a route into it.
func TestLivePrivateL4(t *testing.T) {
	if os.Getenv("SANDBOX_GO_LIVE") != "1" {
		t.Skip("set SANDBOX_GO_LIVE=1 for the private L4 test")
	}
	vpc, sw, sg := os.Getenv("SANDBOX_GO_L4_VPC_ID"), os.Getenv("SANDBOX_GO_L4_VSWITCH_ID"), os.Getenv("SANDBOX_GO_L4_SECURITY_GROUP_ID")
	if vpc == "" && sw == "" && sg == "" {
		t.Skip("set SANDBOX_GO_L4_VPC_ID, SANDBOX_GO_L4_VSWITCH_ID and SANDBOX_GO_L4_SECURITY_GROUP_ID to test a private port")
	}
	if vpc == "" || sw == "" || sg == "" {
		t.Fatal("all three private L4 network identifiers are required")
	}
	_, sb := ownedLiveSandboxWithConfig(t, &VPCConfig{VPCID: &vpc, SecurityGroupID: &sg, VSwitchIDs: []string{sw}}, "")
	nonce := rand.Text()
	script, portFile := "/tmp/go-sdk-l4-"+nonce+".py", "/tmp/go-sdk-l4-"+nonce+".port"
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	if _, err := sb.Files.Write(ctx, script, l4Server, nil); err != nil {
		t.Fatalf("write test server: %v", popLiveError(err))
	}
	handleOutput, err := sb.Commands.Run(ctx, "exec python3 "+script+" "+nonce+" "+portFile, &CommandOptions{Background: true})
	handle := handleOutput.Handle
	if err != nil {
		t.Fatalf("start test server: %v", popLiveError(err))
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 8*time.Second)
		defer stop()
		if _, e := handle.Kill(cleanup); e != nil {
			t.Errorf("stop test server: %v", popLiveError(e))
		}
		if e := handle.Disconnect(); e != nil {
			t.Errorf("close test command stream: %v", popLiveError(e))
		}
	}()
	var port int64
	popUntil(t, 20*time.Second, func() (bool, error) {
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
	dst, err := sb.AllocateL4Endpoint(ctx, int32(port), Ptr("tcp"))
	if err != nil {
		t.Fatalf("allocate private endpoint: %v", popLiveError(err))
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
	logSandboxIO(t, "AllocateL4Endpoint", AllocateSandboxL4EndpointRequest{TeamID: sb.TeamID, SandboxID: sb.SandboxID, InternalPort: int32(port), Protocol: Ptr("tcp")}, dst, dst.ResponseMetadata)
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
