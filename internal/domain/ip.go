package domain

// IPRange 连续 IP 区间 [Start, End]（uint32 表示）
type IPRange struct {
	Start uint32
	End   uint32
}
