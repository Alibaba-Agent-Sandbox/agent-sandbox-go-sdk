package sandbox

import (
	"context"
	"encoding/json"
	"net/url"
)

const regionalPOPVersion = "2026-08-20"

// A regional POP gateway can return a service rejection inside an HTTP success.
func (c *Client) regionalPOP(ctx context.Context, action, method, path string, query url.Values, body map[string]any) (wireResponse, error) {
	r, err := c.pop(ctx, action, regionalPOPVersion, method, path, query, body)
	rule, checksReceipt := regionalReceipts[action]
	if err != nil || !checksReceipt {
		return r, err
	}
	ok, present := r.Body["success"].(bool)
	status, _ := r.Body["httpStatusCode"].(json.Number)
	embedded, _ := status.Int64()
	_, rawCode := serviceErrorCode(r.Body)
	code, _ := rawCode.(string)
	if rule.statusFields && (present && !ok || embedded >= 400 && embedded <= 599) || code != "" && code != rule.code {
		return r, newAPIError(r.Metadata, r.Body, "")
	}
	return r, nil
}
