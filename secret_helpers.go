package sandbox

import (
	"errors"
	"strings"
	"unicode"
)

// Secret constructs local references and workload identity declarations.
const Secret secretHelpers = 0

type secretHelpers uint8

// Fill formats a placeholder for runtimes that resolve E2B secret references.
func (secretHelpers) Fill(name string) (string, error) {
	if name == "" || strings.ContainsAny(name, "{}") || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return "", errors.New("sandbox: secret name must be nonempty and contain no braces or control characters")
	}
	return "${e2b.secrets." + name + "}", nil
}

// IAMToken builds one entry for CreateSandboxRequest.IAM.Tokens.
func (secretHelpers) IAMToken(audience, tokenType string) SandboxIAMToken {
	return SandboxIAMToken{Audience: audience, TokenType: tokenType}
}
