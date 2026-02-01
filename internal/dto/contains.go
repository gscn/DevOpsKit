package dto

// ContainsRequest IP 是否在 CIDR 内请求体
type ContainsRequest struct {
	// IP 要检查的 IPv4 地址
	IP string `json:"ip"`
	// CIDRs 要匹配的 CIDR 列表
	CIDRs []string `json:"cidrs"`
}
