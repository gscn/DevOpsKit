package asn

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const defaultBatchURL = "http://ip-api.com/batch"

// 默认字段：query,status,message,country,as,org
var defaultFields = []string{"query", "status", "message", "country", "as", "org"}

// ipAPIItem ip-api 批量接口单个结果（支持更多字段）
type ipAPIItem struct {
	Query       string  `json:"query"`
	Status      string  `json:"status"`
	Message     string  `json:"message,omitempty"`
	Country     string  `json:"country,omitempty"`
	CountryCode string  `json:"countryCode,omitempty"`
	City        string  `json:"city,omitempty"`
	Region      string  `json:"region,omitempty"`
	RegionName  string  `json:"regionName,omitempty"`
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

// LookupResult 单条 ASN 反查结果（增强版）
type LookupResult struct {
	IP          string  `json:"ip"`
	ASN         string  `json:"asn"`                    // AS 号，如 AS15169
	ASName      string  `json:"asname,omitempty"`       // AS 名称
	Org         string  `json:"org"`                    // 机构名
	ISP         string  `json:"isp,omitempty"`          // ISP
	Country     string  `json:"country"`                // 国家
	CountryCode string  `json:"country_code,omitempty"` // 国家代码
	City        string  `json:"city,omitempty"`         // 城市
	Region      string  `json:"region,omitempty"`       // 地区名称
	Lat         float64 `json:"lat,omitempty"`          // 纬度
	Lon         float64 `json:"lon,omitempty"`          // 经度
	Timezone    string  `json:"timezone,omitempty"`     // 时区
	Mobile      *bool   `json:"mobile,omitempty"`       // 是否移动网络
	Proxy       *bool   `json:"proxy,omitempty"`        // 是否代理
	Hosting     *bool   `json:"hosting,omitempty"`      // 是否托管/数据中心
	OK          bool    `json:"ok"`                     // 是否查询成功
	Note        string  `json:"note,omitempty"`         // 失败时的说明
}

var asnRegex = regexp.MustCompile(`^AS\d+`)

func extractASN(as string) string {
	s := strings.TrimSpace(as)
	if s == "" {
		return ""
	}
	if loc := asnRegex.FindStringIndex(s); len(loc) > 0 {
		return s[loc[0]:loc[1]]
	}
	return s
}

// Client ASN 反查客户端（ip-api 批量接口）
type Client struct {
	apiURL string
	fields []string
	client *http.Client
}

// NewClient 创建 ASN 客户端
func NewClient(apiURL string, timeout time.Duration, fields []string) *Client {
	if apiURL == "" {
		apiURL = defaultBatchURL
	}
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if len(fields) == 0 {
		fields = defaultFields
	}
	return &Client{
		apiURL: apiURL,
		fields: fields,
		client: &http.Client{Timeout: timeout},
	}
}

// buildURL 构建请求 URL（带 fields 参数）
func (c *Client) buildURL() string {
	return c.apiURL + "?fields=" + strings.Join(c.fields, ",")
}

// BatchLookup 批量查询 IP 的 ASN/机构/国家等
// 注意：本方法是并发安全的（http.Client 内部有连接池和并发保护）
func (c *Client) BatchLookup(ips []string) ([]LookupResult, error) {
	if len(ips) == 0 {
		return nil, nil
	}
	body, err := json.Marshal(ips)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, c.buildURL(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DevOpsKit/1.0")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("asn api HTTP %d", resp.StatusCode)
	}
	var items []ipAPIItem
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		return nil, err
	}
	// 与请求 IP 顺序一一对应；ip-api 按请求顺序返回
	results := make([]LookupResult, 0, len(items))
	for i, it := range items {
		ip := it.Query
		if i < len(ips) {
			ip = ips[i]
		}
		r := LookupResult{
			IP:          ip,
			ASN:         extractASN(it.AS),
			ASName:      strings.TrimSpace(it.ASName),
			Org:         strings.TrimSpace(it.Org),
			ISP:         strings.TrimSpace(it.ISP),
			Country:     strings.TrimSpace(it.Country),
			CountryCode: strings.TrimSpace(it.CountryCode),
			City:        strings.TrimSpace(it.City),
			Region:      strings.TrimSpace(it.RegionName),
			Lat:         it.Lat,
			Lon:         it.Lon,
			Timezone:    strings.TrimSpace(it.Timezone),
		}
		// 布尔指针字段：只有在 ip-api 返回时才设置
		if it.Mobile {
			r.Mobile = &it.Mobile
		}
		if it.Proxy {
			r.Proxy = &it.Proxy
		}
		if it.Hosting {
			r.Hosting = &it.Hosting
		}
		if it.Status == "success" {
			r.OK = true
			if r.ASN == "" && it.AS != "" {
				r.ASN = strings.TrimSpace(it.AS)
			}
		} else {
			r.Note = it.Message
			if r.Note == "" {
				r.Note = "lookup failed"
			}
		}
		results = append(results, r)
	}
	return results, nil
}
