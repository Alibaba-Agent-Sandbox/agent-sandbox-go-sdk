package sandbox

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func (s popLive) keyLifecycle(t *testing.T) {
	if os.Getenv("SANDBOX_GO_LIVE_KEY_WRITES") != "1" {
		t.Skip("set SANDBOX_GO_LIVE_KEY_WRITES=1 only for an authorized, disposable Team key lifecycle")
	}
	s.exerciseOwnedKey(t)
}

func (s popLive) exerciseOwnedKey(t *testing.T) {
	teamName := s.marker + "keys"
	teamMatches := func(row liveObject) bool { return row["name"] == teamName && row["description"] == s.marker }
	prior, err := s.listMatch(t, "Team.List", "teams", liveObject{"name": teamName}, func(row liveObject) bool { return row["name"] == teamName })
	if err != nil || prior != nil {
		t.Fatal("cannot confirm that the test Team name is unused")
	}
	teamID := s.createOwned(t, "Team", "team", "teamId", liveObject{"name": teamName, "description": s.marker}, liveObject{"name": teamName}, teamMatches)
	if teamID == "" {
		return
	}
	if teamID == s.team {
		t.Fatal("the test Team must differ from the configured Team")
	}

	// A scoped deletion is independent of subtest selection and of previous failure.
	// Never delete a Team that unexpectedly acquired someone else's key.
	defer func() {
		req := liveObject{"teamId": teamID}
		info, e := s.call(t, "Team.GetInfo", req)
		if popNotFound("Team", e) {
			return
		}
		if e != nil || !teamMatches(popChild(info, "team")) || popChild(info, "team")["teamId"] != teamID {
			t.Error("cannot verify the new Team before cleanup")
			return
		}
		page, e := s.call(t, "APIKey.List", liveObject{"teamId": teamID, "maxResults": 1})
		items, ok := page["apiKeys"].([]any)
		if e != nil || !ok || len(items) != 0 || popStr(page, "nextToken") != "" {
			t.Error("new Team still has keys or could not be checked")
			return
		}
		_, e = s.call(t, "Team.Delete", req)
		if e != nil && !popNotFound("Team", e) {
			t.Errorf("remove new Team: %v", popLiveError(e))
		}
		s.confirmRemoval(t, "Team", "teams", req, liveObject{"name": teamName}, func(row liveObject) bool { return row["teamId"] == teamID || row["name"] == teamName })
	}()
	if t.Failed() {
		return
	}
	name := s.marker + "key"
	page, err := s.call(t, "APIKey.List", liveObject{"teamId": teamID, "maxResults": 1})
	items, ok := page["apiKeys"].([]any)
	if err != nil || !ok || len(items) != 0 || popStr(page, "nextToken") != "" {
		t.Fatal("refusing to create a key in a nonempty or unverified Team")
	}

	// With an empty Team, a gateway read must stop before any key is created.
	_, err = s.client.Sandbox.List(t.Context(), ListSandboxesRequest{TeamID: teamID, MaxResults: Ptr(1)})
	var missing *TeamKeyError
	if !errors.As(err, &missing) || !strings.Contains(missing.Reason, "no active key") {
		t.Fatalf("expected a missing key on the empty Team: %v", popLiveError(err))
	}
	page, err = s.call(t, "APIKey.List", liveObject{"teamId": teamID, "maxResults": 1})
	items, ok = page["apiKeys"].([]any)
	if err != nil || !ok || len(items) != 0 || popStr(page, "nextToken") != "" {
		t.Fatal("RAM lookup did not leave the Team key list empty")
	}

	var id, original, replacement string
	// Only an ambiguous create can trigger recovery by the scoped, unique name.
	// A clear rejection, including a name conflict, never authorizes adopting a key.
	uncertain, removed, deleteSent := false, false, false
	defer func() {
		if removed {
			return
		}
		if id == "" && uncertain {
			popUntil(t, 45*time.Second, func() (bool, error) {
				row, e := s.listMatch(t, "APIKey.List", "apiKeys", liveObject{"teamId": teamID, "name": name}, func(row liveObject) bool { return row["teamId"] == teamID && row["name"] == name })
				if e != nil {
					return false, e
				}
				id = popStr(row, "apiKeyId")
				return id != "", nil
			})
		}
		if id != "" {
			s.eraseOwnedKey(t, teamID, name, id, &deleteSent)
		}
	}()
	expires := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	if !t.Run("APIKey.Create", func(t *testing.T) {
		response, e := s.call(t, "APIKey.Create", liveObject{"teamId": teamID, "name": name, "expireTime": expires})
		if e != nil {
			uncertain = !popRejected(e)
			t.Fatalf("create key: %v", popLiveError(e))
		}
		row := popChild(response, "apiKey")
		if row["teamId"] != teamID || popStr(row, "apiKeyId") == "" {
			uncertain = true
			t.Fatal("creation did not return a scoped key ID")
		}
		candidate := popStr(row, "apiKeyId")
		detail, e := s.call(t, "APIKey.GetInfo", liveObject{"teamId": teamID, "apiKeyId": candidate})
		if e != nil || !ownedKey(popChild(detail, "apiKey"), teamID, name, candidate) {
			uncertain = true
			t.Fatal("new key identity was not confirmed by its detail")
		}
		id = candidate
		original = popStr(row, "apiKeyValue")
		if !printableToken(original) {
			t.Fatal("no usable plaintext in the create result")
		}
		s.verifyKeyAccess(t, teamID, original, true)
	}) || id == "" {
		return
	}

	req := liveObject{"teamId": teamID, "apiKeyId": id}
	if !t.Run("APIKey.Reset", func(t *testing.T) {
		response, e := s.call(t, "APIKey.Reset", req)
		if e != nil {
			t.Fatalf("reset key: %v", popLiveError(e))
		}
		row := popChild(response, "apiKey")
		replacement = popStr(row, "apiKeyValue")
		if row["teamId"] != teamID || popStr(row, "apiKeyId") != id || !printableToken(replacement) ||
			subtle.ConstantTimeCompare([]byte(original), []byte(replacement)) == 1 {
			t.Fatal("reset did not return a different credential for the same key ID")
		}
		s.verifyKeyAccess(t, teamID, replacement, true)
		s.verifyKeyAccess(t, teamID, original, false)
	}) || replacement == "" {
		return
	}
	if !t.Run("APIKey.Update", func(t *testing.T) {
		s.deactivateOwnedKey(t, teamID, name, id)
		s.verifyKeyAccess(t, teamID, replacement, false)
	}) {
		return
	}
	t.Run("APIKey.Delete", func(t *testing.T) { s.eraseOwnedKey(t, teamID, name, id, &deleteSent); removed = true })
}

func ownedKey(row liveObject, team, name, id string) bool {
	return id != "" && name != "" && team != "" && row["teamId"] == team && row["name"] == name && row["apiKeyId"] == id
}

// Authenticate a harmless Sandbox.List with the supplied plaintext. RAM is never
// used for that request. A permission error is not evidence of revocation.
func (s popLive) verifyKeyAccess(t *testing.T, team, secret string, wantActive bool) {
	t.Helper()
	c, err := NewClient(Config{Endpoint: s.client.endpoint, Credential: s.client.credential, APIKey: secret, APIKeyTeamID: team, SandboxEndpoint: s.client.sandboxEndpoint, HTTPClient: s.client.httpClient})
	if err != nil {
		t.Fatal("unable to bind the issued Team key")
	}
	popUntil(t, 30*time.Second, func() (bool, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, err := c.Sandbox.List(ctx, ListSandboxesRequest{TeamID: team, MaxResults: Ptr(1)})
		if err == nil {
			return wantActive, nil
		}
		var e *APIError
		if errors.As(err, &e) && e.StatusCode == http.StatusUnauthorized {
			return !wantActive, nil
		}
		return false, err
	})
}

func (s popLive) deactivateOwnedKey(t *testing.T, team, name, id string) {
	t.Helper()
	req := liveObject{"teamId": team, "apiKeyId": id}
	detail, err := s.call(t, "APIKey.GetInfo", req)
	row := popChild(detail, "apiKey")
	if err != nil || !ownedKey(row, team, name, id) {
		t.Fatal("cannot confirm the key to deactivate")
	}
	switch popStr(row, "status") {
	case "inactive":
		return
	case "active":
		_, err = s.call(t, "APIKey.Update", liveObject{"teamId": team, "apiKeyId": id, "status": "inactive"})
		if err != nil {
			t.Fatalf("deactivate the test key: %v", popLiveError(err))
		}
	default:
		t.Fatal("unexpected state of the test key")
	}
	popUntil(t, 30*time.Second, func() (bool, error) {
		detail, err := s.call(t, "APIKey.GetInfo", req)
		if err != nil {
			return false, err
		}
		row := popChild(detail, "apiKey")
		if !ownedKey(row, team, name, id) {
			return false, errors.New("key ownership changed")
		}
		return row["status"] == "inactive", nil
	})
}

func (s popLive) eraseOwnedKey(t *testing.T, team, name, id string, deleteSent *bool) {
	t.Helper()
	req := liveObject{"teamId": team, "apiKeyId": id}
	response, err := s.call(t, "APIKey.GetInfo", req)
	if !popNotFound("APIKey", err) && !*deleteSent {
		if err != nil || !ownedKey(popChild(response, "apiKey"), team, name, id) {
			t.Fatal("cannot confirm the key to delete")
		}
		s.deactivateOwnedKey(t, team, name, id)
		*deleteSent = true
		_, err = s.call(t, "APIKey.Delete", req)
		if err != nil && !popNotFound("APIKey", err) {
			t.Errorf("delete the test key: %v", popLiveError(err))
		}
	}
	s.confirmRemoval(t, "APIKey", "apiKeys", req, liveObject{"teamId": team}, func(row liveObject) bool { return row["apiKeyId"] == id || row["name"] == name })
}

// Confirm both observations even when the server committed a DELETE but its reply was lost.
func (s popLive) confirmRemoval(t *testing.T, group, rows string, identity, filter liveObject, matches func(liveObject) bool) {
	t.Helper()
	popUntil(t, 30*time.Second, func() (bool, error) {
		_, getErr := s.call(t, group+".GetInfo", identity)
		row, listErr := s.listMatch(t, group+".List", rows, filter, matches)
		if getErr != nil && !popNotFound(group, getErr) {
			return false, getErr
		}
		return popNotFound(group, getErr) && row == nil, listErr
	})
}
