package sandbox

import (
	"errors"
	"slices"
	"sort"
	"strings"
)

// FromImage starts a local build configuration. For a private registry, supply
// one credentials object with UserName and Password set.
func FromImage(image string, auth ...CreateTemplateRegistryAuthConfig) (TemplateBuildConfig, error) {
	b := TemplateBuildConfig{Image: image}
	switch len(auth) {
	case 0:
	case 1:
		if auth[0].UserName == nil || auth[0].Password == nil {
			return TemplateBuildConfig{}, errors.New("sandbox: supply both registry userName and password")
		}
		b.RegistryConfig = &CreateTemplateRegistryConfig{AuthConfig: &CreateTemplateRegistryAuthConfig{UserName: cloneValue(auth[0].UserName), Password: cloneValue(auth[0].Password)}}
	default:
		return TemplateBuildConfig{}, errors.New("sandbox: FromImage expects at most one registry credential")
	}
	return b, nil
}

func (b TemplateBuildConfig) step(kind string, args ...string) TemplateBuildConfig {
	b.Steps = append(slices.Clip(b.Steps), TemplateBuildStep{Type: kind, Args: args})
	return b
}

// RunCmd adds one RUN step. An optional user name or UID sets its user.
func (b TemplateBuildConfig) RunCmd(value any, user ...string) (TemplateBuildConfig, error) {
	var command string
	switch v := value.(type) {
	case string:
		command = v
	case []string:
		command = strings.Join(v, " && ")
	default:
		return b, errors.New("sandbox: command must be a string or []string")
	}
	if len(user) > 1 {
		return b, errors.New("sandbox: a RUN instruction accepts one user")
	}
	if len(user) == 0 {
		return b.step("RUN", command), nil
	}
	return b.step("RUN", command, user[0]), nil
}

// SetWorkdir adds a WORKDIR step to a copy of the build configuration.
func (b TemplateBuildConfig) SetWorkdir(path string) (TemplateBuildConfig, error) {
	return b.step("WORKDIR", path), nil
}

// SetUser adds a USER step. Use name:name or uid:gid to include a group.
func (b TemplateBuildConfig) SetUser(user string) (TemplateBuildConfig, error) {
	return b.step("USER", user), nil
}

// SetEnvs adds an ENV step. A nil or empty map leaves the configuration as is.
func (b TemplateBuildConfig) SetEnvs(values map[string]string) (TemplateBuildConfig, error) {
	if len(values) == 0 {
		return b, nil
	}
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	args := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		args = append(args, k, values[k])
	}
	return b.step("ENV", args...), nil
}

// SetStartCmd sets the startup command and a readiness string or ReadyCmd.
func (b TemplateBuildConfig) SetStartCmd(start string, ready any) (TemplateBuildConfig, error) {
	b, err := b.SetReadyCmd(ready)
	if err != nil {
		return b, err
	}
	b.StartCommand = &start
	return b, nil
}

// SetReadyCmd accepts a shell command string or a local ReadyCmd.
func (b TemplateBuildConfig) SetReadyCmd(ready any) (TemplateBuildConfig, error) {
	var command string
	switch value := ready.(type) {
	case string:
		command = value
	case ReadyCmd:
		command = value.GetCmd()
	default:
		return b, errors.New("sandbox: ready command must be a string or ReadyCmd")
	}
	b.ReadyCommand = &command
	return b, nil
}
