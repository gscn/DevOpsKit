package response

// NormalizeSuccess 规范化成功响应
type NormalizeSuccess struct {
	IPs       []string `json:"ips,omitempty"`   // 规范化后的 IP 列表（去重、排序）
	CIDRs     []string `json:"cidrs,omitempty"` // 规范化后的 CIDR 列表（去重、排序、格式统一）
	IPCount   int      `json:"ip_count,omitempty" example:"10"`
	CIDRCount int      `json:"cidr_count,omitempty" example:"5"`
}
