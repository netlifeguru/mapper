package mapper

import (
	"encoding/json"
	"fmt"
	"reflect"
	"time"
)

var (
	timeType = reflect.TypeOf(time.Time{})
)

type NullStringLike struct {
	String string
	Valid  bool
}

type NullTimeLike struct {
	Time  time.Time
	Valid bool
}

func isNullableStruct(dst reflect.Value) bool {
	if dst.Kind() != reflect.Struct {
		return false
	}

	valid := dst.FieldByName("Valid")
	if !valid.IsValid() || valid.Kind() != reflect.Bool || !valid.CanSet() {
		return false
	}

	return nullableValueField(dst).IsValid()
}

func nullableValueField(dst reflect.Value) reflect.Value {
	if f := dst.FieldByName("String"); f.IsValid() && f.CanSet() {
		return f
	}

	if f := dst.FieldByName("Time"); f.IsValid() && f.CanSet() {
		return f
	}

	if f := dst.FieldByName("Bool"); f.IsValid() && f.CanSet() {
		return f
	}

	if f := dst.FieldByName("Int64"); f.IsValid() && f.CanSet() {
		return f
	}

	if f := dst.FieldByName("Float64"); f.IsValid() && f.CanSet() {
		return f
	}

	return reflect.Value{}
}

func assignNullableStruct(dst reflect.Value, src any) error {
	valid := dst.FieldByName("Valid")
	value := nullableValueField(dst)

	if !valid.IsValid() || !value.IsValid() {
		return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
	}

	if src == nil {
		dst.Set(reflect.Zero(dst.Type()))
		return nil
	}

	if err := AssignValue(value, src); err != nil {
		return err
	}

	valid.SetBool(true)
	return nil
}

func AssignValue(dst reflect.Value, src any) error {
	if !dst.CanSet() {
		return nil
	}

	if src == nil {
		return assignNil(dst)
	}

	if dst.Kind() == reflect.Pointer {
		return assignPointer(dst, src)
	}

	if tryDirectAssign(dst, src) {
		return nil
	}

	switch dst.Kind() {
	case reflect.Interface:
		return assignInterface(dst, src)
	case reflect.String:
		return assignString(dst, src)
	case reflect.Bool:
		return assignBool(dst, src)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return assignInt(dst, src)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return assignUint(dst, src)
	case reflect.Float32, reflect.Float64:
		return assignFloat(dst, src)
	case reflect.Struct:
		return assignStruct(dst, src)
	case reflect.Slice:
		return assignSlice(dst, src)
	case reflect.Map:
		return assignMap(dst, src)
	default:
		return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
	}
}

func assignNil(dst reflect.Value) error {
	switch dst.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Slice, reflect.Map:
		dst.Set(reflect.Zero(dst.Type()))
		return nil

	case reflect.Struct:
		if isNullableStruct(dst) {
			dst.Set(reflect.Zero(dst.Type()))
			return nil
		}
	}

	return nil
}

func assignPointer(dst reflect.Value, src any) error {
	elemType := dst.Type().Elem()
	elem := reflect.New(elemType).Elem()

	if err := AssignValue(elem, src); err != nil {
		return err
	}

	ptr := reflect.New(elemType)
	ptr.Elem().Set(elem)
	dst.Set(ptr)

	return nil
}

func tryDirectAssign(dst reflect.Value, src any) bool {
	srcVal := reflect.ValueOf(src)
	if !srcVal.IsValid() {
		return false
	}

	if srcVal.Type().AssignableTo(dst.Type()) {
		dst.Set(srcVal)
		return true
	}

	switch dst.Kind() {
	case reflect.String,
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return false
	}

	if srcVal.Type().ConvertibleTo(dst.Type()) {
		dst.Set(srcVal.Convert(dst.Type()))
		return true
	}

	return false
}

func assignInterface(dst reflect.Value, src any) error {
	dst.Set(reflect.ValueOf(src))
	return nil
}

func assignString(dst reflect.Value, src any) error {
	switch v := src.(type) {
	case string:
		dst.SetString(v)
	case []byte:
		dst.SetString(string(v))
	default:
		dst.SetString(fmt.Sprint(src))
	}

	return nil
}

func assignBool(dst reflect.Value, src any) error {
	v, ok := src.(bool)
	if !ok {
		return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
	}

	dst.SetBool(v)
	return nil
}

func assignInt(dst reflect.Value, src any) error {
	n, ok := toInt64(src)
	if !ok {
		return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
	}

	if dst.OverflowInt(n) {
		return fmt.Errorf("int overflow assigning %T to %s", src, dst.Type())
	}

	dst.SetInt(n)
	return nil
}

func assignUint(dst reflect.Value, src any) error {
	n, ok := toUint64(src)
	if !ok {
		return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
	}

	if dst.OverflowUint(n) {
		return fmt.Errorf("uint overflow assigning %T to %s", src, dst.Type())
	}

	dst.SetUint(n)
	return nil
}

func assignFloat(dst reflect.Value, src any) error {
	f, ok := toFloat64(src)
	if !ok {
		return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
	}

	if dst.OverflowFloat(f) {
		return fmt.Errorf("float overflow assigning %T to %s", src, dst.Type())
	}

	dst.SetFloat(f)
	return nil
}

func assignStruct(dst reflect.Value, src any) error {
	if dst.Type() == timeType {
		t, ok := src.(time.Time)
		if !ok {
			return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
		}

		dst.Set(reflect.ValueOf(t))
		return nil
	}

	if isNullableStruct(dst) {
		return assignNullableStruct(dst, src)
	}

	return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
}

func assignSlice(dst reflect.Value, src any) error {
	if dst.Type().Elem().Kind() == reflect.Uint8 {
		switch v := src.(type) {
		case []byte:
			buf := make([]byte, len(v))
			copy(buf, v)
			dst.SetBytes(buf)
			return nil
		case string:
			dst.SetBytes([]byte(v))
			return nil
		}
	}

	srcVal := reflect.ValueOf(src)
	if !srcVal.IsValid() {
		dst.Set(reflect.Zero(dst.Type()))
		return nil
	}

	if srcVal.Kind() != reflect.Slice && srcVal.Kind() != reflect.Array {
		switch v := src.(type) {
		case []byte:
			return json.Unmarshal(v, dst.Addr().Interface())
		case string:
			return json.Unmarshal([]byte(v), dst.Addr().Interface())
		default:
			return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
		}
	}

	n := srcVal.Len()
	out := reflect.MakeSlice(dst.Type(), n, n)

	for i := 0; i < n; i++ {
		if err := AssignValue(out.Index(i), srcVal.Index(i).Interface()); err != nil {
			return fmt.Errorf("slice[%d]: %w", i, err)
		}
	}

	dst.Set(out)
	return nil
}

func assignMap(dst reflect.Value, src any) error {
	srcVal := reflect.ValueOf(src)
	if !srcVal.IsValid() {
		dst.Set(reflect.Zero(dst.Type()))
		return nil
	}

	if srcVal.Kind() != reflect.Map {
		switch v := src.(type) {
		case []byte:
			return json.Unmarshal(v, dst.Addr().Interface())
		case string:
			return json.Unmarshal([]byte(v), dst.Addr().Interface())
		default:
			return fmt.Errorf("cannot assign %T to %s", src, dst.Type())
		}
	}

	out := reflect.MakeMapWithSize(dst.Type(), srcVal.Len())
	iter := srcVal.MapRange()

	for iter.Next() {
		k := reflect.New(dst.Type().Key()).Elem()
		v := reflect.New(dst.Type().Elem()).Elem()

		if err := AssignValue(k, iter.Key().Interface()); err != nil {
			return fmt.Errorf("map key: %w", err)
		}

		if err := AssignValue(v, iter.Value().Interface()); err != nil {
			return fmt.Errorf("map value: %w", err)
		}

		out.SetMapIndex(k, v)
	}

	dst.Set(out)
	return nil
}

func parseTime(value string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		time.RFC3339,
		time.RFC3339Nano,
	}

	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("cannot parse time %q", value)
}
