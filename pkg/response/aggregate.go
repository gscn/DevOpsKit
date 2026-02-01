package response

// AggregateSuccess 聚合接口成功响应
type AggregateSuccess struct {
	Mode         string             `json:"mode" example:"strict"`
	InputCount   int                `json:"input_count" example:"20"`
	ValidIPCount int                `json:"valid_ip_count" example:"20"`
	CIDRCount    int                `json:"cidr_count" example:"6"`
	CIDRs        []string           `json:"cidrs"`
	Stats        AggregateStats     `json:"stats"`
	Formats      map[string]string  `json:"formats,omitempty"` // 仅当 options.output_formats 指定时返回
}

// AggregateStats 聚合统计
type AggregateStats struct {
	MergeRatio        float64 `json:"merge_ratio" example:"0.7"`       // 1 - cidr_count/valid_ip_count
	RuleLimitExceeded bool    `json:"rule_limit_exceeded" example:"false"` // 是否超过 options.max_rules
}
