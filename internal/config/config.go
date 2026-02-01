package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config 服务配置
type Config struct {
	Server Server `yaml:"server"`
	CIDR   CIDR   `yaml:"cidr"`
	ASN    ASN    `yaml:"asn"`
}

// Server 服务端配置
type Server struct {
	Port               int `yaml:"port"`
	ReadTimeoutSeconds int `yaml:"read_timeout_seconds"`
	WriteTimeoutSeconds int `yaml:"write_timeout_seconds"`
}

// CIDR 聚合与展开相关配置
type CIDR struct {
	MaxIPsPerRequest int `yaml:"max_ips_per_request"` // 聚合接口单次最大 IP 数
	MaxExpandIPs     int `yaml:"max_expand_ips"`      // 反向展开单次最大输出 IP 数
}

// ASN 反查配置（使用 ip-api.com 批量接口）
type ASN struct {
	Enabled          bool     `yaml:"enabled"`             // 是否启用 ASN 反查
	MaxIPsPerRequest int      `yaml:"max_ips_per_request"` // 单次最大查询 IP 数
	APIURL           string   `yaml:"api_url"`             // 批量接口 URL，默认 ip-api batch
	TimeoutSeconds   int      `yaml:"timeout_seconds"`     // 请求超时秒数
	Fields           []string `yaml:"fields"`              // 需要返回的字段（isp、city、countryCode、proxy、hosting、mobile、asname 等）
}

// Load 从路径加载配置，缺省使用 configs/config.yaml
func Load(path string) (*Config, error) {
	if path == "" {
		path = "configs/config.yaml"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	return &c, nil
}
