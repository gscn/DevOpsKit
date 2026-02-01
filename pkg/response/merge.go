package response

// MergeSuccess CIDR 合并成功响应
type MergeSuccess struct {
	InputCIDRCount  int      `json:"input_cidr_count" example:"10"`
	OutputCIDRCount int      `json:"output_cidr_count" example:"3"`
	CIDRs           []string `json:"cidrs"`
	MergeRatio      float64  `json:"merge_ratio" example:"0.7"` // 1 - output/input
}
