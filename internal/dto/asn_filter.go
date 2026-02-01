package dto

// ASNFilterRequest 按 ASN/国家/机构过滤请求体
type ASNFilterRequest struct {
	// IPs 要过滤的 IPv4 地址列表
	IPs []string `json:"ips"`
	// Raw 多行/逗号/空格分隔的 IP 文本（与 ips 合并）
	Raw string `json:"raw,omitempty"`
	// Filter 过滤条件
	Filter ASNFilter `json:"filter"`
	// Output 输出类型：ips（默认）、cidrs（聚合为 CIDR）
	Output string `json:"output,omitempty"`
}

// ASNFilter 过滤条件
type ASNFilter struct {
	// ASNs 要匹配的 AS 号列表（任意匹配）
	ASNs []string `json:"asns,omitempty"`
	// Countries 要匹配的国家/地区列表（国家名称或代码，任意匹配）
	Countries []string `json:"countries,omitempty"`
	// Orgs 要匹配的机构名称（支持部分匹配）
	Orgs []string `json:"orgs,omitempty"`
	// Exclude 是否排除模式（true 表示排除匹配的，false 表示保留匹配的）
	Exclude bool `json:"exclude,omitempty"`
}
