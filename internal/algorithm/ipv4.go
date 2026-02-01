package algorithm

import (
	"fmt"
	"math"
	"net"
	"sort"
	"strings"

	"DevOpsKit/internal/domain"
	"DevOpsKit/internal/utils"
)

// BuildRanges 将有序、去重后的 IP 列表合并为连续区间
func BuildRanges(ips []uint32) []domain.IPRange {
	if len(ips) == 0 {
		return nil
	}
	sort.Slice(ips, func(i, j int) bool { return ips[i] < ips[j] })

	var ranges []domain.IPRange
	start := ips[0]
	prev := ips[0]

	for i := 1; i < len(ips); i++ {
		if ips[i] == prev+1 {
			prev = ips[i]
			continue
		}
		ranges = append(ranges, domain.IPRange{Start: start, End: prev})
		start = ips[i]
		prev = ips[i]
	}
	ranges = append(ranges, domain.IPRange{Start: start, End: prev})
	return ranges
}

// RangeToCIDR 将连续区间 [start,end] 拆分为最小 CIDR 集合。
// 使用「区间内最大 2 的幂」作为块大小，使连续 IP 尽量合并为一个网段（如 110-113 → /30）。
func RangeToCIDR(start, end uint32) []string {
	var result []string
	for start <= end {
		maxRange := end - start + 1
		// 取不超过 maxRange 的最大 2 的幂，使连续段合并为更少 CIDR
		blockSize := uint32(1)
		for blockSize*2 <= maxRange {
			blockSize *= 2
		}
		prefix := 32 - int(math.Log2(float64(blockSize)))
		cidr := fmt.Sprintf("%s/%d", utils.Uint32ToIP(start).String(), prefix)
		result = append(result, cidr)
		start += blockSize
	}
	return result
}

// IPsToCIDRsStrict 将 IP 列表转为最小 CIDR 集合（零扩大）
func IPsToCIDRsStrict(ipList []string) ([]uint32, []string, error) {
	seen := make(map[uint32]struct{})
	var ips []uint32

	for _, s := range ipList {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		ip := net.ParseIP(s)
		if ip == nil || ip.To4() == nil {
			continue
		}
		n := utils.IpToUint32(ip)
		if _, ok := seen[n]; !ok {
			seen[n] = struct{}{}
			ips = append(ips, n)
		}
	}

	if len(ips) == 0 {
		return nil, nil, nil
	}

	ranges := BuildRanges(ips)
	var cidrs []string
	for _, r := range ranges {
		cidrs = append(cidrs, RangeToCIDR(r.Start, r.End)...)
	}
	return ips, cidrs, nil
}
