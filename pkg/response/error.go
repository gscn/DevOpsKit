package response

const (
	CodeInvalidIPInput     = "INVALID_IP_INPUT"     // IP 格式非法或无有效 IPv4
	CodeEmptyIPList        = "EMPTY_IP_LIST"        // 输入为空
	CodeTooManyIPs         = "TOO_MANY_IPS"         // 超出单次限制
	CodeInternalError      = "INTERNAL_ERROR"       // 服务异常
	CodeEmptyCIDRList      = "EMPTY_CIDR_LIST"      // CIDR 列表为空
	CodeInvalidCIDR        = "INVALID_CIDR"         // CIDR 格式非法
	CodeTooManyExpandIPs   = "TOO_MANY_EXPAND_IPS"  // 展开后 IP 数超出限制
	CodeInvalidIPForCheck  = "INVALID_IP_FOR_CHECK" // contains: IP 格式非法
	CodeInvalidSetOp       = "INVALID_SET_OP"       // set: 运算类型非法
	CodeEmptySetInput      = "EMPTY_SET_INPUT"      // set: 集合 A 或 B 为空
	CodeASNDisabled        = "ASN_DISABLED"         // ASN 反查未启用
	CodeASNTooManyIPs      = "ASN_TOO_MANY_IPS"     // ASN 单次查询 IP 数超限
	CodeASNLookupFailed    = "ASN_LOOKUP_FAILED"    // ASN 外部接口调用失败
	CodeEmptyASNList       = "EMPTY_ASN_LIST"       // ASN 列表为空
	CodeASNPrefixesFailed  = "ASN_PREFIXES_FAILED"  // ASN 前缀查询失败
	CodeEmptyFilter        = "EMPTY_FILTER"         // 过滤条件为空
	CodeTooManyASNs        = "TOO_MANY_ASNS"        // ASN 数量超限
	CodeToolsIPInfoFailed  = "TOOLS_IP_INFO_FAILED" // IP 归属查询失败
	CodeToolsDNSFailed     = "TOOLS_DNS_FAILED"     // 域名解析失败
	CodeInvalidDomain      = "INVALID_DOMAIN"      // 域名格式非法
)

// ErrorBody 统一错误结构
type ErrorBody struct {
	Error ErrDetail `json:"error"`
}

// ErrDetail 错误详情
type ErrDetail struct {
	Code    string `json:"code" example:"EMPTY_IP_LIST"`
	Message string `json:"message" example:"IP list is empty"`
}
