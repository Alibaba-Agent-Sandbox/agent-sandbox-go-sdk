package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aliyun/credentials-go/credentials"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type unavailableReviewRAM struct{}

func (unavailableReviewRAM) GetCredential() (*credentials.CredentialModel, error) {
	return nil, nil
}

type temporarilyUnavailableRAM struct {
	calls atomic.Int32
}

func (r *temporarilyUnavailableRAM) GetCredential() (*credentials.CredentialModel, error) {
	if r.calls.Add(1) == 2 { // The list was signed, the first CreateApiKey was not.
		return nil, errors.New("fixture credentials unavailable")
	}
	return exampleRAM{}.GetCredential()
}

func TestPreviewKeyReselectionAndRecoveryFromUnsignedCreate(t *testing.T) {
	var listed, created, described, instances atomic.Int32
	const (
		inactive int32 = iota + 1
		expired
		masked
		wrongTeam
		wrongID
		multipleKeys
		displayOnly
		invalidHeader
		missing
		maskedOnly
	)
	var detailStatus atomic.Int32
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.Header.Get("x-acs-action") {
		case "ListApiKeys":
			if req.URL.Query().Get("pageNumber") != "1" {
				t.Error("automatic key lookup must explicitly start at page 1")
			}
			listed.Add(1)
			switch {
			case created.Load() == 0 || detailStatus.Load() == missing:
				io.WriteString(w, `{"apiKeys":[],"pageNumber":1,"pageSize":100,"total":0}`)
			case detailStatus.Load() == multipleKeys:
				io.WriteString(w, `{"apiKeys":[{"teamID":"team","apiKeyID":"issued","status":"active"},{"teamID":"team","apiKeyID":"second","status":"active"}],"pageNumber":1,"pageSize":100,"total":2}`)
			default:
				io.WriteString(w, `{"apiKeys":[{"teamID":"team","apiKeyID":"issued","status":"active"}],"pageNumber":1,"pageSize":100,"total":1}`)
			}
		case "CreateApiKey":
			created.Add(1)
			io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","apiKeyValue":"e2b_local_fixture"}}`)
		case "DescribeApiKey":
			described.Add(1)
			if !strings.HasSuffix(req.URL.Path, "/issued") {
				t.Errorf("described an unexpected key path %q", req.URL.Path)
			}
			switch status := detailStatus.Load(); status {
			case 403, 404:
				w.WriteHeader(int(status))
				io.WriteString(w, `{"code":"Unavailable"}`)
			case inactive:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"inactive"}}`)
			case expired:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","expireTime":"2000-01-01T00:00:00Z"}}`)
			case masked:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","apiKeyValue":"e2b_loca****ture"}}`)
			case wrongTeam:
				io.WriteString(w, `{"apiKey":{"teamID":"other","apiKeyID":"issued","status":"active"}}`)
			case wrongID:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"replacement","status":"active"}}`)
			case displayOnly:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","apiKeyValue":"display","apiKeyMask":"display"}}`)
			case invalidHeader:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","apiKeyValue":"invalid\nheader"}}`)
			case maskedOnly:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","apiKeyMask":"e2b_loca****ture"}}`)
			default:
				io.WriteString(w, `{"apiKey":{"teamID":"team","apiKeyID":"issued","status":"active","apiKeyValue":"rotated-fixture"}}`)
			}
		case "":
			expected := "e2b_local_fixture"
			if instances.Add(1) > 1 {
				expected = "rotated-fixture"
			}
			if req.URL.Path != "/sandboxes/instance" || req.Header.Get("X-API-Key") != expected {
				t.Error("wrong instance or Team key")
			}
			io.WriteString(w, `{"sandboxID":"instance","state":"running"}`)
		default:
			t.Errorf("unexpected API %q", req.Header.Get("x-acs-action"))
		}
	}))
	defer svr.Close()
	c, err := NewClient(Config{Endpoint: svr.URL, SandboxEndpoint: svr.URL, Credential: &temporarilyUnavailableRAM{}, CreateAPIKeyIfMissing: true})
	if err != nil {
		t.Fatal(err)
	}
	request := GetSandboxRequest{TeamID: "team", SandboxID: "instance"}
	if _, err := c.Sandbox.GetInfo(t.Context(), request); !errors.Is(err, errRAMCredential) || listed.Load() != 1 || created.Load() != 0 {
		t.Fatalf("unsigned create: error %v, lists %d, creates %d", err, listed.Load(), created.Load())
	}
	for range 2 {
		if _, err := c.Sandbox.GetInfo(t.Context(), request); err != nil {
			t.Fatal(err)
		}
	}
	if listed.Load() != 3 || created.Load() != 1 || described.Load() != 1 || instances.Load() != 2 {
		t.Fatal("expected a new lookup and the current plaintext on the next call")
	}
	for _, status := range []int32{inactive, expired, masked, wrongTeam, wrongID, multipleKeys, displayOnly, invalidHeader, missing, maskedOnly, 403, 404} {
		lists, details := listed.Load(), described.Load()
		if status != multipleKeys && status != missing {
			details++
		}
		detailStatus.Store(status)
		_, err := c.Sandbox.GetInfo(t.Context(), request)
		if err == nil || listed.Load() != lists+1 || described.Load() != details {
			t.Fatalf("unexpected lookup for case %d: %v", status, err)
		}
		if status >= 400 {
			var remote *APIError
			if !errors.As(err, &remote) || remote.StatusCode != int(status) {
				t.Fatalf("describe status %d was lost: %v", status, err)
			}
		}
	}
	if created.Load() != 1 || instances.Load() != 2 {
		t.Fatalf("lists %d, creates %d, describes %d, instance requests %d", listed.Load(), created.Load(), described.Load(), instances.Load())
	}
}

func TestNumberedPagesPreserveRowsAndUseReturnedPage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("x-acs-action") {
		case "ListTeams":
			io.WriteString(w, `{"teams":[{"teamID":"a"},{"teamID":"b"}],"pageNumber":1,"pageSize":1,"total":2}`)
		case "ListApiKeys":
			io.WriteString(w, `{"apiKeys":[{"teamID":"t","apiKeyID":"k","status":"active"}],"pageNumber":2,"pageSize":20,"total":0}`)
		default:
			t.Error("unexpected request after incomplete key listing")
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	teams, err := c.Team.List(ctx, ListTeamsRequest{PageNumber: Ptr(int32(8))})
	if err != nil || len(teams.Teams) != 2 || val(teams.NextToken) != "2" || teams.ResponseMetadata.EnvelopeFields["pageNumber"] != int64(1) {
		t.Fatal(teams, err)
	}
	var repeated *PaginationError
	if _, err = teams.NextPage(ctx); !errors.As(err, &repeated) || repeated.Reason != "repeated cursor" {
		t.Fatal(err)
	}
	for _, start := range []ListTeamsRequest{{PageNumber: Ptr(int32(2))}, {NextToken: Some("2")}} {
		page, err := c.Team.List(ctx, start)
		if !errors.As(err, &repeated) || repeated.LastResult != page || len(page.Teams) != 2 {
			t.Fatal("expected repeated starting page with both rows preserved", err)
		}
	}
	keys, err := c.APIKey.List(ctx, ListAPIKeysRequest{TeamID: Ptr("t")})
	if err != nil || len(keys.APIKeys) != 1 || keys.NextToken != nil || keys.ResponseMetadata.EnvelopeFields["total"] != int64(0) {
		t.Fatal(keys, err)
	}
	var incomplete *TeamKeyError
	if _, err = c.teamKey(ctx, "t"); !errors.As(err, &incomplete) {
		t.Fatal("automatic lookup must reject a skipped key page", err)
	}
}

func TestPreviewNumberedPagesUseServiceTotalsPastPage10000(t *testing.T) {
	for _, total := range []int{10_000, 10_001} {
		t.Run(strconv.Itoa(total), func(t *testing.T) {
			var requests atomic.Int32
			svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				requests.Add(1)
				number := 1
				if query := req.URL.Query(); query.Has("pageNumber") {
					number, _ = strconv.Atoi(query.Get("pageNumber"))
					if number < 9_999 || number > total {
						t.Errorf("unexpected page %d, first request must omit pageNumber", number)
					}
				}
				payload := map[string]any{"pageNumber": number, "pageSize": 1, "total": total}
				switch req.Header.Get("x-acs-action") {
				case "ListTeams":
					payload["teams"] = []any{map[string]any{"teamID": "team"}}
				case "ListApiKeys":
					payload["apiKeys"] = []any{map[string]any{"teamID": "team", "apiKeyID": "key"}}
				default:
					t.Error("unexpected operation")
				}
				_ = json.NewEncoder(w).Encode(payload)
			}))
			defer svr.Close()
			c, err := NewClient(Config{Endpoint: svr.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			q := ListTeamsRequest{MaxResults: Ptr(int32(1))}
			first, err := c.Team.List(t.Context(), q)
			if err != nil || val(first.NextToken) != "2" {
				t.Fatal(err)
			}
			q.NextToken = Some("9999")
			before, err := c.Team.List(t.Context(), q)
			if err != nil || val(before.NextToken) != "10000" {
				t.Fatalf("page 9999: %v, %v", before, err)
			}
			last, err := before.NextPage(t.Context())
			if total > 10_000 {
				if err != nil || val(last.NextToken) != "10001" {
					t.Fatalf("page 10000: %v, %v", last, err)
				}
				last, err = last.NextPage(t.Context())
			}
			if err != nil || last == nil || len(last.Teams) != 1 || last.NextToken != nil || last.ResponseMetadata.EnvelopeFields["total"] != int64(total) {
				t.Fatalf("missing last Team page: %#v, %v", last, err)
			}
			if _, err := last.NextPage(t.Context()); !errors.Is(err, io.EOF) {
				t.Fatal(err)
			}
			keys := ListAPIKeysRequest{TeamID: Ptr("team"), MaxResults: Ptr(int32(1))}
			k, err := c.APIKey.List(t.Context(), keys)
			if err != nil || val(k.NextToken) != "2" {
				t.Fatal(err)
			}
			keys.NextToken = Some("10000")
			got, err := c.APIKey.List(t.Context(), keys)
			want := int32(5)
			if total > 10_000 {
				if err != nil || val(got.NextToken) != "10001" {
					t.Fatalf("key page 10000: %v, %v", got, err)
				}
				got, err = got.NextPage(t.Context())
				want += 2
			}
			if err != nil || got == nil || len(got.APIKeys) != 1 || got.NextToken != nil || requests.Load() != want {
				t.Fatalf("missing last key page or unexpected request count %d: %v", requests.Load(), err)
			}
		})
	}
}

func TestPreviewUnknownKeyCreateIsNotReplayed(t *testing.T) {
	for _, afterSend := range []bool{false, true} {
		t.Run(fmt.Sprintf("second_client_credential_error_%t", afterSend), func(t *testing.T) {
			testUnknownKeyCreate(t, afterSend)
		})
	}
}

func testUnknownKeyCreate(t *testing.T, nestedCredentialFailure bool) {
	var lists, creates atomic.Int32
	svr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("x-acs-action") {
		case "ListApiKeys":
			lists.Add(1)
			fmt.Fprint(w, `{"apiKeys":[],"pageNumber":1,"pageSize":100,"total":0}`)
		case "CreateApiKey":
			creates.Add(1)
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprint(w, `{"code":"Unknown"}`)
		default:
			t.Error("unexpected request")
		}
	}))
	defer svr.Close()
	config := Config{Endpoint: svr.URL, SandboxEndpoint: svr.URL, Credential: exampleRAM{}, CreateAPIKeyIfMissing: true}
	if nestedCredentialFailure {
		other, err := NewClient(Config{Endpoint: svr.URL, Credential: unavailableReviewRAM{}})
		if err != nil {
			t.Fatal(err)
		}
		config.HTTPClient = &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			reply, err := http.DefaultTransport.RoundTrip(req)
			if err == nil && req.Header.Get("x-acs-action") == "CreateApiKey" {
				reply.Body.Close()
				_, err = other.Team.List(req.Context(), ListTeamsRequest{})
				return nil, err
			}
			return reply, err
		})}
	}
	c, err := NewClient(config)
	if err != nil {
		t.Fatal(err)
	}
	request := GetSandboxRequest{TeamID: "team", SandboxID: "instance"}
	_, first := c.Sandbox.GetInfo(t.Context(), request)
	_, second := c.Sandbox.GetInfo(t.Context(), request)
	var remote *APIError
	var claim *TeamKeyError
	if nestedCredentialFailure && !errors.Is(first, errRAMCredential) || !nestedCredentialFailure && (!errors.As(first, &remote) || remote.StatusCode != 502) {
		t.Fatalf("did not observe expected control error: %v", first)
	}
	if definiteProfileRejection(first) || !errors.As(second, &claim) || lists.Load() != 2 || creates.Load() != 1 {
		t.Fatalf("responses %v / %v, list %d, create %d", first, second, lists.Load(), creates.Load())
	}
}

type credentialFunc func() (*credentials.CredentialModel, error)

func (f credentialFunc) GetCredential() (*credentials.CredentialModel, error) { return f() }

func TestCancelAutomaticKeyCreationBeforeAndAfterSubmission(t *testing.T) {
	for _, afterSend := range []bool{false, true} {
		t.Run(fmt.Sprint(afterSend), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var lists, creates, signed int
			client, err := NewClient(Config{
				Endpoint: "https://pop.example", SandboxEndpoint: "https://sandbox.example", CreateAPIKeyIfMissing: true,
				Credential: credentialFunc(func() (*credentials.CredentialModel, error) {
					signed++
					if signed == 2 && !afterSend {
						cancel()
					}
					return exampleRAM{}.GetCredential()
				}),
				HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					body := `{"sandboxID":"one","state":"running"}`
					switch r.Header.Get("x-acs-action") {
					case "ListApiKeys":
						lists++
						body = `{"apiKeys":[],"pageNumber":1,"pageSize":100,"total":0}`
					case "CreateApiKey":
						creates++
						if afterSend {
							cancel()
							return nil, ctx.Err()
						}
						body = `{"apiKey":{"teamID":"team","apiKeyID":"test","status":"active","apiKeyValue":"e2b_local_fixture"}}`
					}
					return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}, nil
				})},
			})
			if err != nil {
				t.Fatal(err)
			}
			req := GetSandboxRequest{TeamID: "team", SandboxID: "one"}
			if _, err := client.Sandbox.GetInfo(ctx, req); !errors.Is(err, context.Canceled) {
				t.Fatalf("missing cancellation: %v", err)
			}
			_, err = client.Sandbox.GetInfo(t.Context(), req)
			var claimed *TeamKeyError
			if afterSend && !errors.As(err, &claimed) || !afterSend && err != nil || lists != 2 || creates != 1 {
				t.Fatalf("second call err %v, lists %d, creates %d", err, lists, creates)
			}
		})
	}
}
