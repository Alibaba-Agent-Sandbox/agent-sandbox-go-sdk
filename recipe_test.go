package sandbox

import (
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
	req, err := prepareControl("CreateTemplate", CreateTemplateRequest{TeamID: "team", Name: "sample", BuildConfig: b}, false)
	if err != nil {
		t.Fatal(err)
	}
	build := obj(req.body["buildConfig"])
	auth := obj(obj(build["registryConfig"])["authConfig"])
	if auth["userName"] != "local-user" || auth["password"] != password || build["startCommand"] != "go run ." || build["readyCommand"] != "test -e /tmp/ready" {
		t.Fatal("private registry or startup input was lost")
	}
}

func TestLocalRecipeShapesAndForwardedValues(t *testing.T) {
	if _, e := FromImage("image", CreateTemplateRegistryAuthConfig{UserName: Ptr("reader")}); e == nil {
		t.Fatal("accepted unpaired registry credential")
	}
	b, _ := FromImage("image")
	if c, e := b.RunCmd(nil); e == nil || !reflect.DeepEqual(b, c) {
		t.Fatal("bad shape accepted")
	}
	c, e := FromImage(" ")
	if e != nil || c.Image != " " {
		t.Fatal("blank image changed")
	}
	c, e = c.RunCmd("echo hi", "root:users")
	if e != nil || c.Steps[0].Args[1] != "root:users" {
		t.Fatal(c, e)
	}
	c, e = c.SetUser("0:users")
	if e != nil || c.Steps[1].Args[0] != "0:users" {
		t.Fatal(c, e)
	}
	c, e = c.SetEnvs(map[string]string{"a-b": "one\ntwo"})
	if e != nil || !reflect.DeepEqual(c.Steps[2].Args, []string{"a-b", "one\ntwo"}) {
		t.Fatal(c, e)
	}
	start := strings.Repeat("测", 5462)
	c, e = c.SetStartCmd(start, WaitForPort(8080))
	if e != nil || *c.StartCommand != start || *c.ReadyCommand != WaitForPort(8080).GetCmd() {
		t.Fatal(e)
	}
	c, e = b.SetEnvs(nil)
	if e != nil || !reflect.DeepEqual(c, b) {
		t.Fatal("empty environment produced a spurious build step")
	}
}
