package envd

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"connectrpc.com/connect"
)

// Some hosted gateways return {"code":404,"message":"..."} or a plain HTTP
// error, including on streaming RPCs. Keep valid Connect errors and their
// details intact; translate gateway statuses before Connect infers an RPC code.
type rpcHTTP struct{ connect.HTTPClient }

func (h rpcHTTP) Do(req *http.Request) (*http.Response, error) {
	res, err := h.HTTPClient.Do(req)
	if err != nil || res.StatusCode < 400 {
		return res, err
	}
	const maxError = 64 << 10
	body, err := io.ReadAll(io.LimitReader(res.Body, maxError+1))
	_ = res.Body.Close()
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Code    json.RawMessage
		Message string
	}
	status := res.StatusCode
	if len(body) <= maxError && json.Unmarshal(body, &envelope) == nil && len(envelope.Code) > 0 {
		if envelope.Code[0] == '"' {
			var code string
			if json.Unmarshal(envelope.Code, &code) == nil {
				for candidate := connect.CodeCanceled; candidate <= connect.CodeUnauthenticated; candidate++ {
					if candidate.String() == code {
						res.Body = io.NopCloser(bytes.NewReader(body))
						return res, nil
					}
				}
			}
		} else {
			var n int
			if json.Unmarshal(envelope.Code, &n) == nil && n >= 400 && n <= 599 {
				status = n
			}
		}
	}
	msg := strings.TrimSpace(envelope.Message)
	if msg == "" {
		msg = http.StatusText(status)
	}
	code, ok := statusCodes[status]
	if !ok {
		code = connect.CodeUnknown
	}
	return nil, connect.NewError(code, errors.New(msg))
}

var statusCodes = map[int]connect.Code{400: connect.CodeInvalidArgument, 401: connect.CodeUnauthenticated, 403: connect.CodePermissionDenied, 404: connect.CodeNotFound, 409: connect.CodeAlreadyExists, 413: connect.CodeResourceExhausted, 429: connect.CodeResourceExhausted, 499: connect.CodeCanceled, 500: connect.CodeInternal, 501: connect.CodeUnimplemented, 502: connect.CodeUnavailable, 503: connect.CodeUnavailable, 504: connect.CodeDeadlineExceeded, 505: connect.CodeUnimplemented}
