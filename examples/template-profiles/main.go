// Display the default and available sizes of an existing template. The example
// reads cloud resources and accepts short-lived RAM credentials from the environment.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	sandbox "github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk"
	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/profilestoretables"
	"github.com/aliyun/aliyun-tablestore-go-sdk/tablestore"
)

func main() {
	for _, key := range []string{"SANDBOX_ENDPOINT", "SANDBOX_TEAM_ID", "SANDBOX_TEMPLATE_ID", "OTS_ENDPOINT", "OTS_INSTANCE", "OTS_TABLE", "ALIBABA_CLOUD_ACCESS_KEY_ID", "ALIBABA_CLOUD_ACCESS_KEY_SECRET", "ALIBABA_CLOUD_SECURITY_TOKEN"} {
		if os.Getenv(key) == "" {
			log.Fatalf("set %s", key)
		}
	}
	ots := tablestore.NewClientWithConfig(os.Getenv("OTS_ENDPOINT"), os.Getenv("OTS_INSTANCE"),
		os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_ID"), os.Getenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET"),
		os.Getenv("ALIBABA_CLOUD_SECURITY_TOKEN"), nil)
	client, err := sandbox.NewClient(sandbox.Config{Endpoint: os.Getenv("SANDBOX_ENDPOINT"),
		TemplateProfileStore: profilestoretables.New(ots, os.Getenv("OTS_TABLE"))})
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	info, err := client.Template.GetInfo(ctx, sandbox.GetTemplateRequest{TeamID: os.Getenv("SANDBOX_TEAM_ID"), TemplateID: os.Getenv("SANDBOX_TEMPLATE_ID")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Template ID:", info.Template.TemplateID)
	for _, p := range info.Template.Profiles {
		state := "unavailable"
		if p.Status != nil {
			state = p.Status.State
		}
		fmt.Printf("CPU=%g MemorySize=%d MB ID=%s build=%s operation=%s\n", p.CPU, p.MemorySize, p.TemplateID, state, p.OperationState)
	}
}
