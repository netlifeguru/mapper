package mapper

import (
	"math"
	"testing"
	"time"
)

func TestAsInt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want int
		ok   bool
	}{
		{"int", int(1), 1, true},
		{"int8", int8(2), 2, true},
		{"int16", int16(3), 3, true},
		{"int32", int32(4), 4, true},
		{"int64", int64(5), 5, true},
		{"float32", float32(6.9), 6, true},
		{"float64", float64(7.9), 7, true},
		{"uint unsupported", uint(8), 0, false},
		{"uint64 unsupported", uint64(8), 0, false},
		{"string unsupported", "9", 0, false},
		{"nil unsupported", nil, 0, false},
		{"bool unsupported", true, 0, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := AsInt(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestAsInt64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want int64
		ok   bool
	}{
		{"int", int(1), 1, true},
		{"int8", int8(2), 2, true},
		{"int16", int16(3), 3, true},
		{"int32", int32(4), 4, true},
		{"int64", int64(5), 5, true},
		{"float32", float32(6.9), 6, true},
		{"float64", float64(7.9), 7, true},
		{"uint unsupported", uint(8), 0, false},
		{"uint64 unsupported", uint64(8), 0, false},
		{"string unsupported", "9", 0, false},
		{"nil unsupported", nil, 0, false},
		{"bool unsupported", true, 0, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := AsInt64(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestAsString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want string
		ok   bool
	}{
		{"string", "hello", "hello", true},
		{"bytes", []byte("hello"), "hello", true},
		{"empty string", "", "", true},
		{"empty bytes", []byte(""), "", true},
		{"int unsupported", 123, "", false},
		{"nil unsupported", nil, "", false},
		{"bool unsupported", true, "", false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := AsString(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestAsBool(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want bool
		ok   bool
	}{
		{"bool true", true, true, true},
		{"bool false", false, false, true},

		{"int one", int(1), true, true},
		{"int zero", int(0), false, true},
		{"int negative", int(-1), true, true},

		{"int8 one", int8(1), true, true},
		{"int16 one", int16(1), true, true},
		{"int32 one", int32(1), true, true},
		{"int64 one", int64(1), true, true},

		{"uint one", uint(1), true, true},
		{"uint zero", uint(0), false, true},
		{"uint8 one", uint8(1), true, true},
		{"uint16 one", uint16(1), true, true},
		{"uint32 one", uint32(1), true, true},
		{"uint64 one", uint64(1), true, true},

		{"float32 one", float32(1), true, true},
		{"float32 zero", float32(0), false, true},
		{"float64 one", float64(1), true, true},
		{"float64 zero", float64(0), false, true},

		{"string 1", "1", true, true},
		{"string 0", "0", false, true},
		{"string true", "true", true, true},
		{"string TRUE", "TRUE", true, true},
		{"string True", "True", true, true},
		{"string false", "false", false, true},
		{"string FALSE", "FALSE", false, true},
		{"string False", "False", false, true},
		{"string yes", "yes", true, true},
		{"string YES", "YES", true, true},
		{"string Yes", "Yes", true, true},
		{"string y", "y", true, true},
		{"string Y", "Y", true, true},
		{"string no", "no", false, true},
		{"string NO", "NO", false, true},
		{"string No", "No", false, true},
		{"string n", "n", false, true},
		{"string N", "N", false, true},

		{"bytes 1", []byte("1"), true, true},
		{"bytes 0", []byte("0"), false, true},
		{"bytes true", []byte("true"), true, true},
		{"bytes false", []byte("false"), false, true},

		{"invalid string", "maybe", false, false},
		{"invalid bytes", []byte("maybe"), false, false},
		{"nil unsupported", nil, false, false},
		{"struct unsupported", struct{}{}, false, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := AsBool(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestParseBoolString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want bool
		ok   bool
	}{
		{"1", "1", true, true},
		{"0", "0", false, true},
		{"true", "true", true, true},
		{"false", "false", false, true},
		{"yes", "yes", true, true},
		{"no", "no", false, true},
		{"y", "y", true, true},
		{"n", "n", false, true},
		{"empty", "", false, false},
		{"invalid", "invalid", false, false},
		{"spaces unsupported", " true ", false, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := parseBoolString(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestAsTime(t *testing.T) {
	t.Parallel()

	expected := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	tests := []struct {
		name string
		in   any
		want time.Time
		ok   bool
	}{
		{"time", expected, expected, true},
		{"datetime string", "2026-05-14 12:30:00", expected, true},
		{"datetime bytes", []byte("2026-05-14 12:30:00"), expected, true},
		{"date string", "2026-05-14", time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC), true},
		{"date bytes", []byte("2026-05-14"), time.Date(2026, 5, 14, 0, 0, 0, 0, time.UTC), true},
		{"rfc3339 string", "2026-05-14T12:30:00Z", expected, true},
		{"rfc3339 bytes", []byte("2026-05-14T12:30:00Z"), expected, true},
		{"invalid string", "not-time", time.Time{}, false},
		{"invalid bytes", []byte("not-time"), time.Time{}, false},
		{"nil unsupported", nil, time.Time{}, false},
		{"int unsupported", 123, time.Time{}, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := AsTime(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if !got.Equal(tt.want) {
				t.Fatalf("expected %s, got %s", tt.want, got)
			}
		})
	}
}

func TestRowAccessors(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	row := Row{
		"id":         int64(42),
		"age":        int(33),
		"name":       []byte("Martin"),
		"active":     int64(1),
		"created_at": createdAt,
		"missing":    nil,
		"bad_bool":   "maybe",
		"bad_time":   "not-time",
	}

	if got, ok := row.Int("age"); !ok || got != 33 {
		t.Fatalf("expected age=33 ok=true, got %d ok=%v", got, ok)
	}

	if got, ok := row.Int64("id"); !ok || got != 42 {
		t.Fatalf("expected id=42 ok=true, got %d ok=%v", got, ok)
	}

	if got, ok := row.String("name"); !ok || got != "Martin" {
		t.Fatalf("expected name=Martin ok=true, got %q ok=%v", got, ok)
	}

	if got, ok := row.Bool("active"); !ok || got != true {
		t.Fatalf("expected active=true ok=true, got %v ok=%v", got, ok)
	}

	if got, ok := row.Time("created_at"); !ok || !got.Equal(createdAt) {
		t.Fatalf("expected created_at=%s ok=true, got %s ok=%v", createdAt, got, ok)
	}

	if got, ok := row.Int("missing"); ok || got != 0 {
		t.Fatalf("expected missing int to fail, got %d ok=%v", got, ok)
	}

	if got, ok := row.Bool("bad_bool"); ok || got != false {
		t.Fatalf("expected bad bool to fail, got %v ok=%v", got, ok)
	}

	if got, ok := row.Time("bad_time"); ok || !got.IsZero() {
		t.Fatalf("expected bad time to fail, got %s ok=%v", got, ok)
	}
}

func TestToInt64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want int64
		ok   bool
	}{
		{"int", int(1), 1, true},
		{"int8", int8(2), 2, true},
		{"int16", int16(3), 3, true},
		{"int32", int32(4), 4, true},
		{"int64", int64(5), 5, true},
		{"uint", uint(6), 6, true},
		{"uint8", uint8(7), 7, true},
		{"uint16", uint16(8), 8, true},
		{"uint32", uint32(9), 9, true},
		{"uint64 ok", uint64(10), 10, true},
		{"float32", float32(11.9), 11, true},
		{"float64", float64(12.9), 12, true},
		{"uint64 overflow", uint64(math.MaxUint64), 0, false},
		{"string unsupported", "13", 0, false},
		{"nil unsupported", nil, 0, false},
		{"bool unsupported", true, 0, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := toInt64(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestToUint64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want uint64
		ok   bool
	}{
		{"uint", uint(1), 1, true},
		{"uint8", uint8(2), 2, true},
		{"uint16", uint16(3), 3, true},
		{"uint32", uint32(4), 4, true},
		{"uint64", uint64(5), 5, true},

		{"int", int(6), 6, true},
		{"int8", int8(7), 7, true},
		{"int16", int16(8), 8, true},
		{"int32", int32(9), 9, true},
		{"int64", int64(10), 10, true},

		{"float32", float32(11.9), 11, true},
		{"float64", float64(12.9), 12, true},

		{"negative int", int(-1), 0, false},
		{"negative int8", int8(-1), 0, false},
		{"negative int16", int16(-1), 0, false},
		{"negative int32", int32(-1), 0, false},
		{"negative int64", int64(-1), 0, false},
		{"negative float32", float32(-1.1), 0, false},
		{"negative float64", float64(-1.1), 0, false},

		{"string unsupported", "13", 0, false},
		{"nil unsupported", nil, 0, false},
		{"bool unsupported", true, 0, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := toUint64(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestToFloat64(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want float64
		ok   bool
	}{
		{"float32", float32(1.5), 1.5, true},
		{"float64", float64(2.5), 2.5, true},
		{"int", int(3), 3, true},
		{"int8", int8(4), 4, true},
		{"int16", int16(5), 5, true},
		{"int32", int32(6), 6, true},
		{"int64", int64(7), 7, true},
		{"uint", uint(8), 8, true},
		{"uint8", uint8(9), 9, true},
		{"uint16", uint16(10), 10, true},
		{"uint32", uint32(11), 11, true},
		{"uint64", uint64(12), 12, true},
		{"string unsupported", "13.5", 0, false},
		{"nil unsupported", nil, 0, false},
		{"bool unsupported", true, 0, false},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := toFloat64(tt.in)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}

			if got != tt.want {
				t.Fatalf("expected %f, got %f", tt.want, got)
			}
		})
	}
}
