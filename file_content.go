package sandbox

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	xencoding "golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/ianaindex"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/encoding/unicode/utf32"
)

// decodeBase64 decodes one standard padded Base64 value for Files.Write or
// another byte input. A regular path is opened explicitly with os.Open.
func decodeBase64(s string) ([]byte, error) {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return nil, fmt.Errorf("sandbox: base64 contains a line break at byte %d", i)
	}
	return base64.StdEncoding.DecodeString(s)
}

// FileContent reads local inputs for Files.Write or another SDK parameter.
const FileContent fileContent = 0

type fileContent uint8

// FromPath returns the exact bytes, or decoded text when an encoding is supplied.
func (fileContent) FromPath(path string, encoding ...any) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return localContent(data, encoding)
}

// FromBase64 accepts standard padded Base64 as a string or []byte.
func (fileContent) FromBase64(value any, encoding ...any) (any, error) {
	var text string
	switch data := value.(type) {
	case string:
		text = data
	case []byte:
		text = string(data)
	default:
		return nil, fmt.Errorf("expected Base64 string or bytes, got %T", value)
	}
	data, err := decodeBase64(text)
	if err != nil {
		return nil, err
	}
	return localContent(data, encoding)
}

// Open returns a binary reader. The caller closes it after uploading.
func (fileContent) Open(path string) (*os.File, error) { return os.Open(path) }

func localContent(data []byte, encoding []any) (any, error) {
	if len(encoding) == 0 || len(encoding) == 1 && encoding[0] == nil {
		return data, nil
	}
	if len(encoding) != 1 {
		return nil, fmt.Errorf("expected one text encoding")
	}
	var enc xencoding.Encoding
	switch v := encoding[0].(type) {
	case xencoding.Encoding:
		// The caller's decoder owns replacement characters and error handling.
		decoded, err := v.NewDecoder().Bytes(data)
		if err != nil {
			return nil, err
		}
		return string(decoded), nil
	case string:
		name := strings.ToLower(strings.ReplaceAll(v, "_", "-"))
		if isUTF7(name) {
			decoded, err := decodeUTF7(data, false)
			if err != nil {
				return nil, err
			}
			return string(decoded), nil
		}
		switch name {
		case "utf-8-sig":
			data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
			fallthrough
		case "utf-8", "utf8", "cp65001":
			if !utf8.Valid(data) {
				return nil, fmt.Errorf("invalid UTF-8 file content")
			}
			return string(data), nil
		case "ascii", "us-ascii":
			for _, b := range data {
				if b > 127 {
					return nil, fmt.Errorf("invalid ASCII content")
				}
			}
			return string(data), nil
		case "latin-1", "latin1", "iso8859-1", "iso-8859-1":
			enc = charmap.ISO8859_1
		case "utf-16", "utf16":
			data, enc = fileUnicodeEncoding(data, []byte{0xff, 0xfe}, []byte{0xfe, 0xff},
				unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM), unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM))
		case "utf-16-le", "utf-16le":
			enc = unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
		case "utf-16-be", "utf-16be":
			enc = unicode.UTF16(unicode.BigEndian, unicode.IgnoreBOM)
		case "utf-32", "utf32":
			data, enc = fileUnicodeEncoding(data, []byte{0xff, 0xfe, 0, 0}, []byte{0, 0, 0xfe, 0xff},
				utf32.UTF32(utf32.LittleEndian, utf32.IgnoreBOM), utf32.UTF32(utf32.BigEndian, utf32.IgnoreBOM))
		case "utf-32-le", "utf-32le":
			enc = utf32.UTF32(utf32.LittleEndian, utf32.IgnoreBOM)
		case "utf-32-be", "utf-32be":
			enc = utf32.UTF32(utf32.BigEndian, utf32.IgnoreBOM)
		default:
			codePage := strings.TrimPrefix(name, "cp")
			if len(codePage) == 4 && strings.HasPrefix(codePage, "125") && codePage[3] >= '0' && codePage[3] <= '8' {
				name = "windows-" + codePage
			}
			enc, _ = ianaindex.IANA.Encoding(name)
			// The published Microsoft CP1255 table leaves 0xCA undefined.
			// x/text maps it to U+05BA.
			if enc == charmap.Windows1255 && bytes.IndexByte(data, 0xca) >= 0 {
				return nil, fmt.Errorf("undefined Windows-1255 byte 0xCA")
			}
		}
		if enc == nil {
			return nil, fmt.Errorf("unknown text encoding %q", v)
		}
	default:
		return nil, fmt.Errorf("expected an encoding name or encoding.Encoding, got %T", v)
	}
	decoded, err := enc.NewDecoder().Bytes(data)
	if err != nil {
		return nil, err
	}
	if bytes.Contains(decoded, []byte("\uFFFD")) {
		// x/text can replace a malformed byte sequence without returning an error.
		encoded, err := enc.NewEncoder().Bytes(decoded)
		if err != nil || !bytes.Equal(encoded, data) {
			return nil, fmt.Errorf("invalid file content for the requested encoding")
		}
	}
	return string(decoded), nil
}

// Return the bytes and their byte order separately so strict decoding can
// distinguish a genuine U+FFFD from malformed input without inventing a BOM.
func fileUnicodeEncoding(data, littleBOM, bigBOM []byte, little, big xencoding.Encoding) ([]byte, xencoding.Encoding) {
	switch {
	case bytes.HasPrefix(data, littleBOM):
		return data[len(littleBOM):], little
	case bytes.HasPrefix(data, bigBOM):
		return data[len(bigBOM):], big
	case binary.NativeEndian.Uint16([]byte{1, 0}) == 1:
		return data, little
	default:
		return data, big
	}
}
