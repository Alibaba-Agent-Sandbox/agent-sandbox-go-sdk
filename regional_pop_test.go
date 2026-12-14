package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegionalDomainPaginationAndServiceRefusal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/pop/2026-08-20/custom-domains" || r.Header.Get("x-acs-version") != "2026-08-20" || r.Header.Get("x-acs-action") != "ListCustomDomains" {
			t.Errorf("incorrect regional route or signing version")
		}
		q := r.URL.Query()
		n := q.Get("pageNumber")
		if n == "3" {
			fmt.Fprint(w, `{"success":false,"httpStatusCode":403,"code":"Denied","message":"test refusal","requestId":"failure-3"}`)
			return
		}
		if q.Get("pageSize") != "1" || (n != "1" && n != "2") || q.Has("nextToken") {
			t.Errorf("unexpected domain pagination query %v", q)
		}
		w.Header().Set("x-acs-request-id", "page-"+n)
		json.NewEncoder(w).Encode(map[string]any{"customDomains": []any{map[string]any{"domainName": "domain-" + n}}, "pageNumber": json.Number(n), "pageSize": 1, "total": 2, "success": true})
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	p, err := c.CustomDomain.List(ctx, ListCustomDomainsRequest{PageNumber: Ptr(1), PageSize: Ptr(1)})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.CustomDomains) != 1 || pointerValue(p.CustomDomains[0].DomainName) != "domain-1" || p.ResponseMetadata.RequestID != "page-1" {
		t.Fatal("incorrect first page")
	}
	p, err = p.NextPage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.CustomDomains) != 1 || pointerValue(p.CustomDomains[0].DomainName) != "domain-2" || p.ResponseMetadata.RequestID != "page-2" {
		t.Fatal("incorrect second page")
	}
	if _, err = p.NextPage(ctx); !errors.Is(err, io.EOF) {
		t.Fatalf("last page: %v", err)
	}
	_, err = c.CustomDomain.List(ctx, ListCustomDomainsRequest{PageNumber: Ptr(3)})
	var refusal *APIError
	if !errors.As(err, &refusal) || refusal.StatusCode != 200 || refusal.Code != "Denied" || refusal.RequestID != "failure-3" {
		t.Fatalf("regional service rejection: %v", err)
	}
}

func TestRegionalDocumentedReceiptFields(t *testing.T) {
	cases := []struct{ name, body string }{
		{"code", `{"code":"AccessDenied","message":"refused"}`},
		{"success", `{"success":false,"message":"refused"}`},
		{"http", `{"httpStatusCode":403,"message":"refused"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("x-acs-request-id", "regional-query")
				io.WriteString(w, tc.body)
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			for _, fn := range []func() error{
				func() error { _, err := c.CustomDomain.List(ctx, ListCustomDomainsRequest{}); return err },
				func() error {
					_, err := c.Metrics.GetInfo(ctx, GetMetricDataRequest{MetricNames: []string{"cpuUsedCores"}, Period: 60})
					return err
				},
				func() error {
					_, err := c.ResourceUsage.GetInfo(ctx, GetResourceUsageRequest{
						UsageNames: []string{"activeVCPU"}, Granularity: "Hour", StartTime: "2026-12-11T00:00:00Z", EndTime: "2026-12-11T01:00:00Z",
					})
					return err
				},
			} {
				var e *APIError
				if err := fn(); !errors.As(err, &e) || e.StatusCode != 200 || e.RequestID != "regional-query" || e.Message != "refused" {
					t.Fatalf("regional service refusal: %v", err)
				}
				if tc.name == "code" && e.Code != "AccessDenied" {
					t.Fatalf("business code: %s", e.Code)
				}
			}
		})
	}
}

func TestRegionalDomainDetailUsesItsOwnResponseShape(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"domainName":"domain.example","code":"custom","success":false}`)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := c.CustomDomain.GetInfo(context.Background(), GetCustomDomainRequest{DomainName: "domain.example"})
	if err != nil || pointerValue(r.DomainName) != "domain.example" {
		t.Fatalf("domain detail: %v", err)
	}
}

func TestRegionalDomainDeleteUsesOnlyItsDocumentedCode(t *testing.T) {
	for _, tc := range []struct {
		code  string
		fails bool
	}{{"200", false}, {"AccessDenied", true}} {
		t.Run(tc.code, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("x-acs-request-id", "domain-delete")
				json.NewEncoder(w).Encode(map[string]any{"code": tc.code, "success": false, "httpStatusCode": 400})
			}))
			defer server.Close()
			c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			result, err := c.CustomDomain.Delete(context.Background(), DeleteCustomDomainRequest{DomainName: "domain.example"})
			if tc.fails {
				var e *APIError
				if !errors.As(err, &e) || e.Code != tc.code || e.StatusCode != 200 || e.RequestID != "domain-delete" {
					t.Fatalf("wrong service error: %v", err)
				}
			} else if err != nil || result.ResponseMetadata.RequestID != "domain-delete" {
				t.Fatalf("wrong deletion receipt: %v", err)
			}
		})
	}
}

func TestDomainPagingUsesServicePositionAndSeparatesTokens(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		w.Header().Set("X-Acs-Request-Id", "domain-page")
		row := map[string]any{"customDomains": []any{}, "pageNumber": 1, "pageSize": 1, "total": 3}
		switch {
		case q.Get("pageNumber") == "9" || (q.Get("pageNumber") == "2" && q.Has("nextToken") && q.Get("nextToken") == ""):
		case q.Get("pageNumber") == "2" && !q.Has("nextToken"):
			row["nextToken"] = "2"
		case q.Get("nextToken") == "2" && !q.Has("pageNumber"):
		default:
			t.Error("unexpected domain query", q)
		}
		json.NewEncoder(w).Encode(row)
	}))
	defer server.Close()
	c, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	for _, start := range []ListCustomDomainsRequest{
		{PageNumber: Ptr(9), PageSize: Ptr(1)},
		{PageNumber: Ptr(2), PageSize: Ptr(1), NextToken: Ptr("")},
	} {
		page, err := c.CustomDomain.List(ctx, start)
		if err != nil {
			t.Fatal(err)
		}
		page, err = page.NextPage(ctx)
		if err != nil || val(page.NextToken) != "2" {
			t.Fatal(page, err)
		}
		page, err = page.NextPage(ctx)
		var repeated *PaginationError
		if !errors.As(err, &repeated) || repeated.LastResult != page || repeated.RequestID != "domain-page" {
			t.Fatal(err)
		}
	}
}
