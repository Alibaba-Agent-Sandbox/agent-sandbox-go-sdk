package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var envName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]*$`)
var numericID = regexp.MustCompile(`^[0-9]+$`)

// EmptyTemplateBuildConfig explicitly sends an empty template build object.
// Leaving CreateTemplateRequest.BuildConfig at its zero value omits it.
func EmptyTemplateBuildConfig() TemplateBuildConfig {
	return TemplateBuildConfig{explicitEmpty: true}
}

// WithImage returns the configuration with a source image, including an
// explicitly supplied empty string. A nonempty Image field has the same effect.
func (b TemplateBuildConfig) WithImage(image string) TemplateBuildConfig {
	b.Image, b.imagePresent = image, true
	return b
}

type templateBuildJSON TemplateBuildConfig

// MarshalJSON preserves an explicitly empty source image.
func (b TemplateBuildConfig) MarshalJSON() ([]byte, error) {
	if b.recipe != nil && (b.recipe.source != nil || b.recipe.registry != nil || b.recipe.forceFrom != nil || len(b.recipe.copies) > 0) {
		return nil, errors.New("sandbox: use Template.Build or BuildInBackground for this build recipe")
	}
	if b.imagePresent && b.Image == "" {
		return json.Marshal(struct {
			templateBuildJSON
			Image string `json:"image"`
		}{templateBuildJSON(b), b.Image})
	}
	return json.Marshal(templateBuildJSON(b))
}

// UnmarshalJSON retains the presence of an empty build object and verifies
// that supplied create actions include their required boolean switch.
func (b *TemplateBuildConfig) UnmarshalJSON(raw []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return errors.New("sandbox: template build configuration must be an object")
	}
	for _, key := range []string{"copy", "envdInject"} {
		if action, ok := fields[key]; ok {
			var flag struct {
				Enabled *bool `json:"enabled"`
			}
			if err := json.Unmarshal(action, &flag); err != nil || flag.Enabled == nil {
				return fmt.Errorf("sandbox: %s.enabled is required when creating a template", key)
			}
		}
	}
	var value templateBuildJSON
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	decoded := TemplateBuildConfig(value)
	decoded.explicitEmpty = true
	if image, ok := fields["image"]; ok {
		var text *string
		if err := json.Unmarshal(image, &text); err != nil || text == nil {
			return errors.New("sandbox: template source image must be a string")
		}
		decoded.imagePresent = true
	}
	*b = decoded
	return nil
}

// UnmarshalJSON distinguishes an omitted step field from an empty array.
func (s *TemplateBuildStep) UnmarshalJSON(raw []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return errors.New("sandbox: template build step must be an object")
	}
	var step TemplateBuildStep
	if value, ok := fields["type"]; ok {
		if err := json.Unmarshal(value, &step.Type); err != nil || step.Type == "" {
			return errors.New("sandbox: a supplied build step type must be a nonempty string")
		}
	}
	if value, ok := fields["args"]; ok {
		var args []*string
		if err := json.Unmarshal(value, &args); err != nil || args == nil {
			return errors.New("sandbox: build step args must be an array of strings")
		}
		step.Args = make([]string, len(args))
		for i, arg := range args {
			if arg == nil {
				return errors.New("sandbox: a build step argument must be a string")
			}
			step.Args[i] = *arg
		}
	}
	*s = step
	return nil
}

// FromImage starts a local build configuration. For a private registry, supply
// one credentials object with nonempty UserName and Password. Both values are passed verbatim.
func FromImage(image string, auth ...CreateTemplateRegistryAuthConfig) (TemplateBuildConfig, error) {
	if err := recipeText("image", image); err != nil {
		return TemplateBuildConfig{}, err
	}
	b := TemplateBuildConfig{Image: image}
	switch len(auth) {
	case 0:
	case 1:
		user, pass := pointerValue(auth[0].UserName), pointerValue(auth[0].Password)
		if user == "" || pass == "" {
			return TemplateBuildConfig{}, errors.New("sandbox: registry userName and password must both be nonempty")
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
func (b *TemplateBuildConfig) step(kind string, args ...string) (TemplateBuildConfig, error) {
	if b.recipeFinal {
		return *b, errors.New("sandbox: append build steps before setting a start or readiness command")
	}
	b.Steps = append(slices.Clip(b.Steps), TemplateBuildStep{Type: kind, Args: args})
	return *b, nil
}

// RunCmd adds one RUN step. An optional user name or UID sets its user.
func (b *TemplateBuildConfig) RunCmd(value any, user ...string) (TemplateBuildConfig, error) {
	var command string
	switch v := value.(type) {
	case string:
		command = v
	case []string:
		for _, part := range v {
			if err := recipeText("command", part); err != nil {
				return *b, err
			}
		}
		command = strings.Join(v, " && ")
	default:
		return *b, errors.New("sandbox: command must be a string or []string")
	}
	if err := recipeText("command", command); err != nil {
		return *b, err
	}
	if len(user) > 1 {
		return *b, errors.New("sandbox: a RUN instruction accepts one user")
	}
	if len(user) == 0 || user[0] == "" {
		return b.step("RUN", command)
	}
	if err := recipeText("user", user[0]); err != nil {
		return *b, err
	}
	if strings.Contains(user[0], ":") {
		return *b, errors.New("sandbox: the RUN user must be a user name or UID")
	}
	return b.step("RUN", command, user[0])
}

// SetWorkdir appends a WORKDIR step to the recipe.
func (b *TemplateBuildConfig) SetWorkdir(path string) (TemplateBuildConfig, error) {
	if err := recipeText("workdir", path); err != nil {
		return *b, err
	}
	return b.step("WORKDIR", path)
}

// SetUser adds a USER step. Use name:name or uid:gid to include a group.
func (b *TemplateBuildConfig) SetUser(user string) (TemplateBuildConfig, error) {
	if err := recipeText("user", user); err != nil {
		return *b, err
	}
	parts := strings.Split(user, ":")
	if len(parts) > 2 || parts[0] == "" || (len(parts) == 2 && (parts[1] == "" || numericID.MatchString(parts[0]) != numericID.MatchString(parts[1]))) {
		return *b, errors.New("sandbox: invalid user/group pair")
	}
	return b.step("USER", user)
}

// SetEnvs adds an ENV step. A nil or empty map leaves the configuration as is.
func (b *TemplateBuildConfig) SetEnvs(values map[string]string) (TemplateBuildConfig, error) {
	if len(values) == 0 {
		if b.recipeFinal {
			return *b, errors.New("sandbox: append build steps before setting a start or readiness command")
		}
		return *b, nil
	}
	keys := make([]string, 0, len(values))
	for k, v := range values {
		if !envName.MatchString(k) || strings.ContainsAny(v, "\r\n\x00") {
			return *b, errors.New("sandbox: invalid environment name or value")
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	args := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		args = append(args, k, values[k])
	}
	return b.step("ENV", args...)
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

// SetStartCmd sets the startup command and a readiness string or ReadyCmd.
func (b TemplateBuildConfig) SetStartCmd(start string, ready any) (TemplateBuildConfig, error) {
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

// SetReadyCmd accepts a shell command string or a local ReadyCmd.
func (b TemplateBuildConfig) SetReadyCmd(ready any) (TemplateBuildConfig, error) {
	if b.recipeFinal {
		return b, errors.New("sandbox: the template recipe is already finalized")
	}
	var command string
	switch value := ready.(type) {
	case string:
		command = value
	case ReadyCmd:
		command = value.GetCmd()
	default:
		return b, errors.New("sandbox: ready command must be a string or ReadyCmd")
	}
	if err := templateCommand("ready command", command); err != nil {
		return b, err
	}
	b.ReadyCommand = &command
	b.recipeFinal = true
	return b, nil
}
