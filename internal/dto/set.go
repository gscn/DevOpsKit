package dto

// SetRequest 集合运算请求体
type SetRequest struct {
	// A 集合 A（ips 或 cidrs 至少其一）
	A SetInput `json:"a"`
	// B 集合 B（ips 或 cidrs 至少其一）
	B SetInput `json:"b"`
	// Op 运算类型：diff（A-B）、intersect（A∩B）、union（A∪B）
	Op string `json:"op"`
	// Output 输出类型：ips（仅 IP 列表）、cidrs（再聚合为 CIDR）、both（两者都返回）
	Output string `json:"output"`
}

// SetInput 集合输入（ips 与 cidrs 可同时提供，合并后去重）
type SetInput struct {
	IPs   []string `json:"ips"`
	CIDRs []string `json:"cidrs"`
}
