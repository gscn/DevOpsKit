package domain

const (
	// ModeStrict 零扩大，绝对精准
	ModeStrict = "strict"
	// ModeRelaxed 最小规则数，可能略扩大
	ModeRelaxed = "relaxed"
)

// AggregateOptions 聚合高级选项
type AggregateOptions struct {
	MaxExpandBits int `json:"max_expand_bits"` // relaxed 模式允许扩展位数 1~3
	MaxRules      int `json:"max_rules"`       // 规则数上限，用于提示
}

// OutputFormat 输出格式
type OutputFormat string

const (
	FormatCIDR       OutputFormat = "cidr"
	FormatIptables   OutputFormat = "iptables"
	FormatNginx      OutputFormat = "nginx"
	FormatCloudflare OutputFormat = "cloudflare"
	FormatAliyun     OutputFormat = "aliyun"   // 阿里云安全组（授权对象 CIDR）
	FormatTencent    OutputFormat = "tencent"  // 腾讯云安全组（来源 CIDR）
)
