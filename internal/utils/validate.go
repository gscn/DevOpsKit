package utils

import (
	"net"
	"regexp"
	"strings"
)

// IsValidIPv4 校验是否为合法 IPv4
func IsValidIPv4(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil
}

// ParseIPList 从多行/逗号/空格分隔文本解析 IP 列表，去重后返回
func ParseIPList(raw string) []string {
	if raw == "" {
		return nil
	}
	re := regexp.MustCompile(`[\s,]+`)
	parts := re.Split(raw, -1)
	seen := make(map[string]struct{})
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !IsValidIPv4(p) {
			continue
		}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}
	return out
}

// IsValidCIDR 校验是否为合法 CIDR
func IsValidCIDR(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	_, _, err := net.ParseCIDR(s)
	return err == nil
}

// NormalizeASN 规范化 ASN 格式（确保有 AS 前缀）
func NormalizeASN(asn string) string {
	asn = strings.ToUpper(strings.TrimSpace(asn))
	if asn == "" {
		return ""
	}
	if !strings.HasPrefix(asn, "AS") {
		return "AS" + asn
	}
	return asn
}
