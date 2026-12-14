package sandbox

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

func isUTF7(name string) bool {
	switch strings.ToLower(strings.ReplaceAll(name, "_", "-")) {
	case "utf-7", "utf7", "u7", "unicode-1-1-utf-7":
		return true
	}
	return false
}

// UTF-7 shifts between direct ASCII and unpadded Base64 of UTF-16BE units.
// FileContent rejects malformed input. Remote HTTP text uses replacement
// characters, as HTTPX does when decoding a response body.
func decodeUTF7(data []byte, replaceInvalid bool) ([]byte, error) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out bytes.Buffer
	out.Grow(len(data))
	invalid := func(at int) error {
		if !replaceInvalid {
			return fmt.Errorf("invalid UTF-7 sequence at byte %d", at)
		}
		out.WriteRune(utf8.RuneError)
		return nil
	}
	for i := 0; i < len(data); {
		start := i
		c := data[i]
		i++
		if c != '+' {
			if c < utf8.RuneSelf {
				out.WriteByte(c)
			} else if err := invalid(start); err != nil {
				return nil, err
			}
			continue
		}
		if i == len(data) {
			break
		}
		if data[i] == '-' {
			out.WriteByte('+')
			i++
			continue
		}
		var buf uint32
		var bits uint
		var units []uint16
		for i < len(data) {
			value := strings.IndexByte(alphabet, data[i])
			if value < 0 {
				break
			}
			i++
			buf = buf<<6 | uint32(value)
			bits += 6
			if bits >= 16 {
				bits -= 16
				units = append(units, uint16(buf>>bits))
				buf &= (1 << bits) - 1
			}
		}
		for _, r := range utf16.Decode(units) {
			out.WriteRune(r)
		}
		switch {
		case len(units) == 0 || bits >= 6 || buf != 0:
			if err := invalid(start); err != nil {
				return nil, err
			}
			// A malformed shift consumes its terminator in replacement mode.
			if i < len(data) {
				i++
			}
		case i < len(data) && data[i] == '-':
			i++
		}
	}
	return out.Bytes(), nil
}
