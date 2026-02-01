package response

// ASNGroup ASN 分组信息
type ASNGroup struct {
	// ASN AS 号
	ASN string `json:"asn"`
	// Org 机构名称
	Org string `json:"org"`
	// Country 国家
	Country string `json:"country"`
	// Count 该 ASN 下的 IP 数
	Count int `json:"count"`
	// Percent 占比（百分比）
	Percent float64 `json:"percent"`
	// SampleIPs 示例 IP 列表
	SampleIPs []string `json:"sample_ips"`
}

// ASNStatsSuccess ASN 聚类统计成功响应
type ASNStatsSuccess struct {
	// TotalIPs 有效 IP 总数
	TotalIPs int `json:"total_ips"`
	// ASNCount 不同 ASN 数
	ASNCount int `json:"asn_count"`
	// TopASNs 按 IP 数排序的 top ASN 列表
	TopASNs []ASNGroup `json:"top_asns"`
}
