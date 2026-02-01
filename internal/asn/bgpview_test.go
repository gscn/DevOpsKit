package asn

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBGPViewClient_GetPrefixes(t *testing.T) {
	// Mock BGPView API response
	mockResp := BGPViewPrefixResponse{
		Status:        "ok",
		StatusMessage: "",
		Data: &BGPViewPrefixData{
			IPv4Prefixes: []BGPViewPrefix{
				{Prefix: "8.8.8.0/24", IP: "8.8.8.0", CIDR: 24},
				{Prefix: "8.8.4.0/24", IP: "8.8.4.0", CIDR: 24},
			},
			IPv6Prefixes: []BGPViewPrefix{
				{Prefix: "2001:4860::/32", IP: "2001:4860::", CIDR: 32},
			},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/15169/prefixes" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(mockResp)
	}))
	defer srv.Close()

	cli := NewBGPViewClient(srv.URL, 0)
	result, err := cli.GetPrefixes("AS15169")
	if err != nil {
		t.Fatalf("GetPrefixes: %v", err)
	}
	if !result.OK {
		t.Fatalf("expected OK=true, got %v, note=%s", result.OK, result.Note)
	}
	if result.ASN != "AS15169" {
		t.Errorf("expected ASN=AS15169, got %s", result.ASN)
	}
	if result.IPv4Count != 2 {
		t.Errorf("expected IPv4Count=2, got %d", result.IPv4Count)
	}
	if result.IPv6Count != 1 {
		t.Errorf("expected IPv6Count=1, got %d", result.IPv6Count)
	}
}

func TestBGPViewClient_GetPrefixes_InvalidASN(t *testing.T) {
	cli := NewBGPViewClient("", 0)
	_, err := cli.GetPrefixes("")
	if err == nil {
		t.Error("expected error for empty ASN")
	}
}

func TestBGPViewClient_GetPrefixes_HTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	cli := NewBGPViewClient(srv.URL, 0)
	result, err := cli.GetPrefixes("12345")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.OK {
		t.Error("expected OK=false for HTTP 404")
	}
	if result.Note == "" {
		t.Error("expected Note to be set for HTTP error")
	}
}

func TestBGPViewClient_GetPrefixes_APIError(t *testing.T) {
	mockResp := BGPViewPrefixResponse{
		Status:        "error",
		StatusMessage: "ASN not found",
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(mockResp)
	}))
	defer srv.Close()

	cli := NewBGPViewClient(srv.URL, 0)
	result, err := cli.GetPrefixes("99999")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.OK {
		t.Error("expected OK=false for API error")
	}
	if result.Note != "ASN not found" {
		t.Errorf("expected Note='ASN not found', got '%s'", result.Note)
	}
}
