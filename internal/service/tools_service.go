package service

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"DevOpsKit/internal/domain"
	"DevOpsKit/internal/dto"
	"DevOpsKit/pkg/response"
)

const ipAPIURL = "http://ip-api.com/json"

var ipv4Regex = regexp.MustCompile(`^(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)\.(25[0-5]|2[0-4]\d|1\d{2}|[1-9]?\d)$`)

// ToolsService 工具箱服务（IP 归属、DNS 解析）
type ToolsService struct {
	httpClient *http.Client
}

// NewToolsService 创建工具箱服务
func NewToolsService(timeoutSeconds int) *ToolsService {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 10
	}
	return &ToolsService{
		httpClient: &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
	}
}

// IpInfo 查询单 IP 归属（代理 ip-api.com 单条接口）
func (s *ToolsService) IpInfo(req *dto.IpInfoRequest) (*response.IpInfoResult, error) {
	ip := strings.TrimSpace(req.IP)
	if ip == "" {
		return nil, &aggregateError{code: response.CodeInvalidIPInput, msg: "ip is required"}
	}
	if !ipv4Regex.MatchString(ip) {
		return nil, &aggregateError{code: response.CodeInvalidIPInput, msg: "invalid IPv4 format"}
	}
	url := ipAPIURL + "/" + ip + "?fields=status,message,country,countryCode,region,regionName,city,zip,lat,lon,timezone,isp,org,as,asname,reverse,mobile,proxy,hosting,query"
	reqBody, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, &aggregateError{code: response.CodeToolsIPInfoFailed, msg: err.Error()}
	}
	reqBody.Header.Set("User-Agent", "DevOpsKit/1.0")
	resp, err := s.httpClient.Do(reqBody)
	if err != nil {
		return nil, &aggregateError{code: response.CodeToolsIPInfoFailed, msg: err.Error()}
	}
	defer resp.Body.Close()
	var raw struct {
		Status      string  `json:"status"`
		Message     string  `json:"message"`
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		Region      string  `json:"region"`
		RegionName  string  `json:"regionName"`
		City        string  `json:"city"`
		Zip         string  `json:"zip"`
		Lat         float64 `json:"lat"`
		Lon         float64 `json:"lon"`
		Timezone    string  `json:"timezone"`
		ISP         string  `json:"isp"`
		Org         string  `json:"org"`
		AS          string  `json:"as"`
		ASName      string  `json:"asname"`
		Reverse     string  `json:"reverse"`
		Mobile      bool    `json:"mobile"`
		Proxy       bool    `json:"proxy"`
		Hosting     bool    `json:"hosting"`
		Query       string  `json:"query"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, &aggregateError{code: response.CodeToolsIPInfoFailed, msg: err.Error()}
	}
	if raw.Status != "success" {
		return nil, &aggregateError{code: response.CodeToolsIPInfoFailed, msg: raw.Message}
	}
	return &response.IpInfoResult{
		Query:       raw.Query,
		Status:      raw.Status,
		Country:     raw.Country,
		CountryCode: raw.CountryCode,
		Region:      raw.Region,
		RegionName:  raw.RegionName,
		City:        raw.City,
		Zip:         raw.Zip,
		Lat:         raw.Lat,
		Lon:         raw.Lon,
		Timezone:    raw.Timezone,
		ISP:         raw.ISP,
		Org:         raw.Org,
		AS:          raw.AS,
		ASName:      raw.ASName,
		Reverse:     raw.Reverse,
		Mobile:      raw.Mobile,
		Proxy:       raw.Proxy,
		Hosting:     raw.Hosting,
	}, nil
}

// DNS 域名解析（A/AAAA、CNAME、MX、TXT）
func (s *ToolsService) DNS(req *dto.DnsRequest) (*response.DnsResult, error) {
	domainStr := strings.TrimSpace(req.Domain)
	if domainStr == "" {
		return nil, &aggregateError{code: response.CodeInvalidDomain, msg: "domain is required"}
	}
	res, err := domain.Lookup(domainStr)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyDomain) {
			return nil, &aggregateError{code: response.CodeInvalidDomain, msg: err.Error()}
		}
		return nil, &aggregateError{code: response.CodeToolsDNSFailed, msg: err.Error()}
	}
	return &response.DnsResult{
		Hosts: res.Hosts,
		CNAME: res.CNAME,
		MX:    res.MX,
		TXT:   res.TXT,
	}, nil
}
