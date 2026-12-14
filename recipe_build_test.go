package sandbox

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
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

func TestCopyRecipePreservesZeroMode(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("content"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := NewTemplateRecipe(&RecipeOptions{FileContextPath: dir}).FromImage("custom")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.CopyFiles("a", "/app"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CopyFiles([]string{"a", "b"}, "/app", RecipeCopyOptions{Mode: Ptr(0)}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.CopyItems([]RecipeCopyItem{
		{Src: "a", Dest: "/app", RecipeCopyOptions: RecipeCopyOptions{Mode: Ptr(0640)}},
		{Src: "a", Dest: "/app", RecipeCopyOptions: RecipeCopyOptions{Mode: Ptr(0), User: "app"}},
		{Src: "a", Dest: "/app"},
	}); err != nil {
		t.Fatal(err)
	}
	raw, err := b.ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	var recipe portableRecipe
	if err := json.Unmarshal([]byte(raw), &recipe); err != nil {
		t.Fatal(err)
	}
	var args [][]string
	for _, step := range recipe.Steps {
		args = append(args, step.Args)
	}
	want := [][]string{
		{"a", "/app", "", ""}, {"a", "/app", "", "0000"}, {"b", "/app", "", "0000"},
		{"a", "/app", "", "0640"}, {"a", "/app", "app", "0000"}, {"a", "/app", "", ""},
	}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("COPY args = %#v, want %#v", args, want)
	}
	if hash := recipe.Steps[0].FilesHash; hash == "" || hash != recipe.Steps[1].FilesHash || hash != recipe.Steps[4].FilesHash {
		t.Fatal("changing COPY permissions changed the source file hash")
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
	input := "FROM alpine:3 AS builder\nARG BIN=app\nENV Z=2 A=1\nRUN echo \"ok\"\nCMD [\"sleep\",\"5\"]"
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

func TestCopySymlinkTargetsAndArchive(t *testing.T) {
	dir := t.TempDir()
	contextDir := filepath.Join(dir, "context")
	for path, contents := range map[string]string{
		"context/inside": "same-workspace", "assets/logo": "asset", "assets/sub/config": "conf",
	} {
		name := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{"in-link": "inside", "asset-link": "../assets/logo", "sub-link": "../assets/sub", "dangling": "missing"}
	for name, target := range links {
		if err := os.Symlink(target, filepath.Join(contextDir, name)); err != nil {
			t.Fatal(err)
		}
	}
	builder := NewTemplateRecipe(&RecipeOptions{FileContextPath: contextDir})
	prepare := func(name string, follow *bool) ([]recipeBuildUpload, error) {
		recipe, err := builder.FromImage("base")
		if err != nil {
			return nil, err
		}
		if _, err = recipe.CopyFiles(name, "/app", RecipeCopyOptions{ResolveSymlinks: follow, Gzip: Ptr(false)}); err != nil {
			return nil, err
		}
		_, uploads, err := recipe.prepareBuildRecipe()
		return uploads, err
	}
	for _, follow := range []*bool{nil, Ptr(false), Ptr(true)} {
		for name, target := range links {
			uploads, err := prepare(name, follow)
			if err != nil || len(uploads) != 1 {
				t.Fatal(name, err)
			}
			a, _, err := uploads[0].archive()
			if pointerValue(follow) && name == "dangling" {
				if !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("dangling link should fail when creating its archive: %v", err)
				}
				continue
			}
			if err != nil {
				t.Fatal(name, err)
			}
			got := map[string]string{}
			reader := tar.NewReader(a)
			for {
				header, err := reader.Next()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				switch header.Typeflag {
				case tar.TypeDir:
					got[header.Name] = "directory"
				case tar.TypeSymlink:
					got[header.Name] = "link=" + header.Linkname
				case tar.TypeReg:
					data, err := io.ReadAll(reader)
					if err != nil {
						t.Fatal(err)
					}
					got[header.Name] = string(data)
				}
			}
			if err = a.Close(); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{name: "link=" + target}
			if pointerValue(follow) {
				want[name] = map[string]string{"in-link": "same-workspace", "asset-link": "asset", "sub-link": "directory"}[name]
			}
			if name == "sub-link" {
				want["sub-link/config"] = "conf"
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("COPY %s, resolve=%v got %v, want %v", name, pointerValue(follow), got, want)
			}
		}
	}
	logo := filepath.Join(dir, "assets", "logo")
	if err := os.Chmod(logo, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(logo); errors.Is(err, os.ErrPermission) {
		if _, err := prepare("asset-link", Ptr(true)); !errors.Is(err, os.ErrPermission) {
			t.Fatalf("expected the file read error, got %v", err)
		}
	}
}

func TestRecipeToolsKeepCustomSources(t *testing.T) {
	image, err := FromImage("custom")
	if err != nil {
		t.Fatal(err)
	}
	template, err := NewTemplateRecipe(nil).FromTemplate("custom")
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range []TemplateBuildConfig{image, template} {
		servers := []string{"first", "second server"}
		if _, err := b.AddMCPServer(servers); err != nil {
			t.Fatal(err)
		}
		if _, err := b.BetaDevContainerPrebuild("/app x"); err != nil {
			t.Fatal(err)
		}
		final, err := b.BetaSetDevContainerStart("/app x")
		if err != nil {
			t.Fatal(err)
		}
		j, err := final.portableRecipe()
		if err != nil || pointerValue(j.Image)+pointerValue(j.Template) != "custom" ||
			len(j.Steps) != 2 || !reflect.DeepEqual(j.Steps[0].Args, []string{"mcp-gateway pull first 'second server'", "root"}) ||
			!reflect.DeepEqual(j.Steps[1].Args, []string{"devcontainer build --workspace-folder '/app x'", "root"}) ||
			!strings.Contains(pointerValue(j.Start), "sudo /prepare-exec.sh '/app x'") ||
			pointerValue(j.Ready) != "[ -f /devcontainer.up ]" || servers[1] != "second server" {
			t.Fatal(j, err)
		}
	}
}
