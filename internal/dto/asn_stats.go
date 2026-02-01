package dto

// ASNStatsRequest ASN 聚类统计请求体
type ASNStatsRequest struct {
	// IPs 要统计的 IPv4 地址列表
	IPs []string `json:"ips"`
	// Raw 多行/逗号/空格分隔的 IP 文本（与 ips 合并）
	Raw string `json:"raw,omitempty"`
	// TopN 返回 top N 个 ASN（默认 10，最大 100）
	TopN int `json:"top_n,omitempty"`
	// SampleSize 每组示例 IP 数（默认 5）
	SampleSize int `json:"sample_size,omitempty"`
}
