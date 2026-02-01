package response

// ASNPrefixItem 单个 ASN 的前缀结果
type ASNPrefixItem struct {
	// ASN AS 号
	ASN string `json:"asn" example:"AS15169"`
	// IPv4Prefixes IPv4 前缀列表
	IPv4Prefixes []string `json:"ipv4_prefixes"`
	// IPv4Count IPv4 前缀数
	IPv4Count int `json:"ipv4_count" example:"100"`
	// IPv6Prefixes IPv6 前缀列表（可选）
	IPv6Prefixes []string `json:"ipv6_prefixes,omitempty"`
	// IPv6Count IPv6 前缀数（可选）
	IPv6Count int `json:"ipv6_count,omitempty" example:"50"`
	// OK 查询是否成功
	OK bool `json:"ok" example:"true"`
	// Note 失败时的说明
	Note string `json:"note,omitempty"`
}

// ASNPrefixesSuccess ASN 前缀查询成功响应
type ASNPrefixesSuccess struct {
	// Count 查询的 ASN 数
	Count int `json:"count" example:"1"`
	// TotalIPv4Prefixes 所有 ASN 的 IPv4 前缀总数
	TotalIPv4Prefixes int `json:"total_ipv4_prefixes" example:"100"`
	// Results 各 ASN 的前缀列表
	Results []ASNPrefixItem `json:"results"`
}
