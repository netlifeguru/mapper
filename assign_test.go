package mapper

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"
)

func assignValueTo[T any](src any) (T, error) {
	var out T
	err := AssignValue(reflect.ValueOf(&out).Elem(), src)
	return out, err
}

func TestAssignValueCannotSetReturnsNil(t *testing.T) {
	t.Parallel()

	v := reflect.ValueOf("readonly")

	err := AssignValue(v, "changed")
	if err != nil {
		t.Fatalf("expected nil error for unsettable value, got %v", err)
	}
}

func TestAssignValueDirectAssign(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[string]("hello")
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if got != "hello" {
		t.Fatalf("expected hello, got %q", got)
	}
}

func TestAssignValueNilToPointer(t *testing.T) {
	t.Parallel()

	ptr := new(int)
	*ptr = 10

	err := AssignValue(reflect.ValueOf(&ptr).Elem(), nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if ptr != nil {
		t.Fatalf("expected nil pointer, got %#v", ptr)
	}
}

func TestAssignValueNilToInterface(t *testing.T) {
	t.Parallel()

	var value any = "hello"

	err := AssignValue(reflect.ValueOf(&value).Elem(), nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if value != nil {
		t.Fatalf("expected nil interface, got %#v", value)
	}
}

func TestAssignValueNilToSlice(t *testing.T) {
	t.Parallel()

	value := []string{"a", "b"}

	err := AssignValue(reflect.ValueOf(&value).Elem(), nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if value != nil {
		t.Fatalf("expected nil slice, got %#v", value)
	}
}

func TestAssignValueNilToMap(t *testing.T) {
	t.Parallel()

	value := map[string]int{"a": 1}

	err := AssignValue(reflect.ValueOf(&value).Elem(), nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if value != nil {
		t.Fatalf("expected nil map, got %#v", value)
	}
}

func TestAssignValueNilToNonNullableValueKeepsValue(t *testing.T) {
	t.Parallel()

	value := 10

	err := AssignValue(reflect.ValueOf(&value).Elem(), nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if value != 10 {
		t.Fatalf("expected value to remain 10, got %d", value)
	}
}

func TestAssignValuePointer(t *testing.T) {
	t.Parallel()

	var got *int

	err := AssignValue(reflect.ValueOf(&got).Elem(), int64(42))
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if got == nil {
		t.Fatal("expected pointer")
	}

	if *got != 42 {
		t.Fatalf("expected 42, got %d", *got)
	}
}

func TestAssignValuePointerPropagatesError(t *testing.T) {
	t.Parallel()

	var got *bool

	err := AssignValue(reflect.ValueOf(&got).Elem(), "not-bool")
	if err == nil {
		t.Fatal("expected error")
	}

	if got != nil {
		t.Fatalf("expected nil pointer on error, got %#v", got)
	}
}

func TestAssignValueInterface(t *testing.T) {
	t.Parallel()

	var got any

	err := AssignValue(reflect.ValueOf(&got).Elem(), int64(123))
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if got != int64(123) {
		t.Fatalf("expected int64(123), got %#v", got)
	}
}

func TestAssignValueString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  any
		want string
	}{
		{"string", "abc", "abc"},
		{"bytes", []byte("abc"), "abc"},
		{"int", 123, "123"},
		{"bool", true, "true"},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := assignValueTo[string](tt.src)
			if err != nil {
				t.Fatalf("AssignValue returned error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestAssignValueBool(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[bool](true)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if !got {
		t.Fatal("expected true")
	}
}

func TestAssignValueBoolRejectsNonBool(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[bool]("true")
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "cannot assign string to bool") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAssignValueIntConversions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  any
		want int64
	}{
		{"int", int(1), 1},
		{"int8", int8(2), 2},
		{"int16", int16(3), 3},
		{"int32", int32(4), 4},
		{"int64", int64(5), 5},
		{"uint", uint(6), 6},
		{"uint8", uint8(7), 7},
		{"uint16", uint16(8), 8},
		{"uint32", uint32(9), 9},
		{"float32", float32(10), 10},
		{"float64", float64(11), 11},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := assignValueTo[int64](tt.src)
			if err != nil {
				t.Fatalf("AssignValue returned error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestAssignValueIntRejectsInvalidType(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[int64]("123")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueIntOverflow(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[int8](int64(128))
	if err == nil {
		t.Fatal("expected overflow error")
	}

	if !strings.Contains(err.Error(), "int overflow") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAssignValueUintConversions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  any
		want uint64
	}{
		{"uint", uint(1), 1},
		{"uint8", uint8(2), 2},
		{"uint16", uint16(3), 3},
		{"uint32", uint32(4), 4},
		{"uint64", uint64(5), 5},
		{"int", int(6), 6},
		{"int8", int8(7), 7},
		{"int16", int16(8), 8},
		{"int32", int32(9), 9},
		{"int64", int64(10), 10},
		{"float32", float32(11), 11},
		{"float64", float64(12), 12},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := assignValueTo[uint64](tt.src)
			if err != nil {
				t.Fatalf("AssignValue returned error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestAssignValueUintRejectsNegative(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[uint64](int64(-1))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueUintOverflow(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[uint8](uint64(256))
	if err == nil {
		t.Fatal("expected overflow error")
	}

	if !strings.Contains(err.Error(), "uint overflow") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAssignValueFloatConversions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  any
		want float64
	}{
		{"float32", float32(1.5), 1.5},
		{"float64", float64(2.5), 2.5},
		{"int", int(3), 3},
		{"int64", int64(4), 4},
		{"uint", uint(5), 5},
		{"uint64", uint64(6), 6},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := assignValueTo[float64](tt.src)
			if err != nil {
				t.Fatalf("AssignValue returned error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("expected %f, got %f", tt.want, got)
			}
		})
	}
}

func TestAssignValueFloatRejectsInvalidType(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[float64]("1.5")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueTime(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	got, err := assignValueTo[time.Time](now)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if !got.Equal(now) {
		t.Fatalf("expected %s, got %s", now, got)
	}
}

func TestAssignValueTimeRejectsString(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[time.Time]("2026-05-14")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueStructRejectsUnsupportedStruct(t *testing.T) {
	t.Parallel()

	type custom struct {
		ID int
	}

	_, err := assignValueTo[custom](map[string]any{"ID": 1})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueNullStringFromString(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[sql.NullString]("hello")
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if !got.Valid {
		t.Fatal("expected valid NullString")
	}

	if got.String != "hello" {
		t.Fatalf("expected hello, got %q", got.String)
	}
}

func TestAssignValueNullStringFromBytes(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[sql.NullString]([]byte("hello"))
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if !got.Valid {
		t.Fatal("expected valid NullString")
	}

	if got.String != "hello" {
		t.Fatalf("expected hello, got %q", got.String)
	}
}

func TestAssignValueNullStringFromNil(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[sql.NullString](nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if got.Valid {
		t.Fatalf("expected invalid NullString, got %#v", got)
	}

	if got.String != "" {
		t.Fatalf("expected empty string, got %q", got.String)
	}
}

func TestAssignValueNullStringFromNonStringUsesStringFormatting(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[sql.NullString](123)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if !got.Valid {
		t.Fatal("expected valid NullString")
	}

	if got.String != "123" {
		t.Fatalf("expected 123, got %q", got.String)
	}
}

func TestAssignValueNullTimeFromTime(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	got, err := assignValueTo[sql.NullTime](now)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if !got.Valid {
		t.Fatal("expected valid NullTime")
	}

	if !got.Time.Equal(now) {
		t.Fatalf("expected %s, got %s", now, got.Time)
	}
}

func TestAssignValueNullTimeRejectsNonTimeValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		src  any
	}{
		{"datetime string", "2026-05-14 12:30:00"},
		{"date string", "2026-05-14"},
		{"rfc3339 string", "2026-05-14T12:30:00Z"},
		{"bytes", []byte("2026-05-14 12:30:00")},
		{"invalid string", "not-time"},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := assignValueTo[sql.NullTime](tt.src)
			if err == nil {
				t.Fatal("expected error")
			}

			if !strings.Contains(err.Error(), "cannot assign") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestAssignValueNullTimeFromNil(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[sql.NullTime](nil)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if got.Valid {
		t.Fatalf("expected invalid NullTime, got %#v", got)
	}

	if !got.Time.IsZero() {
		t.Fatalf("expected zero time, got %s", got.Time)
	}
}

func TestAssignValueNullTimeRejectsInvalidType(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[sql.NullTime](123)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "cannot assign int to time.Time") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAssignValueBytesDirectAssignAliasesSource(t *testing.T) {
	t.Parallel()

	src := []byte("abc")

	got, err := assignValueTo[[]byte](src)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if string(got) != "abc" {
		t.Fatalf("expected abc, got %q", string(got))
	}

	src[0] = 'z'

	if string(got) != "zbc" {
		t.Fatalf("expected assigned slice to reflect source mutation, got %q", string(got))
	}
}

func TestAssignValueBytesFromString(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[[]byte]("abc")
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	if string(got) != "abc" {
		t.Fatalf("expected abc, got %q", string(got))
	}
}

func TestAssignValueSliceFromSlice(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[[]int64]([]int{1, 2, 3})
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := []int64{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueSliceFromArray(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[[]int64]([3]int{1, 2, 3})
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := []int64{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueSliceElementError(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[[]bool]([]string{"true"})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "slice[0]") {
		t.Fatalf("expected slice index in error, got %v", err)
	}
}

func TestAssignValueSliceFromJSONString(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[[]int](`[1,2,3]`)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := []int{1, 2, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueSliceFromByteSliceConvertsEachByte(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[[]string]([]byte(`["a","b"]`))
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := []string{"91", "34", "97", "34", "44", "34", "98", "34", "93"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueSliceRejectsInvalidJSONString(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[[]int](`[1,`)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueSliceRejectsInvalidType(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[[]int](123)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueMapFromMap(t *testing.T) {
	t.Parallel()

	src := map[string]int{
		"a": 1,
		"b": 2,
	}

	got, err := assignValueTo[map[string]int64](src)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := map[string]int64{
		"a": 1,
		"b": 2,
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueMapFromJSONString(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[map[string]int](`{"a":1,"b":2}`)
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := map[string]int{
		"a": 1,
		"b": 2,
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueMapFromJSONBytes(t *testing.T) {
	t.Parallel()

	got, err := assignValueTo[map[string]string]([]byte(`{"a":"x","b":"y"}`))
	if err != nil {
		t.Fatalf("AssignValue returned error: %v", err)
	}

	want := map[string]string{
		"a": "x",
		"b": "y",
	}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}

func TestAssignValueMapKeyError(t *testing.T) {
	t.Parallel()

	src := map[string]int{
		"not-bool": 1,
	}

	_, err := assignValueTo[map[bool]int](src)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "map key") {
		t.Fatalf("expected map key error, got %v", err)
	}
}

func TestAssignValueMapValueError(t *testing.T) {
	t.Parallel()

	src := map[string]string{
		"a": "not-bool",
	}

	_, err := assignValueTo[map[string]bool](src)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "map value") {
		t.Fatalf("expected map value error, got %v", err)
	}
}

func TestAssignValueMapRejectsInvalidJSONString(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[map[string]int](`{"a":`)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueMapRejectsInvalidType(t *testing.T) {
	t.Parallel()

	_, err := assignValueTo[map[string]int](123)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestAssignValueUnsupportedKind(t *testing.T) {
	t.Parallel()

	var got chan int

	err := AssignValue(reflect.ValueOf(&got).Elem(), make(chan int))
	if err != nil {
		t.Fatalf("directly assignable channel should not error: %v", err)
	}

	err = AssignValue(reflect.ValueOf(&got).Elem(), 123)
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "cannot assign int to chan int") {
		t.Fatalf("unexpected error: %v", err)
	}
}
