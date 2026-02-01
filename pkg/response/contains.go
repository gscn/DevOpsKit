package response

// ContainsSuccess IP 是否在 CIDR 内成功响应
type ContainsSuccess struct {
	IP          string `json:"ip" example:"1.2.3.5"`
	Contained   bool   `json:"contained" example:"true"`
	MatchedCIDR string `json:"matched_cidr,omitempty" example:"1.2.3.4/30"` // 首个匹配的 CIDR，不匹配时为空
}
