package parser

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"
)

// logNumber accepts both JSON numbers and quoted nginx variables.
type logNumber string

func (n *logNumber) UnmarshalJSON(b []byte) error {
	var s string
	if len(b) > 0 && b[0] == '"' {
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
	} else {
		s = string(b)
	}
	*n = logNumber(s)
	return nil
}

type jsonAccessLine struct {
	Host         string    `json:"host"`
	ServerName   string    `json:"server_name"`
	RemoteAddr   string    `json:"remote_addr"`
	TimeLocal    string    `json:"time_local"`
	TimeISO8601  string    `json:"time_iso8601"`
	Request      string    `json:"request"`
	Status       logNumber `json:"status"`
	Bytes        logNumber `json:"body_bytes_sent"`
	Referer      string    `json:"http_referer"`
	UserAgent    string    `json:"http_user_agent"`
	RequestTime  logNumber `json:"request_time"`
	UpstreamTime logNumber `json:"upstream_response_time"`
}

// SiteFields reads explicit site metadata only. It never guesses a site from
// a referer, a request path or a shared log filename. Keeping metadata in the
// existing raw column also makes older index segments readable without a
// storage migration or a reindex.
func SiteFields(raw string) (host, serverName string) {
	if !bytes.HasPrefix(bytes.TrimSpace([]byte(raw)), []byte("{")) {
		return "", ""
	}
	var v struct {
		Host       string `json:"host"`
		ServerName string `json:"server_name"`
	}
	if json.Unmarshal([]byte(raw), &v) != nil {
		return "", ""
	}
	return v.Host, v.ServerName
}
func (p *Parser) parseJSONLine(line []byte, entry *AccessLogEntry) error {
	var v jsonAccessLine
	if err := json.Unmarshal(line, &v); err != nil {
		return ErrUnsupportedLogFormat
	}
	var ts time.Time
	var err error
	if v.TimeISO8601 != "" {
		ts, err = time.Parse(time.RFC3339, v.TimeISO8601)
	} else {
		ts, err = time.Parse(p.config.TimeLayout, v.TimeLocal)
	}
	if err != nil || ts.IsZero() || v.RemoteAddr == "" {
		return ErrUnsupportedLogFormat
	}
	status, err := strconv.Atoi(string(v.Status))
	if err != nil || status < 100 || status > 599 {
		return ErrUnsupportedLogFormat
	}
	parts := strings.SplitN(v.Request, " ", 3)
	if len(parts) != 3 {
		return ErrUnsupportedLogFormat
	}
	size := int64(0)
	if v.Bytes != "" && v.Bytes != "-" {
		size, err = strconv.ParseInt(string(v.Bytes), 10, 64)
		if err != nil || size < 0 {
			return ErrUnsupportedLogFormat
		}
	}
	*entry = AccessLogEntry{Host: v.Host, ServerName: v.ServerName, Timestamp: ts.Unix(), IP: v.RemoteAddr, Method: parts[0], Path: parts[1], Protocol: parts[2], Status: status, BytesSent: size, Referer: v.Referer, UserAgent: v.UserAgent}
	if n, e := strconv.ParseFloat(string(v.RequestTime), 64); e == nil && n >= 0 && !math.IsInf(n, 0) {
		entry.RequestTime = n
	}
	if n, e := strconv.ParseFloat(string(v.UpstreamTime), 64); e == nil && n >= 0 && !math.IsInf(n, 0) {
		entry.UpstreamTime = &n
	}
	if p.config.EnableGeoIP && p.geoService != nil {
		if geo, e := p.geoService.Search(v.RemoteAddr); e == nil && geo != nil {
			entry.RegionCode = geo.RegionCode
			if entry.RegionCode == "" {
				entry.RegionCode = geo.CountryCode
			}
			entry.Province = geo.Province
			entry.City = geo.City
			entry.C1 = geo.C1
			entry.C2 = geo.C2
			entry.C3 = geo.C3
			entry.C4 = geo.C4
		}
	}
	if p.config.EnableUA && p.uaParser != nil {
		ua := p.uaParser.Parse(v.UserAgent)
		entry.Browser = ua.Browser
		entry.BrowserVer = ua.BrowserVer
		entry.OS = ua.OS
		entry.OSVersion = ua.OSVersion
		entry.DeviceType = ua.DeviceType
	}
	return nil
}
