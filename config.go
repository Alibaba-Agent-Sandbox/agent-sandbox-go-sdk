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
	// Retries bounds additional attempts for reads and instance reconnects that receive 429 with Retry-After.
	Retries  *int
	Endpoint string
	// APIURL is an alternative spelling of the regional POP endpoint.
	APIURL, Domain        string
	Debug                 bool
	Credential            CredentialProvider
	HTTPClient            *http.Client
	RequestTimeout        *time.Duration
	APIKey                string
	APIKeyTeamID          string
	CreateAPIKeyIfMissing bool
	SandboxEndpoint       string
	// SandboxURL is an explicit default envd origin for instances created or connected by this client.
	SandboxURL string
}
