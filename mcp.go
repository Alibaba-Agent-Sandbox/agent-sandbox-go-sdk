package sandbox

import "context"

// GetMCPURL returns the MCP gateway address on this sandbox's business-port route.
func (r *Runtime) GetMCPURL() (string, error) {
	host, err := r.GetHost(50005)
	if err != nil {
		return "", err
	}
	return "https://" + host + "/mcp", nil
}

// GetMCPToken reads the current gateway token as root on each call.
func (r *Runtime) GetMCPToken(ctx context.Context) (string, error) {
	if r == nil || r.Files == nil {
		return "", ErrDataUnavailable
	}
	result, err := r.Files.Read(ctx, "/etc/mcp-gateway/.token", &ReadOptions{User: Ptr("root")})
	if err != nil {
		return "", err
	}
	return result.Text, nil
}
