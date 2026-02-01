package response

// ExpandSuccess CIDR 反向展开成功响应
type ExpandSuccess struct {
	CIDRCount int      `json:"cidr_count" example:"2"`
	IPCount   int      `json:"ip_count" example:"8"`
	IPs       []string `json:"ips"`
}
