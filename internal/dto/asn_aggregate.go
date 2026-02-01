package dto

// ASNAggregateRequest 按 ASN 分组聚合 CIDR 请求体
type ASNAggregateRequest struct {
	// IPs 要聚合的 IPv4 地址列表
	IPs []string `json:"ips"`
	// Raw 多行/逗号/空格分隔的 IP 文本（与 ips 合并）
	Raw string `json:"raw,omitempty"`
	// OutputFormats 需要返回的平台格式：cidr、iptables、nginx、cloudflare、aliyun、tencent
	OutputFormats []string `json:"output_formats,omitempty"`
}
