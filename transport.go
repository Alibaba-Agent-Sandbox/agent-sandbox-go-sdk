package sandbox

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
)

func stringField(m map[string]any, key string) string { s, _ := m[key].(string); return s }

var errRAMCredential = errors.New("sandbox: a signed request requires RAM credentials")

// Only a direct error from this request's preparation proves that it was not submitted.
type unsentControlError struct{ error }

func (e *unsentControlError) Error() string {
	if errors.Is(e.error, errRAMCredential) {
		return errRAMCredential.Error() // Provider details remain available through errors.Unwrap.
	}
	return e.error.Error()
}
func (e *unsentControlError) Unwrap() error { return e.error }
func unsignedCredentialFailure(err error) bool {
	e, ok := err.(*unsentControlError)
	return ok && errors.Is(e, errRAMCredential)
}

func beforeSendCancellation(ctx context.Context, action string) error {
	err := ctx.Err()
	if err != nil && action == "CreateApiKey" {
		return &unsentControlError{err}
	}
	return err
}

type signingCredential struct {
	accessKeyID, accessKeySecret, securityToken, providerName string
}

func (c *Client) credentialForSigning(ctx context.Context, action string) (signingCredential, error) {
	if c.credential == nil {
		return signingCredential{}, &unsentControlError{errRAMCredential}
	}
	// A provider may reuse its result on its next lookup. Copy the values while
	// this client and its header views still hold the shared gate.
	select {
	case c.credentialGate <- struct{}{}:
		defer func() { <-c.credentialGate }()
	case <-ctx.Done():
		return signingCredential{}, beforeSendCancellation(ctx, action)
	}
	if err := beforeSendCancellation(ctx, action); err != nil {
		return signingCredential{}, err
	}
	cm, err := c.credential.GetCredential()
	if cancelled := beforeSendCancellation(ctx, action); cancelled != nil {
		return signingCredential{}, cancelled
	}
	if err != nil {
		return signingCredential{}, &unsentControlError{errors.Join(errRAMCredential, err)}
	}
	if cm == nil || cm.AccessKeyId == nil || cm.AccessKeySecret == nil || *cm.AccessKeyId == "" || *cm.AccessKeySecret == "" {
		return signingCredential{}, &unsentControlError{errRAMCredential}
	}
	return signingCredential{
		accessKeyID: *cm.AccessKeyId, accessKeySecret: *cm.AccessKeySecret,
		securityToken: pointerValue(cm.SecurityToken), providerName: pointerValue(cm.ProviderName),
	}, nil
}

func (c *Client) pop(ctx context.Context, action, version, method, path string, query url.Values, body map[string]any) (wireResponse, error) {
	if method == http.MethodGet && c.retries > 0 {
		return c.readAttempts(ctx, c.endpoint, func(attempt context.Context) (wireResponse, error) {
			return c.popOnce(attempt, action, version, method, path, query, body)
		})
	}
	return c.popOnce(ctx, action, version, method, path, query, body)
}

func (c *Client) popOnce(ctx context.Context, action, version, method, path string, query url.Values, body map[string]any) (wireResponse, error) {
	req, raw, err := c.request(ctx, method, c.endpoint+path, query, body)
	if err != nil {
		return wireResponse{}, err
	}
	cred, err := c.credentialForSigning(ctx, action)
	if err != nil {
		return wireResponse{}, err
	}
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return wireResponse{}, err
	}
	if cred.providerName != "" {
		req.Header.Set("x-acs-credentials-provider", cred.providerName)
	}
	req.Header.Set("x-acs-signature-nonce", hex.EncodeToString(nonce))
	req.Header.Set("x-acs-action", action)
	req.Header.Set("x-acs-version", version)
	req.Header.Set("x-acs-date", time.Now().UTC().Format("2006-01-02T15:04:05Z"))
	sum := sha256.Sum256(raw)
	payload := hex.EncodeToString(sum[:])
	req.Header.Set("x-acs-content-sha256", payload)
	if cred.securityToken != "" {
		req.Header.Set("x-acs-security-token", cred.securityToken)
		req.Header.Set("x-acs-accesskey-id", cred.accessKeyID)
	}
	req.Header.Set("Authorization", authorization(req, payload, cred.accessKeyID, cred.accessKeySecret))
	if err := beforeSendCancellation(ctx, action); err != nil {
		return wireResponse{}, err
	}
	r, data, err := c.do(req)
	if err != nil {
		return r, err
	}
	if data != nil {
		m, ok := data.(map[string]any)
		if !ok {
			return r, &ContractError{Action: action, Field: "JSON object"}
		}
		r.Body = m
	}
	return r, nil
}

func (c *Client) request(ctx context.Context, method, address string, query url.Values, body map[string]any) (*http.Request, []byte, error) {
	var raw []byte
	var err error
	if body != nil {
		raw, err = json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(raw))
	if err != nil {
		return nil, nil, err
	}
	req.GetBody = nil
	req.URL.RawQuery = strings.ReplaceAll(query.Encode(), "+", "%20")
	for k, vs := range c.headers {
		req.Header[k] = append([]string(nil), vs...)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
	}
	return c.apiClient.prepare(req, c.connection.RequestTimeout), raw, nil
}

const algorithm = "ACS3-HMAC-SHA256"

// ACS3 signs the exact URI, query, and explicit request headers. A map of query
// values cannot represent a ListSandboxes filter such as state=running&state=paused.
func authorization(req *http.Request, payload, key, secret string) string {
	headers := make(map[string][]string, len(req.Header)+1)
	headers["host"] = []string{req.URL.Host}
	for name, values := range req.Header {
		header := strings.ToLower(name)
		// HTTP/2 and Go's transport own content-length framing.
		if header == "content-length" {
			continue
		}
		for _, value := range values {
			headers[header] = append(headers[header], strings.TrimSpace(value))
		}
	}
	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	var lines strings.Builder
	for _, name := range names {
		values := headers[name]
		sort.Strings(values)
		fmt.Fprintf(&lines, "%s:%s\n", name, strings.Join(values, ","))
	}
	signed := strings.Join(names, ";")
	canonical := strings.Join([]string{req.Method, req.URL.EscapedPath(), req.URL.RawQuery, lines.String(), signed, payload}, "\n")
	sum := sha256.Sum256([]byte(canonical))
	signature := openapi.SignatureMethod(secret, algorithm+"\n"+hex.EncodeToString(sum[:]), algorithm)
	return fmt.Sprintf("%s Credential=%s,SignedHeaders=%s,Signature=%x", algorithm, key, signed, signature)
}

// The regional control transport and the long-lived envd transport have independent timeouts.
func controlHTTPClient(base *http.Client, configured *time.Duration) (*http.Client, time.Duration, error) {
	read, connectTimeout := 10*time.Second, 5*time.Second
	if configured != nil {
		if *configured < 0 {
			return nil, 0, errors.New("sandbox: RequestTimeout cannot be negative")
		}
		read, connectTimeout = *configured, *configured
	}
	hc := *base
	if hc.Transport == nil {
		if tr, ok := http.DefaultTransport.(*http.Transport); ok {
			transport := tr.Clone()
			dial := &net.Dialer{Timeout: connectTimeout, KeepAlive: 30 * time.Second}
			transport.DialContext = dial.DialContext
			transport.TLSHandshakeTimeout = connectTimeout
			transport.ResponseHeaderTimeout = read
			hc.Transport = transport
		}
	}
	return &hc, read, nil
}

type controlBodyReader struct {
	r       io.Reader
	timeout time.Duration
	cancel  context.CancelFunc
}

func (r controlBodyReader) Read(p []byte) (int, error) {
	timer := time.AfterFunc(r.timeout, r.cancel)
	n, err := r.r.Read(p)
	timer.Stop()
	return n, err
}

func (c *Client) do(req *http.Request) (wireResponse, any, error) {
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	client, apiState := apiRequestClient(req, c.controlHTTP)
	_, standardKey := req.Header["Idempotency-Key"]
	_, alternateKey := req.Header["X-Idempotency-Key"]
	if (standardKey || alternateKey) && req.Method != http.MethodGet && (req.Body == nil || req.Body == http.NoBody) {
		// On a reused connection net/http may send a bodyless write a second time
		// after losing its response, based solely on either application header.
		// The control API does not promise deduplication for writes such as key reset.
		if transport, ok := client.Transport.(*http.Transport); ok {
			fresh := transport.Clone()
			fresh.DisableKeepAlives = true
			defer fresh.CloseIdleConnections()
			once := *client
			once.Transport = fresh
			client = &once
		} else {
			// A wrapper delegating to net/http also needs a non-rewindable empty body.
			req.Body = io.NopCloser(bytes.NewReader(nil))
		}
	}
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return wireResponse{}, nil, err
	}
	defer resp.Body.Close()
	observeResponse(ctx, req, resp, c.connection.Logger, c.debug)
	if apiState != nil && apiState.client.Jar != nil {
		apiState.client.Jar.SetCookies(req.URL, resp.Cookies())
	}
	meta := publicMetadata(resp)
	var reader io.Reader = resp.Body
	if c.readTimeout > 0 && apiState == nil {
		reader = controlBodyReader{reader, c.readTimeout, cancel}
	}
	r := wireResponse{Metadata: meta, nextToken: resp.Header.Get("X-Next-Token"), nextTokenPresent: len(resp.Header.Values("X-Next-Token")) != 0}
	// net/http decompresses only when it added Accept-Encoding itself. An explicit
	// application header is signed and leaves the compressed body to the reader.
	if !resp.Uncompressed && strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		decoded, err := gzip.NewReader(reader)
		if err != nil {
			return r, nil, fmt.Errorf("read gzip control response: %w", err)
		}
		defer decoded.Close()
		reader = decoded
	}
	raw, err := io.ReadAll(reader)
	if err != nil {
		return r, nil, fmt.Errorf("read control response: %w", err)
	}
	var data any
	if len(bytes.TrimSpace(raw)) > 0 {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()
		err = d.Decode(&data)
		if err == nil && d.Decode(new(any)) != io.EOF {
			err = errors.New("multiple JSON values")
		}
	}
	m := obj(data)
	for _, key := range []string{"requestId", "RequestId"} {
		if id, found := m[key].(string); found && strings.TrimSpace(id) != "" {
			r.Metadata.RequestID = id
			break
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return r, nil, newAPIError(r.Metadata, m, http.StatusText(resp.StatusCode))
	}
	if err != nil {
		return r, nil, resourceContract(req.Method, "JSON response", r)
	}
	return r, data, nil
}

func publicMetadata(resp *http.Response) ResponseMetadata {
	meta := ResponseMetadata{StatusCode: resp.StatusCode, RequestID: resp.Header.Get("x-acs-request-id"), Headers: http.Header{}}
	if strings.TrimSpace(meta.RequestID) == "" {
		meta.RequestID = resp.Header.Get("x-request-id")
	}
	for k, values := range resp.Header {
		if publicResponseHeader(k) {
			meta.Headers[k] = append([]string(nil), values...)
		}
	}
	return meta
}

func newAPIError(meta ResponseMetadata, body map[string]any, fallbackMessage string) *APIError {
	message := stringField(body, "message")
	if message == "" {
		message = stringField(body, "Message")
	}
	if message == "" {
		message = fallbackMessage
	}
	details := body["details"]
	if details == nil {
		details = body["Details"]
	}
	denied := body["accessDeniedDetail"]
	if denied == nil {
		denied = body["AccessDeniedDetail"]
	}
	code, rawCode := serviceErrorCode(body)
	return &APIError{
		RawCode: rawCode, StatusCode: meta.StatusCode, Code: code, Message: message, RequestID: meta.RequestID,
		Headers: meta.Headers, Details: details, AccessDeniedDetail: denied,
	}
}

// serviceErrorCode also accepts numeric business codes used by the instance gateway.
func serviceErrorCode(body map[string]any) (string, any) {
	for _, key := range []string{"code", "Code"} {
		switch value := body[key].(type) {
		case string:
			return value, value
		case json.Number:
			return value.String(), value
		}
	}
	return "", nil
}

// Pagination tokens are consumed by the relevant adapter before the public header filter.
func publicResponseHeader(k string) bool {
	k = strings.ToLower(k)
	for _, sensitive := range []string{"auth", "token", "cookie", "signature", "credential", "secret", "api-key", "access-key"} {
		if strings.Contains(k, sensitive) {
			return false
		}
	}
	return true
}
