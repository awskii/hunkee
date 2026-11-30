package hunkee

import (
	"net"
	"net/netip"
	"testing"
	"time"
)

type nginxEntry[IP net.IP | netip.Addr] struct {
	ParsedAtTimestamp          time.Time `hunk:"date"`
	RemoteUser                 string    `hunk:"remote_user"`
	RemoteIP                   IP        `hunk:"remote_addr"`
	RemoteIPRaw                string    `hunk:"remote_addr_raw"`
	GeoIPCountryCode           string    `hunk:"geoip_country_code"`
	GeoIPCity                  string    `hunk:"geoip_city"`
	GcdnTimetamp               time.Time `hunk:"time_local"`
	GcdnResponderName          string    `hunk:"responder_name"`
	GcdnAPIClientID            uint64    `hunk:"gcdn_api_client_id"`
	GcdnResourceID             int64     `hunk:"gcdn_api_resource_id"`
	RQHeaderHost               string    `hunk:"host"`
	RQHeaderUserAgent          string    `hunk:"http_user_agent"`
	RQLength                   int64     `hunk:"request_length"`
	Size                       uint64    `hunk:"body_bytes_sent"`
	HTTPRequestRaw             string    `hunk:"request"`
	HTTPStatus                 int       `hunk:"status"`
	HTTPReferer                string    `hunk:"http_referer"`
	HTTPScheme                 string    `hunk:"scheme"`
	HTTPRangeRaw               string    `hunk:"http_range"`
	ServerToClientBytesSent    uint64    `hunk:"bytes_sent"`
	ServerToClientBytesSentRaw string    `hunk:"bytes_sent_raw"`
	SentHTTPContentSize        uint64    `hunk:"sent_http_content_size"`
	SentHTTPContentSizeRaw     string    `hunk:"sent_http_content_size_raw"`
	UpstreamResponseTimeRaw    string    `hunk:"upstream_response_time"`
	UpstreamResponseLengthRaw  string    `hunk:"upstream_response_length"`
	CacheStatus                string    `hunk:"upstream_cache_status"`
	ProcessingTime             float64   `hunk:"request_time"`
	UpstreamIPRaw              string    `hunk:"upstream_addr"`
	UIDCookieGot               string    `hunk:"uid_got"`
	UIDCookieSet               string    `hunk:"uid_set"`
	ShieldUsedRaw              string    `hunk:"shield_type"`
}

const (
	nginxFormat = `:remote_addr - :remote_user :time_local :request :status ` +
		`:body_bytes_sent :http_referer :http_user_agent :bytes_sent :sent_http_content_size ` +
		`:scheme :host :request_time :upstream_response_time :request_length :http_range ` +
		`:responder_name :upstream_cache_status :upstream_response_length :upstream_addr ` +
		`:gcdn_api_client_id :gcdn_api_resource_id :uid_got :uid_set :geoip_country_code ` +
		`:geoip_city :shield_type`
	nginxLine = `"62.149.10.131" "-" "-" "[04/Jan/2018:19:15:39 +0000]" "GET /dino.jpg HTTP/1.1" "200" "207402" "" "saelmon" "207957" "-" "https" "di.gcdn.co" "0.000" "-" "88" "-" "[gn]" "HIT" "-" "-" "777" "1337" "-" "-" "UA" "-" "shield_no"`
)

func nginxParser[IP net.IP | netip.Addr](tb testing.TB) (*Parser, *nginxEntry[IP]) {
	var s nginxEntry[IP]
	p, err := NewParser(nginxFormat, &s)
	if err != nil {
		tb.Fatal(err)
	}
	p.SetTokenSeparator('"')
	p.SetTimeLayout("time_local", "[02/Jan/2006:15:04:05 -0700]")
	if err := p.ParseLine(nginxLine, &s); err != nil {
		tb.Fatal(err)
	}
	return p, &s
}

func benchNginx[IP net.IP | netip.Addr](b *testing.B) {
	p, s := nginxParser[IP](b)
	b.ReportAllocs()
	for b.Loop() {
		if err := p.ParseLine(nginxLine, s); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseNginx(b *testing.B) {
	benchNginx[net.IP](b)
}

func BenchmarkParseNginxAddr(b *testing.B) {
	benchNginx[netip.Addr](b)
}
