//go:build !race

package hunkee

import (
	"net/netip"
	"testing"
	"time"
)

func TestParseLineAllocs(t *testing.T) {
	var s Beach
	p, err := NewParser(format, &s)
	if err != nil {
		t.Fatal(err)
	}
	p.SetTimeLayout("time", time.RFC3339)
	var r struct {
		ID    int    `hunk:"id"`
		IDRaw string `hunk:"id_raw"`
		Name  string `hunk:"name"`
	}
	pr, err := NewParser(":id :name", &r)
	if err != nil {
		t.Fatal(err)
	}
	np, ns := nginxParser[netip.Addr](t)
	for name, f := range map[string]func(){
		"nginx line with a netip.Addr field": func() { _ = np.ParseLine(nginxLine, ns) },
		"string, number and UTC time fields": func() { _ = p.ParseLine(entry, &s) },
		"raw string field":                   func() { _ = pr.ParseLine("17 Brighton", &r) },
	} {
		if n := testing.AllocsPerRun(100, f); n != 0 {
			t.Errorf("%s: %.0f allocations per line, want 0", name, n)
		}
	}
	off := "2018-07-28T21:10:45+05:30 17522 Brighton 20 25.6"
	t.Logf("time with a +05:30 offset: %.0f allocations per line", testing.AllocsPerRun(100, func() { _ = p.ParseLine(off, &s) }))
}
