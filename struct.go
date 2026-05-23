package mapper

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
	Columns() ([]string, error)
}

type structScanPlan struct {
	columnsSignature string
	direct           []directColumnBinder
	indirect         []indirectColumnBinder
}

type directColumnBinder struct {
	colIdx   int
	fieldIdx int
}

type indirectColumnBinder struct {
	colIdx    int
	fieldIdx  int
	fieldName string
}

type structScanPlanKey struct {
	typ     reflect.Type
	columns string
}

var structScanPlanCache sync.Map

func makeColumnsKey(cols []string) string {
	if len(cols) == 0 {
		return ""
	}

	var n int
	for i := range cols {
		n += len(cols[i]) + 1
	}

	var b strings.Builder
	b.Grow(n)

	for i := range cols {
		if i > 0 {
			b.WriteByte('|')
		}
		b.WriteString(cols[i])
	}

	return b.String()
}

func getStructScanPlan[T any](cols []string) (*structScanPlan, error) {
	typ := reflect.TypeOf((*T)(nil)).Elem()
	columnsKey := makeColumnsKey(cols)

	key := structScanPlanKey{
		typ:     typ,
		columns: columnsKey,
	}

	if v, ok := structScanPlanCache.Load(key); ok {
		return v.(*structScanPlan), nil
	}

	meta, err := getTypeMeta(typ)
	if err != nil {
		return nil, err
	}

	direct := make([]directColumnBinder, 0, len(cols))
	indirect := make([]indirectColumnBinder, 0)

	for i := range cols {
		fm, ok := meta.fields[cols[i]]
		if !ok {
			continue
		}

		if canDirectScan(fm.typ) && fm.typ.Kind() != reflect.Pointer {
			direct = append(direct, directColumnBinder{
				colIdx:   i,
				fieldIdx: fm.Index,
			})
			continue
		}

		indirect = append(indirect, indirectColumnBinder{
			colIdx:    i,
			fieldIdx:  fm.Index,
			fieldName: cols[i],
		})
	}

	plan := &structScanPlan{
		columnsSignature: columnsKey,
		direct:           direct,
		indirect:         indirect,
	}

	actual, _ := structScanPlanCache.LoadOrStore(key, plan)
	return actual.(*structScanPlan), nil
}

func ScanStructRows[T any](rows Rows, each func(*T) error) error {
	cols, err := rows.Columns()
	if err != nil {
		return err
	}

	plan, err := getStructScanPlan[T](cols)
	if err != nil {
		return err
	}

	return scanStructRowsWithPlan[T](rows, len(cols), plan, each)
}

func scanStructRowsWithPlan[T any](
	rows Rows,
	size int,
	plan *structScanPlan,
	each func(*T) error,
) error {
	ws := getWorkspace(size)
	defer putWorkspace(ws)

	var (
		out  T
		zero T
	)

	rv := reflect.ValueOf(&out).Elem()

	for i := 0; i < size; i++ {
		ws.values[i] = nil
		ws.scan[i] = &ws.values[i]
	}

	for i := range plan.direct {
		b := plan.direct[i]
		ws.scan[b.colIdx] = rv.Field(b.fieldIdx).Addr().Interface()
	}

	for rows.Next() {
		out = zero

		for i := range plan.indirect {
			ws.values[plan.indirect[i].colIdx] = nil
		}

		if err := rows.Scan(ws.scan...); err != nil {
			return err
		}

		for i := range plan.indirect {
			b := plan.indirect[i]

			if err := AssignValue(rv.Field(b.fieldIdx), ws.values[b.colIdx]); err != nil {
				return fmt.Errorf("scan struct field %q: %w", b.fieldName, err)
			}
		}

		if err := each(&out); err != nil {
			return err
		}
	}

	return rows.Err()
}

func FillFromMap[T any](dst *T, m map[string]any) error {
	if dst == nil {
		return fmt.Errorf("fillFromMap: destination must be non-nil pointer")
	}

	elem := reflect.ValueOf(dst).Elem()

	meta, err := getTypeMeta(elem.Type())
	if err != nil {
		return err
	}

	for key, src := range m {
		fm, ok := meta.fields[key]
		if !ok {
			continue
		}

		if err := AssignValue(elem.Field(fm.Index), src); err != nil {
			return fmt.Errorf("fillFromMap: field %q: %w", key, err)
		}
	}

	return nil
}

func normalizeScannedValue(v any) any {
	if v == nil {
		return nil
	}

	switch vv := v.(type) {
	case []byte:
		return string(vv)
	case map[string]any, []any:
		b, err := json.Marshal(vv)
		if err != nil {
			return nil
		}
		return string(b)
	default:
		return v
	}
}

func ScanMapRows(rows Rows, each func(row map[string]any) error) error {
	cols, err := rows.Columns()
	if err != nil {
		return err
	}
	size := len(cols)

	ws := getWorkspace(size)
	defer putWorkspace(ws)

	for i, col := range cols {
		ws.scan[i] = &ws.values[i]
		ws.names[i] = col
	}

	for rows.Next() {
		if err := rows.Scan(ws.scan...); err != nil {
			return err
		}

		m := make(map[string]any, size)
		for i := range cols {
			m[ws.names[i]] = normalizeScannedValue(ws.values[i])
		}

		if err := each(m); err != nil {
			return err
		}
	}

	return rows.Err()
}

func ScanStructRowsWithCacheKey[T any](
	rows Rows,
	cacheKey string,
	each func(*T) error,
) error {
	cols, err := rows.Columns()
	if err != nil {
		return err
	}

	plan, err := getNamedStructScanPlan[T](cacheKey, cols)
	if err != nil {
		return err
	}

	return scanStructRowsWithPlan[T](rows, len(cols), plan, each)
}

func ScanStructSlice[T any](rows Rows) ([]T, error) {
	var out []T

	err := ScanStructRows[T](rows, func(v *T) error {
		out = append(out, *v)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return out, nil
}

func ScanStructOne[T any](rows Rows) (*T, error) {
	var result *T
	count := 0

	err := ScanStructRows[T](rows, func(v *T) error {
		count++

		if count > 1 {
			return fmt.Errorf("%w", ErrTooManyRows)
		}

		x := *v
		result = &x
		return nil
	})
	if err != nil {
		return nil, err
	}

	if result == nil {
		return nil, ErrNoRows
	}

	return result, nil
}
