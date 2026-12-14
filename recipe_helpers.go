package sandbox

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Helpers with a string option use the zero value to inherit the image user.
// A caller passing a second argument to RunCmd supplied it explicitly.
func (b TemplateBuildConfig) runWithOptionalUser(command, user string) (TemplateBuildConfig, error) {
	if user == "" {
		return b.RunCmd(command)
	}
	return b.RunCmd(command, user)
}

func oneRecipeOption[T any](options []T) (T, error) {
	var zero T
	switch len(options) {
	case 0:
		return zero, nil
	case 1:
		return options[0], nil
	default:
		return zero, errors.New("sandbox: at most one recipe option is accepted")
	}
}

func namedRecipeImage(repository, defaultTag string, tag []string) (TemplateBuildConfig, error) {
	if len(tag) > 1 {
		return TemplateBuildConfig{}, errors.New("sandbox: an image accepts at most one tag")
	}
	if len(tag) == 1 {
		defaultTag = tag[0]
	}
	return FromImage(repository + ":" + defaultTag)
}

// FromDebianImage starts a Debian recipe with stable as the default tag.
func FromDebianImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("debian", "stable", variant)
}

// FromUbuntuImage starts an Ubuntu recipe with latest as the default tag.
func FromUbuntuImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("ubuntu", "latest", variant)
}

// FromFedoraImage starts a Fedora recipe with 44 as the default tag.
func FromFedoraImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("fedora", "44", variant)
}

// FromAlpineImage starts an Alpine recipe with 3.24 as the default tag.
func FromAlpineImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("alpine", "3.24", variant)
}

// FromArchImage starts an Arch Linux recipe with latest as the default tag.
func FromArchImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("archlinux", "latest", variant)
}

// FromPythonImage starts a Python recipe with 3 as the default tag.
func FromPythonImage(version ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("python", "3", version)
}

// FromNodeImage starts a Node.js recipe with lts as the default tag.
func FromNodeImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("node", "lts", variant)
}

// FromBunImage starts a Bun recipe with latest as the default tag.
func FromBunImage(variant ...string) (TemplateBuildConfig, error) {
	return namedRecipeImage("oven/bun", "latest", variant)
}

// FromBaseImage starts a recipe from the upstream e2bdev/base image.
func FromBaseImage() (TemplateBuildConfig, error) { return FromImage("e2bdev/base") }

// RecipeRemoveOptions selects rm flags and the user for the build step.
type RecipeRemoveOptions struct {
	Force, Recursive bool
	User             string
}

// RecipeForceOptions selects the force flag and user for a rename or symbolic link.
type RecipeForceOptions struct {
	Force bool
	User  string
}

// RecipeDirectoryOptions selects the directory's Unix mode and the user for mkdir.
type RecipeDirectoryOptions struct {
	Mode int
	User string
}

// PipInstallOptions selects packages and the pip install scope. Global defaults to true.
type PipInstallOptions struct {
	Packages any
	Global   *bool
}

// PackageInstallOptions selects packages and flags for npm and bun.
type PackageInstallOptions struct {
	Packages    any
	Global, Dev bool
}

// APTInstallOptions selects the apt-get install flags.
type APTInstallOptions struct{ NoInstallRecommends, FixMissing bool }

// RecipeGitCloneOptions selects the target directory, branch, depth and build user.
type RecipeGitCloneOptions struct {
	Path, Branch string
	Depth        int
	User         string
}

func recipeStrings(value any) ([]string, error) {
	switch v := value.(type) {
	case nil:
		return nil, nil
	case string:
		return []string{v}, nil
	case []string:
		return v, nil
	default:
		return nil, errors.New("sandbox: expected a string or []string")
	}
}

func recipePaths(path any) ([]string, error) {
	paths, err := recipeStrings(path)
	if err != nil {
		return nil, err
	}
	if path == nil {
		return nil, errors.New("sandbox: expected a path or []string")
	}
	words := make([]string, len(paths))
	for i, p := range paths {
		words[i] = quoteShellWord(p)
	}
	return words, nil
}

// Remove appends an rm step for a path or a slice of paths in the image.
func (b TemplateBuildConfig) Remove(path any, opts ...RecipeRemoveOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	words, err := recipePaths(path)
	if err != nil {
		return b, err
	}
	args := []string{"rm"}
	if o.Recursive {
		args = append(args, "-r")
	}
	if o.Force {
		args = append(args, "-f")
	}
	return b.runWithOptionalUser(strings.Join(append(args, words...), " "), o.User)
}

// Rename appends an mv step inside the image.
func (b TemplateBuildConfig) Rename(src, dest string, opts ...RecipeForceOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	args := []string{"mv", quoteShellWord(src), quoteShellWord(dest)}
	if o.Force {
		args = append(args, "-f")
	}
	return b.runWithOptionalUser(strings.Join(args, " "), o.User)
}

// MakeDir appends a mkdir -p step for one or more paths.
func (b TemplateBuildConfig) MakeDir(path any, opts ...RecipeDirectoryOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	paths, err := recipePaths(path)
	if err != nil {
		return b, err
	}
	args := []string{"mkdir", "-p"}
	if o.Mode != 0 {
		args = append(args, "-m", fmt.Sprintf("%04o", o.Mode))
	}
	return b.runWithOptionalUser(strings.Join(append(args, paths...), " "), o.User)
}

// MakeSymlink appends a symbolic link creation step inside the image.
func (b TemplateBuildConfig) MakeSymlink(src, dest string, opts ...RecipeForceOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	args := []string{"ln", "-s"}
	if o.Force {
		args = append(args, "-f")
	}
	args = append(args, quoteShellWord(src), quoteShellWord(dest))
	return b.runWithOptionalUser(strings.Join(args, " "), o.User)
}

// PipInstall installs supplied packages, or the current directory when omitted.
func (b TemplateBuildConfig) PipInstall(opts ...PipInstallOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	packages, err := recipeStrings(o.Packages)
	if err != nil {
		return b, err
	}
	args := []string{"pip", "install"}
	user := "root"
	if o.Global != nil && !*o.Global {
		args = append(args, "--user")
		user = ""
	}
	if len(packages) == 0 {
		packages = []string{"."}
	}
	return b.runWithOptionalUser(strings.Join(append(args, packages...), " "), user)
}

func (b TemplateBuildConfig) packageInstall(tool, devFlag string, opts []PackageInstallOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	packages, err := recipeStrings(o.Packages)
	if err != nil {
		return b, err
	}
	args := []string{tool, "install"}
	user := ""
	if o.Global {
		args = append(args, "-g")
		user = "root"
	}
	if o.Dev {
		args = append(args, devFlag)
	}
	return b.runWithOptionalUser(strings.Join(append(args, packages...), " "), user)
}

// NPMInstall appends an npm install step.
func (b TemplateBuildConfig) NPMInstall(opts ...PackageInstallOptions) (TemplateBuildConfig, error) {
	return b.packageInstall("npm", "--save-dev", opts)
}

// BunInstall appends a bun install step.
func (b TemplateBuildConfig) BunInstall(opts ...PackageInstallOptions) (TemplateBuildConfig, error) {
	return b.packageInstall("bun", "--dev", opts)
}

// APTInstall updates apt's package list and installs the supplied packages as root.
func (b TemplateBuildConfig) APTInstall(packages any, opts ...APTInstallOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	names, err := recipeStrings(packages)
	if err != nil {
		return b, err
	}
	if packages == nil {
		return b, errors.New("sandbox: apt packages must be a string or []string")
	}
	args := []string{"DEBIAN_FRONTEND=noninteractive DEBCONF_NOWARNINGS=yes apt-get install -y"}
	if o.NoInstallRecommends {
		args = append(args, "--no-install-recommends")
	}
	if o.FixMissing {
		args = append(args, "--fix-missing")
	}
	args = append(args, strings.Join(names, " "))
	return b.RunCmd([]string{"apt-get update", strings.Join(args, " ")}, "root")
}

// GitClone appends a git clone step, optionally checking out a branch or limiting history.
func (b TemplateBuildConfig) GitClone(url string, opts ...RecipeGitCloneOptions) (TemplateBuildConfig, error) {
	o, err := oneRecipeOption(opts)
	if err != nil {
		return b, err
	}
	args := []string{"git", "clone", quoteShellWord(url)}
	if o.Branch != "" {
		args = append(args, "--branch", quoteShellWord(o.Branch), "--single-branch")
	}
	if o.Depth != 0 {
		args = append(args, "--depth", strconv.Itoa(o.Depth))
	}
	if o.Path != "" {
		args = append(args, quoteShellWord(o.Path))
	}
	return b.runWithOptionalUser(strings.Join(args, " "), o.User)
}

// AddMCPServer adds a pull step for a source with mcp-gateway installed.
func (b TemplateBuildConfig) AddMCPServer(servers any) (TemplateBuildConfig, error) {
	list, err := recipeStrings(servers)
	if err != nil || servers == nil {
		return b, errors.New("sandbox: expected a server name or []string")
	}
	words := make([]string, len(list))
	for i, name := range list {
		words[i] = quoteShellWord(name)
	}
	return b.RunCmd("mcp-gateway pull "+strings.Join(words, " "), "root")
}

// BetaDevContainerPrebuild adds a prebuild command for a source with devcontainer installed.
func (b TemplateBuildConfig) BetaDevContainerPrebuild(directory string) (TemplateBuildConfig, error) {
	return b.RunCmd("devcontainer build --workspace-folder "+quoteShellWord(directory), "root")
}

// BetaSetDevContainerStart sets the devcontainer start and readiness commands.
func (b TemplateBuildConfig) BetaSetDevContainerStart(directory string) (TemplateBuildConfig, error) {
	dir := quoteShellWord(directory)
	return b.SetStartCmd("sudo devcontainer up --workspace-folder "+dir+" && sudo /prepare-exec.sh "+dir+" | sudo tee /devcontainer.sh > /dev/null && sudo chmod +x /devcontainer.sh && sudo touch /devcontainer.up", WaitForFile("/devcontainer.up"))
}
