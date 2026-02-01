package dto

// ExpandRequest CIDR 反向展开请求体
type ExpandRequest struct {
	// CIDRs 要展开的 CIDR 列表（如 1.2.3.4/30）
	CIDRs []string `json:"cidrs"`
}
