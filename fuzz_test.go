package hunkee

import (
	"net"
	"net/netip"
	"net/url"
	"testing"
	"time"
)

type fuzzEntry struct {
	S    string        `hunk:"s"`
	SRaw string        `hunk:"s_raw"`
	I    int8          `hunk:"i"`
	IRaw string        `hunk:"i_raw"`
	U    uint16        `hunk:"u"`
	F    float32       `hunk:"f"`
	B    bool          `hunk:"b"`
	T    time.Time     `hunk:"t"`
	D    time.Duration `hunk:"d"`
	IP   net.IP        `hunk:"ip"`
	A    netip.Addr    `hunk:"a"`
	URL  url.URL       `hunk:"url"`
	PURL *url.URL      `hunk:"purl"`
	Rest string        `hunk:"rest"`
}

func FuzzParseLine(f *testing.F) {
	for _, seed := range []struct {
		line string
		sep  byte
	}{
		{"x 1 2 3.5 true 2018-07-28T21:10:45Z 1s 1.2.3.4 ::1 http://a/b /c tail of the line", 0},
		{"- - - - - - - - - - - -", 0},
		{`"x" "-1" "" "" "" "" "15" "" "" "" "" ""`, '"'},
		{`"x" "1"`, '"'},
		{"# comment", 0},
		{"x 300 70000 1e40 maybe yesterday 1h1 999.1.1.1 1.2.3 http://[::1 %zz", 0},
	} {
		f.Add(seed.line, seed.sep)
	}
	f.Fuzz(func(t *testing.T, line string, sep byte) {
		var e fuzzEntry
		p, err := NewParser(":s :i :u :f :b :t :d :ip :a :url :purl :rest", &e)
		if err != nil {
			t.Fatal(err)
		}
		p.SetTokenSeparator(sep)
		if err := p.ParseLine(line, &e); err == nil && e.S != e.SRaw {
			t.Fatalf("ParseLine(%q) set S %q but S_raw %q", line, e.S, e.SRaw)
		}
	})
}
