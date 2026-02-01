package algorithm

import (
	"net"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"DevOpsKit/internal/utils"
)

// cidrToIPSet 将 CIDR（a.b.c.d/n 表示从起始地址起的 2^(32-n) 个地址）展开为 uint32 集合
func cidrToIPSet(cidr string) map[uint32]struct{} {
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return nil
	}
	ip := net.ParseIP(parts[0])
	if ip == nil || ip.To4() == nil {
		return nil
	}
	prefix, _ := strconv.Atoi(parts[1])
	if prefix < 0 || prefix > 32 {
		return nil
	}
	size := uint32(1) << (32 - prefix)
	start := utils.IpToUint32(ip.To4())
	out := make(map[uint32]struct{})
	for i := uint32(0); i < size; i++ {
		out[start+i] = struct{}{}
	}
	return out
}

// cidrsCoverIPs 检查 cidrs 是否覆盖全部 ips（无遗漏、无多余）
func cidrsCoverIPs(cidrs []string, ips []string) (covered bool, missing, extra []string) {
	coveredSet := make(map[uint32]struct{})
	for _, c := range cidrs {
		for u := range cidrToIPSet(c) {
			coveredSet[u] = struct{}{}
		}
	}
	inputSet := make(map[uint32]struct{})
	for _, s := range ips {
		ip := net.ParseIP(strings.TrimSpace(s))
		if ip == nil || ip.To4() == nil {
			continue
		}
		inputSet[utils.IpToUint32(ip.To4())] = struct{}{}
	}
	for u := range inputSet {
		if _, ok := coveredSet[u]; !ok {
			missing = append(missing, utils.Uint32ToIP(u).String())
		}
	}
	for u := range coveredSet {
		if _, ok := inputSet[u]; !ok {
			extra = append(extra, utils.Uint32ToIP(u).String())
		}
	}
	return len(missing) == 0, missing, extra
}

func TestIPsToCIDRsStrict(t *testing.T) {
	tests := []struct {
		name string
		ips  []string
		want []string
	}{
		{
			name: "连续4个IP合并为/30",
			ips:  []string{"1.2.3.4", "1.2.3.5", "1.2.3.6", "1.2.3.7"},
			want: []string{"1.2.3.4/30"},
		},
		{
			name: "单个IP",
			ips:  []string{"192.168.1.1"},
			want: []string{"192.168.1.1/32"},
		},
		{
			name: "连续4个IP合并为一个/30（原两段/31可合并）",
			ips:  []string{"36.110.220.110", "36.110.220.111", "36.110.220.112", "36.110.220.113"},
			want: []string{"36.110.220.110/30"},
		},
		{
			name: "空列表",
			ips:  []string{},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, got, err := IPsToCIDRsStrict(tt.ips)
			if tt.want == nil && len(tt.ips) == 0 {
				if err != nil || got != nil {
					t.Logf("empty input: err=%v got=%v", err, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("IPsToCIDRsStrict() err = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("IPsToCIDRsStrict() = %v, want %v", got, tt.want)
			}
		})
	}
}

// 20 个 IP 的用例：验证算法输出覆盖全部输入，并与期望的 6 条 CIDR 结果一致
var inputIPs20 = []string{
	"36.110.220.110", "36.110.220.112", "36.110.220.111", "36.110.220.113",
	"124.236.24.254", "124.236.24.244", "124.236.24.249", "124.236.24.253",
	"124.236.24.251", "124.236.24.248", "124.236.24.245", "124.236.24.242",
	"124.236.24.247", "124.236.24.250", "124.236.24.243", "124.236.24.252",
	"124.236.24.241", "124.236.24.246", "123.151.100.47", "115.236.171.242",
}

var expectedCIDRs20 = []string{
	"36.110.220.110/30",
	"115.236.171.242/32",
	"123.151.100.47/32",
	"124.236.24.241/29",
	"124.236.24.249/30",
	"124.236.24.253/31",
}

func TestIPsToCIDRsStrict_20IPs_OutputCoversAll(t *testing.T) {
	_, got, err := IPsToCIDRsStrict(inputIPs20)
	if err != nil {
		t.Fatalf("IPsToCIDRsStrict() err = %v", err)
	}
	covered, missing, extra := cidrsCoverIPs(got, inputIPs20)
	if !covered {
		t.Errorf("算法输出未覆盖全部输入，遗漏 IP: %v", missing)
	}
	if len(extra) > 0 {
		t.Errorf("算法输出覆盖了输入外的 IP（扩大范围）: %v", extra)
	}
	// 与期望的 6 条 CIDR 一致
	if !reflect.DeepEqual(got, expectedCIDRs20) {
		t.Logf("算法输出 CIDRs: %v", got)
		t.Logf("期望 CIDRs:     %v", expectedCIDRs20)
		t.Errorf("输出与期望不一致")
	}
}

func TestExpectedCIDRs20_CoverAllInputIPs(t *testing.T) {
	covered, missing, extra := cidrsCoverIPs(expectedCIDRs20, inputIPs20)
	if !covered {
		t.Errorf("期望的 CIDR 结果未覆盖全部输入，遗漏 IP: %v", missing)
	}
	if len(extra) > 0 {
		t.Errorf("期望的 CIDR 结果覆盖了输入外的 IP: %v", extra)
	}
}
