package domain

import (
	"errors"
	"net"
	"strings"
)

// ErrEmptyDomain 域名为空
var ErrEmptyDomain = errors.New("empty domain")

// LookupResult 域名解析结果
type LookupResult struct {
	Hosts []string
	CNAME string
	MX    []string
	TXT   []string
}

// Lookup 对域名执行 A/AAAA、CNAME、MX、TXT 解析
func Lookup(domain string) (*LookupResult, error) {
	domain = strings.TrimSpace(strings.TrimSuffix(domain, "."))
	if domain == "" {
		return nil, ErrEmptyDomain
	}

	r := &LookupResult{}

	if hosts, err := net.LookupHost(domain); err == nil {
		r.Hosts = hosts
	}
	if cname, err := net.LookupCNAME(domain); err == nil && cname != "" && cname != domain+"." {
		r.CNAME = strings.TrimSuffix(cname, ".")
	}
	if mx, err := net.LookupMX(domain); err == nil {
		for _, m := range mx {
			r.MX = append(r.MX, m.Host)
		}
	}
	if txt, err := net.LookupTXT(domain); err == nil {
		r.TXT = txt
	}

	return r, nil
}
