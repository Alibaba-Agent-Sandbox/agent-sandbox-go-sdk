package sandbox

import (
	"log/slog"
	"net/http"
	"time"
)

// Config selects the regional service and credentials. HTTPClient is optional.
// With no Credential, signed calls resolve the official default credential chain.
type Config struct {
	// APIClient customizes one control origin independently of the envd transport.
	APIClient *APIClient
	// Additional application headers, explicit proxy and diagnostics for network calls.
	APIHeaders http.Header
	Proxy      string
	Logger     *slog.Logger
	// Retries limits eligible 429 Retry-After responses for Connect and instance metrics.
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
