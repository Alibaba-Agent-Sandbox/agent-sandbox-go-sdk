package sandbox

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// DecodeBase64 decodes one standard padded Base64 value for Files.Write or
// another byte input. A regular path is opened explicitly with os.Open.
func DecodeBase64(s string) ([]byte, error) {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return nil, fmt.Errorf("sandbox: base64 contains a line break at byte %d", i)
	}
	return base64.StdEncoding.DecodeString(s)
}
