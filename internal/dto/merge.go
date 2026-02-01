package dto

// MergeRequest CIDR 列表合并请求体
type MergeRequest struct {
	// CIDRs 要合并的 CIDR 列表
	CIDRs []string `json:"cidrs"`
}
