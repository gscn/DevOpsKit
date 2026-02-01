package asn

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_BatchLookup(t *testing.T) {
	// Mock ip-api batch response
	body := []map[string]interface{}{
		{"query": "8.8.8.8", "status": "success", "country": "United States", "as": "AS15169 Google LLC", "org": "Google LLC"},
		{"query": "1.1.1.1", "status": "success", "country": "Australia", "as": "AS13335 Cloudflare, Inc.", "org": "Cloudflare, Inc."},
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		var ips []string
		if err := json.NewDecoder(r.Body).Decode(&ips); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}
		if len(ips) != 2 {
			t.Errorf("expected 2 IPs, got %d", len(ips))
		}
		_ = json.NewEncoder(w).Encode(body)
	}))
	defer srv.Close()

	cli := NewClient(srv.URL, 0, nil)
	results, err := cli.BatchLookup([]string{"8.8.8.8", "1.1.1.1"})
	if err != nil {
		t.Fatalf("BatchLookup: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].IP != "8.8.8.8" || results[0].ASN != "AS15169" || !results[0].OK {
		t.Errorf("first result: ip=%s asn=%s ok=%v", results[0].IP, results[0].ASN, results[0].OK)
	}
	if results[1].IP != "1.1.1.1" || results[1].ASN != "AS13335" || !results[1].OK {
		t.Errorf("second result: ip=%s asn=%s ok=%v", results[1].IP, results[1].ASN, results[1].OK)
	}
}

func TestClient_BatchLookup_Empty(t *testing.T) {
	cli := NewClient("http://example.com", 0, nil)
	results, err := cli.BatchLookup(nil)
	if err != nil {
		t.Fatalf("BatchLookup: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestExtractASN(t *testing.T) {
	if g := extractASN("AS15169 Google LLC"); g != "AS15169" {
		t.Errorf("extractASN: got %q", g)
	}
	if g := extractASN("AS13335"); g != "AS13335" {
		t.Errorf("extractASN: got %q", g)
	}
	if g := extractASN(""); g != "" {
		t.Errorf("extractASN empty: got %q", g)
	}
}
