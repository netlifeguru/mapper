package mapper

import (
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

type structTestRows struct {
	columns    []string
	columnsErr error
	rows       [][]any
	idx        int
	scanErr    error
	err        error
	closed     bool
}

var _ Rows = (*structTestRows)(nil)

func (r *structTestRows) Next() bool {
	if r.idx >= len(r.rows) {
		return false
	}

	r.idx++
	return true
}

func (r *structTestRows) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}

	if r.idx == 0 || r.idx > len(r.rows) {
		return errors.New("scan called without current row")
	}

	row := r.rows[r.idx-1]
	if len(dest) != len(row) {
		return errors.New("destination count mismatch")
	}

	for i := range dest {
		switch d := dest[i].(type) {
		case *any:
			*d = row[i]

		case *int:
			v, ok := row[i].(int)
			if !ok {
				return errors.New("expected int")
			}
			*d = v

		case *int64:
			v, ok := row[i].(int64)
			if !ok {
				return errors.New("expected int64")
			}
			*d = v

		case *string:
			v, ok := row[i].(string)
			if !ok {
				return errors.New("expected string")
			}
			*d = v

		case *bool:
			v, ok := row[i].(bool)
			if !ok {
				return errors.New("expected bool")
			}
			*d = v

		case *float64:
			v, ok := row[i].(float64)
			if !ok {
				return errors.New("expected float64")
			}
			*d = v

		case *time.Time:
			v, ok := row[i].(time.Time)
			if !ok {
				return errors.New("expected time.Time")
			}
			*d = v

		case *[]byte:
			v, ok := row[i].([]byte)
			if !ok {
				return errors.New("expected []byte")
			}

			buf := make([]byte, len(v))
			copy(buf, v)
			*d = buf

		default:
			return errors.New("unsupported destination type")
		}
	}

	return nil
}

func (r *structTestRows) Err() error {
	return r.err
}

func (r *structTestRows) Close() error {
	r.closed = true
	return nil
}

func (r *structTestRows) Columns() ([]string, error) {
	if r.columnsErr != nil {
		return nil, r.columnsErr
	}

	out := make([]string, len(r.columns))
	copy(out, r.columns)

	return out, nil
}

type structTestUser struct {
	ID        int64     `db:"id"`
	Name      string    `db:"name"`
	Active    bool      `db:"active"`
	Score     float64   `db:"score"`
	CreatedAt time.Time `db:"created_at"`
	Ignored   string    `db:"-"`
	private   string
}

type structTestComplex struct {
	ID     *int64         `db:"id"`
	Tags   []string       `db:"tags"`
	Meta   map[string]int `db:"meta"`
	Blob   []byte         `db:"blob"`
	AnyVal any            `db:"any_val"`
}

type structTestSnake struct {
	CreatedAt time.Time
	UserName  string
}

func resetStructScanPlanCacheForTest(t *testing.T) {
	t.Helper()

	structScanPlanCache = sync.Map{}
}

func TestMakeColumnsKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cols []string
		want string
	}{
		{"empty nil", nil, ""},
		{"empty slice", []string{}, ""},
		{"one", []string{"id"}, "id"},
		{"many", []string{"id", "name", "created_at"}, "id|name|created_at"},
		{"keeps empty column", []string{"id", "", "name"}, "id||name"},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := makeColumnsKey(tt.cols)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestGetStructScanPlanBuildsDirectAndIndirectBinders(t *testing.T) {
	resetStructScanPlanCacheForTest(t)

	cols := []string{
		"id",
		"name",
		"active",
		"score",
		"created_at",
		"unknown",
	}

	plan, err := getStructScanPlan[structTestUser](cols)
	if err != nil {
		t.Fatalf("getStructScanPlan returned error: %v", err)
	}

	if plan.columnsSignature != makeColumnsKey(cols) {
		t.Fatalf("expected signature %q, got %q", makeColumnsKey(cols), plan.columnsSignature)
	}

	if len(plan.direct) != 5 {
		t.Fatalf("expected 5 direct binders, got %d", len(plan.direct))
	}

	if len(plan.indirect) != 0 {
		t.Fatalf("expected 0 indirect binders, got %d", len(plan.indirect))
	}

	for _, binder := range plan.direct {
		if binder.colIdx == 5 {
			t.Fatal("unknown column should not get a direct binder")
		}
	}
}

func TestGetStructScanPlanBuildsIndirectBinders(t *testing.T) {
	resetStructScanPlanCacheForTest(t)

	cols := []string{"id", "tags", "meta", "blob", "any_val"}

	plan, err := getStructScanPlan[structTestComplex](cols)
	if err != nil {
		t.Fatalf("getStructScanPlan returned error: %v", err)
	}

	if len(plan.direct) != 1 {
		t.Fatalf("expected 1 direct binder for []byte blob, got %d", len(plan.direct))
	}

	if len(plan.indirect) != 4 {
		t.Fatalf("expected 4 indirect binders, got %d", len(plan.indirect))
	}

	if plan.direct[0].colIdx != 3 {
		t.Fatalf("expected blob column index 3 to be direct, got %d", plan.direct[0].colIdx)
	}
}

func TestGetStructScanPlanUsesCache(t *testing.T) {
	resetStructScanPlanCacheForTest(t)

	cols := []string{"id", "name"}

	first, err := getStructScanPlan[structTestUser](cols)
	if err != nil {
		t.Fatalf("first getStructScanPlan returned error: %v", err)
	}

	second, err := getStructScanPlan[structTestUser](cols)
	if err != nil {
		t.Fatalf("second getStructScanPlan returned error: %v", err)
	}

	if first != second {
		t.Fatal("expected cached plan pointer to be reused")
	}
}

func TestGetStructScanPlanDifferentColumnsDifferentPlan(t *testing.T) {
	resetStructScanPlanCacheForTest(t)

	first, err := getStructScanPlan[structTestUser]([]string{"id"})
	if err != nil {
		t.Fatalf("first getStructScanPlan returned error: %v", err)
	}

	second, err := getStructScanPlan[structTestUser]([]string{"id", "name"})
	if err != nil {
		t.Fatalf("second getStructScanPlan returned error: %v", err)
	}

	if first == second {
		t.Fatal("expected different columns to create different plans")
	}
}

func TestGetStructScanPlanDifferentTypeDifferentPlan(t *testing.T) {
	resetStructScanPlanCacheForTest(t)

	cols := []string{"id", "name"}

	first, err := getStructScanPlan[structTestUser](cols)
	if err != nil {
		t.Fatalf("first getStructScanPlan returned error: %v", err)
	}

	second, err := getStructScanPlan[structTestComplex](cols)
	if err != nil {
		t.Fatalf("second getStructScanPlan returned error: %v", err)
	}

	if first == second {
		t.Fatal("expected different destination type to create different plans")
	}
}

func TestGetStructScanPlanRejectsNonStruct(t *testing.T) {
	resetStructScanPlanCacheForTest(t)

	_, err := getStructScanPlan[int]([]string{"id"})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "map target must be struct") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestScanStructRows(t *testing.T) {
	t.Parallel()

	createdAt1 := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)
	createdAt2 := time.Date(2026, 5, 15, 9, 0, 0, 0, time.UTC)

	rows := &structTestRows{
		columns: []string{"id", "name", "active", "score", "created_at"},
		rows: [][]any{
			{int64(1), "John", true, float64(10.5), createdAt1},
			{int64(2), "Jane", false, float64(0), createdAt2},
		},
	}

	var users []structTestUser

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		users = append(users, *user)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanStructRows returned error: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	if users[0].ID != 1 || users[0].Name != "John" || !users[0].Active || users[0].Score != 10.5 || !users[0].CreatedAt.Equal(createdAt1) {
		t.Fatalf("unexpected first user: %#v", users[0])
	}

	if users[1].ID != 2 || users[1].Name != "Jane" || users[1].Active || users[1].Score != 0 || !users[1].CreatedAt.Equal(createdAt2) {
		t.Fatalf("unexpected second user: %#v", users[1])
	}
}

func TestScanStructRowsResetsOutputBetweenRows(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name", "active", "score"},
		rows: [][]any{
			{int64(1), "John", true, float64(100)},
			{int64(2), "Jane", false, float64(0)},
		},
	}

	var users []structTestUser

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		users = append(users, *user)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanStructRows returned error: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	if users[1].Active {
		t.Fatal("expected second Active to be false")
	}

	if users[1].Score != 0 {
		t.Fatalf("expected second Score to be zero, got %f", users[1].Score)
	}
}

func TestScanStructRowsIgnoresExtraColumns(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name", "unknown"},
		rows: [][]any{
			{int64(1), "John", "ignored"},
		},
	}

	var got []structTestUser

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		got = append(got, *user)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanStructRows returned error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 row, got %d", len(got))
	}

	if got[0].ID != 1 || got[0].Name != "John" {
		t.Fatalf("unexpected user: %#v", got[0])
	}
}

func TestScanStructRowsLeavesMissingColumnsZero(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows: [][]any{
			{int64(1), "John"},
		},
	}

	var got []structTestUser

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		got = append(got, *user)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanStructRows returned error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 row, got %d", len(got))
	}

	if got[0].Active {
		t.Fatal("expected Active zero value false")
	}

	if got[0].Score != 0 {
		t.Fatalf("expected Score zero value, got %f", got[0].Score)
	}

	if !got[0].CreatedAt.IsZero() {
		t.Fatalf("expected CreatedAt zero value, got %s", got[0].CreatedAt)
	}
}

func TestScanStructRowsSnakeCaseMapping(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	rows := &structTestRows{
		columns: []string{"created_at", "user_name"},
		rows: [][]any{
			{createdAt, "Martin"},
		},
	}

	var got []structTestSnake

	err := ScanStructRows[structTestSnake](rows, func(v *structTestSnake) error {
		got = append(got, *v)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanStructRows returned error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 row, got %d", len(got))
	}

	if !got[0].CreatedAt.Equal(createdAt) {
		t.Fatalf("expected CreatedAt %s, got %s", createdAt, got[0].CreatedAt)
	}

	if got[0].UserName != "Martin" {
		t.Fatalf("expected UserName Martin, got %q", got[0].UserName)
	}
}

func TestScanStructRowsIndirectFields(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "tags", "meta", "blob", "any_val"},
		rows: [][]any{
			{
				int64(42),
				[]string{"go", "db"},
				map[string]int{"a": 1},
				[]byte("blob"),
				"anything",
			},
		},
	}

	var got []structTestComplex

	err := ScanStructRows[structTestComplex](rows, func(v *structTestComplex) error {
		got = append(got, *v)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanStructRows returned error: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 row, got %d", len(got))
	}

	if got[0].ID == nil || *got[0].ID != 42 {
		t.Fatalf("expected ID pointer to 42, got %#v", got[0].ID)
	}

	if !reflect.DeepEqual(got[0].Tags, []string{"go", "db"}) {
		t.Fatalf("unexpected Tags: %#v", got[0].Tags)
	}

	if !reflect.DeepEqual(got[0].Meta, map[string]int{"a": 1}) {
		t.Fatalf("unexpected Meta: %#v", got[0].Meta)
	}

	if string(got[0].Blob) != "blob" {
		t.Fatalf("unexpected Blob: %q", string(got[0].Blob))
	}

	if got[0].AnyVal != "anything" {
		t.Fatalf("unexpected AnyVal: %#v", got[0].AnyVal)
	}
}

func TestScanStructRowsColumnsError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("columns failed")

	rows := &structTestRows{
		columnsErr: wantErr,
	}

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected columns error, got %v", err)
	}
}

func TestScanStructRowsPlanError(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id"},
	}

	err := ScanStructRows[int](rows, func(v *int) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected plan error")
	}
}

func TestScanStructRowsScanError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("scan failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
		scanErr: wantErr,
	}

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected scan error, got %v", err)
	}
}

func TestScanStructRowsRowsErr(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("rows failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
		err: wantErr,
	}

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected rows error, got %v", err)
	}
}

func TestScanStructRowsCallbackError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("callback failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
	}

	err := ScanStructRows[structTestUser](rows, func(user *structTestUser) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected callback error, got %v", err)
	}
}

func TestScanStructRowsAssignError(t *testing.T) {
	t.Parallel()

	type target struct {
		Active *bool `db:"active"`
	}

	rows := &structTestRows{
		columns: []string{"active"},
		rows: [][]any{
			{"not-bool"},
		},
	}

	err := ScanStructRows[target](rows, func(v *target) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected assign error")
	}

	if !strings.Contains(err.Error(), `scan struct field "active"`) {
		t.Fatalf("expected field name in error, got %v", err)
	}
}

func TestScanStructRowsWithPlan(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows: [][]any{
			{int64(1), "John"},
		},
	}

	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("Columns returned error: %v", err)
	}

	plan, err := getStructScanPlan[structTestUser](cols)
	if err != nil {
		t.Fatalf("getStructScanPlan returned error: %v", err)
	}

	var got []structTestUser

	err = scanStructRowsWithPlan[structTestUser](rows, len(cols), plan, func(user *structTestUser) error {
		got = append(got, *user)
		return nil
	})
	if err != nil {
		t.Fatalf("scanStructRowsWithPlan returned error: %v", err)
	}

	if len(got) != 1 || got[0].ID != 1 || got[0].Name != "John" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestScanStructRowsWithCacheKey(t *testing.T) {
	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows: [][]any{
			{int64(1), "John"},
		},
	}

	var got []structTestUser

	err := ScanStructRowsWithCacheKey[structTestUser](
		rows,
		"struct-test-user:v1",
		func(user *structTestUser) error {
			got = append(got, *user)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("ScanStructRowsWithCacheKey returned error: %v", err)
	}

	if len(got) != 1 || got[0].ID != 1 || got[0].Name != "John" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestScanStructSlice(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows: [][]any{
			{int64(1), "John"},
			{int64(2), "Jane"},
		},
	}

	got, err := ScanStructSlice[structTestUser](rows)
	if err != nil {
		t.Fatalf("ScanStructSlice returned error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(got))
	}

	if got[0].ID != 1 || got[0].Name != "John" {
		t.Fatalf("unexpected first row: %#v", got[0])
	}

	if got[1].ID != 2 || got[1].Name != "Jane" {
		t.Fatalf("unexpected second row: %#v", got[1])
	}
}

func TestScanStructSliceError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("columns failed")

	rows := &structTestRows{
		columnsErr: wantErr,
	}

	got, err := ScanStructSlice[structTestUser](rows)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected error %v, got %v", wantErr, err)
	}

	if got != nil {
		t.Fatalf("expected nil result on error, got %#v", got)
	}
}

func TestScanStructOne(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows: [][]any{
			{int64(1), "John"},
		},
	}

	got, err := ScanStructOne[structTestUser](rows)
	if err != nil {
		t.Fatalf("ScanStructOne returned error: %v", err)
	}

	if got == nil {
		t.Fatal("expected result")
	}

	if got.ID != 1 || got.Name != "John" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestScanStructOneNoRows(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows:    nil,
	}

	got, err := ScanStructOne[structTestUser](rows)
	if !errors.Is(err, ErrNoRows) {
		t.Fatalf("expected ErrNoRows, got %v", err)
	}

	if got != nil {
		t.Fatalf("expected nil result, got %#v", got)
	}
}

func TestScanStructOneTooManyRows(t *testing.T) {
	t.Parallel()

	rows := &structTestRows{
		columns: []string{"id", "name"},
		rows: [][]any{
			{int64(1), "John"},
			{int64(2), "Jane"},
		},
	}

	got, err := ScanStructOne[structTestUser](rows)
	if !errors.Is(err, ErrTooManyRows) {
		t.Fatalf("expected ErrTooManyRows, got %v", err)
	}

	if got != nil {
		t.Fatalf("expected nil result on too many rows, got %#v", got)
	}
}

func TestScanStructOnePropagatesScanError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("scan failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
		scanErr: wantErr,
	}

	got, err := ScanStructOne[structTestUser](rows)
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected scan error, got %v", err)
	}

	if got != nil {
		t.Fatalf("expected nil result on error, got %#v", got)
	}
}

func TestNormalizeScannedValue(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   any
		want any
	}{
		{"nil", nil, nil},
		{"string", "hello", "hello"},
		{"bytes", []byte("hello"), "hello"},
		{"map", map[string]any{"a": float64(1)}, `{"a":1}`},
		{"slice", []any{"a", float64(1)}, `["a",1]`},
		{"int", 123, 123},
	}

	for _, tt := range tests {
		tt := tt

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := normalizeScannedValue(tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("expected %#v, got %#v", tt.want, got)
			}
		})
	}
}

func TestScanMapRows(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	rows := &structTestRows{
		columns: []string{"id", "name", "payload", "created_at"},
		rows: [][]any{
			{int64(1), []byte("John"), map[string]any{"ok": true}, createdAt},
			{int64(2), []byte("Jane"), []any{"a", "b"}, createdAt},
		},
	}

	var got []map[string]any

	err := ScanMapRows(rows, func(row map[string]any) error {
		got = append(got, row)
		return nil
	})
	if err != nil {
		t.Fatalf("ScanMapRows returned error: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(got))
	}

	if got[0]["id"] != int64(1) {
		t.Fatalf("expected first id 1, got %#v", got[0]["id"])
	}

	if got[0]["name"] != "John" {
		t.Fatalf("expected first name John, got %#v", got[0]["name"])
	}

	if got[0]["payload"] != `{"ok":true}` {
		t.Fatalf("expected first payload JSON, got %#v", got[0]["payload"])
	}

	if !got[0]["created_at"].(time.Time).Equal(createdAt) {
		t.Fatalf("unexpected created_at: %#v", got[0]["created_at"])
	}

	if got[1]["payload"] != `["a","b"]` {
		t.Fatalf("expected second payload JSON, got %#v", got[1]["payload"])
	}
}

func TestScanMapRowsColumnsError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("columns failed")

	rows := &structTestRows{
		columnsErr: wantErr,
	}

	err := ScanMapRows(rows, func(row map[string]any) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected columns error, got %v", err)
	}
}

func TestScanMapRowsScanError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("scan failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
		scanErr: wantErr,
	}

	err := ScanMapRows(rows, func(row map[string]any) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected scan error, got %v", err)
	}
}

func TestScanMapRowsCallbackError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("callback failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
	}

	err := ScanMapRows(rows, func(row map[string]any) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected callback error, got %v", err)
	}
}

func TestScanMapRowsRowsErr(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("rows failed")

	rows := &structTestRows{
		columns: []string{"id"},
		rows: [][]any{
			{int64(1)},
		},
		err: wantErr,
	}

	err := ScanMapRows(rows, func(row map[string]any) error {
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected rows error, got %v", err)
	}
}

func TestFillFromMap(t *testing.T) {
	t.Parallel()

	createdAt := time.Date(2026, 5, 14, 12, 30, 0, 0, time.UTC)

	var user structTestUser

	err := FillFromMap(&user, map[string]any{
		"id":         int64(1),
		"name":       []byte("John"),
		"active":     true,
		"score":      float64(10.5),
		"created_at": createdAt,
		"unknown":    "ignored",
	})
	if err != nil {
		t.Fatalf("FillFromMap returned error: %v", err)
	}

	if user.ID != 1 || user.Name != "John" || !user.Active || user.Score != 10.5 || !user.CreatedAt.Equal(createdAt) {
		t.Fatalf("unexpected user: %#v", user)
	}
}

func TestFillFromMapNilDestination(t *testing.T) {
	t.Parallel()

	err := FillFromMap[structTestUser](nil, map[string]any{
		"id": int64(1),
	})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "destination must be non-nil pointer") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFillFromMapInvalidDestinationType(t *testing.T) {
	t.Parallel()

	var value int

	err := FillFromMap(&value, map[string]any{
		"id": int64(1),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestFillFromMapAssignError(t *testing.T) {
	t.Parallel()

	type target struct {
		Active bool `db:"active"`
	}

	var value target

	err := FillFromMap(&value, map[string]any{
		"active": "not-bool",
	})
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), `fillFromMap: field "active"`) {
		t.Fatalf("expected field name in error, got %v", err)
	}
}
