package service

import (
	"testing"

	"DevOpsKit/internal/dto"
)

func TestCIDRService_Aggregate_RawInput(t *testing.T) {
	svc := NewCIDRService(10000, 65536)
	req := &dto.AggregateRequest{
		IPs:  nil,
		Raw:  "1.2.3.4\n1.2.3.5 1.2.3.6, 1.2.3.7",
		Mode: "strict",
	}
	res, err := svc.Aggregate(req)
	if err != nil {
		t.Fatalf("Aggregate() err = %v", err)
	}
	if res.CIDRCount != 1 || len(res.CIDRs) != 1 || res.CIDRs[0] != "1.2.3.4/30" {
		t.Errorf("raw input: got cidrs=%v, want [1.2.3.4/30]", res.CIDRs)
	}
	if res.ValidIPCount != 4 {
		t.Errorf("valid_ip_count = %d, want 4", res.ValidIPCount)
	}
}

func TestCIDRService_Aggregate_EmptyList(t *testing.T) {
	svc := NewCIDRService(10000, 65536)
	_, err := svc.Aggregate(&dto.AggregateRequest{IPs: []string{}, Raw: ""})
	if err == nil {
		t.Fatal("expected error for empty list")
	}
	ae, ok := AsAggregateError(err)
	if !ok || ae.Code() != "EMPTY_IP_LIST" {
		t.Errorf("expected EMPTY_IP_LIST, got %v", err)
	}
}

func TestCIDRService_Expand(t *testing.T) {
	svc := NewCIDRService(10000, 65536)
	res, err := svc.Expand(&dto.ExpandRequest{
		CIDRs: []string{"1.2.3.4/30", "10.0.0.0/31"},
	})
	if err != nil {
		t.Fatalf("Expand() err = %v", err)
	}
	if res.CIDRCount != 2 || res.IPCount != 6 {
		t.Errorf("cidr_count=%d ip_count=%d, want 2 and 6", res.CIDRCount, res.IPCount)
	}
	// 1.2.3.4/30 -> 4 IPs, 10.0.0.0/31 -> 2 IPs, total 6
	if len(res.IPs) != 6 {
		t.Errorf("len(ips)=%d, want 6", len(res.IPs))
	}
}

func TestCIDRService_Expand_EmptyList(t *testing.T) {
	svc := NewCIDRService(10000, 65536)
	_, err := svc.Expand(&dto.ExpandRequest{CIDRs: []string{}})
	if err == nil {
		t.Fatal("expected error for empty CIDR list")
	}
	ae, ok := AsAggregateError(err)
	if !ok || ae.Code() != "EMPTY_CIDR_LIST" {
		t.Errorf("expected EMPTY_CIDR_LIST, got %v", err)
	}
}
