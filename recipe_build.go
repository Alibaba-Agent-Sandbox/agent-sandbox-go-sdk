package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// RecipeOptions selects the local build context used by COPY and registry files.
type RecipeOptions struct {
	FileContextPath    string
	FileIgnorePatterns []string
}

// RecipeBuilder starts independent build recipes using the same context.
type RecipeBuilder struct {
	options RecipeOptions
	force   bool
}

// NewTemplateRecipe creates a local recipe builder. A nil configuration uses the working directory.
func NewTemplateRecipe(options *RecipeOptions) *RecipeBuilder {
	o := pointerValue(options)
	o.FileIgnorePatterns = slices.Clone(o.FileIgnorePatterns)
	return &RecipeBuilder{options: o}
}

type buildRecipeState struct {
	options   RecipeOptions
	source    *string
	registry  *recipeRegistry
	forceBase bool
	forceFrom *int
	copies    map[int]RecipeCopyOptions
}

// SkipCache forces the base and subsequent steps of this builder's recipes.
func (r *RecipeBuilder) SkipCache() *RecipeBuilder { r.force = true; return r }

func (r *RecipeBuilder) init(b TemplateBuildConfig, err error) (TemplateBuildConfig, error) {
	if err != nil {
		return b, err
	}
	b.recipe = &buildRecipeState{options: r.options, forceBase: r.force}
	if r.force {
		b.recipe.forceFrom = Ptr(0)
	}
	return b, nil
}

// FromImage selects an image and optionally supplies private registry credentials.
func (r *RecipeBuilder) FromImage(image string, auth ...CreateTemplateRegistryAuthConfig) (TemplateBuildConfig, error) {
	return r.init(FromImage(image, auth...))
}

func (r *RecipeBuilder) FromDebianImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromDebianImage(variant...))
}
func (r *RecipeBuilder) FromUbuntuImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromUbuntuImage(variant...))
}
func (r *RecipeBuilder) FromFedoraImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromFedoraImage(variant...))
}
func (r *RecipeBuilder) FromAlpineImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromAlpineImage(variant...))
}
func (r *RecipeBuilder) FromArchImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromArchImage(variant...))
}
func (r *RecipeBuilder) FromNodeImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromNodeImage(variant...))
}
func (r *RecipeBuilder) FromBunImage(variant ...string) (TemplateBuildConfig, error) {
	return r.init(FromBunImage(variant...))
}
func (r *RecipeBuilder) FromPythonImage(version ...string) (TemplateBuildConfig, error) {
	return r.init(FromPythonImage(version...))
}
func (r *RecipeBuilder) FromBaseImage() (TemplateBuildConfig, error) {
	return r.init(FromBaseImage())
}

// FromTemplate starts a build using an existing template ID or alias.
func (r *RecipeBuilder) FromTemplate(template string) (TemplateBuildConfig, error) {
	b, err := r.init(TemplateBuildConfig{}, nil)
	b.recipe.source = Ptr(template)
	return b, err
}

func FromTemplate(template string) (TemplateBuildConfig, error) {
	return NewTemplateRecipe(nil).FromTemplate(template)
}

// FromAWSRegistry specifies the ECR image and registry authentication for a build.
func (r *RecipeBuilder) FromAWSRegistry(image, accessKeyID, secretAccessKey, region string) (TemplateBuildConfig, error) {
	b, err := r.init(TemplateBuildConfig{Image: image}, nil)
	b.recipe.registry = &recipeRegistry{Type: "aws", AWSAccessKeyID: &accessKeyID, AWSSecretAccessKey: &secretAccessKey, AWSRegion: &region}
	return b, err
}

func FromAWSRegistry(image, accessKeyID, secretAccessKey, region string) (TemplateBuildConfig, error) {
	return NewTemplateRecipe(nil).FromAWSRegistry(image, accessKeyID, secretAccessKey, region)
}

// FromGCPRegistry accepts a service-account object or a path containing its JSON.
func (r *RecipeBuilder) FromGCPRegistry(image string, serviceAccountJSON any) (TemplateBuildConfig, error) {
	var data []byte
	var err error
	switch v := serviceAccountJSON.(type) {
	case string:
		path := v
		if !filepath.IsAbs(path) {
			path = filepath.Join(r.options.FileContextPath, path)
		}
		data, err = os.ReadFile(path)
	case map[string]any, map[string]string:
		data, err = json.Marshal(v)
	default:
		err = errors.New("sandbox: service account must be a JSON object or path")
	}
	if err != nil {
		return TemplateBuildConfig{}, err
	}
	b, err := r.init(TemplateBuildConfig{Image: image}, nil)
	b.recipe.registry = &recipeRegistry{Type: "gcp", ServiceAccountJSON: Ptr(string(data))}
	return b, err
}

func FromGCPRegistry(image string, serviceAccountJSON any) (TemplateBuildConfig, error) {
	return NewTemplateRecipe(nil).FromGCPRegistry(image, serviceAccountJSON)
}

// SkipCache forces subsequent instructions. Earlier steps keep their cache policy.
func (b *TemplateBuildConfig) SkipCache() (TemplateBuildConfig, error) {
	if b.recipeFinal {
		return *b, errors.New("sandbox: the template recipe is already finalized")
	}
	state := pointerValue(b.recipe)
	if state.forceFrom == nil {
		state.forceFrom = Ptr(len(b.Steps))
	}
	b.recipe = &state
	return *b, nil
}

type RecipeCopyOptions struct {
	ForceUpload     *bool
	User            string
	Mode            *int
	ResolveSymlinks *bool
	Gzip            *bool
}

type RecipeCopyItem struct {
	Src  any // A string or []string relative to FileContextPath.
	Dest string
	RecipeCopyOptions
}

// CopyFiles appends one COPY instruction per local source. Archives are prepared when the build requests them.
func (b *TemplateBuildConfig) CopyFiles(src any, dest string, options ...RecipeCopyOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(options)
	if err != nil {
		return *b, err
	}
	paths, err := recipeStrings(src)
	if err != nil || src == nil {
		return *b, errors.New("sandbox: COPY source must be a string or []string")
	}
	mode := ""
	if o.Mode != nil && *o.Mode != 0 {
		mode = fmt.Sprintf("%04o", *o.Mode)
	}
	for _, path := range paths {
		if !filepath.IsLocal(path) && path != "" {
			return *b, fmt.Errorf("sandbox: COPY source must be relative to the build context: %q", path)
		}
		index := len(b.Steps)
		if _, err := b.step("COPY", path, dest, o.User, mode); err != nil {
			return *b, err
		}
		state := pointerValue(b.recipe)
		state.copies = maps.Clone(state.copies)
		if state.copies == nil {
			state.copies = map[int]RecipeCopyOptions{}
		}
		state.copies[index] = o
		b.recipe = &state
	}
	return *b, nil
}

// CopyItems appends all supplied file specifications in order.
func (b *TemplateBuildConfig) CopyItems(items []RecipeCopyItem) (TemplateBuildConfig, error) {
	for _, item := range items {
		if _, err := b.CopyFiles(item.Src, item.Dest, item.RecipeCopyOptions); err != nil {
			return *b, err
		}
	}
	return *b, nil
}

// AddMCPServer appends the gateway installation step to an mcp-gateway template recipe.
func (b *TemplateBuildConfig) AddMCPServer(servers any) (TemplateBuildConfig, error) {
	if b.recipe == nil || pointerValue(b.recipe.source) != "mcp-gateway" {
		return *b, errors.New("sandbox: MCP servers require the mcp-gateway source template")
	}
	list, err := recipeStrings(servers)
	if err != nil || servers == nil {
		return *b, errors.New("sandbox: expected a server name or []string")
	}
	return b.RunCmd("mcp-gateway pull "+strings.Join(list, " "), "root")
}

// BetaDevContainerPrebuild adds a prebuild command to a devcontainer template recipe.
func (b *TemplateBuildConfig) BetaDevContainerPrebuild(directory string) (TemplateBuildConfig, error) {
	if b.recipe == nil || pointerValue(b.recipe.source) != "devcontainer" {
		return *b, errors.New("sandbox: devcontainers require the devcontainer source template")
	}
	return b.RunCmd("devcontainer build --workspace-folder "+quoteShellWord(directory), "root")
}

// BetaSetDevContainerStart sets the devcontainer start and readiness commands.
func (b TemplateBuildConfig) BetaSetDevContainerStart(directory string) (TemplateBuildConfig, error) {
	if b.recipe == nil || pointerValue(b.recipe.source) != "devcontainer" {
		return b, errors.New("sandbox: devcontainers require the devcontainer source template")
	}
	dir := quoteShellWord(directory)
	return b.SetStartCmd("sudo devcontainer up --workspace-folder "+dir+" && sudo /prepare-exec.sh "+dir+" | sudo tee /devcontainer.sh > /dev/null && sudo chmod +x /devcontainer.sh && sudo touch /devcontainer.up", WaitForFile("/devcontainer.up"))
}
