package sandbox

import (
	"log/slog"
	"net/http"
	"time"
)

// Config selects the regional service and credentials. HTTPClient is optional.
// With no Credential, signed calls resolve the official default credential chain.
type Config struct {
	// Additional application headers, explicit proxy and diagnostics for network calls.
	APIHeaders http.Header
	Proxy      string
	Logger     *slog.Logger
	// Retries applies only to Connect after a 429 carrying Retry-After.
	Retries               int
	Endpoint              string
	Credential            CredentialProvider
	HTTPClient            *http.Client
	RequestTimeout        *time.Duration
	APIKey                string
	APIKeyTeamID          string
	CreateAPIKeyIfMissing bool
	SandboxEndpoint       string
}
