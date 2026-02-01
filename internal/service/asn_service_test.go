package service

import (
	"testing"

	"DevOpsKit/internal/dto"
)

func TestASNService_Lookup_Disabled(t *testing.T) {
	svc := NewASNService(false, 50, "", 10, nil)
	_, err := svc.Lookup(&dto.ASNLookupRequest{IPs: []string{"8.8.8.8"}})
	if err == nil {
		t.Fatal("expected error when disabled")
	}
	ae, ok := AsAggregateError(err)
	if !ok || ae.Code() != "ASN_DISABLED" {
		t.Errorf("expected ASN_DISABLED, got %v", err)
	}
}

func TestASNService_Lookup_NoValidIP(t *testing.T) {
	svc := NewASNService(true, 50, "http://invalid", 1, nil)
	_, err := svc.Lookup(&dto.ASNLookupRequest{IPs: []string{"", "invalid", "1.2.3.4.5"}})
	if err == nil {
		t.Fatal("expected error when no valid IP")
	}
	ae, ok := AsAggregateError(err)
	if !ok || ae.Code() != "INVALID_IP_INPUT" {
		t.Errorf("expected INVALID_IP_INPUT, got %v", err)
	}
}

func TestASNService_Lookup_TooManyIPs(t *testing.T) {
	svc := NewASNService(true, 2, "http://invalid", 1, nil)
	_, err := svc.Lookup(&dto.ASNLookupRequest{IPs: []string{"1.2.3.4", "5.6.7.8", "9.10.11.12"}})
	if err == nil {
		t.Fatal("expected error when too many IPs")
	}
	ae, ok := AsAggregateError(err)
	if !ok || ae.Code() != "ASN_TOO_MANY_IPS" {
		t.Errorf("expected ASN_TOO_MANY_IPS, got %v", err)
	}
}
