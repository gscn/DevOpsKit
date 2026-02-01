package response

// ASNGroupCIDR 按 ASN 分组的 CIDR 聚合结果
type ASNGroupCIDR struct {
	// ASN AS 号
	ASN string `json:"asn"`
	// Org 机构名称
	Org string `json:"org"`
	// Country 国家
	Country string `json:"country"`
	// IPCount 该 ASN 下的 IP 数
	IPCount int `json:"ip_count"`
	// CIDRCount CIDR 条数
	CIDRCount int `json:"cidr_count"`
	// CIDRs CIDR 列表
	CIDRs []string `json:"cidrs"`
	// Formats 按 output_formats 返回的格式化输出（可选）
	Formats map[string]string `json:"formats,omitempty"`
}

// ASNAggregateSuccess 按 ASN 分组聚合成功响应
type ASNAggregateSuccess struct {
	// TotalIPs 有效 IP 总数
	TotalIPs int `json:"total_ips"`
	// ASNCount 不同 ASN 数
	ASNCount int `json:"asn_count"`
	// TotalCIDRs 所有分组 CIDR 总数
	TotalCIDRs int `json:"total_cidrs"`
	// Groups 按 ASN 分组的 CIDR 列表
	Groups []ASNGroupCIDR `json:"groups"`
}
