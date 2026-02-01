package algorithm

import (
	"DevOpsKit/internal/domain"
	"DevOpsKit/internal/utils"
	"fmt"
	"net"
	"sort"
	"strings"
)

// SetOperation 集合运算类型
type SetOperation string

const (
	OpDiff      SetOperation = "diff"      // A - B
	OpIntersect SetOperation = "intersect" // A ∩ B
	OpUnion     SetOperation = "union"     // A ∪ B
)

// SetOp performs set operations on mixed IP/CIDR inputs, returning merged Ranges.
func SetOp(aIPs, aCIDRs []string, bIPs, bCIDRs []string, op SetOperation) ([]domain.IPRange, error) {
	rangesA, err := normalizeToRanges(aIPs, aCIDRs)
	if err != nil {
		return nil, fmt.Errorf("invalid input A: %w", err)
	}
	rangesB, err := normalizeToRanges(bIPs, bCIDRs)
	if err != nil {
		return nil, fmt.Errorf("invalid input B: %w", err)
	}

	switch op {
	case OpUnion:
		// Merge all
		all := append(rangesA, rangesB...)
		return mergeRanges(all), nil
	case OpDiff:
		return rangeDiff(rangesA, rangesB)
	case OpIntersect:
		return rangeIntersect(rangesA, rangesB)
	default:
		return nil, fmt.Errorf("unknown operation: %s", op)
	}
}

func normalizeToRanges(ips, cidrs []string) ([]domain.IPRange, error) {
	// 1. IPs to ranges
	var list []domain.IPRange
	for _, s := range ips {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		ip := net.ParseIP(s)
		if ip == nil || ip.To4() == nil {
			continue // or error? Strict behavior might require error.
		}
		u := utils.IpToUint32(ip.To4())
		list = append(list, domain.IPRange{Start: u, End: u})
	}
	// 2. CIDRs to ranges
	cidrRanges, err := utils.CidrsToRanges(cidrs)
	if err != nil {
		return nil, err
	}
	list = append(list, cidrRanges...)

	return mergeRanges(list), nil
}

func mergeRanges(ranges []domain.IPRange) []domain.IPRange {
	if len(ranges) == 0 {
		return nil
	}
	// Copy to avoid mutating input if needed, though here we own 'ranges' if passed by value (slice header)
	// but the underlying array might be shared. Safe to sort here as we usually construct new slice.
	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].Start < ranges[j].Start
	})

	var merged []domain.IPRange
	curr := ranges[0]
	for i := 1; i < len(ranges); i++ {
		next := ranges[i]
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
	return merged
}

// rangeDiff returns A - B
func rangeDiff(a, b []domain.IPRange) ([]domain.IPRange, error) {
	// A and B must be sorted and merged.
	var result []domain.IPRange

	// Concept: Iterate A, subtract overlapping parts of B.
	// Since both are sorted, we can optimize.
	// But simpler implementation: For each range in A, cut it by B.

	// Better: Sweep line or standard interval difference.
	// Implementation:
	// For each interval in A, verify against all intersecting intervals in B.
	// Since B is sorted, we can maintain a pointer.

	bIdx := 0
	for _, rA := range a {
		// rA is the current chunk of A we want to keep.
		// We might need to split rA into multiple pieces if B cuts through it.

		val := rA // Copy
		for bIdx < len(b) && b[bIdx].End < val.Start {
			bIdx++
		}

		// Temporary pointer for B to check intersections
		currBIdx := bIdx

		// Use a stack or iterative splitting?
		// Iterative: processing 'val'.
		var pieces []domain.IPRange
		pieces = append(pieces, val)

		for currBIdx < len(b) {
			rB := b[currBIdx]
			if rB.Start > val.End {
				break
			}

			// Overlap exists: [max(val.Start, rB.Start), min(val.End, rB.End)]
			// We want to REMOVE this overlap from 'pieces'.
			// Effectively, for every piece in pieces, subtract rB.
			var newPieces []domain.IPRange
			for _, p := range pieces {
				subs := subtractRange(p, rB)
				newPieces = append(newPieces, subs...)
			}
			pieces = newPieces
			currBIdx++
		}
		result = append(result, pieces...)
	}

	return result, nil
}

func subtractRange(target, cutter domain.IPRange) []domain.IPRange {
	// intersection
	start := maxU32(target.Start, cutter.Start)
	end := minU32(target.End, cutter.End)

	if start > end {
		// No overlap
		return []domain.IPRange{target}
	}

	var res []domain.IPRange
	// Left part
	if target.Start < start {
		res = append(res, domain.IPRange{Start: target.Start, End: start - 1})
	}
	// Right part
	if target.End > end {
		res = append(res, domain.IPRange{Start: end + 1, End: target.End})
	}
	return res
}

// rangeIntersect A ∩ B
func rangeIntersect(a, b []domain.IPRange) ([]domain.IPRange, error) {
	var result []domain.IPRange
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		rA := a[i]
		rB := b[j]

		// Check overlap
		start := maxU32(rA.Start, rB.Start)
		end := minU32(rA.End, rB.End)

		if start <= end {
			result = append(result, domain.IPRange{Start: start, End: end})
		}

		// Advance the one that ends earlier
		if rA.End < rB.End {
			i++
		} else {
			j++
		}
	}
	return result, nil
}

func maxU32(a, b uint32) uint32 {
	if a > b {
		return a
	}
	return b
}

func minU32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}
