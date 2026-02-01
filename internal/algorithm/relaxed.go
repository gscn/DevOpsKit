package algorithm

import (
	"sort"

	"DevOpsKit/internal/domain"
	"DevOpsKit/internal/utils"
)

// IPsToCIDRsRelaxed 最小规则数模式（可能略扩大）。
// 当 options.MaxRules > 0 且 strict 结果条数 > MaxRules 时，尝试合并相邻 CIDR（允许扩大小段空白）直至 ≤ MaxRules。
func IPsToCIDRsRelaxed(ipList []string, opts *domain.AggregateOptions) ([]uint32, []string, error) {
	// 先用 strict 得到初始结果
	validIPs, cidrs, err := IPsToCIDRsStrict(ipList)
	if err != nil || len(cidrs) == 0 {
		return validIPs, cidrs, err
	}
	// 若未设置 max_rules 或已满足，直接返回
	if opts == nil || opts.MaxRules <= 0 || len(cidrs) <= opts.MaxRules {
		return validIPs, cidrs, nil
	}
	// 尝试合并：将相邻 CIDR 合并为更大块（允许扩大小段空白）
	merged := mergeAdjacentCIDRs(cidrs, opts.MaxRules)
	return validIPs, merged, nil
}

// mergeAdjacentCIDRs 将 CIDR 列表合并为 ≤ maxRules 条（允许扩大小段空白）
func mergeAdjacentCIDRs(cidrs []string, maxRules int) []string {
	if len(cidrs) <= maxRules {
		return cidrs
	}

	var ranges []domain.IPRange
	for _, c := range cidrs {
		s, e, err := utils.CidrToRange(c)
		if err == nil {
			ranges = append(ranges, domain.IPRange{Start: s, End: e})
		}
	}

	// 排序
	sort.Slice(ranges, func(i, j int) bool { return ranges[i].Start < ranges[j].Start })

	// 合并相邻（允许小间隙）
	var merged []domain.IPRange
	if len(ranges) > 0 {
		current := ranges[0]
		for i := 1; i < len(ranges); i++ {
			// gap calculation
			// current.End < ranges[i].Start
			gap := uint64(ranges[i].Start) - uint64(current.End) - 1

			// 若间隙 ≤ 3（可配置），则合并
			if gap <= 3 {
				current.End = ranges[i].End
			} else {
				merged = append(merged, current)
				current = ranges[i]
			}
		}
		merged = append(merged, current)
	}
	// 转回 CIDR
	var result []string
	for _, r := range merged {
		result = append(result, RangeToCIDR(r.Start, r.End)...)
	}
	// 若仍超限，返回原结果（或继续合并更大间隙）
	if len(result) > maxRules {
		return cidrs
	}
	return result
}
