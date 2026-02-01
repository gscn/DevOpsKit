package service

import (
	"fmt"
	"net"
	"sort"
	"strings"

	"DevOpsKit/internal/algorithm"
	"DevOpsKit/internal/domain"
	"DevOpsKit/internal/dto"
	"DevOpsKit/internal/utils"
	"DevOpsKit/pkg/response"
)

const (
	DefaultMaxIPs       = 10000
	DefaultMaxExpandIPs = 65536
)

// CIDRService 聚合与反向展开业务逻辑
type CIDRService struct {
	MaxIPsPerRequest int
	MaxExpandIPs     int
}

// NewCIDRService 创建 CIDR 服务
func NewCIDRService(maxIPs, maxExpandIPs int) *CIDRService {
	if maxIPs <= 0 {
		maxIPs = DefaultMaxIPs
	}
	if maxExpandIPs <= 0 {
		maxExpandIPs = DefaultMaxExpandIPs
	}
	return &CIDRService{MaxIPsPerRequest: maxIPs, MaxExpandIPs: maxExpandIPs}
}

// Aggregate 执行 IP -> CIDR 聚合
func (s *CIDRService) Aggregate(req *dto.AggregateRequest) (*response.AggregateSuccess, error) {
	var ips []string
	for _, v := range req.IPs {
		v = strings.TrimSpace(v)
		if v != "" {
			ips = append(ips, v)
		}
	}
	if strings.TrimSpace(req.Raw) != "" {
		ips = append(ips, utils.ParseIPList(req.Raw)...)
	}
	if len(ips) == 0 {
		return nil, errEmptyList
	}
	if len(ips) > s.MaxIPsPerRequest {
		return nil, errTooManyIPs
	}
	inputCount := len(ips)

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != domain.ModeRelaxed {
		mode = domain.ModeStrict
	}

	var validIPs []uint32
	var cidrs []string
	var err error

	if mode == domain.ModeRelaxed && req.Options != nil {
		opt := &domain.AggregateOptions{
			MaxExpandBits: req.Options.MaxExpandBits,
			MaxRules:      req.Options.MaxRules,
		}
		validIPs, cidrs, err = algorithm.IPsToCIDRsRelaxed(ips, opt)
	} else {
		validIPs, cidrs, err = algorithm.IPsToCIDRsStrict(ips)
	}
	if err != nil {
		return nil, err
	}
	validCount := len(validIPs)
	if validCount == 0 {
		return nil, errNoValidIP
	}

	maxRules := 0
	if req.Options != nil && req.Options.MaxRules > 0 {
		maxRules = req.Options.MaxRules
	}
	ruleLimitExceeded := maxRules > 0 && len(cidrs) > maxRules

	mergeRatio := 0.0
	if validCount > 0 {
		mergeRatio = 1.0 - float64(len(cidrs))/float64(validCount)
	}

	out := &response.AggregateSuccess{
		Mode:         mode,
		InputCount:   inputCount,
		ValidIPCount: validCount,
		CIDRCount:    len(cidrs),
		CIDRs:        cidrs,
		Stats: response.AggregateStats{
			MergeRatio:        mergeRatio,
			RuleLimitExceeded: ruleLimitExceeded,
		},
	}

	if req.Options != nil && len(req.Options.OutputFormats) > 0 {
		out.Formats = make(map[string]string)
		fm := utils.FormatCIDRsMap(cidrs)
		for _, f := range req.Options.OutputFormats {
			f = strings.TrimSpace(strings.ToLower(f))
			if v, ok := fm[f]; ok {
				out.Formats[f] = v
			}
		}
	}

	return out, nil
}

// Expand 将多个 CIDR 反向展开为去重、排序后的 IP 列表
func (s *CIDRService) Expand(req *dto.ExpandRequest) (*response.ExpandSuccess, error) {
	var cidrs []string
	for _, c := range req.CIDRs {
		c = strings.TrimSpace(c)
		if c != "" {
			cidrs = append(cidrs, c)
		}
	}
	if len(cidrs) == 0 {
		return nil, errEmptyCIDRList
	}

	// Use Ranges to check size first
	ranges, err := utils.CidrsToRanges(cidrs)
	if err != nil {
		return nil, err // or ignore invalid?
	}
	if len(ranges) == 0 {
		return nil, errNoValidCIDR
	}

	totalCount := uint64(0)
	for _, r := range ranges {
		totalCount += uint64(r.End - r.Start + 1)
	}

	if totalCount > uint64(s.MaxExpandIPs) {
		return nil, errTooManyExpandIPs
	}

	// Safe to allocate
	ips := make([]string, 0, totalCount)
	for _, r := range ranges {
		for i := r.Start; i <= r.End; i++ {
			ips = append(ips, utils.Uint32ToIP(i).String())
		}
	}

	return &response.ExpandSuccess{
		CIDRCount: len(cidrs),
		IPCount:   len(ips),
		IPs:       ips,
	}, nil
}

// Contains 判断 IP 是否在指定 CIDR 列表内
func (s *CIDRService) Contains(req *dto.ContainsRequest) (*response.ContainsSuccess, error) {
	ipStr := strings.TrimSpace(req.IP)
	if ipStr == "" || !utils.IsValidIPv4(ipStr) {
		return nil, errInvalidIPCheck
	}
	var cidrs []string
	for _, c := range req.CIDRs {
		c = strings.TrimSpace(c)
		if c != "" {
			cidrs = append(cidrs, c)
		}
	}
	if len(cidrs) == 0 {
		return nil, errEmptyCIDRList
	}
	contained, matched := utils.IPInAnyCIDR(ipStr, cidrs)
	return &response.ContainsSuccess{
		IP:          ipStr,
		Contained:   contained,
		MatchedCIDR: matched,
	}, nil
}

// Merge 将多个 CIDR 合并为最小 CIDR 集合（Range-based implementation）
func (s *CIDRService) Merge(req *dto.MergeRequest) (*response.MergeSuccess, error) {
	var cidrs []string
	for _, c := range req.CIDRs {
		c = strings.TrimSpace(c)
		if c != "" {
			cidrs = append(cidrs, c)
		}
	}
	if len(cidrs) == 0 {
		return nil, errEmptyCIDRList
	}
	inputCount := len(cidrs)

	// Convert to Ranges (merged automatically)
	ranges, err := utils.CidrsToRanges(cidrs)
	if err != nil {
		return nil, err
	}
	if len(ranges) == 0 {
		return nil, errNoValidCIDR
	}

	// Convert Ranges back to CIDRs
	var mergedCIDRs []string
	for _, r := range ranges {
		mergedCIDRs = append(mergedCIDRs, algorithm.RangeToCIDR(r.Start, r.End)...)
	}

	// Calculate ratio based on count?
	// The original logic compared output CIDR count to input CIDR count?
	// Wait, original logic: mergeRatio = 1.0 - len(merged) / inputCount
	mergeRatio := 0.0
	if inputCount > 0 {
		mergeRatio = 1.0 - float64(len(mergedCIDRs))/float64(inputCount)
	}
	return &response.MergeSuccess{
		InputCIDRCount:  inputCount,
		OutputCIDRCount: len(mergedCIDRs),
		CIDRs:           mergedCIDRs,
		MergeRatio:      mergeRatio,
	}, nil
}

// Set 执行集合运算（差集/交集/并集）
func (s *CIDRService) Set(req *dto.SetRequest) (*response.SetSuccess, error) {
	op := strings.ToLower(strings.TrimSpace(req.Op))
	if op != "diff" && op != "intersect" && op != "union" {
		return nil, errInvalidSetOp
	}
	output := strings.ToLower(strings.TrimSpace(req.Output))
	if output != "ips" && output != "cidrs" && output != "both" {
		output = "ips" // 默认
	}
	// 检查 A/B 至少有内容
	aEmpty := len(req.A.IPs) == 0 && len(req.A.CIDRs) == 0
	bEmpty := len(req.B.IPs) == 0 && len(req.B.CIDRs) == 0
	if aEmpty || bEmpty {
		return nil, errEmptySetInput
	}

	// Perform Set Operation (returns Ranges)
	resultRanges, err := algorithm.SetOp(req.A.IPs, req.A.CIDRs, req.B.IPs, req.B.CIDRs, algorithm.SetOperation(op))
	if err != nil {
		return nil, err
	}

	// Calculate total IP count
	totalIPs := uint64(0)
	for _, r := range resultRanges {
		totalIPs += uint64(r.End - r.Start + 1)
	}

	res := &response.SetSuccess{
		Op:      op,
		IPCount: int(totalIPs), // Might overflow int on 32-bit but mostly fine as we cap check below
	}

	if output == "ips" || output == "both" {
		if totalIPs > uint64(s.MaxExpandIPs) {
			// If requested IPs but too many, should we error or truncate?
			// Let's error to be safe as previously.
			return nil, fmt.Errorf("result too large to expand to IPs (%d > %d)", totalIPs, s.MaxExpandIPs)
		}
		ips := make([]string, 0, totalIPs)
		for _, r := range resultRanges {
			for i := r.Start; i <= r.End; i++ {
				ips = append(ips, utils.Uint32ToIP(i).String())
			}
		}
		res.IPs = ips
	}

	if output == "cidrs" || output == "both" {
		var cidrs []string
		for _, r := range resultRanges {
			cidrs = append(cidrs, algorithm.RangeToCIDR(r.Start, r.End)...)
		}
		res.CIDRs = cidrs
		res.CIDRCount = len(cidrs)
	}

	return res, nil
}

// Normalize 对 IP 或 CIDR 列表进行去重、排序、格式规范化
func (s *CIDRService) Normalize(req *dto.NormalizeRequest) (*response.NormalizeSuccess, error) {
	hasIPs := len(req.IPs) > 0
	hasCIDRs := len(req.CIDRs) > 0
	if !hasIPs && !hasCIDRs {
		return nil, errEmptyList
	}
	res := &response.NormalizeSuccess{}
	// 规范化 IPs
	if hasIPs {
		seen := make(map[uint32]struct{})
		var ips []uint32
		for _, s := range req.IPs {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			ip := net.ParseIP(s)
			if ip == nil || ip.To4() == nil {
				continue
			}
			u := utils.IpToUint32(ip.To4())
			if _, ok := seen[u]; !ok {
				seen[u] = struct{}{}
				ips = append(ips, u)
			}
		}
		sort.Slice(ips, func(i, j int) bool { return ips[i] < ips[j] })
		out := make([]string, 0, len(ips))
		for _, u := range ips {
			out = append(out, utils.Uint32ToIP(u).String())
		}
		res.IPs = out
		res.IPCount = len(out)
	}
	// 规范化 CIDRs
	if hasCIDRs {
		// Just parse and standardize string format, don't merge?
		// "Normalize" usually means standard format.
		// Existing logic: "CIDR 格式并规范化为 a.b.c.d/n"
		// Does NOT merge.

		seen := make(map[string]struct{})
		var cidrs []string
		for _, c := range req.CIDRs {
			c = strings.TrimSpace(c)
			if c == "" {
				continue
			}
			parts := strings.Split(c, "/")
			if len(parts) != 2 {
				continue
			}
			ip := net.ParseIP(parts[0])
			if ip == nil || ip.To4() == nil {
				continue
			}
			prefix := strings.TrimSpace(parts[1])
			normalized := ip.To4().String() + "/" + prefix
			if _, ok := seen[normalized]; !ok {
				seen[normalized] = struct{}{}
				cidrs = append(cidrs, normalized)
			}
		}
		sort.Strings(cidrs)
		res.CIDRs = cidrs
		res.CIDRCount = len(cidrs)
	}
	return res, nil
}
