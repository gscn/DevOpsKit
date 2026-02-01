package service

import (
	"sort"
	"strings"
	"time"

	"DevOpsKit/internal/algorithm"
	"DevOpsKit/internal/asn"
	"DevOpsKit/internal/domain"
	"DevOpsKit/internal/dto"
	"DevOpsKit/internal/utils"
	"DevOpsKit/pkg/response"
)

// ASNService ASN 反查服务
type ASNService struct {
	enabled       bool
	maxIPs        int
	client        *asn.Client
	bgpViewClient *asn.BGPViewClient
}

// NewASNService 创建 ASN 反查服务
func NewASNService(enabled bool, maxIPs int, apiURL string, timeoutSeconds int, fields []string) *ASNService {
	to := time.Duration(timeoutSeconds) * time.Second
	if to <= 0 {
		to = 10 * time.Second
	}
	if maxIPs <= 0 {
		maxIPs = 50
	}
	cli := asn.NewClient(apiURL, to, fields)
	bgpCli := asn.NewBGPViewClient("", 15*time.Second)
	return &ASNService{enabled: enabled, maxIPs: maxIPs, client: cli, bgpViewClient: bgpCli}
}

// Lookup 批量查询 IP 的 ASN / 机构 / 国家
func (s *ASNService) Lookup(req *dto.ASNLookupRequest) (*response.ASNLookupSuccess, error) {
	if !s.enabled {
		return nil, errASNDisabled
	}
	seen := make(map[string]struct{})
	var ips []string
	// 解析 raw 文本
	if req.Raw != "" {
		for _, ip := range utils.ParseIPList(req.Raw) {
			if _, ok := seen[ip]; !ok {
				seen[ip] = struct{}{}
				ips = append(ips, ip)
			}
		}
	}
	// 合并 ips 数组
	for _, v := range req.IPs {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if !utils.IsValidIPv4(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		ips = append(ips, v)
	}
	if len(ips) == 0 {
		return nil, errNoValidIP
	}
	if s.maxIPs > 0 && len(ips) > s.maxIPs {
		return nil, errASNTooManyIPs
	}
	results, err := s.client.BatchLookup(ips)
	if err != nil {
		return nil, errASNLookupFailed
	}
	out := make([]response.ASNLookupResult, 0, len(results))
	for _, r := range results {
		out = append(out, response.ASNLookupResult{
			IP:          r.IP,
			ASN:         r.ASN,
			ASName:      r.ASName,
			Org:         r.Org,
			ISP:         r.ISP,
			Country:     r.Country,
			CountryCode: r.CountryCode,
			City:        r.City,
			Region:      r.Region,
			Lat:         r.Lat,
			Lon:         r.Lon,
			Timezone:    r.Timezone,
			Mobile:      r.Mobile,
			Proxy:       r.Proxy,
			Hosting:     r.Hosting,
			OK:          r.OK,
			Note:        r.Note,
		})
	}
	return &response.ASNLookupSuccess{
		Count:   len(out),
		Results: out,
	}, nil
}

// Stats 统计 IP 按 ASN 分组的分布
func (s *ASNService) Stats(req *dto.ASNStatsRequest) (*response.ASNStatsSuccess, error) {
	if !s.enabled {
		return nil, errASNDisabled
	}
	// 解析 IP 列表
	seen := make(map[string]struct{})
	var ips []string
	if req.Raw != "" {
		for _, ip := range utils.ParseIPList(req.Raw) {
			if _, ok := seen[ip]; !ok {
				seen[ip] = struct{}{}
				ips = append(ips, ip)
			}
		}
	}
	for _, v := range req.IPs {
		v = strings.TrimSpace(v)
		if v == "" || !utils.IsValidIPv4(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		ips = append(ips, v)
	}
	if len(ips) == 0 {
		return nil, errNoValidIP
	}
	if s.maxIPs > 0 && len(ips) > s.maxIPs {
		return nil, errASNTooManyIPs
	}
	// 查询 ASN
	results, err := s.client.BatchLookup(ips)
	if err != nil {
		return nil, errASNLookupFailed
	}
	// 按 ASN 分组
	type asnInfo struct {
		ASN     string
		Org     string
		Country string
		IPs     []string
	}
	groups := make(map[string]*asnInfo)
	validCount := 0
	for _, r := range results {
		if !r.OK || r.ASN == "" {
			continue
		}
		validCount++
		if g, ok := groups[r.ASN]; ok {
			g.IPs = append(g.IPs, r.IP)
		} else {
			groups[r.ASN] = &asnInfo{
				ASN:     r.ASN,
				Org:     r.Org,
				Country: r.Country,
				IPs:     []string{r.IP},
			}
		}
	}
	// 如果没有任何有效结果，返回空列表而非错误
	if validCount == 0 {
		return &response.ASNStatsSuccess{
			TotalIPs: len(ips),
			ASNCount: 0,
			TopASNs:  []response.ASNGroup{},
		}, nil
	}
	// 转为切片并排序
	var list []*asnInfo
	for _, g := range groups {
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool {
		return len(list[i].IPs) > len(list[j].IPs)
	})
	// 确定 topN 和 sampleSize
	topN := req.TopN
	if topN <= 0 {
		topN = 10
	}
	if topN > 100 {
		topN = 100
	}
	sampleSize := req.SampleSize
	if sampleSize <= 0 {
		sampleSize = 5
	}
	// 取 top N
	if len(list) > topN {
		list = list[:topN]
	}
	totalIPs := len(ips)
	topASNs := make([]response.ASNGroup, 0, len(list))
	for _, g := range list {
		sample := g.IPs
		if len(sample) > sampleSize {
			sample = sample[:sampleSize]
		}
		topASNs = append(topASNs, response.ASNGroup{
			ASN:       g.ASN,
			Org:       g.Org,
			Country:   g.Country,
			Count:     len(g.IPs),
			Percent:   float64(len(g.IPs)) * 100 / float64(totalIPs),
			SampleIPs: sample,
		})
	}
	return &response.ASNStatsSuccess{
		TotalIPs: totalIPs,
		ASNCount: len(groups),
		TopASNs:  topASNs,
	}, nil
}

// AggregateByASN 按 ASN 分组后聚合 CIDR
func (s *ASNService) AggregateByASN(req *dto.ASNAggregateRequest) (*response.ASNAggregateSuccess, error) {
	if !s.enabled {
		return nil, errASNDisabled
	}
	// 解析 IP 列表
	seen := make(map[string]struct{})
	var ips []string
	if req.Raw != "" {
		for _, ip := range utils.ParseIPList(req.Raw) {
			if _, ok := seen[ip]; !ok {
				seen[ip] = struct{}{}
				ips = append(ips, ip)
			}
		}
	}
	for _, v := range req.IPs {
		v = strings.TrimSpace(v)
		if v == "" || !utils.IsValidIPv4(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		ips = append(ips, v)
	}
	if len(ips) == 0 {
		return nil, errNoValidIP
	}
	if s.maxIPs > 0 && len(ips) > s.maxIPs {
		return nil, errASNTooManyIPs
	}
	// 查询 ASN
	results, err := s.client.BatchLookup(ips)
	if err != nil {
		return nil, errASNLookupFailed
	}
	// 按 ASN 分组
	type asnInfo struct {
		ASN     string
		Org     string
		Country string
		IPs     []string
	}
	groups := make(map[string]*asnInfo)
	validIPCount := 0
	for _, r := range results {
		if !r.OK || r.ASN == "" {
			continue
		}
		validIPCount++
		if g, ok := groups[r.ASN]; ok {
			g.IPs = append(g.IPs, r.IP)
		} else {
			groups[r.ASN] = &asnInfo{
				ASN:     r.ASN,
				Org:     r.Org,
				Country: r.Country,
				IPs:     []string{r.IP},
			}
		}
	}
	// 如果所有 IP 查询都失败，返回错误
	if validIPCount == 0 {
		return nil, errASNLookupFailed
	}
	// 转为切片并排序（按 IP 数降序）
	var list []*asnInfo
	for _, g := range groups {
		list = append(list, g)
	}
	sort.Slice(list, func(i, j int) bool {
		return len(list[i].IPs) > len(list[j].IPs)
	})
	// 聚合每组 IP 为 CIDR
	totalCIDRs := 0
	groupResults := make([]response.ASNGroupCIDR, 0, len(list))
	for _, g := range list {
		_, cidrs, err := algorithm.IPsToCIDRsStrict(g.IPs)
		if err != nil {
			// 聚合失败时降级返回 /32
			cidrs = make([]string, 0, len(g.IPs))
			for _, ip := range g.IPs {
				cidrs = append(cidrs, ip+"/32")
			}
		}
		totalCIDRs += len(cidrs)
		gr := response.ASNGroupCIDR{
			ASN:       g.ASN,
			Org:       g.Org,
			Country:   g.Country,
			IPCount:   len(g.IPs),
			CIDRCount: len(cidrs),
			CIDRs:     cidrs,
		}
		// 生成指定格式
		if len(req.OutputFormats) > 0 {
			gr.Formats = make(map[string]string)
			for _, f := range req.OutputFormats {
				formatted := utils.FormatCIDRs(cidrs, domain.OutputFormat(f))
				gr.Formats[f] = strings.Join(formatted, "\n")
			}
		}
		groupResults = append(groupResults, gr)
	}
	return &response.ASNAggregateSuccess{
		TotalIPs:   len(ips),
		ASNCount:   len(groups),
		TotalCIDRs: totalCIDRs,
		Groups:     groupResults,
	}, nil
}

// Prefixes 查询 ASN 宣告的 IP 前缀
func (s *ASNService) Prefixes(req *dto.ASNPrefixesRequest) (*response.ASNPrefixesSuccess, error) {
	if !s.enabled {
		return nil, errASNDisabled
	}
	if len(req.ASNs) == 0 {
		return nil, errEmptyASNList
	}
	// 限制单次查询 ASN 数量（防止滥用）
	if len(req.ASNs) > 20 {
		return nil, errTooManyASNs
	}
	results := make([]response.ASNPrefixItem, 0, len(req.ASNs))
	totalIPv4 := 0
	validCount := 0
	for _, asn := range req.ASNs {
		asn = strings.TrimSpace(asn)
		if asn == "" {
			continue
		}
		// 规范化 ASN 格式
		asn = utils.NormalizeASN(asn)
		if asn == "" {
			continue
		}
		pr, err := s.bgpViewClient.GetPrefixes(asn)
		if err != nil {
			results = append(results, response.ASNPrefixItem{
				ASN:  asn,
				OK:   false,
				Note: err.Error(),
			})
			continue
		}
		if pr.OK {
			validCount++
		}
		item := response.ASNPrefixItem{
			ASN:          pr.ASN,
			IPv4Prefixes: pr.IPv4Prefixes,
			IPv4Count:    pr.IPv4Count,
			OK:           pr.OK,
			Note:         pr.Note,
		}
		if req.IncludeIPv6 {
			item.IPv6Prefixes = pr.IPv6Prefixes
			item.IPv6Count = pr.IPv6Count
		}
		totalIPv4 += pr.IPv4Count
		results = append(results, item)
	}
	return &response.ASNPrefixesSuccess{
		Count:             len(results),
		TotalIPv4Prefixes: totalIPv4,
		Results:           results,
	}, nil
}

// Filter 按 ASN/国家/机构过滤 IP 列表
func (s *ASNService) Filter(req *dto.ASNFilterRequest) (*response.ASNFilterSuccess, error) {
	if !s.enabled {
		return nil, errASNDisabled
	}
	// 检查过滤条件是否为空
	if len(req.Filter.ASNs) == 0 && len(req.Filter.Countries) == 0 && len(req.Filter.Orgs) == 0 {
		return nil, errEmptyFilter
	}
	// 解析 IP 列表
	seen := make(map[string]struct{})
	var ips []string
	if req.Raw != "" {
		for _, ip := range utils.ParseIPList(req.Raw) {
			if _, ok := seen[ip]; !ok {
				seen[ip] = struct{}{}
				ips = append(ips, ip)
			}
		}
	}
	for _, v := range req.IPs {
		v = strings.TrimSpace(v)
		if v == "" || !utils.IsValidIPv4(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		ips = append(ips, v)
	}
	if len(ips) == 0 {
		return nil, errNoValidIP
	}
	if s.maxIPs > 0 && len(ips) > s.maxIPs {
		return nil, errASNTooManyIPs
	}
	// 查询 ASN
	results, err := s.client.BatchLookup(ips)
	if err != nil {
		return nil, errASNLookupFailed
	}
	// 构建过滤条件集合（规范化处理）
	asnSet := make(map[string]struct{})
	for _, a := range req.Filter.ASNs {
		a = strings.ToUpper(strings.TrimSpace(a))
		// 规范化 ASN 格式：确保有 AS 前缀
		if a != "" {
			if !strings.HasPrefix(a, "AS") {
				a = "AS" + a
			}
			asnSet[a] = struct{}{}
		}
	}
	countrySet := make(map[string]struct{})
	for _, c := range req.Filter.Countries {
		c = strings.ToLower(strings.TrimSpace(c))
		if c != "" {
			countrySet[c] = struct{}{}
		}
	}
	orgs := make([]string, 0, len(req.Filter.Orgs))
	for _, o := range req.Filter.Orgs {
		o = strings.TrimSpace(o)
		if o != "" {
			orgs = append(orgs, strings.ToLower(o))
		}
	}
	// 匹配函数
	matches := func(r asn.LookupResult) bool {
		if !r.OK {
			return false
		}
		// 如果设置了条件但为空，则不匹配
		hasFilter := len(asnSet) > 0 || len(countrySet) > 0 || len(orgs) > 0
		if !hasFilter {
			return false
		}
		// ASN 匹配
		if len(asnSet) > 0 {
			if _, ok := asnSet[strings.ToUpper(r.ASN)]; ok {
				return true
			}
		}
		// 国家匹配（名称或代码）
		if len(countrySet) > 0 {
			if _, ok := countrySet[strings.ToLower(r.Country)]; ok {
				return true
			}
			if _, ok := countrySet[strings.ToLower(r.CountryCode)]; ok {
				return true
			}
		}
		// 机构匹配（部分匹配）
		if len(orgs) > 0 {
			orgLower := strings.ToLower(r.Org)
			for _, o := range orgs {
				if strings.Contains(orgLower, o) {
					return true
				}
			}
		}
		return false
	}
	// 过滤
	var filtered []string
	for _, r := range results {
		matched := matches(r)
		if req.Filter.Exclude {
			// 排除模式：不匹配的保留
			if !matched {
				filtered = append(filtered, r.IP)
			}
		} else {
			// 保留模式：匹配的保留
			if matched {
				filtered = append(filtered, r.IP)
			}
		}
	}
	// 输出
	resp := &response.ASNFilterSuccess{
		InputCount:   len(ips),
		MatchedCount: len(filtered),
	}
	if req.Output == "cidrs" && len(filtered) > 0 {
		_, cidrs, err := algorithm.IPsToCIDRsStrict(filtered)
		if err == nil {
			resp.CIDRs = cidrs
			resp.OutputCount = len(cidrs)
		} else {
			// 如果聚合失败，降级返回 IP 列表
			resp.IPs = filtered
			resp.OutputCount = len(filtered)
		}
	} else {
		resp.IPs = filtered
		resp.OutputCount = len(filtered)
	}
	return resp, nil
}
