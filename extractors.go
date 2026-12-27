package hunkee

import (
	"errors"
	"log"
	"reflect"
	"strings"
	"unicode/utf8"
)

const (
	unexportedTag = "-"
	libtag        = "hunk"
)

var debug bool

func (p *Parser) isComment(line string) bool {
	return p.mapper.prefixActive && strings.HasPrefix(line, p.mapper.comPrefix)
}

// parseLine processing one log line into structure
func (p *Parser) parseLine(line string, dest interface{}) (err error) {
	if line == "" || line == "\n" {
		return ErrEmptyLine
	}

	var (
		offset  int
		lineLen = len(line)
	)

	if debug {
		log.Printf("Entry: %q Len: %d\n", line, len(line))
	}

	// Check if line has commentary prefix. If so, skip
	if p.isComment(line) {
		if debug {
			log.Printf("Entry: %q skipped due to matched prefix %q", line, p.mapper.comPrefix)
		}
		return
	}

	destination := reflect.Indirect(reflect.ValueOf(dest))
	for _, field := range p.mapper.seq {
		var token string

		if offset < 0 {
			return errors.New("provided line has less tokens than expected")
		}

		start := offset
		// if token separator is 0, no need to search first occurrence
		if p.mapper.tokenSep != 0 {
			start = findNextSep(line, offset, p.mapper.tokenSep)
			if start < 0 {
				return errors.New("provided line has less tokens than expected")
			}
		}
		end := findNextSep(line, start, p.mapper.tokenSep)

		// findNextSpace returns -1 if no other space found
		// so if no space found - read line from current position
		// to the end of line, else read all between offset and end
		if end < offset || end >= lineLen-1 {
			token = line[offset:]
		} else {
			token = line[offset:end]
		}
		if field.ftype == typeIgnored {
			offset = end
			continue
		}

		token = trimToken(token, p.mapper.tokenSep)

		if debug {
			log.Printf("Field: %q Token: %q Pos:[%d:%d] HasRaw: %t TimeOption: %#+v\n",
				field.name, token, offset, end, field.hasRaw, field.timeOptions)
		}

		if err = p.mapper.processField(field, destination, token); err != nil {
			return err
		}

		offset = end
	}
	return
}

// if provided sep is empty, space lookup will be used instead
func findNextSep(line string, start int, sep byte) int {
	if start >= len(line) {
		return -1
	}
	if sep == 0 {
		sep = ' '
	}

	for i := start + 1; i < len(line); i++ {
		if line[i] == sep || line[i] == '\n' {
			return i
		}
	}
	return -1
}

// deref is Indirect for reflect.Types
func deref(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func trimToken(s string, sep byte) string {
	if sep < utf8.RuneSelf {
		s = strings.TrimSpace(s)
	} else {
		s = strings.Trim(s, " \t\n\v\f\r")
	}
	for len(s) > 0 && s[0] == sep {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] == sep {
		s = s[:len(s)-1]
	}
	return s
}
