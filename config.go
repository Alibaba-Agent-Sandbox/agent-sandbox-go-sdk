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
	// Retries bounds additional attempts after a 429 with Retry-After on reads and connects.
	Retries *int
	// SandboxURL selects an explicit envd origin. Debug logs the HTTP method, host and status.
	SandboxURL string
	Debug      bool
	Endpoint   string
	// APIURL is an alternative spelling of the regional POP endpoint.
	APIURL         string
	Credential     CredentialProvider
	HTTPClient     *http.Client
	RequestTimeout *time.Duration
}
