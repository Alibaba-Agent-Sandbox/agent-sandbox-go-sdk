package sandbox

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"

	"github.com/Alibaba-Agent-Sandbox/agent-sandbox-go-sdk/internal/envd"
)

// ErrDataUnavailable means the instance receipt has insufficient information for this operation.
var ErrDataUnavailable = errors.New("sandbox data connection is unavailable")

// EnvdVersionError reports an option that requires a newer instance runtime.
type EnvdVersionError struct{ Option, Required, Actual string }

func (e *EnvdVersionError) Error() string {
	return fmt.Sprintf("%s requires envd %s or later (instance reports %s)", e.Option, e.Required, e.Actual)
}

// EnvdHTTPError reports an HTTP response from the instance's file or health endpoint.
type EnvdHTTPError struct {
	StatusCode int
	Operation  string
	// Message holds the returned JSON message, or the text body when it has none.
	// Error does not include the response body.
	Message string
}

func (e *EnvdHTTPError) Error() string {
	return fmt.Sprintf("envd %s returned HTTP %d", e.Operation, e.StatusCode)
}

func envdHTTPError(resp *http.Response, operation string) *EnvdHTTPError {
	result := &EnvdHTTPError{StatusCode: resp.StatusCode, Operation: operation}
	var reader io.Reader = resp.Body
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		gz, err := gzip.NewReader(reader)
		if err != nil {
			return result
		}
		defer gz.Close()
		reader = gz
	}
	body, _ := io.ReadAll(reader)
	var response struct {
		Message *string `json:"message"`
	}
	if json.Unmarshal(body, &response) == nil && response.Message != nil {
		result.Message = *response.Message
	} else {
		decoded, _ := decodeEnvdText(bytes.NewReader(body), resp.Header.Get("Content-Type"))
		result.Message = string(decoded)
	}
	return result
}

// Runtime provides the data operations on one sandbox. Contexts belong to individual calls.
type Runtime struct {
	configDomain                                                           string // Issued domain captured when binding the envd configuration.
	authDisabled                                                           bool
	requestTimeout                                                         *time.Duration
	userAgent                                                              string
	Commands                                                               *Commands
	Git                                                                    *Git
	Files                                                                  *Files
	PTY                                                                    *PTY
	http                                                                   *http.Client
	instanceID, domain, version, origin, directOrigin, token, trafficToken string
}

// Isolate long-lived output from unary requests. Some public gateways stall a
// second HTTP/2 request behind a live command. The HTTP/1.1 pool is shared by
// default clients; explicitly configured transports retain their own policy.
var defaultStreamTransport = sync.OnceValue(func() http.RoundTripper {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	return http1StreamPool(base)
})

func http1StreamPool(base *http.Transport) *http.Transport {
	stream := base.Clone()
	// Clone may copy an already initialized HTTP/2 ALPN list from the base.
	if stream.TLSClientConfig == nil {
		stream.TLSClientConfig = &tls.Config{}
	}
	stream.TLSClientConfig.NextProtos = []string{"http/1.1"}
	stream.ForceAttemptHTTP2 = false
	stream.Protocols = new(http.Protocols)
	stream.Protocols.SetHTTP1(true)
	return stream
}

func newRuntime(client *http.Client, id, domain, version, origin, token, trafficToken string, owner ...*Client) *Runtime {
	if client == nil {
		client = http.DefaultClient
	}
	// Tokens and routing headers are valid only at this instance's original address.
	hc := &http.Client{Transport: client.Transport, Timeout: client.Timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r := &Runtime{http: hc, instanceID: id, domain: domain, version: version, origin: strings.TrimRight(origin, "/"), token: token, trafficToken: trafficToken}
	if domain != "" {
		r.directOrigin = "https://49983-" + id + "." + domain
	}
	streamHTTP := *hc
	if streamHTTP.Transport == nil {
		streamHTTP.Transport = defaultStreamTransport()
	}
	if len(owner) > 0 {
		c := owner[0]
		r.requestTimeout = c.connection.RequestTimeout
		r.userAgent = c.headers.Get("User-Agent")
		if (c.connection.Proxy != "" || c.directProxy) && strings.EqualFold(origin, "https://49983-"+id+"."+domain) && matchInstanceDomain(domain) != nil {
			if base, ok := hc.Transport.(*http.Transport); ok {
				streamHTTP.Transport = http1StreamPool(base)
			}
		}
		if log := c.connection.Logger; log != nil || c.debug {
			tr := hc.Transport
			if tr == nil {
				tr = http.DefaultTransport
			}
			hc.Transport = observedTransport{tr, log, c.debug}
			streamHTTP.Transport = observedTransport{streamHTTP.Transport, log, c.debug}
		}
	}
	r.Commands = &Commands{r: r, rpc: envd.NewProcess(hc, &streamHTTP, r.origin, r.requestTimeout)}
	r.Git = &Git{commands: r.Commands}
	r.Files = &Files{r: r, rpc: envd.NewFilesystem(hc, &streamHTTP, r.origin, r.requestTimeout)}
	r.PTY = &PTY{commands: r.Commands}
	return r
}

func (r *Runtime) String() string   { return "Runtime(" + r.instanceID + ")" }
func (r *Runtime) GoString() string { return r.String() }

func (r *Runtime) available() error {
	if r == nil || r.origin == "" {
		return ErrDataUnavailable
	}
	return r.checkIdentity()
}

func (r *Runtime) checkIdentity() error {
	if (!printableToken(r.token) && !r.authDisabled) || r.version == "" {
		return ErrDataUnavailable
	}
	if _, _, ok := envdVersionParts(r.version); !ok {
		return fmt.Errorf("%w: unrecognized envd version", ErrDataUnavailable)
	}
	return nil
}

var envdSuffix = regexp.MustCompile(`^[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*$`)
var envdPythonPrerelease = regexp.MustCompile(`^(\d+(?:\.\d+)+)(a|b|rc)(\d+)$`)

// The provider checks build aliases before binding. A prerelease precedes its final version.
func envdCompareParts(v string) ([]int, bool, bool) {
	var build string
	var hasBuild bool
	v = strings.TrimPrefix(v, "v")
	v, build, hasBuild = strings.Cut(v, "+")
	if hasBuild && !envdSuffix.MatchString(build) {
		return nil, false, false
	}
	// The Python SDK also accepts compact prerelease spellings when a caller
	// supplies an envd version explicitly. Keep their pre-release ordering.
	if match := envdPythonPrerelease.FindStringSubmatch(v); match != nil {
		v = match[1] + "-" + match[2] + match[3]
	}
	base, suffix, pre := strings.Cut(v, "-")
	if pre {
		if !envdSuffix.MatchString(suffix) {
			return nil, false, false
		}
		for _, part := range strings.Split(suffix, ".") {
			if len(part) > 1 && part[0] == '0' && strings.Trim(part, "0123456789") == "" {
				return nil, false, false
			}
		}
	}
	parts := strings.Split(base, ".")
	if len(parts) < 2 || (pre && suffix == "") {
		return nil, false, false
	}
	numbers := make([]int, len(parts))
	for i, p := range parts {
		if p == "" || (len(p) > 1 && p[0] == '0') {
			return nil, false, false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return nil, false, false
			}
		}
		n, err := strconv.ParseUint(p, 10, 31)
		if err != nil {
			return nil, false, false
		}
		numbers[i] = int(n)
	}
	return numbers, pre, true
}

func envdVersionParts(v string) ([3]int, bool, bool) {
	var numbers [3]int
	all, pre, ok := envdCompareParts(v)
	if !ok {
		return numbers, false, false
	}
	copy(numbers[:], all)
	return numbers, pre, true
}

func (r *Runtime) supports(required string) bool {
	got, pre, ok := envdCompareParts(r.version)
	if !ok {
		return false
	}
	need, _, _ := envdCompareParts(required)
	limit := max(len(got), len(need))
	for i := range limit {
		var gv, nv int
		if i < len(got) {
			gv = got[i]
		}
		if i < len(need) {
			nv = need[i]
		}
		if gv != nv {
			return gv > nv
		}
	}
	return !pre
}
func (r *Runtime) require(option, version string) error {
	if err := r.available(); err != nil {
		return err
	}
	if !r.supports(version) {
		return &EnvdVersionError{option, version, r.version}
	}
	return nil
}
func (r *Runtime) userOrDefault(user *string) string {
	if user != nil {
		return *user
	}
	if !r.supports("0.4.0") {
		return "user"
	}
	return ""
}
func (r *Runtime) headers(h http.Header) {
	if r.token != "" {
		h.Set("X-Access-Token", r.token)
	}
	if r.userAgent != "" {
		h.Set("User-Agent", r.userAgent)
	}
	h.Set("E2b-Sandbox-Id", r.instanceID)
	h.Set("E2b-Sandbox-Port", "49983")
}
func dataRequest[T any](r *Runtime, msg *T, user *string, asUser, keepAlive bool) *connect.Request[T] {
	req := connect.NewRequest(msg)
	r.headers(req.Header())
	req.Header().Del("User-Agent")
	req.Header().Set("Accept-Encoding", "identity")
	if asUser {
		if name := r.userOrDefault(user); name != "" {
			req.Header().Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(name+":")))
		}
	}
	if keepAlive {
		req.Header().Set("Keepalive-Ping-Interval", "50")
	}
	return req
}

// IsRunning checks the envd health endpoint. A 502 indicates an unavailable instance.
func (r *Runtime) IsRunning(ctx context.Context) (bool, error) {
	if err := r.available(); err != nil {
		return false, err
	}
	ctx, cancel := envd.RequestContext(ctx, r.requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.origin+"/health", nil)
	if err != nil {
		return false, err
	}
	r.headers(req.Header)
	resp, err := r.http.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusBadGateway {
		return false, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, envdHTTPError(resp, "health")
	}
	return true, nil
}

// SandboxDomain returns the domain reported by the instance's control response.
func (s *Sandbox) SandboxDomain() string { return val(s.Result.Sandbox.Domain) }

// EnvdAPIURL returns the endpoint used for instance file and process calls.
func (r *Runtime) EnvdAPIURL() (string, error) {
	if r == nil || r.origin == "" {
		return "", ErrDataUnavailable
	}
	return r.origin, nil
}

// EnvdDirectURL returns the endpoint used to construct signed file links.
func (r *Runtime) EnvdDirectURL() (string, error) {
	if r == nil || r.directOrigin == "" {
		return "", ErrDataUnavailable
	}
	return r.directOrigin, nil
}

// GetHost formats the confirmed hostname for a port of this instance.
func (r *Runtime) GetHost(port int) (string, error) {
	if r == nil || r.domain == "" || r.instanceID == "" {
		return "", fmt.Errorf("%w: no confirmed domain for business ports", ErrDataUnavailable)
	}
	return fmt.Sprintf("%d-%s.%s", port, r.instanceID, r.domain), nil
}

// TrafficAccessToken returns the token for a protected application port's e2b-traffic-access-token header.
func (r *Runtime) TrafficAccessToken() string { return r.trafficToken }

// FileURLOptions selects a sandbox user and optional signature lifetime in seconds.
type FileURLOptions struct {
	User                       *string
	SignatureExpirationSeconds *int64
}

// UploadURL signs a file upload. The protected gateway may also require the instance's X-Access-Token.
func (r *Runtime) UploadURL(path string, options *FileURLOptions) (string, error) {
	return r.fileURL(path, "write", options)
}

// DownloadURL signs a file download.
func (r *Runtime) DownloadURL(path string, options *FileURLOptions) (string, error) {
	return r.fileURL(path, "read", options)
}
func (r *Runtime) fileURL(path, op string, options *FileURLOptions) (string, error) {
	if r == nil || r.directOrigin == "" {
		return "", ErrDataUnavailable
	}
	if err := r.checkIdentity(); err != nil {
		return "", err
	}
	if options == nil {
		options = &FileURLOptions{}
	}
	user := r.userOrDefault(options.User)
	q := url.Values{}
	if path != "" {
		q.Set("path", path)
	}
	if user != "" {
		q.Set("username", user)
	}
	if r.token == "" {
		if options.SignatureExpirationSeconds != nil {
			return "", errors.New("signature expiration requires a secured sandbox")
		}
		u := r.directOrigin + "/files"
		if len(q) > 0 {
			u += "?" + strings.ReplaceAll(q.Encode(), "+", "%20")
		}
		return u, nil
	}
	sig, err := GetSignature(path, op, &user, r.token, options.SignatureExpirationSeconds)
	if err != nil {
		return "", err
	}
	q.Set("signature", sig.Signature)
	if sig.Expiration != nil {
		q.Set("signature_expiration", strconv.FormatInt(*sig.Expiration, 10))
	}
	return r.directOrigin + "/files?" + strings.ReplaceAll(q.Encode(), "+", "%20"), nil
}

// FileSignature is a local v1 signature and its optional Unix expiration in seconds.
type FileSignature struct {
	Signature  string
	Expiration *int64
}

// GetSignature signs a read or write file operation for one instance.
// A nil user selects the empty user; a nil lifetime omits the expiration.
func GetSignature(path, operation string, user *string, envdAccessToken string, expirationInSeconds *int64) (FileSignature, error) {
	if envdAccessToken == "" {
		return FileSignature{}, errors.New("sandbox: an envd access token is required to generate a file signature")
	}
	msg := strings.Join([]string{path, operation, pointerValue(user), envdAccessToken}, ":")
	var result FileSignature
	if expirationInSeconds != nil {
		expiration := time.Now().Unix() + *expirationInSeconds
		result.Expiration = &expiration
		msg += ":" + strconv.FormatInt(expiration, 10)
	}
	digest := sha256.Sum256([]byte(msg))
	result.Signature = "v1_" + base64.RawStdEncoding.EncodeToString(digest[:])
	return result, nil
}

// The first event and individual streaming reads have separate limits from the
// overall context. Stopping this timer never cancels a successfully opened stream.
func waitForIO[T any](limit *time.Duration, cancel context.CancelFunc, read func() (T, error)) (T, error) {
	duration := time.Minute
	if limit != nil {
		duration = *limit
	}
	if duration < 0 {
		var zero T
		return zero, errors.New("a negative I/O timeout is invalid")
	}
	if duration == 0 {
		return read()
	}
	done := make(chan struct{})
	timer := time.AfterFunc(duration, func() { cancel(); close(done) })
	value, err := read()
	if !timer.Stop() {
		<-done
		return value, context.DeadlineExceeded
	}
	return value, err
}

func (r *Runtime) streamTimeout(ctx context.Context, limit *time.Duration) *time.Duration {
	if limit != nil {
		return limit
	}
	return envd.Timeout(ctx, r.requestTimeout)
}
