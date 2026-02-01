package dto

// IpInfoRequest IP 归属查询请求
type IpInfoRequest struct {
	IP string `json:"ip" example:"8.8.8.8"`
}

// DnsRequest 域名解析请求
type DnsRequest struct {
	Domain string `json:"domain" example:"example.com"`
}
