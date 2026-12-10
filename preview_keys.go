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
	switch val(k.Status) {
	case "inactive":
		return false, nil
	case "active":
	default:
		return false, &TeamKeyError{"unknown Team key status"}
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
	c.keyState.Lock()
	saved, owns := c.keyState.created[team]
	c.keyState.Unlock()
	if owns {
		return c.describeTeamKey(ctx, team, saved.id)
	}
	pager, err := c.APIKey.Pages(ListAPIKeysRequest{TeamID: team, Status: Ptr("active"), MaxResults: Ptr(int32(100))})
	if err != nil {
		return "", err
	}
	seen := map[string]bool{}
	selected := ""
	var pages int64
	total := int64(-1)
	for {
		page, err := pager.NextPage(ctx)
		if errors.Is(err, io.EOF) {
			break
		}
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
				if selected != "" {
					return "", &TeamKeyError{"multiple active Team keys; configure APIKey and APIKeyTeamID"}
				}
				selected = id
			}
		}
	}
	if int64(len(seen)) != total {
		return "", &TeamKeyError{"incomplete Team key listing"}
	}
	if selected != "" {
		return c.describeTeamKey(ctx, team, selected)
	}
	if !c.createKey {
		return "", &TeamKeyError{"no active key; configure a Team key or explicitly enable creation"}
	}
	c.keyState.Lock()
	if c.keyState.attempted[team] {
		c.keyState.Unlock()
		return "", &TeamKeyError{"key creation already requested; check the Team before retrying"}
	}
	c.keyState.attempted[team] = true
	c.keyState.Unlock()
	r, err := c.APIKey.Create(ctx, CreateAPIKeyRequest{TeamID: team, Name: Ptr("agent-sandbox-sdk-preview")})
	if err != nil {
		if _, notSent := err.(*unsentControlError); notSent {
			// Only the caller that claimed this creation may release it. A
			// confirmed pre-send cancellation or signing failure is safe to retry.
			c.keyState.Lock()
			delete(c.keyState.attempted, team)
			c.keyState.Unlock()
		}
		return "", err
	}
	return c.resolvedKey(r.APIKey, team, "", true)
}

func (c *Client) describeTeamKey(ctx context.Context, team, id string) (string, error) {
	r, err := c.APIKey.GetInfo(ctx, DescribeAPIKeyRequest{TeamID: team, APIKeyID: id})
	if err != nil {
		return "", err
	}
	return c.resolvedKey(r.APIKey, team, id, false)
}

func (c *Client) resolvedKey(k APIKeyInfo, team, expected string, created bool) (string, error) {
	ok, err := validTeamKey(k, team)
	if err != nil {
		return "", err
	}
	id := val(k.APIKeyID)
	if !ok || expected != "" && id != expected {
		return "", &TeamKeyError{"Team key does not match selected identity and status"}
	}
	value, mask := val(k.APIKeyValue), val(k.APIKeyMask)
	c.keyState.Lock()
	defer c.keyState.Unlock()
	saved, ours := c.keyState.created[team]
	if ours && saved.id != id {
		return "", &TeamKeyError{"previously issued key identity changed"}
	}
	if strings.HasPrefix(value, "e2b_") && len(value) > 4 && printableToken(value) && !strings.Contains(value, "*") && value != mask {
		if ours && saved.value != value {
			return "", &TeamKeyError{"previously issued key was rotated"}
		}
		if created {
			c.keyState.created[team] = issuedKey{id, value}
		}
		return value, nil
	}
	if ours && !created && len(saved.value) >= 12 {
		savedMask := saved.value[:8] + "****" + saved.value[len(saved.value)-4:]
		if (mask == "" || mask == savedMask) && (value == "" || value == savedMask) {
			return saved.value, nil
		}
	}
	return "", &TeamKeyError{"Team key plaintext unavailable; configure an explicit key"}
}
