package utils

import (
	"strings"

	"DevOpsKit/internal/domain"
)

// FormatCIDRs 按指定格式输出 CIDR 列表
func FormatCIDRs(cidrs []string, format domain.OutputFormat) []string {
	var out []string
	for _, c := range cidrs {
		switch format {
		case domain.FormatIptables:
			out = append(out, "-A INPUT -s "+c+" -j DROP")
		case domain.FormatNginx:
			out = append(out, "deny "+c+";")
		case domain.FormatCloudflare:
			out = append(out, "ip.src in {"+c+"}")
		case domain.FormatAliyun:
			// 阿里云安全组规则授权对象（简化格式，用户需补充协议/端口/策略）
			out = append(out, c+" # 阿里云授权对象（需配置协议/端口/策略）")
		case domain.FormatTencent:
			// 腾讯云安全组规则来源（简化格式，用户需补充协议/端口/策略）
			out = append(out, c+" # 腾讯云来源（需配置协议/端口/策略）")
		default:
			out = append(out, c)
		}
	}
	return out
}

// FormatCIDRsMap 返回各格式的字符串（用换行拼接）
func FormatCIDRsMap(cidrs []string) map[string]string {
	m := make(map[string]string)
	m["cidr"] = strings.Join(cidrs, "\n")
	m["iptables"] = strings.Join(FormatCIDRs(cidrs, domain.FormatIptables), "\n")
	m["nginx"] = strings.Join(FormatCIDRs(cidrs, domain.FormatNginx), "\n")
	m["cloudflare"] = strings.Join(FormatCIDRs(cidrs, domain.FormatCloudflare), "\n")
	m["aliyun"] = strings.Join(FormatCIDRs(cidrs, domain.FormatAliyun), "\n")
	m["tencent"] = strings.Join(FormatCIDRs(cidrs, domain.FormatTencent), "\n")
	return m
}
