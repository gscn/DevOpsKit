package utils

import (
	"testing"
)

func TestIsValidCIDR(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"192.168.1.0/24", true},
		{"10.0.0.0/8", true},
		{"1.2.3.4/32", true},
		{"1.2.3.4/0", true},
		{"invalid", false},
		{"192.168.1.0", false},
		{"", false},
		{"192.168.1.0/33", false},
		{"192.168.1.0/-1", false},
	}
	for _, tt := range tests {
		got := IsValidCIDR(tt.input)
		if got != tt.want {
			t.Errorf("IsValidCIDR(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestNormalizeASN(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"AS15169", "AS15169"},
		{"15169", "AS15169"},
		{"as13335", "AS13335"},
		{"13335", "AS13335"},
		{"", ""},
		{"  AS12345  ", "AS12345"},
		{"  12345  ", "AS12345"},
	}
	for _, tt := range tests {
		got := NormalizeASN(tt.input)
		if got != tt.want {
			t.Errorf("NormalizeASN(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseIPList_Empty(t *testing.T) {
	result := ParseIPList("")
	if result != nil {
		t.Errorf("expected nil for empty input, got %v", result)
	}
}

func TestParseIPList_MixedValidInvalid(t *testing.T) {
	input := "1.2.3.4\ninvalid\n5.6.7.8\n"
	result := ParseIPList(input)
	if len(result) != 2 {
		t.Errorf("expected 2 valid IPs, got %d", len(result))
	}
}
