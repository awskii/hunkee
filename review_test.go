package hunkee

import (
	"net/url"
	"testing"
	"time"
)

func TestParseLineInterfaceFieldErrors(t *testing.T) {
	t.Parallel()

	for name, v := range map[string]any{
		"time":     time.Time{},
		"duration": time.Second,
		"url":      url.URL{},
	} {
		s := struct {
			F any `hunk:"f"`
		}{F: v}
		p, err := NewParser(":f", &s)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s: ParseLine panicked: %v", name, r)
				}
			}()
			if err := p.ParseLine("1s", &s); err == nil {
				t.Fatalf("%s: expected a not supported error for an interface field", name)
			}
		}()
	}
}

func TestParseLineRawInterfaceField(t *testing.T) {
	t.Parallel()

	var s struct {
		ID    int `hunk:"id"`
		IDRaw any `hunk:"id_raw"`
	}
	p, err := NewParser(":id", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("5", &s); err != nil {
		t.Fatal(err)
	}
	if s.ID != 5 || s.IDRaw != "5" {
		t.Fatalf("got ID %d, IDRaw %#v", s.ID, s.IDRaw)
	}
}

func TestParseLineRawFieldDeclaredFirst(t *testing.T) {
	t.Parallel()

	var s struct {
		URaw  string        `hunk:"u_raw"`
		U     url.URL       `hunk:"u"`
		DRaw  string        `hunk:"d_raw"`
		D     time.Duration `hunk:"d"`
		TRaw  string        `hunk:"t_raw"`
		T     time.Time     `hunk:"t"`
		IDRaw string        `hunk:"id_raw"`
		ID    int           `hunk:"id"`
	}
	p, err := NewParser(":u :d :t :id", &s)
	if err != nil {
		t.Fatal(err)
	}
	p.SetTimeLayout("t", "2006-01-02")
	if err := p.ParseLine("http://x/y 2s 2026-11-28 7", &s); err != nil {
		t.Fatal(err)
	}
	if s.U.Host != "x" || s.D != 2*time.Second || s.T.Day() != 28 || s.ID != 7 {
		t.Fatalf("values: %v %v %v %d", s.U, s.D, s.T, s.ID)
	}
	if s.URaw != "http://x/y" || s.DRaw != "2s" || s.TRaw != "2026-11-28" || s.IDRaw != "7" {
		t.Fatalf("raw values: %q %q %q %q", s.URaw, s.DRaw, s.TRaw, s.IDRaw)
	}
}

func TestParseLineURLPointerDash(t *testing.T) {
	t.Parallel()

	var s struct {
		U *url.URL `hunk:"u"`
	}
	p, err := NewParser(":u", &s)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.ParseLine("-", &s); err != nil {
		t.Fatal(err)
	}
	if s.U == nil || *s.U != (url.URL{}) {
		t.Fatalf(`"-" should leave an empty *url.URL, got %#v`, s.U)
	}
}
