package asn

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const defaultBGPViewURL = "https://api.bgpview.io/asn"

// BGPViewPrefixResponse BGPView API 响应结构
type BGPViewPrefixResponse struct {
	Status        string             `json:"status"`
	StatusMessage string             `json:"status_message"`
	Data          *BGPViewPrefixData `json:"data"`
}

// BGPViewPrefixData 前缀数据
type BGPViewPrefixData struct {
	IPv4Prefixes []BGPViewPrefix `json:"ipv4_prefixes"`
	IPv6Prefixes []BGPViewPrefix `json:"ipv6_prefixes"`
}

// BGPViewPrefix 单个前缀信息
type BGPViewPrefix struct {
	Prefix      string `json:"prefix"`
	IP          string `json:"ip"`
	CIDR        int    `json:"cidr"`
	ROAStatus   string `json:"roa_status,omitempty"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}

// PrefixResult 前缀查询结果
type PrefixResult struct {
	ASN          string   `json:"asn"`
	IPv4Prefixes []string `json:"ipv4_prefixes"`
	IPv4Count    int      `json:"ipv4_count"`
	IPv6Prefixes []string `json:"ipv6_prefixes,omitempty"`
	IPv6Count    int      `json:"ipv6_count,omitempty"`
	OK           bool     `json:"ok"`
	Note         string   `json:"note,omitempty"`
}

// BGPViewClient BGPView API 客户端
type BGPViewClient struct {
	baseURL string
	client  *http.Client
}

// NewBGPViewClient 创建 BGPView 客户端
func NewBGPViewClient(baseURL string, timeout time.Duration) *BGPViewClient {
	if baseURL == "" {
		baseURL = defaultBGPViewURL
	}
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &BGPViewClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		client:  &http.Client{Timeout: timeout},
	}
}

// GetPrefixes 获取指定 ASN 宣告的前缀
// 注意：本方法是并发安全的（http.Client 内部有连接池和并发保护）
func (c *BGPViewClient) GetPrefixes(asn string) (*PrefixResult, error) {
	// 规范化 ASN 格式：移除 "AS" 前缀
	asnNum := strings.TrimPrefix(strings.ToUpper(asn), "AS")
	if asnNum == "" {
		return nil, fmt.Errorf("invalid ASN: %s", asn)
	}

	url := fmt.Sprintf("%s/%s/prefixes", c.baseURL, asnNum)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "DevOpsKit/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &PrefixResult{
			ASN:  "AS" + asnNum,
			OK:   false,
			Note: fmt.Sprintf("HTTP %d", resp.StatusCode),
		}, nil
	}

	var apiResp BGPViewPrefixResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	if apiResp.Status != "ok" {
		return &PrefixResult{
			ASN:  "AS" + asnNum,
			OK:   false,
			Note: apiResp.StatusMessage,
		}, nil
	}

	result := &PrefixResult{
		ASN:          "AS" + asnNum,
		OK:           true,
		IPv4Prefixes: []string{},
		IPv6Prefixes: []string{},
	}

	if apiResp.Data != nil {
		// 预分配容量以提升性能
		if len(apiResp.Data.IPv4Prefixes) > 0 {
			result.IPv4Prefixes = make([]string, 0, len(apiResp.Data.IPv4Prefixes))
			for _, p := range apiResp.Data.IPv4Prefixes {
				result.IPv4Prefixes = append(result.IPv4Prefixes, p.Prefix)
			}
		}
		result.IPv4Count = len(result.IPv4Prefixes)

		if len(apiResp.Data.IPv6Prefixes) > 0 {
			result.IPv6Prefixes = make([]string, 0, len(apiResp.Data.IPv6Prefixes))
			for _, p := range apiResp.Data.IPv6Prefixes {
				result.IPv6Prefixes = append(result.IPv6Prefixes, p.Prefix)
			}
		}
		result.IPv6Count = len(result.IPv6Prefixes)
	}

	return result, nil
}
