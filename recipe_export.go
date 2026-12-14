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
	Type        string   `json:"type"`
	Args        []string `json:"args,omitzero"`
	Force       bool     `json:"force"`
	FilesHash   string   `json:"filesHash,omitempty"`
	ForceUpload *bool    `json:"forceUpload,omitempty"`
}
type recipeRegistry struct {
	Type               string  `json:"type"`
	Username           *string `json:"username,omitempty"`
	Password           *string `json:"password,omitempty"`
	AWSAccessKeyID     *string `json:"awsAccessKeyId,omitempty"`
	AWSSecretAccessKey *string `json:"awsSecretAccessKey,omitempty"`
	AWSRegion          *string `json:"awsRegion,omitempty"`
	ServiceAccountJSON *string `json:"serviceAccountJson,omitempty"`
}
type portableRecipe struct {
	Steps    []recipeInstruction `json:"steps"`
	Force    bool                `json:"force"`
	Image    *string             `json:"fromImage,omitempty"`
	Template *string             `json:"fromTemplate,omitempty"`
	Registry *recipeRegistry     `json:"fromImageRegistry,omitempty"`
	Start    *string             `json:"startCmd,omitempty"`
	Ready    *string             `json:"readyCmd,omitempty"`
}

func (b TemplateBuildConfig) recipeInstructions() (portableRecipe, error) {
	var recipe portableRecipe
	if b.Image != "" || b.imagePresent || (b.recipe != nil && b.recipe.registry != nil) {
		recipe.Image = &b.Image
	} else if b.recipe == nil || b.recipe.source == nil {
		return recipe, errors.New("sandbox: a recipe export requires a source image")
	}
	// A native build option has no portable recipe representation.
	remainder := b
	remainder.Image, remainder.Steps, remainder.RegistryConfig, remainder.StartCommand, remainder.ReadyCommand = "", nil, nil, nil, nil
	remainder.imagePresent, remainder.explicitEmpty, remainder.recipeFinal = false, false, false
	remainder.recipe = nil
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
		recipe.Registry = &recipeRegistry{Type: "registry", Username: a.UserName, Password: a.Password}
	}
	if state := b.recipe; state != nil {
		recipe.Template, recipe.Force = state.source, state.forceBase
		if state.registry != nil {
			recipe.Registry = state.registry
		}
	}
	recipe.Start, recipe.Ready = b.StartCommand, b.ReadyCommand
	recipe.Steps = make([]recipeInstruction, 0, len(b.Steps))
	for index, step := range b.Steps {
		if step.Type == nil {
			return recipe, errors.New("sandbox: a recipe step requires a type")
		}
		if *step.Type == "COPY" && (b.recipe == nil || len(step.Args) != 4) {
			return recipe, errors.New("sandbox: use CopyFiles or CopyItems to include local files in a recipe")
		}
		inst := recipeInstruction{Type: *step.Type, Args: step.Args}
		if state := b.recipe; state != nil {
			inst.Force = state.forceFrom != nil && index >= *state.forceFrom
			if copy, ok := state.copies[index]; ok {
				inst.ForceUpload = copy.ForceUpload
				inst.Force = inst.Force || pointerValue(copy.ForceUpload)
			}
		}
		recipe.Steps = append(recipe.Steps, inst)
	}
	return recipe, nil
}

func (b TemplateBuildConfig) portableRecipe() (portableRecipe, error) {
	recipe, _, err := b.prepareBuildRecipe()
	return recipe, err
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
	recipe, err := b.recipeInstructions()
	if err != nil {
		return "", err
	}
	if recipe.Template != nil {
		return "", errors.New("sandbox: cannot convert a recipe based on another template to a Dockerfile")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "FROM %s\n", *recipe.Image)
	for _, step := range recipe.Steps {
		args := step.Args
		switch step.Type {
		case "RUN":
			if len(args) < 1 || len(args) > 2 {
				return "", errors.New("sandbox: Dockerfile RUN expects a command and an optional user")
			}
			args = args[:1]
		case "COPY":
			args = args[:2]
		case "ENV":
			if len(args)%2 != 0 {
				return "", errors.New("sandbox: Dockerfile ENV requires key-value pairs")
			}
			pairs := make([]string, 0, len(args)/2)
			for i := 0; i < len(args); i += 2 {
				pair := args[i] + "=" + args[i+1]
				if strings.ContainsAny(pair, "\r\n\x00") {
					return "", errors.New("sandbox: Dockerfile ENV cannot encode a line break or NUL")
				}
				pairs = append(pairs, pair)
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
