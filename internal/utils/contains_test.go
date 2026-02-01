package utils

import "testing"

func TestIPInCIDR(t *testing.T) {
	tests := []struct {
		ip   string
		cidr string
		want bool
	}{
		{"1.2.3.5", "1.2.3.4/30", true},  // 1.2.3.4/30 covers 4-7
		{"1.2.3.8", "1.2.3.4/30", false}, // 8 not in 4-7
		{"10.0.0.1", "10.0.0.0/24", true},
		{"10.0.1.1", "10.0.0.0/24", false},
	}
	for _, tt := range tests {
		got := IPInCIDR(tt.ip, tt.cidr)
		if got != tt.want {
			t.Errorf("IPInCIDR(%s, %s) = %v, want %v", tt.ip, tt.cidr, got, tt.want)
		}
	}
}

func TestIPInAnyCIDR(t *testing.T) {
	contained, matched := IPInAnyCIDR("1.2.3.5", []string{"10.0.0.0/24", "1.2.3.4/30"})
	if !contained || matched != "1.2.3.4/30" {
		t.Errorf("IPInAnyCIDR() = %v, %s, want true, 1.2.3.4/30", contained, matched)
	}
	contained, _ = IPInAnyCIDR("8.8.8.8", []string{"1.2.3.4/30"})
	if contained {
		t.Errorf("IPInAnyCIDR(8.8.8.8) should be false")
	}
}
