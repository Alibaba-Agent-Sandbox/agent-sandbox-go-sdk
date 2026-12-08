package sandbox

import (
	"net/http"
	"time"
)

// Config selects the regional service and credentials. HTTPClient is optional.
// With no Credential, signed calls resolve the official default credential chain.
type Config struct {
	Endpoint              string
	Credential            CredentialProvider
	HTTPClient            *http.Client
	RequestTimeout        *time.Duration
	APIKey                string
	APIKeyTeamID          string
	CreateAPIKeyIfMissing bool
	SandboxEndpoint       string
	// TemplateProfileStore optionally enables the existing shared operation history.
	// A nil store uses the regional Sandbox template APIs for multi-size templates.
	TemplateProfileStore TemplateProfileStore
}

// NewClient creates a preview client. No cloud resources are created during construction.
func NewClient(config Config) (*Client, error) {
	return newClient(config, false)
}
