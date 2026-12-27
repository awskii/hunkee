package hunkee

import (
	"errors"
	"fmt"
	"reflect"
	"time"
)

var (
	ErrSyntax       = errors.New("syntax error")
	ErrOnlyStructs  = errors.New("only struct types supported")
	ErrNotSpecified = errors.New("tag not specified")
	ErrNotUint      = errors.New("corresponded kind is not Uint-like")
	ErrNotInt       = errors.New("corresponded kind is not Int-like")
	ErrNotFloat     = errors.New("corresponded kind is not Float32 or Float64")
	ErrEmptyLine    = errors.New("empty line passed")

	ErrComaNotSupported = errors.New("coma-separated tag options is not supported")
	ErrUnexpectedColon  = errors.New("unexpected ':' while parsing format string")
	ErrNotSupportedType = errors.New("corresponded kind is not supported")
	ErrNilTimeOptions   = errors.New("nil time options, time cannot be parsed")
)

type Parser struct {
	entryType reflect.Type
	mapper    *mapper
	debug     bool
}

func NewParser(format string, to interface{}) (*Parser, error) {
	mapper, err := initMapper(format, to)
	if err != nil {
		return nil, err
	}
	p := &Parser{
		mapper:    mapper,
		entryType: reflect.Indirect(reflect.ValueOf(to)).Type(),
	}
	p.SetCommentPrefix("#")
	return p, nil
}

type TimeOption struct {
	Layout   string
	Location *time.Location
}

// ParseLine gets line of input and structure to parse in
// Returns ErrEmptyLine if passed empty string or string with only \n
func (p *Parser) ParseLine(line string, to interface{}) error {
	return p.parseLine(line, to)
}

// Parse appends one new entry per non-comment line to a pointer to a slice
// of struct pointers (e.g. &entries where entries is []*Entry). The struct
// type must match NewParser. On error the destination is unchanged.
func (p *Parser) Parse(lines []string, to interface{}) error {
	dst := reflect.ValueOf(to)
	if p.entryType == nil || dst.Kind() != reflect.Pointer || dst.IsNil() ||
		dst.Elem().Type() != reflect.SliceOf(reflect.PointerTo(p.entryType)) {
		return fmt.Errorf("expected a non-nil pointer to a slice of pointers to %v", p.entryType)
	}

	entries := reflect.MakeSlice(dst.Elem().Type(), 0, len(lines))
	for i, line := range lines {
		if p.isComment(line) {
			continue
		}
		entry := reflect.New(p.entryType)
		if err := p.ParseLine(line, entry.Interface()); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
		entries = reflect.Append(entries, entry)
	}
	if entries.Len() > 0 {
		dst.Elem().Set(reflect.AppendSlice(dst.Elem(), entries))
	}
	return nil
}

// SetDebug makes hunkee more verbose
func (p *Parser) SetDebug(val bool) {
	p.debug = val
	debug = val
}

// SetTimeLayout setups provided time layout for time.Time
// fields in log entry. By default it's corresponded to
// RFC3339 - "2006-01-02T15:04:05Z07:00"
func (p *Parser) SetTimeLayout(tag, timeLayout string) {
	p.mapper.fields[tag].timeOptions.Layout = timeLayout
}

// SetMultiplyTimeLayout receives map of TAG -> LAYOUT and sets up
// proposed layouts for different fields by their tag.
func (p *Parser) SetMultiplyTimeLayout(tagToLayouts map[string]string) {
	for tag, layout := range tagToLayouts {
		p.SetTimeLayout(tag, layout)
	}
}

// SetTimeLocation used to parse time in provided location.
func (p *Parser) SetTimeLocation(tag string, loc *time.Location) {
	if loc == nil {
		panic("passed nil location")
	}
	p.mapper.fields[tag].timeOptions.Location = loc
}

// SetTimeOption sets provided timeOption to provided tag.
// Make sure you do it once at start, no andy dynamic behavior
func (p *Parser) SetTimeOption(tag string, to *TimeOption) {
	if to == nil {
		return
	}
	p.mapper.fields[tag].timeOptions = to
}

// TimeOption returns corresponded TimeOptions for tag
func (p *Parser) TimeOption(tag string) *TimeOption {
	if to := p.mapper.fields[tag].timeOptions; to != nil {
		return to
	}
	return nil
}

// SetCommentPrefix receives prefix which from will be start commented lines.
// As soon parser will get string with such prefix, that line will be ignored.
// Default commentary prefix is '#'.
func (p *Parser) SetCommentPrefix(pref string) {
	p.mapper.comPrefix = pref
	p.mapper.prefixActive = true
}

// Deprecated: SetWorkersAmount has no effect. ParseLine has no limit on concurrent calls.
func (p *Parser) SetWorkersAmount(amount int) {
}

// SetTokenSeparator receives byte which will be before token and right after it
// (useful when some fields contains more than one word).
// E.g. provided line:
//
// '"user" "123" "hunkee is slow"' with the next format line:
// ':name :id :description'
// The token separator here is '"'.
func (p *Parser) SetTokenSeparator(sep byte) {
	p.mapper.tokenSep = sep
}

func DefaultTimeOptions() *TimeOption {
	return &TimeOption{
		Layout: time.RFC3339, // default time layout "2006-01-02T15:04:05Z07:00"
	}
}
