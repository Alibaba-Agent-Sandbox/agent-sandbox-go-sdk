package native

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

//go:embed schemas.json
var schemaBytes []byte

var validators = sync.OnceValues(func() (map[string]*jsonschema.Schema, error) {
	const uri = "urn:agent-sandbox:preview-native"
	var doc map[string]any
	decoder := json.NewDecoder(bytes.NewReader(schemaBytes))
	decoder.UseNumber()
	if err := decoder.Decode(&doc); err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(uri, doc); err != nil {
		return nil, err
	}
	result := map[string]*jsonschema.Schema{}
	for name := range doc["$defs"].(map[string]any) {
		if !strings.HasPrefix(name, "res_") && !strings.HasPrefix(name, "body_") {
			continue
		}
		s, err := c.Compile(uri + "#/$defs/" + name)
		if err != nil {
			return nil, err
		}
		result[name] = s
	}
	return result, nil
})

// Validate checks an actual native request or receipt. Only the field path is
// exposed; validation messages can include the input value, such as a token.
func Validate(name string, value map[string]any) (string, error) {
	schemas, err := validators()
	if err != nil {
		return "", err
	}
	s := schemas[name]
	if s == nil {
		return "", fmt.Errorf("unknown preview wire contract %s", name)
	}
	err = s.Validate(value)
	if err == nil {
		return "", nil
	}
	var bad *jsonschema.ValidationError
	if errors.As(err, &bad) {
		for len(bad.Causes) == 1 {
			bad = bad.Causes[0]
		}
		path := ""
		if len(bad.InstanceLocation) > 0 {
			path = "." + strings.Join(bad.InstanceLocation, ".")
		}
		if required, ok := bad.ErrorKind.(*kind.Required); ok && strings.HasPrefix(name, "res_") && len(required.Missing) > 0 {
			path += "." + required.Missing[0]
		}
		return path, err
	}
	return "", err
}
