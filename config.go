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
}
