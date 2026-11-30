package hunkee

import (
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestParseLineURL(t *testing.T) {
	t.Parallel()

	var s struct {
		U url.URL `hunk:"u"`
	}
	p, err := NewParser(":u", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("http://localhost:81/a?p=b#c", &s); err != nil {
		t.Fatal(err)
	}
	if s.U.Host != "localhost:81" || s.U.Path != "/a" || s.U.Query().Get("p") != "b" || s.U.Fragment != "c" {
		t.Fatalf("url.URL parsed wrong: %#v", s.U)
	}
}

func TestParseLineURLPointer(t *testing.T) {
	t.Parallel()

	var s struct {
		U *url.URL `hunk:"u"`
	}
	p, err := NewParser(":u", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("https://example.org/x", &s); err != nil {
		t.Fatal(err)
	}
	if s.U == nil || s.U.Host != "example.org" || s.U.Path != "/x" {
		t.Fatalf("*url.URL parsed wrong: %#v", s.U)
	}
}

func TestParseLineDuration(t *testing.T) {
	t.Parallel()

	var s struct {
		D time.Duration `hunk:"d"`
	}
	p, err := NewParser(":d", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("1500ms", &s); err != nil {
		t.Fatal(err)
	}
	if s.D != 1500*time.Millisecond {
		t.Fatalf("time.Duration parsed wrong: %v", s.D)
	}
}

func TestParseLineDurationCompat(t *testing.T) {
	t.Parallel()

	var s struct {
		D time.Duration `hunk:"d"`
		N int           `hunk:"n"`
	}
	p, err := NewParser(":d :n", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("1500 7", &s); err != nil {
		t.Fatal(err)
	}
	if s.D != 1500 {
		t.Fatalf("bare integer duration should stay nanoseconds, got %v", s.D)
	}
	if err := p.ParseLine("20x 7", &s); err == nil {
		t.Fatal("expected an error for an invalid duration")
	}

	p.SetTokenSeparator('"')
	s.D = time.Second
	if err := p.ParseLine(`"" "7"`, &s); err != nil {
		t.Fatal(err)
	}
	if s.D != 0 {
		t.Fatalf("empty duration token should give 0, got %v", s.D)
	}
}

func TestParseLineRawOnlyField(t *testing.T) {
	t.Parallel()

	var s struct {
		IDRaw string `hunk:"id_raw"`
	}
	p, err := NewParser(":id", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("5", &s); err == nil {
		t.Fatal("expected an error for a tag with only a raw field")
	}
}

func TestParseLineNetipAddr(t *testing.T) {
	t.Parallel()

	var s struct {
		A    netip.Addr `hunk:"a"`
		ARaw string     `hunk:"a_raw"`
		N    int        `hunk:"n"`
	}
	p, err := NewParser(":a :n", &s)
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{"62.149.10.131", "2001:db8::1", "fe80::1%eth0", "::ffff:1.2.3.4"} {
		if err := p.ParseLine(tok+" 1", &s); err != nil || s.A != netip.MustParseAddr(tok) || s.ARaw != tok {
			t.Fatalf("ParseLine(%q) = %v, A %v, raw %q", tok, err, s.A, s.ARaw)
		}
	}
	if err := p.ParseLine("- 2", &s); err != nil || s.A != netip.MustParseAddr("::ffff:1.2.3.4") || s.N != 2 {
		t.Fatalf(`ParseLine("- 2") = %v, A %v, want the previous address kept`, err, s.A)
	}
	if err := p.ParseLine("1.2.3 3", &s); err == nil || !strings.Contains(err.Error(), "field: a parse:") {
		t.Fatalf("bad address: got %v, want a field parse error", err)
	}

	p.SetTokenSeparator('"')
	if err := p.ParseLine(`"" "4"`, &s); err != nil || s.A.IsValid() || s.N != 4 {
		t.Fatalf("empty token: got %v, A %v, want the zero Addr", err, s.A)
	}
}
