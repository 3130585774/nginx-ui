package parser

import (
	"strings"
	"testing"
)

const siteJSON = `{"time_iso8601":"2026-11-17T08:00:00+00:00","remote_addr":"203.0.113.7","request":"GET /missing HTTP/1.1","status":"404","body_bytes_sent":"123","http_referer":"-","http_user_agent":"curl/8.0","request_time":"0.004","upstream_response_time":"-","host":"requested.example","server_name":"configured.example"}`

func TestJSONAccessSiteFields(t *testing.T) {
	cfg := DefaultParserConfig()
	cfg.StrictMode = true
	p := NewParser(cfg, nil, nil)
	e, err := p.ParseLine(siteJSON)
	if err != nil {
		t.Fatal(err)
	}
	if e.Host != "requested.example" || e.ServerName != "configured.example" || e.Status != 404 || e.Path != "/missing" || e.BytesSent != 123 || e.RequestTime != 0.004 || e.UpstreamTime != nil || e.Raw != siteJSON {
		t.Fatalf("unexpected entry: %+v", e)
	}
	numeric := strings.ReplaceAll(strings.ReplaceAll(siteJSON, `"status":"404"`, `"status":404`), `"body_bytes_sent":"123"`, `"body_bytes_sent":123`)
	if _, err := p.ParseLine(numeric); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{broken`, strings.Replace(siteJSON, `"404"`, `"bad"`, 1), strings.Replace(siteJSON, `2026-11-17T08:00:00+00:00`, `invalid`, 1)} {
		if _, err := p.ParseLine(bad); err == nil {
			t.Fatalf("accepted malformed entry %s", bad)
		}
	}
	// A pooled entry must not leak metadata into the next combined line.
	combined := `203.0.113.7 - - [17/Nov/2026:08:00:00 +0000] "GET / HTTP/1.1" 200 123 "-" "curl/8.0"`
	e, err = p.ParseLine(combined)
	if err != nil || e.Host != "" || e.ServerName != "" || e.Status != 200 {
		t.Fatalf("combined regression: %+v %v", e, err)
	}
}
func TestSiteFieldsDoesNotGuess(t *testing.T) {
	host, server := SiteFields(siteJSON)
	if host != "requested.example" || server != "configured.example" {
		t.Fatal(host, server)
	}
	for _, raw := range []string{`203.0.113.7 - - "GET /server_name=fake HTTP/1.1" 404 1`, `{"host":42}`, `{broken`} {
		host, server = SiteFields(raw)
		if host != "" || server != "" {
			t.Fatal("invented site metadata")
		}
	}
}
