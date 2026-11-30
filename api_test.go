package hunkee

import (
	"bytes"
	"errors"
	"log"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSetDebugLogsTokens(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	var s struct {
		A string `hunk:"a"`
		B int    `hunk:"b"`
	}
	p, err := NewParser(":a :b", &s)
	if err != nil {
		t.Fatal(err)
	}
	p.SetDebug(true)
	defer p.SetDebug(false)

	if err := p.ParseLine("x 1", &s); err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("# comment", &s); err != nil {
		t.Fatal(err)
	}
	if _, err := extractNames(":a :b"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`Entry: "x 1"`, `Field: "a" Token: "x"`, "skipped due to matched prefix", "format string has been successfully parsed"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("debug log has no %q:\n%s", want, buf.String())
		}
	}
}

func TestSetTimeLocation(t *testing.T) {
	t.Parallel()

	var s struct {
		T time.Time `hunk:"t"`
	}
	p, err := NewParser(":t", &s)
	if err != nil {
		t.Fatal(err)
	}
	loc := time.FixedZone("UTC+7", 7*3600)
	p.SetTimeLayout("t", "2006-01-02 15:04")
	p.SetTimeLocation("t", loc)
	if err := p.ParseLine(`2026-11-28_16:20`, &s); err == nil {
		t.Fatal("expected an error for a line that does not match the layout")
	}
	p.SetTimeLayout("t", "2006-01-02_15:04")
	if err := p.ParseLine(`2026-11-28_16:20`, &s); err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 11, 28, 16, 20, 0, 0, loc); !s.T.Equal(want) || s.T.Location() != loc {
		t.Fatalf("got %v, want %v", s.T, want)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("SetTimeLocation(nil) did not panic")
		}
	}()
	p.SetTimeLocation("t", nil)
}

func TestTimeOption(t *testing.T) {
	t.Parallel()

	var s struct {
		T time.Time `hunk:"t"`
		N int       `hunk:"n"`
	}
	p, err := NewParser(":t :n", &s)
	if err != nil {
		t.Fatal(err)
	}
	if got := p.TimeOption("t"); got == nil || got.Layout != time.RFC3339 {
		t.Fatalf("default time option is %+v", got)
	}
	if got := p.TimeOption("n"); got != nil {
		t.Fatalf("non-time field has time option %+v", got)
	}

	to := &TimeOption{Layout: time.Kitchen, Location: time.UTC}
	p.SetTimeOption("t", to)
	p.SetTimeOption("t", nil)
	if got := p.TimeOption("t"); got != to {
		t.Fatalf("got %+v, want %+v", got, to)
	}
	if err := p.ParseLine("3:04PM 1", &s); err != nil {
		t.Fatal(err)
	}
	if s.T.Hour() != 15 || s.T.Minute() != 4 {
		t.Fatalf("time parsed wrong: %v", s.T)
	}
}

func TestSetWorkersAmountIsCallable(t *testing.T) {
	t.Parallel()

	var s struct {
		A int `hunk:"a"`
	}
	p, err := NewParser(":a", &s)
	if err != nil {
		t.Fatal(err)
	}
	p.SetWorkersAmount(1)
	if err := p.ParseLine("7", &s); err != nil || s.A != 7 {
		t.Fatalf("got %d, %v", s.A, err)
	}
}

func TestParseLineErrors(t *testing.T) {
	t.Parallel()

	var s struct {
		A string `hunk:"a"`
		B string `hunk:"b"`
		P *int   `hunk:"p"`
	}

	p, err := NewParser(":a :b", &s)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"", "\n"} {
		if err := p.ParseLine(line, &s); !errors.Is(err, ErrEmptyLine) {
			t.Fatalf("ParseLine(%q) = %v, want ErrEmptyLine", line, err)
		}
	}

	p.SetTokenSeparator('"')
	for _, line := range []string{`"x"`, `"x" "y`} {
		if err := p.ParseLine(line, &s); err == nil {
			t.Fatalf("ParseLine(%q): expected an error for fewer tokens than the format", line)
		}
	}

	pp, err := NewParser(":p", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := pp.ParseLine("1", &s); err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("pointer to int: got %v, want a not supported error", err)
	}
	if s.P == nil {
		t.Fatal("nil pointer field was not allocated")
	}
}

func TestParseLineTimeError(t *testing.T) {
	t.Parallel()

	var s struct {
		T time.Time `hunk:"t"`
	}
	p, err := NewParser(":t", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("yesterday", &s); err == nil || !strings.Contains(err.Error(), "field: t parse:") {
		t.Fatalf("got %v, want a field parse error", err)
	}
}

func TestParseLineURLError(t *testing.T) {
	t.Parallel()

	var s struct {
		U struct{ X int } `hunk:"u"`
	}
	f := &field{ftype: typeURL}
	if err := parseStringToStruct(reflect.ValueOf(&s.U).Elem(), "http://[::1", f); err == nil {
		t.Fatal("expected a url.Parse error")
	}
}

func TestNewParserErrors(t *testing.T) {
	t.Parallel()

	var ok struct {
		A string `hunk:"a"`
	}
	var comma struct {
		A string `hunk:"a,omitempty"`
	}
	for _, tc := range []struct {
		name   string
		format string
		to     interface{}
	}{
		{"bad symbol", ":a!", &ok},
		{"double colon", ":a:b", &ok},
		{"unknown tag", ":z", &ok},
		{"not a struct", ":a", new(int)},
		{"comma in tag", ":a", &comma},
	} {
		if _, err := NewParser(tc.format, tc.to); err == nil {
			t.Errorf("%s: NewParser(%q) returned no error", tc.name, tc.format)
		}
	}
}

func TestTokenSeparatorTrim(t *testing.T) {
	t.Parallel()

	var s struct {
		S string `hunk:"s"`
		N int    `hunk:"n"`
	}
	p, err := NewParser(":s :n", &s)
	if err != nil {
		t.Fatal(err)
	}
	for _, sep := range []byte{0, '"', '|', 0x7f, 0x80, 0xc3, 0xff} {
		p.SetTokenSeparator(sep)
		q := string([]byte{sep})
		line := q + "x" + q + " " + q + "7" + q
		if err := p.ParseLine(line, &s); err != nil || s.S != "x" || s.N != 7 {
			t.Errorf("separator %#x: ParseLine(%q) = %v, S %q, N %d, want x, 7", sep, line, err, s.S, s.N)
		}
	}

	p.SetTokenSeparator(0xc2)
	if err := p.ParseLine("\xc2\x85x\xc2 \xc2\xa07\xc2", &s); err == nil || s.S != "\x85x" {
		t.Errorf("separator 0xc2: S %q, err %v, want S \"\\x85x\" and an error for N \"\\xa07\"", s.S, err)
	}
}
