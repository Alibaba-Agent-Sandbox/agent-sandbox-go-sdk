package sandbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf16"
)

type recipeInstruction struct {
	Type  string   `json:"type"`
	Args  []string `json:"args"`
	Force bool     `json:"force"`
}
type recipeRegistry struct {
	Type     string `json:"type"`
	Username string `json:"username"`
	Password string `json:"password"`
}
type portableRecipe struct {
	Steps    []recipeInstruction `json:"steps"`
	Force    bool                `json:"force"`
	Image    string              `json:"fromImage"`
	Registry *recipeRegistry     `json:"fromImageRegistry,omitempty"`
	Start    *string             `json:"startCmd,omitempty"`
	Ready    *string             `json:"readyCmd,omitempty"`
}

func (b TemplateBuildConfig) portableRecipe() (portableRecipe, error) {
	var recipe portableRecipe
	if b.Image == "" {
		return recipe, errors.New("sandbox: a recipe export requires a source image")
	}
	// A native build option has no portable recipe representation.
	remainder := b
	remainder.Image, remainder.Steps, remainder.RegistryConfig, remainder.StartCommand, remainder.ReadyCommand = "", nil, nil, nil, nil
	remainder.imagePresent, remainder.explicitEmpty, remainder.recipeFinal = false, false, false
	if !reflect.ValueOf(remainder).IsZero() {
		return recipe, errors.New("sandbox: the recipe contains native build options")
	}
	if registry := b.RegistryConfig; registry != nil {
		if registry.CertConfig != nil || registry.AuthConfig == nil {
			return recipe, errors.New("sandbox: registry settings cannot be represented in a portable recipe")
		}
		a := registry.AuthConfig
		if a.Password == nil || a.UserName == nil {
			return recipe, errors.New("sandbox: the recipe registry requires a username and a password")
		}
		recipe.Registry = &recipeRegistry{"registry", *a.UserName, *a.Password}
	}
	recipe.Image, recipe.Start, recipe.Ready = b.Image, b.StartCommand, b.ReadyCommand
	recipe.Steps = make([]recipeInstruction, 0, len(b.Steps))
	for _, step := range b.Steps {
		size := len(step.Args)
		valid := false
		switch step.Type {
		case "ENV":
			valid = size > 0 && size%2 == 0
		case "RUN":
			valid = size == 1 || size == 2
		case "WORKDIR", "USER":
			valid = size == 1
		}
		if !valid {
			return recipe, errors.New("sandbox: recipe steps require RUN, ENV, USER or WORKDIR with their arguments")
		}
		recipe.Steps = append(recipe.Steps, recipeInstruction{Type: step.Type, Args: step.Args})
	}
	return recipe, nil
}

// ToJSON renders an E2B image recipe. The output contains plain registry
// credentials when a username and password were supplied to FromImage.
func (b TemplateBuildConfig) ToJSON() (string, error) {
	recipe, err := b.portableRecipe()
	if err != nil {
		return "", err
	}
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err = encoder.Encode(recipe); err != nil {
		return "", err
	}
	// Python's json.dumps uses ASCII escapes, including UTF-16 surrogate pairs.
	var out strings.Builder
	for _, letter := range strings.TrimSuffix(raw.String(), "\n") {
		switch {
		case letter < 0x7f:
			out.WriteRune(letter)
		case letter <= 0xffff:
			fmt.Fprintf(&out, "\\u%04x", letter)
		default:
			hi, lo := utf16.EncodeRune(letter)
			fmt.Fprintf(&out, "\\u%04x\\u%04x", hi, lo)
		}
	}
	return out.String(), nil
}

// ToDockerfile renders the Dockerfile text of an E2B image recipe.
func (b TemplateBuildConfig) ToDockerfile() (string, error) {
	recipe, err := b.portableRecipe()
	if err != nil {
		return "", err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "FROM %s\n", recipe.Image)
	for _, step := range recipe.Steps {
		args := step.Args
		switch step.Type {
		case "RUN":
			args = args[:1]
		case "ENV":
			pairs := make([]string, 0, len(args)/2)
			for i := 0; i < len(args); i += 2 {
				pairs = append(pairs, args[i]+"="+args[i+1])
			}
			args = pairs
		}
		fmt.Fprintf(&out, "%s %s\n", step.Type, strings.Join(args, " "))
	}
	if recipe.Start != nil && *recipe.Start != "" {
		fmt.Fprintf(&out, "ENTRYPOINT %s\n", *recipe.Start)
	}
	return out.String(), nil
}
