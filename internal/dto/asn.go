package dto

// ASNLookupRequest ASN 反查请求体
type ASNLookupRequest struct {
	// IPs 要查询的 IPv4 地址列表
	IPs []string `json:"ips"`
	// Raw 多行/逗号/空格分隔的 IP 文本（与 ips 合并）
	Raw string `json:"raw,omitempty"`
}
