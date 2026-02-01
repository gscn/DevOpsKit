package utils

import (
	"net"
	"strconv"
	"strings"
)

// IPInCIDR 判断 IP 是否在 CIDR 网段内
func IPInCIDR(ipStr, cidr string) bool {
	ipStr = strings.TrimSpace(ipStr)
	cidr = strings.TrimSpace(cidr)
	if ipStr == "" || cidr == "" {
		return false
	}
	ip := net.ParseIP(ipStr)
	if ip == nil || ip.To4() == nil {
		return false
	}
	parts := strings.Split(cidr, "/")
	if len(parts) != 2 {
		return false
	}
	networkIP := net.ParseIP(parts[0])
	if networkIP == nil || networkIP.To4() == nil {
		return false
	}
	prefix, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || prefix < 0 || prefix > 32 {
		return false
	}
	ipUint := IpToUint32(ip.To4())
	networkUint := IpToUint32(networkIP.To4())
	// 计算掩码：前 prefix 位为 1
	mask := uint32(0xFFFFFFFF) << (32 - prefix)
	return (ipUint & mask) == (networkUint & mask)
}

// IPInAnyCIDR 判断 IP 是否在多个 CIDR 中任意一个内，返回是否包含及首个匹配的 CIDR
func IPInAnyCIDR(ipStr string, cidrs []string) (bool, string) {
	for _, c := range cidrs {
		if IPInCIDR(ipStr, c) {
			return true, c
		}
	}
	return false, ""
}
