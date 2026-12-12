package sandbox

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
)

// DataConnection selects the instance transport. URL serves HTTP and RPC;
// DirectURL serves externally consumed file URLs. Neither receives control credentials.
type DataConnection struct {
	URL, Version, DirectURL string
	RequestTimeout          *time.Duration
	APIHeaders              http.Header
	Proxy                   string
	Logger                  *slog.Logger
}

// WithRequestTimeout overrides the default request timeout for a control or data
// call. Zero disables the SDK's timeout. Cancellation of ctx remains effective.
func WithRequestTimeout(ctx context.Context, limit time.Duration) (context.Context, error) {
	if ctx == nil || limit < 0 {
		return nil, errors.New("sandbox: expected a context and nonnegative request timeout")
	}
	return envd.WithRequestTimeout(ctx, limit), nil
}

type boundReconnectKey struct{}

func (c *Client) connectionForCall(ctx context.Context, options *DataConnection, retries *int) (*Client, error) {
	// A call-specific timeout becomes the new handle's data default, unless
	// the caller is refreshing a handle that already has its own default.
	if d := envd.Timeout(ctx, nil); d != nil && ctx.Value(boundReconnectKey{}) == nil {
		var resolved DataConnection
		if options != nil {
			resolved = *options
		}
		resolved.RequestTimeout = d
		options = &resolved
	}
	return c.connectionView(options, retries)
}

func (c *Client) connectionView(options *DataConnection, retries *int) (*Client, error) {
	if options == nil && retries == nil {
		return c, nil
	}
	view := *c
	if retries != nil {
		if *retries < 0 {
			return nil, errors.New("sandbox: Retries cannot be negative")
		}
		view.retries, view.retriesSet = *retries, true
	}
	if options != nil {
		d := &view.connection
		if options.URL != "" {
			if _, err := dataOrigin(options.URL); err != nil {
				return nil, err
			}
			// With a shared envd address configured, an instance override supersedes
			// it for both request and direct file URLs.
			if d.URL != "" && d.URL == d.DirectURL && options.DirectURL == "" {
				d.DirectURL = options.URL
			}
			d.URL = options.URL
		}
		if options.DirectURL != "" {
			if _, err := dataOrigin(options.DirectURL); err != nil {
				return nil, err
			}
			d.DirectURL = options.DirectURL
		}
		if options.Version != "" {
			if _, _, ok := envdVersionParts(options.Version); !ok {
				return nil, errors.New("sandbox: invalid envd version")
			}
			d.Version = options.Version
		}
		if options.RequestTimeout != nil {
			if *options.RequestTimeout < 0 {
				return nil, errors.New("sandbox: RequestTimeout cannot be negative")
			}
			value := *options.RequestTimeout
			d.RequestTimeout = &value
		}
		if options.Logger != nil {
			d.Logger = options.Logger
		}
		if options.Proxy != "" {
			d.Proxy = options.Proxy
		}
		if len(options.APIHeaders) > 0 {
			h, err := view.WithAPIHeaders(options.APIHeaders)
			if err != nil {
				return nil, err
			}
			view.headers = h.headers
		}
		if err := view.configureHTTP(); err != nil {
			return nil, err
		}
	}
	view.Resources = newResources(&view)
	return &view, nil
}

type observedTransport struct {
	base   http.RoundTripper
	logger *slog.Logger
	debug  bool
}

func observeResponse(ctx context.Context, req *http.Request, resp *http.Response, logger *slog.Logger, debug bool) {
	if logger == nil {
		if !debug {
			return
		}
		logger = slog.Default()
	}
	level := slog.LevelDebug
	if debug {
		level = slog.LevelInfo
	}
	logger.Log(ctx, level, "sandbox HTTP response", "method", req.Method, "host", req.URL.Hostname(), "status", resp.StatusCode)
}

func (t observedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if resp != nil {
		observeResponse(req.Context(), req, resp, t.logger, t.debug)
	}
	return resp, err
}

func (c *Client) configureHTTP() error {
	data := *c.baseHTTP
	control, read, err := controlHTTPClient(&data, c.connection.RequestTimeout)
	if err != nil {
		return err
	}
	if c.connection.Proxy != "" || c.directProxy {
		// Apply the proxy after configuring POP's connect, TLS and response-header
		// timeouts. The envd transport keeps its streaming timeout policy.
		data.Transport, err = proxyTransport(data.Transport, c.connection.Proxy)
		if err != nil {
			return err
		}
		control.Transport, err = proxyTransport(control.Transport, c.connection.Proxy)
		if err != nil {
			return err
		}
	}
	c.controlHTTP, c.readTimeout, c.httpClient = control, read, &data
	return nil
}

// Retry only a confirmed 429 with a valid delta-seconds Retry-After within the remaining call budget.
func (c *Client) readAttempts(ctx context.Context, send func(context.Context) (wireResponse, error)) (wireResponse, error) {
	if c.retries == 0 {
		return send(ctx)
	}
	wait := 10 * time.Second
	if limit := envd.Timeout(ctx, c.connection.RequestTimeout); limit != nil {
		wait = *limit
		if wait == 0 {
			wait = time.Minute
		}
	}
	deadline := time.Now().Add(wait)
	if existing, ok := ctx.Deadline(); ok && existing.Before(deadline) {
		deadline = existing
	}
	for i := 0; ; i++ {
		r, err := send(ctx)
		header := strings.TrimSpace(r.Metadata.Headers.Get("Retry-After"))
		if i >= c.retries || r.Metadata.StatusCode != 429 || header == "" || len(header) > 10 {
			return r, err
		}
		for _, digit := range header {
			if digit < '0' || digit > '9' {
				return r, err
			}
		}
		seconds, parse := strconv.ParseUint(header, 10, 31)
		delay := time.Duration(seconds) * time.Second
		if parse != nil || !time.Now().Add(delay).Before(deadline) {
			return r, err
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return r, ctx.Err()
		case <-timer.C:
		}
		if i == 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, deadline)
			defer cancel()
		}
	}
}
