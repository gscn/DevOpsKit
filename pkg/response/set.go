package response

// SetSuccess 集合运算成功响应
type SetSuccess struct {
	Op       string   `json:"op" example:"diff"`
	IPCount  int      `json:"ip_count" example:"5"`
	IPs      []string `json:"ips,omitempty"`      // output=ips 或 both 时返回
	CIDRs    []string `json:"cidrs,omitempty"`    // output=cidrs 或 both 时返回
	CIDRCount int     `json:"cidr_count,omitempty" example:"2"` // output=cidrs 或 both 时返回
}
