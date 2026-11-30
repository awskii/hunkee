package hunkee

import (
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strings"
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

const fuzzFormat = ":s :i :u :f :b :t :d :ip :a :url :purl :rest"

func FuzzParseLine(f *testing.F) {
	valid := []string{"x", "1", "2", "3.5", "true", "2018-07-28T21:10:45Z", "1s", "1.2.3.4", "::1", "http://a/b", "/c", "tail"}
	quote := func(tokens []string) string {
		return `"` + strings.Join(tokens, `" "`) + `"`
	}
	f.Add(strings.Join(valid, " "), byte(0))
	f.Add(quote(valid), byte('"'))
	f.Add(quote([]string{"x", "", "", "", "true", valid[5], "", "", "", "", "", ""}), byte('"'))
	f.Add(strings.Repeat("- ", 11)+"-", byte(0))
	f.Add("# comment", byte(0))
	f.Add(`"x" "1"`, byte('"'))
	f.Add("\xc3x\xc3 \xc3tail\xc3", byte(0xc3))
	for i, b := range []string{"300", "70000", "1e40", "maybe", "yesterday", "1h1", "999.1.1.1", "1.2.3", "http://[::1", "%zz"} {
		line := slices.Clone(valid)
		line[i+1] = b
		f.Add(strings.Join(line, " "), byte(0))
	}
	f.Fuzz(func(t *testing.T, line string, sep byte) {
		var e fuzzEntry
		p, err := NewParser(fuzzFormat, &e)
		if err != nil {
			t.Fatal(err)
		}
		p.SetTokenSeparator(sep)
		_ = p.ParseLine(line, &e)

		var w struct {
			S    string `hunk:"s"`
			Rest string `hunk:"rest"`
		}
		ps, err := NewParser(":s :rest", &w)
		if err != nil {
			t.Fatal(err)
		}
		ps.SetTokenSeparator(sep)
		if err := ps.ParseLine(line, &w); err != nil {
			return
		}
		for _, v := range []string{w.S, w.Rest} {
			if n := len(v); n > 0 && (v[0] == sep || v[n-1] == sep) {
				t.Fatalf("ParseLine(%q) left separator %#x around %q", line, sep, v)
			}
		}
	})
}
