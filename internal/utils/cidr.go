package utils

import (
	"DevOpsKit/internal/domain"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// CidrToIPList 将单个 CIDR（a.b.c.d/n）展开为从起始地址起的 2^(32-n) 个 IP 的 uint32 列表
// Deprecated: Uses O(N) memory. Use CidrToRange instead for large CIDRs.
func CidrToIPList(cidr string) ([]uint32, error) {
	cidr = strings.TrimSpace(cidr)
	if cidr == "" {
		return nil, nil
	}
	start, end, err := CidrToRange(cidr)
	if err != nil {
		return nil, err
	}

	size := end - start + 1
	// Safeguard against OOM
	if size > 1<<20 { // > 1M IPs
		return nil, fmt.Errorf("CIDR too large to expand to list: %s (size: %d)", cidr, size)
	}

	out := make([]uint32, 0, size)
	for i := uint32(0); i < size; i++ {
		out = append(out, start+i)
	}
	return out, nil
}

// CidrsToIPList 将多个 CIDR 展开为去重、排序后的 uint32 IP 列表
// Deprecated: Uses O(N) memory. Use CidrsToRanges instead.
func CidrsToIPList(cidrs []string) ([]uint32, error) {
	ranges, err := CidrsToRanges(cidrs)
	if err != nil {
		return nil, err
	}

	totalSize := uint64(0)
	for _, r := range ranges {
		totalSize += uint64(r.End - r.Start + 1)
	}
	if totalSize > 1<<20 {
		return nil, fmt.Errorf("Total IPs too large to expand: %d", totalSize)
	}

	seen := make(map[uint32]struct{})
	for _, r := range ranges {
		for i := r.Start; i <= r.End; i++ {
			seen[i] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return nil, nil
	}
	out := make([]uint32, 0, len(seen))
	for u := range seen {
		out = append(out, u)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

// CidrToRange Parses CIDR to [start, end] range.
func CidrToRange(cidr string) (uint32, uint32, error) {
	cidr = strings.TrimSpace(cidr)
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid CIDR format: %s", cidr)
	}
	ip := net.ParseIP(parts[0])
	if ip == nil || ip.To4() == nil {
		return 0, 0, fmt.Errorf("invalid IP in CIDR: %s", cidr)
	}
	prefix, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || prefix < 0 || prefix > 32 {
		return 0, 0, fmt.Errorf("invalid prefix in CIDR: %s", cidr)
	}

	start := IpToUint32(ip.To4())
	// Mask unused bits
	mask := uint32(0xFFFFFFFF) << (32 - prefix)
	start &= mask

	size := uint32(1) << (32 - prefix)
	end := start + size - 1
	if size == 0 { // Handle /0 corner case if technically possible with logic above, though prefix<=32 limits it to 2^32 which wraps uint32
		// If prefix=0, size=2^32, which overflows uint32 to 0.
		// logic: start=0, end=0-1 = UINT32_MAX
		if prefix == 0 {
			start = 0
			end = 0xFFFFFFFF
		}
	} else {
		// end is correct for prefix > 0
	}

	return start, end, nil
}

// CidrsToRanges converts list of CIDRs to unified, merged ranges.
func CidrsToRanges(cidrs []string) ([]domain.IPRange, error) {
	var ranges []domain.IPRange
	for _, c := range cidrs {
		if strings.TrimSpace(c) == "" {
			continue
		}
		s, e, err := CidrToRange(c)
		if err != nil {
			continue // Skip invalid CIDRs or return error? Current logic skips.
		}
		ranges = append(ranges, domain.IPRange{Start: s, End: e})
	}
	if len(ranges) == 0 {
		return nil, nil // or empty list
	}

	// Sort and merge ranges
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].Start < ranges[j].Start
	})

	var merged []domain.IPRange
	if len(ranges) > 0 {
		curr := ranges[0]
		for i := 1; i < len(ranges); i++ {
			next := ranges[i]
			// overlapping or adjacent: if next.Start <= curr.End + 1
			// Note: curr.End+1 can overflow if curr.End is max uint32, but next.Start won't be > max.
			// However next.Start > curr.Start (sorted).
			if next.Start <= curr.End+1 {
				if next.End > curr.End {
					curr.End = next.End
				}
			} else {
				merged = append(merged, curr)
				curr = next
			}
		}
		merged = append(merged, curr)
	}
	return merged, nil
}
