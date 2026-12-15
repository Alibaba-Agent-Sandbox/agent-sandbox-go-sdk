package sandbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

func domainEdgePage(number, size, total int, names []string, token any) map[string]any {
	rows := make([]any, len(names))
	for i, name := range names {
		rows[i] = map[string]any{"domainName": name}
	}
	return map[string]any{"customDomains": rows, "pageNumber": number, "pageSize": size, "total": total, "nextToken": token}
}

func TestDomainContinuationFollowsServiceMode(t *testing.T) {
	for _, sample := range []struct {
		name    string
		request ListCustomDomainsRequest
		pages   []map[string]any
		queries []url.Values
	}{
		{"cursor-to-numeric", ListCustomDomainsRequest{NextToken: Ptr("cursor-p2")},
			[]map[string]any{domainEdgePage(2, 2, 5, []string{"three.test", "four.test"}, nil), domainEdgePage(3, 2, 5, []string{"five.test"}, nil)},
			[]url.Values{{"nextToken": {"cursor-p2"}}, {"pageNumber": {"3"}, "pageSize": {"2"}}}},
		{"numeric-to-cursor", ListCustomDomainsRequest{PageNumber: Ptr(1), PageSize: Ptr(10)},
			[]map[string]any{domainEdgePage(1, 10, 11, []string{"first.test"}, "tok2"), domainEdgePage(2, 10, 11, []string{"last.test"}, nil)},
			[]url.Values{{"pageNumber": {"1"}, "pageSize": {"10"}}, {"nextToken": {"tok2"}}}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			var queries []url.Values
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				index := len(queries)
				queries = append(queries, r.URL.Query())
				if index >= len(sample.pages) {
					t.Error("requested an extra page")
					w.WriteHeader(500)
					return
				}
				w.Header().Set("X-Acs-Request-Id", fmt.Sprintf("page-%d", index))
				json.NewEncoder(w).Encode(sample.pages[index])
			}))
			defer server.Close()
			client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
			if err != nil {
				t.Fatal(err)
			}
			page, err := client.CustomDomain.List(t.Context(), sample.request)
			for index, expected := range sample.pages {
				if index > 0 {
					page, err = page.NextPage(t.Context())
				}
				if err != nil {
					t.Fatal(err)
				}
				if page.ResponseMetadata.RequestID != fmt.Sprintf("page-%d", index) || pointerValue(page.PageNumber) != expected["pageNumber"].(int) || len(page.CustomDomains) != len(expected["customDomains"].([]any)) {
					t.Fatalf("lost page or receipt: %#v", page)
				}
			}
			if _, err := page.NextPage(t.Context()); !errors.Is(err, io.EOF) {
				t.Fatal("expected final page", err)
			}
			if !reflect.DeepEqual(queries, sample.queries) {
				t.Fatalf("queries: %#v; want %#v", queries, sample.queries)
			}
		})
	}
}

func TestDomainRepeatedNumericSuccessorKeepsCurrentReceipt(t *testing.T) {
	var queries []url.Values
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		queries = append(queries, r.URL.Query())
		w.Header().Set("X-Acs-Request-Id", fmt.Sprintf("page-%d", len(queries)))
		json.NewEncoder(w).Encode(domainEdgePage(2, 2, 5, []string{"three.test", "four.test"}, nil))
	}))
	defer server.Close()
	client, err := NewClient(Config{Endpoint: server.URL, Credential: exampleRAM{}})
	if err != nil {
		t.Fatal(err)
	}
	first, err := client.CustomDomain.List(t.Context(), ListCustomDomainsRequest{NextToken: Ptr("cursor-p2")})
	if err != nil {
		t.Fatal(err)
	}
	repeated, err := first.NextPage(t.Context())
	var invalid *PaginationError
	if !errors.As(err, &invalid) || invalid.RequestID != "page-2" || invalid.LastResult != repeated || pointerValue(repeated.PageNumber) != 2 {
		t.Fatalf("lost current receipt: %#v %v", repeated, err)
	}
	if _, err := repeated.NextPage(t.Context()); !errors.Is(err, io.EOF) {
		t.Fatal("repeated page did not stop", err)
	}
	want := []url.Values{{"nextToken": {"cursor-p2"}}, {"pageNumber": {"3"}, "pageSize": {"2"}}}
	if !reflect.DeepEqual(queries, want) {
		t.Fatalf("queries: %#v", queries)
	}
}
