// Command quickstart runs Python in an Alibaba Cloud sandbox and releases it.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func run(ctx context.Context) (err error) {
	teamID := os.Getenv("SANDBOX_TEAM_ID")
	if teamID == "" {
		return errors.New("set SANDBOX_TEAM_ID to the Team that owns the template")
	}
	endpoint := os.Getenv("SANDBOX_ENDPOINT")
	if endpoint == "" {
		endpoint = "sandbox.cn-hangzhou.aliyuncs.com"
	}
	config := sandbox.Config{Endpoint: endpoint}
	if key := os.Getenv("SANDBOX_API_KEY"); key != "" {
		config.APIKey, config.APIKeyTeamID = key, teamID
	}
	client, err := sandbox.NewClient(config)
	if err != nil {
		return err
	}
	template := os.Getenv("SANDBOX_TEMPLATE_ID")
	if template == "" {
		template = "base"
	}
	sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{TeamID: teamID, TemplateID: &template, Timeout: sandbox.Ptr(int32(180))})
	if err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if _, e := sb.Kill(cleanup); e != nil {
			err = errors.Join(err, fmt.Errorf("release sandbox %s: %w", sb.SandboxID, e))
		}
	}()
	_, err = sb.Files.Write(ctx, "/tmp/hello.py", strings.NewReader("print('Hello from the sandbox!')\n"), nil)
	if err != nil {
		return err
	}
	command, err := sb.Commands.Run(ctx, "python3 /tmp/hello.py", nil)
	if err != nil {
		return err
	}
	fmt.Print(command.Stdout)
	return nil
}
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
