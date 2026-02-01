package dto

// NormalizeRequest 规范化请求体
type NormalizeRequest struct {
	// IPs IPv4 地址列表（与 CIDRs 至少其一）
	IPs []string `json:"ips"`
	// CIDRs CIDR 列表（与 IPs 至少其一）
	CIDRs []string `json:"cidrs"`
}
