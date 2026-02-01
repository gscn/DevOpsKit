package response

// IpInfoResult IP 归属单条结果（与 ip-api 字段对齐）
type IpInfoResult struct {
	Query       string  `json:"query"`
	Status      string  `json:"status"`
	Message     string  `json:"message,omitempty"`
	Country     string  `json:"country,omitempty"`
	CountryCode string  `json:"countryCode,omitempty"`
	Region      string  `json:"region,omitempty"`
	RegionName  string  `json:"regionName,omitempty"`
	City        string  `json:"city,omitempty"`
	Zip         string  `json:"zip,omitempty"`
	Lat         float64 `json:"lat,omitempty"`
	Lon         float64 `json:"lon,omitempty"`
	Timezone    string  `json:"timezone,omitempty"`
	ISP         string  `json:"isp,omitempty"`
	Org         string  `json:"org,omitempty"`
	AS          string  `json:"as,omitempty"`
	ASName      string  `json:"asname,omitempty"`
	Reverse     string  `json:"reverse,omitempty"`
	Mobile      bool    `json:"mobile,omitempty"`
	Proxy       bool    `json:"proxy,omitempty"`
	Hosting     bool    `json:"hosting,omitempty"`
}

// DnsResult 域名解析结果
type DnsResult struct {
	Hosts []string `json:"hosts"`   // A/AAAA 解析结果
	CNAME string  `json:"cname"`   // CNAME 若存在
	MX    []string `json:"mx"`    // MX 记录（优先/主机）
	TXT   []string `json:"txt"`   // TXT 记录
}
