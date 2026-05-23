package mapper

import (
	"reflect"
	"sync"
	"sync/atomic"
)

type structScanPlanCacheKey struct {
	typ           reflect.Type
	cacheKey      string
	schemaVersion string
}

var structScanPlanNamedCache sync.Map

var schemaVersion atomic.Value

func init() {
	schemaVersion.Store("default")
}

func SetSchemaVersion(version string) {
	if version == "" {
		version = "default"
	}

	schemaVersion.Store(version)
}

func CurrentSchemaVersion() string {
	v, ok := schemaVersion.Load().(string)
	if !ok || v == "" {
		return "default"
	}

	return v
}

func ClearNamedStructScanPlanCache() {
	structScanPlanNamedCache.Range(func(key, value any) bool {
		structScanPlanNamedCache.Delete(key)
		return true
	})
}

func getNamedStructScanPlan[T any](cacheKey string, cols []string) (*structScanPlan, error) {
	if cacheKey == "" {
		return getStructScanPlan[T](cols)
	}

	typ := reflect.TypeOf((*T)(nil)).Elem()

	key := structScanPlanCacheKey{
		typ:           typ,
		cacheKey:      cacheKey,
		schemaVersion: CurrentSchemaVersion(),
	}

	columnsSignature := makeColumnsKey(cols)

	if cached, ok := structScanPlanNamedCache.Load(key); ok {
		plan := cached.(*structScanPlan)

		if plan.columnsSignature == columnsSignature {
			return plan, nil
		}

		structScanPlanNamedCache.Delete(key)
	}

	plan, err := getStructScanPlan[T](cols)
	if err != nil {
		return nil, err
	}

	actual, _ := structScanPlanNamedCache.LoadOrStore(key, plan)
	return actual.(*structScanPlan), nil
}
