package dto

// ASNPrefixesRequest ASN 前缀查询请求体
type ASNPrefixesRequest struct {
	// ASNs 要查询的 AS 号列表（支持 "AS15169" 或 "15169" 格式）
	ASNs []string `json:"asns"`
	// IncludeIPv6 是否包含 IPv6 前缀（默认 false，仅返回 IPv4）
	IncludeIPv6 bool `json:"include_ipv6,omitempty"`
}
