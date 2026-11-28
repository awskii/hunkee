package hunkee

import (
	"fmt"
	"net"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// processField gets token and parse it into corresponded type and puts into 'final' value
func (m *mapper) processField(field *field, final reflect.Value, token string) error {
	if len(field.index) == 0 {
		return fmt.Errorf("type %+v is not supported", field)
	}
	v := final.Field(field.index[0])
	if v.Kind() == reflect.Ptr && v.IsNil() {
		// Allocate memory
		v.Set(reflect.New(deref(v.Type())))
	}

	// set raw value
	if field.hasRaw {
		if field.raw == nil {
			panic(fmt.Sprintf("%s field should have raw field, but it's not provided", field.name))
		}
		if rv := final.Field(field.raw.index[0]); rv.Kind() == reflect.String {
			rv.SetString(token)
		} else {
			rv.Set(reflect.ValueOf(token))
		}
	}

	// nothing to process, but if it's string, we should set token to the field
	if token == "-" {
		if field.reflectKind == reflect.String {
			v.SetString(token)
		}
		return nil
	}

	switch field.ftype {
	case typeDuration:
		if token == "" {
			v.SetInt(0)
			return nil
		}
		if err := parseStringToStruct(v, token, field); err != nil {
			return fmt.Errorf("field: %s parse: %s", field.name, err)
		}
		return nil
	case typeTime, typeURL:
		if err := parseStringToStruct(v, token, field); err != nil {
			return fmt.Errorf("field: %s parse: %s", field.name, err)
		}
		return nil
	case typeIP:
		v.SetBytes(net.ParseIP(token))
		return nil
	}

	switch field.reflectKind {
	case reflect.Bool:
		b, err := strconv.ParseBool(token)
		if err != nil {
			return err
		}
		v.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i64, err := parseInt(field.reflectKind, token)
		if err != nil && token != "" {
			return fmt.Errorf("field: %s parse: %s", field.name, err)
		}
		v.SetInt(i64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		ui64, err := parseUint(field.reflectKind, token)
		if err != nil && token != "" {
			return fmt.Errorf("field: %s parse: %s", field.name, err)
		}
		v.SetUint(ui64)
	case reflect.String:
		v.SetString(token)
	case reflect.Float32, reflect.Float64:
		fl64, err := parseFloat(field.reflectKind, token)
		if err != nil && token != "" {
			return fmt.Errorf("field: %s parse: %s", field.name, err)
		}
		v.SetFloat(fl64)
	default:
		return fmt.Errorf("type %+v is not supported", field)
	}

	return nil
}

func parseUint(kind reflect.Kind, token string) (uint64, error) {
	var size int
	switch kind {
	case reflect.Uint8:
		size = 8
	case reflect.Uint16:
		size = 16
	case reflect.Uint32:
		size = 32
	case reflect.Uint64, reflect.Uint:
		size = 64
	default:
		return 0, ErrNotUint
	}

	return strconv.ParseUint(token, 10, size)
}

func parseInt(kind reflect.Kind, token string) (int64, error) {
	var size int
	switch kind {
	case reflect.Int8:
		size = 8
	case reflect.Int16:
		size = 16
	case reflect.Int32:
		size = 32
	case reflect.Int, reflect.Int64:
		size = 64
	default:
		return 0, ErrNotInt
	}

	return strconv.ParseInt(token, 10, size)
}

func parseFloat(kind reflect.Kind, token string) (float64, error) {
	var size int
	switch kind {
	case reflect.Float32:
		size = 32
	case reflect.Float64:
		size = 64
	default:
		return 0, ErrNotFloat
	}

	return strconv.ParseFloat(token, size)
}

// parseStringToStruct gets token and parses it into
// net.Addr, time.Time, time.Duration, url.URL
func parseStringToStruct(v reflect.Value, token string, field *field) (err error) {
	switch field.ftype {
	case typeTime:
		if field.timeOptions == nil {
			return ErrNilTimeOptions
		}

		// Write directly to the struct field via pointer to avoid
		// reflect.ValueOf(t) which heap-allocates a copy of time.Time (24 bytes).
		tp := v.Addr().Interface().(*time.Time)
		if field.timeOptions.Location == nil {
			*tp, err = time.Parse(field.timeOptions.Layout, token)
		} else {
			*tp, err = time.ParseInLocation(field.timeOptions.Layout, token, field.timeOptions.Location)
		}
		if err != nil {
			return err
		}
	case typeURL:
		u, err := url.Parse(token)
		if err != nil {
			return err
		}
		if v.Kind() == reflect.Ptr {
			*v.Addr().Interface().(**url.URL) = u
		} else {
			*v.Addr().Interface().(*url.URL) = *u
		}
	case typeDuration:
		d, err := time.ParseDuration(token)
		if err != nil {
			ns, nsErr := strconv.ParseInt(token, 10, 64)
			if nsErr != nil {
				return err
			}
			d = time.Duration(ns)
		}
		v.SetInt(int64(d))
	default:
		return fmt.Errorf("type %s is not supported: ftype: %d name: %s", field.reflectType, field.ftype, field.name)
	}
	return nil
}

// processTag returns full tag, normalName aka not raw name and error, if exists
func processTag(tagLine reflect.StructTag) (tag, normalName string, err error) {
	var ok bool
	tag, ok = tagLine.Lookup(libtag)
	if !ok || tag == "" || tag == unexportedTag {
		tag = unexportedTag
		return
	}

	if strings.ContainsAny(tag, ".,") {
		err = ErrComaNotSupported
		return
	}

	if strings.HasSuffix(tag, "_raw") {
		normalName = strings.TrimSuffix(tag, "_raw")
	}

	return
}
