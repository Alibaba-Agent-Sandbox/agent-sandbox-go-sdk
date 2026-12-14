package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
)

func run(ctx context.Context) (err error) {
	team, image := os.Getenv("SANDBOX_TEAM_ID"), os.Getenv("SANDBOX_TEMPLATE_IMAGE")
	if team == "" || image == "" {
		return errors.New("set SANDBOX_TEAM_ID and SANDBOX_TEMPLATE_IMAGE")
	}
	cfg := sandbox.Config{Endpoint: os.Getenv("SANDBOX_ENDPOINT"), RequestTimeout: sandbox.Ptr(20 * time.Second)}
	if cfg.Endpoint == "" {
		cfg.Endpoint = "sandbox.cn-hangzhou.aliyuncs.com"
	}
	if key := os.Getenv("SANDBOX_API_KEY"); key != "" {
		cfg.APIKey, cfg.APIKeyTeamID = key, team
	}
	client, err := sandbox.NewClient(cfg)
	if err != nil {
		return err
	}
	name := "demo-" + rand.Text()[:12]
	fmt.Println("Creating", name)
	created, err := client.Template.Create(ctx, sandbox.CreateTemplateRequest{
		TeamID: &team, Name: name, BuildConfig: sandbox.TemplateBuildConfig{Image: image},
	})
	if err != nil {
		return err
	}
	id := created.Template.TemplateID
	fmt.Println("Template", id, "request", created.ResponseMetadata.RequestID)
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, e := client.Template.Delete(cleanup, sandbox.DeleteTemplateRequest{
			TeamID: team, TemplateID: id, PhysicalOnly: true,
		})
		err = errors.Join(err, e)
	}()

	build, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	for {
		info, err := client.Template.GetInfo(build, sandbox.GetTemplateRequest{TeamID: team, TemplateID: id})
		if err != nil {
			return err
		}
		status := info.Template.Status
		if status != nil && status.State != nil {
			if *status.State == "ready" {
				break
			}
			if *status.State == "error" || *status.State == "updateFailed" {
				return fmt.Errorf("template %s build failed", id)
			}
		}
		select {
		case <-build.Done():
			return build.Err()
		case <-time.After(3 * time.Second):
		}
	}
	sb, err := client.Sandbox.Create(ctx, sandbox.CreateSandboxRequest{
		TeamID: team, TemplateID: &id, Timeout: sandbox.Ptr(int32(120)), Secure: sandbox.Ptr(true),
		Network: &sandbox.SandboxNetworkCreate{AllowPublicTraffic: sandbox.Ptr(false)},
	})
	if err != nil {
		var ce *sandbox.ContractError
		if errors.As(err, &ce) && ce.SandboxID != "" {
			fmt.Println("Check instance", ce.SandboxID, "request", ce.RequestID)
		}
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, e := sb.Kill(cleanup)
		err = errors.Join(err, e)
	}()
	fmt.Println("Sandbox", sb.SandboxID, "request", sb.Result.ResponseMetadata.RequestID)
	result, err := sb.Commands.Run(ctx, "python3 -c 'print(sum([10, 20, 12]))'", nil)
	if err != nil {
		return err
	}
	fmt.Print(result.Stdout)
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
