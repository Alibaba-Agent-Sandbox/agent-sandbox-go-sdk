package sandbox

import (
	"context"
	"sync"
)

type mcpTokenCache struct {
	mu    sync.Mutex
	token string
}

// GetMCPURL returns the MCP gateway address on this sandbox's business-port route.
func (r *Runtime) GetMCPURL() (string, error) {
	host, err := r.GetHost(50005)
	if err != nil {
		return "", err
	}
	return "https://" + host + "/mcp", nil
}

// GetMCPToken reads the gateway token as root. A missing file returns the filesystem error.
func (r *Runtime) GetMCPToken(ctx context.Context) (string, error) {
	if r == nil || r.Files == nil || r.mcp == nil {
		return "", ErrDataUnavailable
	}
	cache := r.mcp
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.token != "" {
		return cache.token, nil
	}
	root := "root"
	result, err := r.Files.Read(ctx, "/etc/mcp-gateway/.token", &ReadOptions{User: &root})
	if err != nil {
		return "", err
	}
	cache.token = result.Text
	return cache.token, nil
}
