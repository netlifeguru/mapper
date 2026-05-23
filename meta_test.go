package mapper

import (
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func resetTypeMetaCacheForTest(t *testing.T) {
	t.Helper()

	typeMetaCache = sync.Map{}
}

type metaTestStruct struct {
	ID        int64  `db:"id"`
	UserName  string `json:"user_name"`
	Email     string
	Password  string    `db:"-"`
	Ignored   string    `json:"-"`
	CreatedAt time.Time `db:"created_at"`
	raw       string
}

type metaTestDBPriorityStruct struct {
	Name string `db:"db_name" json:"json_name"`
}

type metaTestEmptyTagStruct struct {
	Name string `db:",omitempty" json:"json_name"`
}

type metaTestJSONEmptyTagStruct struct {
	Name string `json:",omitempty"`
}

type metaTestSnakeCollisionStruct struct {
	UserID  int64 `db:"user_id"`
	UserId2 int64
}

type metaTestPointerStruct struct {
	Name string `db:"name"`
}

func TestResolveFieldNameUsesDBTag(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestStruct{}).FieldByName("ID")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if !include {
		t.Fatal("expected field to be included")
	}

	if name != "id" {
		t.Fatalf("expected id, got %q", name)
	}
}

func TestResolveFieldNameDBTagHasPriorityOverJSONTag(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestDBPriorityStruct{}).FieldByName("Name")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if !include {
		t.Fatal("expected field to be included")
	}

	if name != "db_name" {
		t.Fatalf("expected db_name, got %q", name)
	}
}

func TestResolveFieldNameFallsBackToJSONWhenDBTagNameEmpty(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestEmptyTagStruct{}).FieldByName("Name")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if !include {
		t.Fatal("expected field to be included")
	}

	if name != "json_name" {
		t.Fatalf("expected json_name, got %q", name)
	}
}

func TestResolveFieldNameFallsBackToFieldNameWhenJSONTagNameEmpty(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestJSONEmptyTagStruct{}).FieldByName("Name")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if !include {
		t.Fatal("expected field to be included")
	}

	if name != "Name" {
		t.Fatalf("expected Name, got %q", name)
	}
}

func TestResolveFieldNameSkipsDBDash(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestStruct{}).FieldByName("Password")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if include {
		t.Fatalf("expected field to be skipped, got name %q", name)
	}
}

func TestResolveFieldNameSkipsJSONDash(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestStruct{}).FieldByName("Ignored")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if include {
		t.Fatalf("expected field to be skipped, got name %q", name)
	}
}

func TestResolveFieldNameFallsBackToFieldName(t *testing.T) {
	f, ok := reflect.TypeOf(metaTestStruct{}).FieldByName("Email")
	if !ok {
		t.Fatal("field not found")
	}

	name, include := resolveFieldName(f)
	if !include {
		t.Fatal("expected field to be included")
	}

	if name != "Email" {
		t.Fatalf("expected Email, got %q", name)
	}
}

func TestCanDirectScan(t *testing.T) {
	tests := []struct {
		name string
		typ  reflect.Type
		want bool
	}{
		{"string", reflect.TypeOf(""), true},
		{"bool", reflect.TypeOf(true), true},

		{"int", reflect.TypeOf(int(0)), true},
		{"int8", reflect.TypeOf(int8(0)), true},
		{"int16", reflect.TypeOf(int16(0)), true},
		{"int32", reflect.TypeOf(int32(0)), true},
		{"int64", reflect.TypeOf(int64(0)), true},

		{"uint", reflect.TypeOf(uint(0)), true},
		{"uint8", reflect.TypeOf(uint8(0)), true},
		{"uint16", reflect.TypeOf(uint16(0)), true},
		{"uint32", reflect.TypeOf(uint32(0)), true},
		{"uint64", reflect.TypeOf(uint64(0)), true},

		{"float32", reflect.TypeOf(float32(0)), true},
		{"float64", reflect.TypeOf(float64(0)), true},

		{"time", reflect.TypeOf(time.Time{}), true},
		{"bytes", reflect.TypeOf([]byte{}), true},

		{"pointer string", reflect.TypeOf((*string)(nil)), true},
		{"pointer bool", reflect.TypeOf((*bool)(nil)), true},
		{"pointer int", reflect.TypeOf((*int)(nil)), true},
		{"pointer time", reflect.TypeOf((*time.Time)(nil)), true},
		{"pointer bytes", reflect.TypeOf((*[]byte)(nil)), true},

		{"struct unsupported", reflect.TypeOf(struct{ ID int }{}), false},
		{"slice int unsupported", reflect.TypeOf([]int{}), false},
		{"map unsupported", reflect.TypeOf(map[string]any{}), false},
		{"interface unsupported", reflect.TypeOf((*any)(nil)).Elem(), false},
		{"chan unsupported", reflect.TypeOf(make(chan int)), false},
		{"func unsupported", reflect.TypeOf(func() {}), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := canDirectScan(tt.typ)
			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestBuildTypeMeta(t *testing.T) {
	meta, err := buildTypeMeta(reflect.TypeOf(metaTestStruct{}))
	if err != nil {
		t.Fatalf("buildTypeMeta returned error: %v", err)
	}

	if meta.typ != reflect.TypeOf(metaTestStruct{}) {
		t.Fatalf("unexpected meta type: %v", meta.typ)
	}

	assertField := func(name string, index int, typ reflect.Type) {
		t.Helper()

		got, ok := meta.fields[name]
		if !ok {
			t.Fatalf("expected field %q to exist", name)
		}

		if got.Index != index {
			t.Fatalf("field %q expected index %d, got %d", name, index, got.Index)
		}

		if got.typ != typ {
			t.Fatalf("field %q expected type %v, got %v", name, typ, got.typ)
		}
	}

	assertMissing := func(name string) {
		t.Helper()

		if _, ok := meta.fields[name]; ok {
			t.Fatalf("expected field %q to be missing", name)
		}
	}

	assertField("id", 0, reflect.TypeOf(int64(0)))
	assertField("user_name", 1, reflect.TypeOf(""))
	assertField("Email", 2, reflect.TypeOf(""))
	assertField("email", 2, reflect.TypeOf(""))
	assertField("created_at", 5, reflect.TypeOf(time.Time{}))

	assertMissing("Password")
	assertMissing("password")
	assertMissing("Ignored")
	assertMissing("ignored")
	assertMissing("raw")
}

func TestBuildTypeMetaRejectsNonStruct(t *testing.T) {
	_, err := buildTypeMeta(reflect.TypeOf(123))
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "map target must be struct") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildTypeMetaKeepsExistingSnakeAlias(t *testing.T) {
	meta, err := buildTypeMeta(reflect.TypeOf(metaTestSnakeCollisionStruct{}))
	if err != nil {
		t.Fatalf("buildTypeMeta returned error: %v", err)
	}

	field, ok := meta.fields["user_id"]
	if !ok {
		t.Fatal("expected user_id field")
	}

	if field.Index != 0 {
		t.Fatalf("expected user_id to keep explicit field index 0, got %d", field.Index)
	}
}

func TestBuildTypeMetaAddsSnakeAliasForUntaggedField(t *testing.T) {
	type target struct {
		CreatedAt time.Time
	}

	meta, err := buildTypeMeta(reflect.TypeOf(target{}))
	if err != nil {
		t.Fatalf("buildTypeMeta returned error: %v", err)
	}

	field, ok := meta.fields["created_at"]
	if !ok {
		t.Fatal("expected created_at alias")
	}

	if field.Index != 0 {
		t.Fatalf("expected created_at index 0, got %d", field.Index)
	}
}

func TestBuildTypeMetaDoesNotOverwriteExistingExplicitNameWithSnakeAlias(t *testing.T) {
	type target struct {
		CreatedAt  time.Time `db:"created_at"`
		Created_At string
	}

	meta, err := buildTypeMeta(reflect.TypeOf(target{}))
	if err != nil {
		t.Fatalf("buildTypeMeta returned error: %v", err)
	}

	field, ok := meta.fields["created_at"]
	if !ok {
		t.Fatal("expected created_at field")
	}

	if field.Index != 0 {
		t.Fatalf("expected explicit created_at field index 0, got %d", field.Index)
	}
}

func TestBuildTypeMetaSkipsUnexportedFields(t *testing.T) {
	type target struct {
		ID  string `db:"id"`
		raw string `db:"raw"`
	}

	meta, err := buildTypeMeta(reflect.TypeOf(target{}))
	if err != nil {
		t.Fatalf("buildTypeMeta returned error: %v", err)
	}

	if _, ok := meta.fields["id"]; !ok {
		t.Fatal("expected exported field id")
	}

	if _, ok := meta.fields["raw"]; ok {
		t.Fatal("expected unexported field raw to be skipped")
	}
}

func TestGetTypeMetaDereferencesPointer(t *testing.T) {
	resetTypeMetaCacheForTest(t)

	meta, err := getTypeMeta(reflect.TypeOf(&metaTestPointerStruct{}))
	if err != nil {
		t.Fatalf("getTypeMeta returned error: %v", err)
	}

	if meta.typ != reflect.TypeOf(metaTestPointerStruct{}) {
		t.Fatalf("expected dereferenced type, got %v", meta.typ)
	}
}

func TestGetTypeMetaDereferencesMultiplePointers(t *testing.T) {
	resetTypeMetaCacheForTest(t)

	typ := reflect.TypeOf((***metaTestPointerStruct)(nil))

	meta, err := getTypeMeta(typ)
	if err != nil {
		t.Fatalf("getTypeMeta returned error: %v", err)
	}

	if meta.typ != reflect.TypeOf(metaTestPointerStruct{}) {
		t.Fatalf("expected dereferenced type, got %v", meta.typ)
	}
}

func TestGetTypeMetaUsesCache(t *testing.T) {
	resetTypeMetaCacheForTest(t)

	typ := reflect.TypeOf(metaTestStruct{})

	first, err := getTypeMeta(typ)
	if err != nil {
		t.Fatalf("first getTypeMeta returned error: %v", err)
	}

	second, err := getTypeMeta(typ)
	if err != nil {
		t.Fatalf("second getTypeMeta returned error: %v", err)
	}

	if first != second {
		t.Fatal("expected cached meta pointer to be reused")
	}
}

func TestGetTypeMetaUsesSameCacheForPointerAndValue(t *testing.T) {
	resetTypeMetaCacheForTest(t)

	valueMeta, err := getTypeMeta(reflect.TypeOf(metaTestPointerStruct{}))
	if err != nil {
		t.Fatalf("value getTypeMeta returned error: %v", err)
	}

	pointerMeta, err := getTypeMeta(reflect.TypeOf(&metaTestPointerStruct{}))
	if err != nil {
		t.Fatalf("pointer getTypeMeta returned error: %v", err)
	}

	if valueMeta != pointerMeta {
		t.Fatal("expected pointer and value type to reuse same cached meta")
	}
}

func TestGetTypeMetaRejectsNonStruct(t *testing.T) {
	resetTypeMetaCacheForTest(t)

	_, err := getTypeMeta(reflect.TypeOf(123))
	if err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(err.Error(), "map target must be struct") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"ID", "id"},
		{"User", "user"},
		{"UserName", "user_name"},
		{"UserID", "user_id"},
		{"HTTPServer", "httpserver"},
		{"HTTPServerID", "httpserver_id"},
		{"User2Name", "user2_name"},
		{"Already_Snake", "already_snake"},
		{"already_snake", "already_snake"},
		{"URLValue", "urlvalue"},
		{"CreatedAt", "created_at"},
		{"CreatedAt2", "created_at2"},
		{"Created2At", "created2_at"},
		{"A", "a"},
		{"AB", "ab"},
		{"Ab", "ab"},
		{"A1B", "a1_b"},
	}

	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			got := ToSnakeCase(tt.in)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
