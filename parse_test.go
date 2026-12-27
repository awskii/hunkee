package hunkee

import (
	"errors"
	"strings"
	"testing"
)

func TestParseLines(t *testing.T) {
	type entry struct {
		ID int `hunk:"id"`
	}
	p, err := NewParser(":id", &entry{})
	if err != nil {
		t.Fatal(err)
	}
	var entries []*entry
	if err := p.Parse([]string{"# comment"}, &entries); err != nil || entries != nil {
		t.Fatalf("comment-only batch: entries=%v, err=%v", entries, err)
	}
	p.SetCommentPrefix("//")
	if err := p.Parse([]string{"10", "// skip", "20"}, &entries); err != nil {
		t.Fatal(err)
	}
	if err := p.Parse([]string{"30"}, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || entries[0].ID != 10 || entries[1].ID != 20 || entries[2].ID != 30 {
		t.Fatalf("unexpected entries: %+v", entries)
	}
	err = p.Parse([]string{"40", "// skipped", ""}, &entries)
	if !errors.Is(err, ErrEmptyLine) || !strings.Contains(err.Error(), "line 3") || len(entries) != 3 {
		t.Fatalf("failed batch: entries=%v, err=%v", entries, err)
	}
}

func TestParseInvalidDestination(t *testing.T) {
	type entry struct {
		ID int `hunk:"id"`
	}
	p, err := NewParser(":id", &entry{})
	if err != nil {
		t.Fatal(err)
	}
	for _, dst := range []interface{}{nil, (*[]*entry)(nil), []*entry{}, &[]entry{}, &[]*struct{}{}} {
		if err := p.Parse([]string{"1"}, dst); err == nil {
			t.Errorf("accepted invalid destination %T", dst)
		}
	}
}
