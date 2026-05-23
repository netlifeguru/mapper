package mapper

import (
	"reflect"
	"testing"
	"time"
)

var (
	benchSinkBool   bool
	benchSinkInt    int
	benchSinkInt64  int64
	benchSinkString string
	benchSinkAny    any
)

type benchUserFill struct {
	ID    int64  `json:"id"`
	Name  string `db:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func BenchmarkBuildTypeMeta_SmallStruct(b *testing.B) {
	typ := reflect.TypeOf(benchUserFill{})

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		meta, err := buildTypeMeta(typ)
		if err != nil {
			b.Fatal(err)
		}
		benchSinkInt = len(meta.fields)
	}
}

func BenchmarkGetTypeMeta_Hot_SmallStruct(b *testing.B) {
	typ := reflect.TypeOf(benchUserFill{})

	if _, err := getTypeMeta(typ); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		meta, err := getTypeMeta(typ)
		if err != nil {
			b.Fatal(err)
		}
		benchSinkInt = len(meta.fields)
	}
}

func BenchmarkAssignValue_Int64(b *testing.B) {
	dst := reflect.New(reflect.TypeOf(int64(0))).Elem()
	src := int64(42)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dst.SetInt(0)
		if err := AssignValue(dst, src); err != nil {
			b.Fatal(err)
		}
		benchSinkInt64 = dst.Int()
	}
}

func BenchmarkAssignValue_String(b *testing.B) {
	dst := reflect.New(reflect.TypeOf("")).Elem()
	src := "john@example.com"

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dst.SetString("")
		if err := AssignValue(dst, src); err != nil {
			b.Fatal(err)
		}
		benchSinkString = dst.String()
	}
}

func BenchmarkAssignValue_BytesToString(b *testing.B) {
	dst := reflect.New(reflect.TypeOf("")).Elem()
	src := []byte("john@example.com")

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dst.SetString("")
		if err := AssignValue(dst, src); err != nil {
			b.Fatal(err)
		}
		benchSinkString = dst.String()
	}
}

func BenchmarkAssignValue_PointerInt64(b *testing.B) {
	var zero *int64
	dst := reflect.New(reflect.TypeOf(zero)).Elem()
	src := int64(42)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dst.Set(reflect.Zero(dst.Type()))
		if err := AssignValue(dst, src); err != nil {
			b.Fatal(err)
		}
		benchSinkBool = !dst.IsNil()
	}
}

func BenchmarkAssignValue_Time(b *testing.B) {
	dst := reflect.New(timeType).Elem()
	src := time.Unix(1_700_000_000, 0).UTC()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		dst.Set(reflect.Zero(dst.Type()))
		if err := AssignValue(dst, src); err != nil {
			b.Fatal(err)
		}
		benchSinkAny = dst.Interface()
	}
}
