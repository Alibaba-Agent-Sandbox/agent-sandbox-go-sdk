package sandbox

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCopyRecipeBytesAndCacheIdentity(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.bin"), []byte{'A', 0, 'B'}, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "app.bin"), 0644); err != nil {
		t.Fatal(err)
	}
	r := NewTemplateRecipe(&RecipeOptions{FileContextPath: dir})
	b, err := r.FromTemplate("devcontainer")
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.SkipCache()
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.CopyItems([]RecipeCopyItem{{Src: "app.bin", Dest: "/app", RecipeCopyOptions: RecipeCopyOptions{User: "app", Mode: Ptr(0750), ForceUpload: Ptr(true), Gzip: Ptr(false), ResolveSymlinks: Ptr(true)}}})
	if err != nil {
		t.Fatal(err)
	}
	recipe, uploads, err := b.prepareBuildRecipe()
	if err != nil {
		t.Fatal(err)
	}
	step := recipe.Steps[0]
	// From e2b 2.51.0 Template.to_json for the same regular file, bytes and mode.
	const expected = "64d2d31dff5ab8e1e75fed6afc1c30b51141a43107c1e2a3f584b499685bf8d4"
	if pointerValue(recipe.Template) != "devcontainer" || recipe.Force || !step.Force || !pointerValue(step.ForceUpload) || step.FilesHash != expected || len(uploads) != 1 || !reflect.DeepEqual(step.Args, []string{"app.bin", "/app", "app", "0750"}) {
		t.Fatal(recipe, uploads)
	}
	archive, size, err := uploads[0].archive()
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	tr := tar.NewReader(archive)
	header, err := tr.Next()
	if err != nil || size < 1024 || header.Name != "app.bin" {
		t.Fatal(header, size, err)
	}
	data, err := io.ReadAll(tr)
	if err != nil || string(data) != "A\x00B" {
		t.Fatal(data, err)
	}
	if _, err := json.Marshal(b); err == nil {
		t.Fatal("V3-only recipe silently projected to POP")
	}
	if err := os.WriteFile(filepath.Join(dir, "app.bin"), []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	if a, _, err := uploads[0].archive(); err == nil {
		a.Close()
		t.Fatal("changed bytes used the old file hash")
	}
}

func TestBuildRecipeFilesAndSources(t *testing.T) {
	dir := t.TempDir()
	for file, contents := range map[string]string{"src/a/data.txt": "payload", "src/a/hidden.skip": "ignore", "src/b.txt": "ignore", ".dockerignore": "src/b.txt\n", "account.json": "{\"project_id\":\"fixture\"}\n"} {
		dst := filepath.Join(dir, file)
		if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	r := NewTemplateRecipe(&RecipeOptions{FileContextPath: dir, FileIgnorePatterns: []string{"**/*.skip"}})
	b, err := r.FromImage("base")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.CopyFiles([]string{"src"}, "/dest"); err != nil {
		t.Fatal(err)
	}
	recipe, uploads, err := b.prepareBuildRecipe()
	if err != nil || len(recipe.Steps) != 1 || uploads[0].Force {
		t.Fatal(recipe, err)
	}
	a, _, err := uploads[0].archive()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	gz, err := gzip.NewReader(a)
	if err != nil {
		t.Fatal(err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var names []string
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, h.Name)
	}
	if !reflect.DeepEqual(names, []string{"src", "src/a", "src/a/data.txt"}) {
		t.Fatal(names)
	}
	file, err := r.FromGCPRegistry("image", "account.json")
	if err != nil {
		t.Fatal(err)
	}
	j, err := file.portableRecipe()
	if err != nil || pointerValue(j.Registry.ServiceAccountJSON) != "{\"project_id\":\"fixture\"}\n" {
		t.Fatal(j, err)
	}
	aws, err := r.SkipCache().FromAWSRegistry("image", "id", "test-key", "region")
	if err != nil {
		t.Fatal(err)
	}
	j, err = aws.portableRecipe()
	if err != nil || !j.Force || pointerValue(j.Registry.AWSRegion) != "region" {
		t.Fatal(j, err)
	}
	mcp, _ := r.FromTemplate("mcp-gateway")
	if _, err = mcp.AddMCPServer([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	if _, err = mcp.BetaDevContainerPrebuild("/app"); err == nil {
		t.Fatal("unexpected source template accepted")
	}
	j, err = mcp.portableRecipe()
	if err != nil || !reflect.DeepEqual(j.Steps[0].Args, []string{"mcp-gateway pull a b", "root"}) || !j.Steps[0].Force {
		t.Fatal(j, err)
	}
	dev, _ := r.FromTemplate("devcontainer")
	if _, err = dev.BetaDevContainerPrebuild("/app x"); err != nil {
		t.Fatal(err)
	}
	final, err := dev.BetaSetDevContainerStart("/app x")
	if err != nil || pointerValue(final.ReadyCommand) != "[ -f /devcontainer.up ]" || !strings.Contains(pointerValue(final.StartCommand), "'/app x'") {
		t.Fatal(final, err)
	}
	if _, err = final.ToDockerfile(); err == nil {
		t.Fatal("invented an image for a template source")
	}
	input := "FROM alpine:3\nARG BIN=app\nENV Z=2 A=1\nRUN echo \"ok\"\nCMD [\"sleep\",\"5\"]"
	docker, err := FromDockerfile(input)
	if err != nil {
		t.Fatal(err)
	}
	exported, err := docker.ToDockerfile()
	if err != nil || exported != "FROM alpine:3\nUSER root\nWORKDIR /\nENV BIN=app\nENV Z=2 A=1\nRUN echo \"ok\"\nUSER user\nWORKDIR /home/user\nENTRYPOINT sleep 5\n" {
		t.Fatal(exported, err)
	}
	if _, err = FromDockerfile("FROM base\nFROM other"); err == nil {
		t.Fatal("multi-stage recipe accepted")
	}
}
