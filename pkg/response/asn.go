package response

// ASNLookupResult 单条 ASN 反查结果（增强版）
type ASNLookupResult struct {
	IP          string  `json:"ip" example:"8.8.8.8"`
	ASN         string  `json:"asn" example:"AS15169"`
	ASName      string  `json:"asname,omitempty" example:"GOOGLE"`
	Org         string  `json:"org" example:"Google LLC"`
	ISP         string  `json:"isp,omitempty" example:"Google LLC"`
	Country     string  `json:"country" example:"United States"`
	CountryCode string  `json:"country_code,omitempty" example:"US"`
	City        string  `json:"city,omitempty" example:"Mountain View"`
	Region      string  `json:"region,omitempty" example:"California"`
	Lat         float64 `json:"lat,omitempty" example:"37.4223"`
	Lon         float64 `json:"lon,omitempty" example:"-122.085"`
	Timezone    string  `json:"timezone,omitempty" example:"America/Los_Angeles"`
	Mobile      *bool   `json:"mobile,omitempty" example:"false"`
	Proxy       *bool   `json:"proxy,omitempty" example:"false"`
	Hosting     *bool   `json:"hosting,omitempty" example:"true"`
	OK          bool    `json:"ok" example:"true"`
	Note        string  `json:"note,omitempty"`
}

// ASNLookupSuccess ASN 反查成功响应
type ASNLookupSuccess struct {
	Count   int               `json:"count" example:"2"`
	Results []ASNLookupResult `json:"results"`
}
