package response

// ASNFilterSuccess 按 ASN/国家/机构过滤成功响应
type ASNFilterSuccess struct {
	// InputCount 输入 IP 数
	InputCount int `json:"input_count" example:"100"`
	// MatchedCount 匹配的 IP 数
	MatchedCount int `json:"matched_count" example:"30"`
	// OutputCount 输出数量（IPs 或 CIDRs 数）
	OutputCount int `json:"output_count" example:"30"`
	// IPs 过滤后的 IP 列表（output=ips 时返回）
	IPs []string `json:"ips,omitempty"`
	// CIDRs 过滤后聚合的 CIDR 列表（output=cidrs 时返回）
	CIDRs []string `json:"cidrs,omitempty"`
}
