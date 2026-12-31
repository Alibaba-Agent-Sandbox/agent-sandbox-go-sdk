package sandbox

import (
	"context"
	"errors"
	"io"
	"regexp"
	"strings"
	"time"
)

// TeamKeyError means RAM could not select a usable key for precisely one Team.
type TeamKeyError struct{ Reason string }

func (e *TeamKeyError) Error() string { return "sandbox: " + e.Reason }

func val(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

var keyExpiry = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.[0-9]+)?(?:[Zz]|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9])$`)

func validTeamKey(k APIKeyInfo, team string) (bool, error) {
	if val(k.TeamID) != team || val(k.APIKeyID) == "" {
		return false, &TeamKeyError{"key identity or Team was not confirmed"}
	}
	status := val(k.Status)
	if status == "" {
		return false, &TeamKeyError{"unknown Team key status"}
	}
	if status != "active" {
		return false, nil
	}
	if expiry := val(k.ExpireTime); expiry != "" {
		if !keyExpiry.MatchString(expiry) {
			return false, &TeamKeyError{"unknown Team key expiry"}
		}
		t, err := time.Parse(time.RFC3339Nano, strings.ToUpper(expiry))
		if err != nil {
			return false, &TeamKeyError{"unknown Team key expiry"}
		}
		return t.After(time.Now()), nil
	}
	return true, nil
}

func (c *Client) teamKey(ctx context.Context, team string) (string, error) {
	page, err := c.APIKey.List(ctx, ListAPIKeysRequest{
		TeamID: Ptr(team), Status: Ptr("active"), PageNumber: Ptr(int32(1)), MaxResults: Ptr(int32(100)),
	})
	if err != nil {
		return "", err
	}
	seen := map[string]bool{}
	var candidates []string
	var pages int64
	total := int64(-1)
	for ; !errors.Is(err, io.EOF); page, err = page.NextPage(ctx) {
		if err != nil {
			return "", err
		}
		pages++
		count, ok := numberAsInt(page.ResponseMetadata.EnvelopeFields["total"])
		number, nok := numberAsInt(page.ResponseMetadata.EnvelopeFields["pageNumber"])
		if !ok || !nok || number != pages || count < 0 || total >= 0 && total != count {
			return "", &TeamKeyError{"Team key listing changed during lookup"}
		}
		total = count
		for _, k := range page.APIKeys {
			active, err := validTeamKey(k, team)
			if err != nil {
				return "", err
			}
			id := val(k.APIKeyID)
			if seen[id] {
				return "", &TeamKeyError{"repeated key in Team listing"}
			}
			seen[id] = true
			if active {
				candidates = append(candidates, id)
			}
		}
	}
	if int64(len(seen)) != total {
		return "", &TeamKeyError{"incomplete Team key listing"}
	}
	if len(candidates) == 0 {
		return "", &TeamKeyError{"no active key; configure a Team key or call APIKey.Create explicitly"}
	}
	var lastErr error
	for _, selected := range candidates {
		r, err := c.APIKey.GetInfo(ctx, DescribeAPIKeyRequest{TeamID: Ptr(team), APIKeyID: selected})
		if err != nil {
			return "", err
		}
		k := r.APIKey
		ok, err := validTeamKey(k, team)
		if err != nil {
			lastErr = err
			continue
		}
		if !ok || val(k.APIKeyID) != selected {
			lastErr = &TeamKeyError{"Team key does not match selected identity and status"}
			continue
		}
		value, mask := val(k.APIKeyValue), val(k.APIKeyMask)
		if !printableToken(value) || strings.Contains(value, "*") || value == mask {
			lastErr = &TeamKeyError{"Team key plaintext unavailable; configure an explicit key"}
			continue
		}
		return value, nil
	}
	return "", lastErr
}
