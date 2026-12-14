package contract

import (
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
)

// ResponsePath locates the invalid response field without interpolating its value.
func ResponsePath(value any, reason *jsonschema.ValidationError) string {
	// Schema keyword locations distinguish declared properties from caller-owned map keys.
	detail := reason.DetailedOutput()
	for len(detail.Errors) == 1 {
		detail = &detail.Errors[0]
	}
	keywords := strings.Split(detail.KeywordLocation, "/")
	for len(reason.Causes) == 1 {
		reason = reason.Causes[0]
	}
	var path strings.Builder
	path.WriteByte('$')
	for _, part := range reason.InstanceLocation {
		label := "*"
		// References and composition keywords do not descend into the response.
		for len(keywords) > 0 {
			keyword := keywords[0]
			keywords = keywords[1:]
			switch keyword {
			case "properties", "patternProperties":
				if len(keywords) > 0 {
					keywords = keywords[1:]
				}
				if keyword == "properties" {
					label = part
				}
			case "additionalProperties", "items":
			default:
				continue
			}
			break
		}
		switch node := value.(type) {
		case map[string]any:
			path.WriteByte('.')
			path.WriteString(label)
			value = node[part]
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return path.String()
			}
			path.WriteByte('[')
			path.WriteString(part)
			path.WriteByte(']')
			value = node[index]
		default:
			return path.String()
		}
	}
	if required, ok := reason.ErrorKind.(*kind.Required); ok && len(required.Missing) > 0 {
		path.WriteByte('.')
		path.WriteString(required.Missing[0])
	}
	return path.String()
}
