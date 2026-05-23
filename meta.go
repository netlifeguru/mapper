package mapper

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
)

type ScanMapper interface {
	ScanMap(map[string]any) error
}

var typeMetaCache sync.Map

type fieldMeta struct {
	Index int
	typ   reflect.Type
}

type typeMeta struct {
	typ    reflect.Type
	fields map[string]fieldMeta
}

func resolveFieldName(f reflect.StructField) (string, bool) {
	if tag := f.Tag.Get("db"); tag != "" {
		name := strings.Split(tag, ",")[0]
		if name == "-" {
			return "", false
		}
		if name != "" {
			return name, true
		}
	}

	if tag := f.Tag.Get("json"); tag != "" {
		name := strings.Split(tag, ",")[0]
		if name == "-" {
			return "", false
		}
		if name != "" {
			return name, true
		}
	}

	return f.Name, true
}

func canDirectScan(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.String,
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	case reflect.Struct:
		return t == timeType
	case reflect.Slice:
		return t.Elem().Kind() == reflect.Uint8 // []byte
	default:
		return false
	}
}

func getTypeMeta(t reflect.Type) (*typeMeta, error) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if cached, ok := typeMetaCache.Load(t); ok {
		return cached.(*typeMeta), nil
	}

	meta, err := buildTypeMeta(t)
	if err != nil {
		return nil, err
	}

	actual, _ := typeMetaCache.LoadOrStore(t, meta)
	return actual.(*typeMeta), nil
}

func buildTypeMeta(t reflect.Type) (*typeMeta, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("map target must be struct, got %s", t.Kind())
	}

	fields := make(map[string]fieldMeta, t.NumField()*2)

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		name, ok := resolveFieldName(f)
		if !ok {
			continue
		}

		fields[name] = fieldMeta{
			Index: i,
			typ:   f.Type,
		}

		snake := ToSnakeCase(f.Name)
		if snake != name {
			if _, exists := fields[snake]; !exists {
				fields[snake] = fieldMeta{
					Index: i,
					typ:   f.Type,
				}
			}
		}
	}

	return &typeMeta{
		typ:    t,
		fields: fields,
	}, nil
}

func ToSnakeCase(s string) string {
	if s == "" {
		return s
	}

	var b strings.Builder
	b.Grow(len(s) + 4)

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				prev := s[i-1]
				if (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9') {
					b.WriteByte('_')
				}
			}
			b.WriteByte(c + ('a' - 'A'))
			continue
		}
		b.WriteByte(c)
	}

	return b.String()
}
