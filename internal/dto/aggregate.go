package dto

// AggregateRequest 聚合请求体
type AggregateRequest struct {
	// IPs IPv4 地址列表（与 raw 二选一或同时提供，合并后去重）
	IPs []string `json:"ips"`
	// Raw 多行/逗号/空格分隔的 IP 文本，自动解析、去重（与 ips 可同时提供）
	Raw     string            `json:"raw"`
	Mode    string            `json:"mode"`
	Options *AggregateOptions `json:"options"`
}

// AggregateOptions 请求中的选项
type AggregateOptions struct {
	// MaxExpandBits relaxed 模式允许扩展位数（1~3）
	MaxExpandBits int `json:"max_expand_bits"`
	// MaxRules 规则数上限，用于 stats.rule_limit_exceeded 提示
	MaxRules int `json:"max_rules"`
	// OutputFormats 需要返回的平台格式：cidr / iptables / nginx / cloudflare / aliyun / tencent
	OutputFormats []string `json:"output_formats"`
}
