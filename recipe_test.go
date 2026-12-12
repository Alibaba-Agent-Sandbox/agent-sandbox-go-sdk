package sandbox

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestLocalRecipeAndPrivateRegistryWire(t *testing.T) {
	user, password := "local-user", "test-password"
	b, err := FromImage("registry.example.test/demo:1", CreateTemplateRegistryAuthConfig{UserName: &user, Password: &password})
	if err != nil {
		t.Fatal(err)
	}
	user = "mutated"
	source := b
	b, err = b.RunCmd([]string{"id", "pwd"}, "1000")
	if err != nil {
		t.Fatal(err)
	}
	b, err = b.SetUser("1000:2000")
	if err != nil {
		t.Fatal(err)
	}
	b, err = b.SetWorkdir("/work")
	if err != nil {
		t.Fatal(err)
	}
	b, err = b.SetEnvs(map[string]string{"B": "two", "A": ""})
	if err != nil {
		t.Fatal(err)
	}
	b, err = b.SetStartCmd("go run .", "test -e /tmp/ready")
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Steps) != 0 || source.ReadyCommand != nil || source.StartCommand != nil {
		t.Fatal("builder changed its source")
	}
	if !reflect.DeepEqual(b.Steps, []TemplateBuildStep{{Type: "RUN", Args: []string{"id && pwd", "1000"}}, {Type: "USER", Args: []string{"1000:2000"}}, {Type: "WORKDIR", Args: []string{"/work"}}, {Type: "ENV", Args: []string{"A", "", "B", "two"}}}) {
		t.Fatalf("unexpected recipe: %+v", b.Steps)
	}
	req, err := prepareControl("CreateTemplate", CreateTemplateRequest{TeamID: Ptr("team"), Name: "sample", BuildConfig: b}, false)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := previewTemplateBody("CreateTemplate", "team", req.body)
	if err != nil {
		t.Fatal(err)
	}
	box := obj(obj(wire["runtimeConfig"])["sandboxConfig"])
	auth := obj(obj(box["registryConfig"])["authConfig"])
	if auth["userName"] != "local-user" || auth["password"] != password || box["startCommand"] != "go run ." || box["readyCommand"] != "test -e /tmp/ready" {
		t.Fatal("private registry or startup input was lost")
	}
	row := previewTemplateRecord(map[string]any{"templateID": "t", "teamID": "team", "runtimeConfig": wire["runtimeConfig"]})
	public, _ := json.Marshal(row)
	if strings.Contains(string(public), password) || strings.Contains(string(public), "local-user") {
		t.Fatal("private registry credential in output")
	}
}

func TestLocalRecipeInvalidInputsReturnErrors(t *testing.T) {
	if _, e := FromImage(" "); e == nil {
		t.Fatal("accepted blank image")
	}
	if _, e := FromImage("image", CreateTemplateRegistryAuthConfig{UserName: Ptr("reader")}); e == nil {
		t.Fatal("accepted unpaired registry credential")
	}
	b, _ := FromImage("image")
	for _, attempt := range []func() (TemplateBuildConfig, error){
		func() (TemplateBuildConfig, error) { return b.RunCmd([]string{"id", "\x00"}) },
		func() (TemplateBuildConfig, error) { return b.RunCmd(nil) },
		func() (TemplateBuildConfig, error) { return b.RunCmd("echo hi", "root:users") },
		func() (TemplateBuildConfig, error) { return b.SetWorkdir(" ") },
		func() (TemplateBuildConfig, error) { return b.SetUser("0:users") },
		func() (TemplateBuildConfig, error) { return b.SetEnvs(map[string]string{"A": "one\ntwo"}) },
		func() (TemplateBuildConfig, error) { return b.SetEnvs(map[string]string{"a-b": "x"}) },
		func() (TemplateBuildConfig, error) { return b.SetReadyCmd("  ") },
		func() (TemplateBuildConfig, error) { return b.SetStartCmd(strings.Repeat("测", 5462), "true") },
	} {
		c, e := attempt()
		if e == nil || !reflect.DeepEqual(b, c) {
			t.Fatal("invalid helper input accepted or changed the source")
		}
	}
	c, e := b.SetEnvs(nil)
	if e != nil || !reflect.DeepEqual(c, b) {
		t.Fatal("empty environment produced a spurious build step")
	}
}

func TestRegistryCredentialsPreserveWhitespace(t *testing.T) {
	b, err := FromImage("image", CreateTemplateRegistryAuthConfig{UserName: Ptr(" user "), Password: Ptr(" ")})
	if err != nil {
		t.Fatal(err)
	}
	req, err := prepareControl("CreateTemplate", CreateTemplateRequest{TeamID: Ptr("team"), Name: "sample", BuildConfig: b}, false)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := previewTemplateBody("CreateTemplate", "team", req.body)
	if err != nil {
		t.Fatal(err)
	}
	box := obj(obj(wire["runtimeConfig"])["sandboxConfig"])
	auth := obj(obj(box["registryConfig"])["authConfig"])
	if auth["userName"] != " user " || auth["password"] != " " {
		t.Fatal("registry credential changed")
	}
}

func TestRecipeAppendsToBuilderAndFinalizesAnIndependentBranch(t *testing.T) {
	b, err := FromImage("image")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.RunCmd("first"); err != nil || len(b.Steps) != 1 {
		t.Fatalf("original recipe after RunCmd: %+v, %v", b.Steps, err)
	}
	ready, err := b.SetReadyCmd("ready")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.RunCmd("second"); err != nil || len(b.Steps) != 2 || len(ready.Steps) != 1 || b.ReadyCommand != nil {
		t.Fatalf("expected two independent branches after SetReadyCmd: %v %+v %+v", err, b, ready)
	}
	started, err := b.SetStartCmd("start", "ready")
	if err != nil {
		t.Fatal(err)
	}
	for _, final := range []TemplateBuildConfig{ready, started} {
		if _, err := final.RunCmd("late"); err == nil {
			t.Fatal("accepted a build step on a finalized recipe")
		}
		if _, err := final.SetReadyCmd("again"); err == nil {
			t.Fatal("replaced the readiness command on a finalized recipe")
		}
	}
}
