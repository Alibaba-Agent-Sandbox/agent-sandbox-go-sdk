package sandbox

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/moby/buildkit/frontend/dockerfile/parser"
	"github.com/moby/buildkit/frontend/dockerfile/shell"
)

// FromDockerfile reads a local file or parses inline Dockerfile contents.
func FromDockerfile(contentOrPath string) (TemplateBuildConfig, error) {
	return NewTemplateRecipe(nil).FromDockerfile(contentOrPath)
}

// FromDockerfile translates a single-stage Dockerfile into build recipe instructions.
func (r *RecipeBuilder) FromDockerfile(contentOrPath string) (TemplateBuildConfig, error) {
	contents := contentOrPath
	if info, err := os.Stat(contentOrPath); err == nil && info.Mode().IsRegular() {
		data, err := os.ReadFile(contentOrPath)
		if err != nil {
			return TemplateBuildConfig{}, err
		}
		contents = string(data)
	}
	docker, err := parser.Parse(strings.NewReader(contents))
	if err != nil {
		return TemplateBuildConfig{}, err
	}
	var image string
	for _, node := range docker.AST.Children {
		if strings.EqualFold(node.Value, "FROM") {
			if image != "" {
				return TemplateBuildConfig{}, errors.New("sandbox: multi-stage Dockerfiles are not supported")
			}
			if node.Next == nil || node.Next.Value == "" {
				return TemplateBuildConfig{}, errors.New("sandbox: FROM requires a base image")
			}
			image = node.Next.Value
		}
	}
	if image == "" {
		return TemplateBuildConfig{}, errors.New("sandbox: Dockerfile requires a FROM instruction")
	}
	b, err := r.FromImage(image)
	if err != nil {
		return b, err
	}
	_, _ = b.SetUser("root")
	_, _ = b.SetWorkdir("/")
	userSet, workdirSet := false, false
	for _, node := range docker.AST.Children {
		kind := strings.ToUpper(node.Value)
		raw := strings.TrimSpace(node.Original[len(node.Value):])
		switch kind {
		case "FROM":
		case "RUN":
			_, err = b.RunCmd(raw)
		case "USER":
			_, err = b.SetUser(raw)
			userSet = true
		case "WORKDIR":
			_, err = b.SetWorkdir(raw)
			workdirSet = true
		case "ENV":
			var args []string
			for pair := node.Next; pair != nil && pair.Next != nil && pair.Next.Next != nil; pair = pair.Next.Next.Next {
				args = append(args, pair.Value, strings.Trim(pair.Next.Value, "'\""))
			}
			if len(args) > 0 {
				_, err = b.step("ENV", args...)
			}
		case "ARG":
			key, value, _ := strings.Cut(raw, "=")
			_, err = b.step("ENV", key, strings.Trim(value, "'\""))
		case "CMD", "ENTRYPOINT":
			if node.Attributes["json"] {
				var args []string
				for arg := node.Next; arg != nil; arg = arg.Next {
					args = append(args, arg.Value)
				}
				raw = strings.Join(args, " ")
			}
			b.StartCommand, b.ReadyCommand = Ptr(raw), Ptr("sleep 20")
		case "COPY", "ADD":
			lex := shell.NewLex(docker.EscapeToken)
			lex.SkipUnsetEnv = true
			words, e := lex.ProcessWords(raw, shell.EnvsFromSlice(nil))
			if e != nil {
				return b, e
			}
			opts := RecipeCopyOptions{}
			var paths []string
			for _, word := range words {
				if value, ok := strings.CutPrefix(word, "--chown="); ok {
					opts.User = value
				} else if !strings.HasPrefix(word, "--") {
					paths = append(paths, word)
				}
			}
			if len(paths) >= 2 {
				_, err = b.CopyFiles(paths[:len(paths)-1], paths[len(paths)-1], opts)
			}
		default:
			fmt.Fprintf(os.Stdout, "Unsupported instruction: %s\n", kind)
		}
		if err != nil {
			return b, err
		}
	}
	if !userSet {
		_, _ = b.SetUser("user")
	}
	if !workdirSet {
		_, _ = b.SetWorkdir("/home/user")
	}
	return b, nil
}
