package sandbox

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

// FromImage starts a local build configuration. For a private registry, supply
// one credentials object with UserName and Password set.
func FromImage(image string, auth ...CreateTemplateRegistryAuthConfig) (TemplateBuildConfig, error) {
	if err := recipeText("image", image); err != nil {
		return TemplateBuildConfig{}, err
	}
	b := TemplateBuildConfig{Image: image}
	switch len(auth) {
	case 0:
	case 1:
		user, pass := pointerValue(auth[0].UserName), pointerValue(auth[0].Password)
		if err := recipeText("registry userName", user); err != nil {
			return TemplateBuildConfig{}, err
		}
		if err := recipeText("registry password", pass); err != nil {
			return TemplateBuildConfig{}, err
		}
		b.RegistryConfig = &CreateTemplateRegistryConfig{AuthConfig: &CreateTemplateRegistryAuthConfig{UserName: &user, Password: &pass}}
	default:
		return TemplateBuildConfig{}, errors.New("sandbox: FromImage expects at most one registry credential")
	}
	return b, nil
}

func recipeText(name, value string) error {
	if strings.TrimSpace(value) == "" || strings.ContainsRune(value, 0) {
		return fmt.Errorf("sandbox: %s requires a nonempty string without NUL", name)
	}
	return nil
}
func (b TemplateBuildConfig) step(kind string, args ...string) TemplateBuildConfig {
	b.Steps = append(slices.Clip(b.Steps), TemplateBuildStep{Type: kind, Args: args})
	return b
}

// RunCmd adds one RUN step. An optional user name or UID sets its user.
func (b TemplateBuildConfig) RunCmd(command string, user ...string) (TemplateBuildConfig, error) {
	if err := recipeText("command", command); err != nil {
		return b, err
	}
	if len(user) > 1 {
		return b, errors.New("sandbox: a RUN instruction accepts one user")
	}
	if len(user) == 0 || user[0] == "" {
		return b.step("RUN", command), nil
	}
	if err := recipeText("user", user[0]); err != nil {
		return b, err
	}
	if strings.Contains(user[0], ":") {
		return b, errors.New("sandbox: the RUN user must be a user name or UID")
	}
	return b.step("RUN", command, user[0]), nil
}

// RunCmds joins the supplied commands with " && " in one RUN step.
func (b TemplateBuildConfig) RunCmds(commands []string, user ...string) (TemplateBuildConfig, error) {
	for _, command := range commands {
		if err := recipeText("command", command); err != nil {
			return b, err
		}
	}
	return b.RunCmd(strings.Join(commands, " && "), user...)
}

// SetWorkdir adds a WORKDIR step to a copy of the build configuration.
func (b TemplateBuildConfig) SetWorkdir(path string) (TemplateBuildConfig, error) {
	if err := recipeText("workdir", path); err != nil {
		return b, err
	}
	return b.step("WORKDIR", path), nil
}

// SetUser adds a USER step. Use name:name or uid:gid to include a group.
func (b TemplateBuildConfig) SetUser(user string) (TemplateBuildConfig, error) {
	if err := recipeText("user", user); err != nil {
		return b, err
	}
	parts := strings.Split(user, ":")
	if len(parts) > 2 || parts[0] == "" || (len(parts) == 2 && (parts[1] == "" || numericID.MatchString(parts[0]) != numericID.MatchString(parts[1]))) {
		return b, errors.New("sandbox: invalid user/group pair")
	}
	return b.step("USER", user), nil
}

// SetEnvs adds an ENV step. A nil or empty map leaves the configuration as is.
func (b TemplateBuildConfig) SetEnvs(values map[string]string) (TemplateBuildConfig, error) {
	if len(values) == 0 {
		return b, nil
	}
	keys := make([]string, 0, len(values))
	for k, v := range values {
		if !envName.MatchString(k) || strings.ContainsAny(v, "\r\n\x00") {
			return b, errors.New("sandbox: invalid environment name or value")
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	args := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		args = append(args, k, values[k])
	}
	return b.step("ENV", args...), nil
}

func templateCommand(name, value string) error {
	if err := recipeText(name, value); err != nil {
		return err
	}
	if len(value) > 16*1024 {
		return fmt.Errorf("sandbox: %s exceeds 16 KiB", name)
	}
	return nil
}

// SetStartCmd sets the start and readiness commands together.
func (b TemplateBuildConfig) SetStartCmd(start, ready string) (TemplateBuildConfig, error) {
	if err := templateCommand("start command", start); err != nil {
		return b, err
	}
	b, err := b.SetReadyCmd(ready)
	if err != nil {
		return b, err
	}
	b.StartCommand = &start
	return b, nil
}

// SetReadyCmd sets the command used to check that the template is ready.
func (b TemplateBuildConfig) SetReadyCmd(ready string) (TemplateBuildConfig, error) {
	if err := templateCommand("ready command", ready); err != nil {
		return b, err
	}
	b.ReadyCommand = &ready
	return b, nil
}
