package mapper

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
)

type queryCacheUser struct {
	ID    string `db:"id"`
	Name  string `db:"name"`
	Email string `db:"email"`
}

type queryCacheUserAlt struct {
	ID   string `db:"id"`
	Name string `db:"name"`
}

func resetQueryCacheForTest(t *testing.T) {
	t.Helper()

	structScanPlanNamedCache = sync.Map{}
	SetSchemaVersion("default")
}

func TestSetSchemaVersion(t *testing.T) {
	resetQueryCacheForTest(t)

	SetSchemaVersion("2026_05_15_001")

	got := CurrentSchemaVersion()
	if got != "2026_05_15_001" {
		t.Fatalf("expected schema version %q, got %q", "2026_05_15_001", got)
	}
}

func TestSetSchemaVersionEmptyUsesDefault(t *testing.T) {
	resetQueryCacheForTest(t)

	SetSchemaVersion("")

	got := CurrentSchemaVersion()
	if got != "default" {
		t.Fatalf("expected default schema version, got %q", got)
	}
}

func TestCurrentSchemaVersionFallbackWhenEmpty(t *testing.T) {
	resetQueryCacheForTest(t)

	schemaVersion.Store("")

	got := CurrentSchemaVersion()
	if got != "default" {
		t.Fatalf("expected default schema version, got %q", got)
	}
}

func TestCurrentSchemaVersionFallbackWhenWrongType(t *testing.T) {
	schemaVersion = atomic.Value{}
	schemaVersion.Store(123)

	t.Cleanup(func() {
		schemaVersion = atomic.Value{}
		schemaVersion.Store("default")
	})

	got := CurrentSchemaVersion()
	if got != "default" {
		t.Fatalf("expected default schema version, got %q", got)
	}
}

func TestClearNamedStructScanPlanCache(t *testing.T) {
	resetQueryCacheForTest(t)

	cols := []string{"id", "name", "email"}

	_, err := getNamedStructScanPlan[queryCacheUser]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("getNamedStructScanPlan returned error: %v", err)
	}

	countBefore := countNamedCacheEntries()
	if countBefore != 1 {
		t.Fatalf("expected 1 named cache entry before clear, got %d", countBefore)
	}

	ClearNamedStructScanPlanCache()

	countAfter := countNamedCacheEntries()
	if countAfter != 0 {
		t.Fatalf("expected 0 named cache entries after clear, got %d", countAfter)
	}
}

func TestGetNamedStructScanPlanEmptyCacheKeyUsesStructPlanCache(t *testing.T) {
	resetQueryCacheForTest(t)

	cols := []string{"id", "name", "email"}

	plan, err := getNamedStructScanPlan[queryCacheUser]("", cols)
	if err != nil {
		t.Fatalf("getNamedStructScanPlan returned error: %v", err)
	}

	if plan == nil {
		t.Fatal("expected plan")
	}

	if plan.columnsSignature != makeColumnsKey(cols) {
		t.Fatalf("expected columns signature %q, got %q", makeColumnsKey(cols), plan.columnsSignature)
	}

	if countNamedCacheEntries() != 0 {
		t.Fatal("expected empty cache key not to populate named cache")
	}
}

func TestGetNamedStructScanPlanCachesByKey(t *testing.T) {
	resetQueryCacheForTest(t)

	cols := []string{"id", "name", "email"}

	first, err := getNamedStructScanPlan[queryCacheUser]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("first getNamedStructScanPlan returned error: %v", err)
	}

	second, err := getNamedStructScanPlan[queryCacheUser]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("second getNamedStructScanPlan returned error: %v", err)
	}

	if first != second {
		t.Fatal("expected same cached plan pointer")
	}

	if countNamedCacheEntries() != 1 {
		t.Fatalf("expected 1 named cache entry, got %d", countNamedCacheEntries())
	}
}

func TestGetNamedStructScanPlanCachesBySchemaVersion(t *testing.T) {
	resetQueryCacheForTest(t)

	cols := []string{"id", "name", "email"}

	SetSchemaVersion("v1")

	v1Plan, err := getNamedStructScanPlan[queryCacheUser]("users:list", cols)
	if err != nil {
		t.Fatalf("v1 getNamedStructScanPlan returned error: %v", err)
	}

	SetSchemaVersion("v2")

	v2Plan, err := getNamedStructScanPlan[queryCacheUser]("users:list", cols)
	if err != nil {
		t.Fatalf("v2 getNamedStructScanPlan returned error: %v", err)
	}

	if v1Plan == nil || v2Plan == nil {
		t.Fatal("expected plans")
	}

	if countNamedCacheEntries() != 2 {
		t.Fatalf("expected 2 named cache entries for different schema versions, got %d", countNamedCacheEntries())
	}
}

func TestGetNamedStructScanPlanCachesByType(t *testing.T) {
	resetQueryCacheForTest(t)

	cols := []string{"id", "name"}

	userPlan, err := getNamedStructScanPlan[queryCacheUser]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("queryCacheUser getNamedStructScanPlan returned error: %v", err)
	}

	altPlan, err := getNamedStructScanPlan[queryCacheUserAlt]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("queryCacheUserAlt getNamedStructScanPlan returned error: %v", err)
	}

	if userPlan == nil || altPlan == nil {
		t.Fatal("expected plans")
	}

	if countNamedCacheEntries() != 2 {
		t.Fatalf("expected 2 named cache entries for different destination types, got %d", countNamedCacheEntries())
	}
}

func TestGetNamedStructScanPlanCachesByCacheKey(t *testing.T) {
	resetQueryCacheForTest(t)

	cols := []string{"id", "name", "email"}

	first, err := getNamedStructScanPlan[queryCacheUser]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("first getNamedStructScanPlan returned error: %v", err)
	}

	second, err := getNamedStructScanPlan[queryCacheUser]("users:list:v2", cols)
	if err != nil {
		t.Fatalf("second getNamedStructScanPlan returned error: %v", err)
	}

	if first == nil || second == nil {
		t.Fatal("expected plans")
	}

	if countNamedCacheEntries() != 2 {
		t.Fatalf("expected 2 named cache entries for different cache keys, got %d", countNamedCacheEntries())
	}
}

func TestGetNamedStructScanPlanDeletesStalePlanWhenColumnsChange(t *testing.T) {
	resetQueryCacheForTest(t)

	cacheKey := "users:list:v1"

	firstCols := []string{"id", "name"}
	secondCols := []string{"id", "name", "email"}

	first, err := getNamedStructScanPlan[queryCacheUser](
		cacheKey,
		firstCols,
	)
	if err != nil {
		t.Fatalf("first getNamedStructScanPlan returned error: %v", err)
	}

	if first.columnsSignature != makeColumnsKey(firstCols) {
		t.Fatalf("expected first signature %q, got %q", makeColumnsKey(firstCols), first.columnsSignature)
	}

	second, err := getNamedStructScanPlan[queryCacheUser](
		cacheKey,
		secondCols,
	)
	if err != nil {
		t.Fatalf("second getNamedStructScanPlan returned error: %v", err)
	}

	if second.columnsSignature != makeColumnsKey(secondCols) {
		t.Fatalf("expected second signature %q, got %q", makeColumnsKey(secondCols), second.columnsSignature)
	}

	if first == second {
		t.Fatal("expected stale plan to be replaced when columns signature changes")
	}

	if countNamedCacheEntries() != 1 {
		t.Fatalf("expected stale entry to be replaced with one entry, got %d", countNamedCacheEntries())
	}
}

func TestGetNamedStructScanPlanReusesPlanAfterColumnsChangeReplacement(t *testing.T) {
	resetQueryCacheForTest(t)

	cacheKey := "users:list:v1"

	_, err := getNamedStructScanPlan[queryCacheUser](
		cacheKey,
		[]string{"id", "name"},
	)
	if err != nil {
		t.Fatalf("initial getNamedStructScanPlan returned error: %v", err)
	}

	replaced, err := getNamedStructScanPlan[queryCacheUser](
		cacheKey,
		[]string{"id", "name", "email"},
	)
	if err != nil {
		t.Fatalf("replacement getNamedStructScanPlan returned error: %v", err)
	}

	reused, err := getNamedStructScanPlan[queryCacheUser](
		cacheKey,
		[]string{"id", "name", "email"},
	)
	if err != nil {
		t.Fatalf("reuse getNamedStructScanPlan returned error: %v", err)
	}

	if replaced != reused {
		t.Fatal("expected replaced plan to be reused")
	}
}

func TestGetNamedStructScanPlanRejectsInvalidDestinationType(t *testing.T) {
	resetQueryCacheForTest(t)

	_, err := getNamedStructScanPlan[int]("bad:v1", []string{"id"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestNamedCacheKeyShape(t *testing.T) {
	resetQueryCacheForTest(t)

	SetSchemaVersion("v1")

	cols := []string{"id", "name"}

	_, err := getNamedStructScanPlan[queryCacheUser]("users:list:v1", cols)
	if err != nil {
		t.Fatalf("getNamedStructScanPlan returned error: %v", err)
	}

	typ := reflect.TypeOf(queryCacheUser{})

	key := structScanPlanCacheKey{
		typ:           typ,
		cacheKey:      "users:list:v1",
		schemaVersion: "v1",
	}

	value, ok := structScanPlanNamedCache.Load(key)
	if !ok {
		t.Fatal("expected cache entry for exact key")
	}

	plan, ok := value.(*structScanPlan)
	if !ok {
		t.Fatalf("expected *structScanPlan, got %T", value)
	}

	if plan.columnsSignature != makeColumnsKey(cols) {
		t.Fatalf("expected signature %q, got %q", makeColumnsKey(cols), plan.columnsSignature)
	}
}

func countNamedCacheEntries() int {
	count := 0

	structScanPlanNamedCache.Range(func(key, value any) bool {
		count++
		return true
	})

	return count
}
