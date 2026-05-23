package mapper

import (
	"sync"
	"testing"
)

func resetWorkspacePoolForTest(t *testing.T) {
	t.Helper()

	workspacePool = sync.Pool{
		New: func() any {
			return &scanWorkspace{
				values: make([]any, 0, 16),
				scan:   make([]any, 0, 16),
				names:  make([]string, 0, 16),
			}
		},
	}
}

func TestGetWorkspaceSize(t *testing.T) {
	t.Parallel()

	ws := getWorkspace(3)
	defer putWorkspace(ws)

	if len(ws.values) != 3 {
		t.Fatalf("expected values len 3, got %d", len(ws.values))
	}

	if len(ws.scan) != 3 {
		t.Fatalf("expected scan len 3, got %d", len(ws.scan))
	}

	if len(ws.names) != 3 {
		t.Fatalf("expected names len 3, got %d", len(ws.names))
	}

	if cap(ws.values) < 3 {
		t.Fatalf("expected values cap >= 3, got %d", cap(ws.values))
	}

	if cap(ws.scan) < 3 {
		t.Fatalf("expected scan cap >= 3, got %d", cap(ws.scan))
	}

	if cap(ws.names) < 3 {
		t.Fatalf("expected names cap >= 3, got %d", cap(ws.names))
	}
}

func TestGetWorkspaceZeroSize(t *testing.T) {
	t.Parallel()

	ws := getWorkspace(0)
	defer putWorkspace(ws)

	if len(ws.values) != 0 {
		t.Fatalf("expected values len 0, got %d", len(ws.values))
	}

	if len(ws.scan) != 0 {
		t.Fatalf("expected scan len 0, got %d", len(ws.scan))
	}

	if len(ws.names) != 0 {
		t.Fatalf("expected names len 0, got %d", len(ws.names))
	}

	if cap(ws.values) < 16 {
		t.Fatalf("expected default values cap >= 16, got %d", cap(ws.values))
	}

	if cap(ws.scan) < 16 {
		t.Fatalf("expected default scan cap >= 16, got %d", cap(ws.scan))
	}

	if cap(ws.names) < 16 {
		t.Fatalf("expected default names cap >= 16, got %d", cap(ws.names))
	}
}

func TestGetWorkspaceDefaultCapacity(t *testing.T) {
	t.Parallel()

	ws := getWorkspace(16)
	defer putWorkspace(ws)

	if len(ws.values) != 16 {
		t.Fatalf("expected values len 16, got %d", len(ws.values))
	}

	if len(ws.scan) != 16 {
		t.Fatalf("expected scan len 16, got %d", len(ws.scan))
	}

	if len(ws.names) != 16 {
		t.Fatalf("expected names len 16, got %d", len(ws.names))
	}

	if cap(ws.values) != 16 {
		t.Fatalf("expected values cap 16, got %d", cap(ws.values))
	}

	if cap(ws.scan) != 16 {
		t.Fatalf("expected scan cap 16, got %d", cap(ws.scan))
	}

	if cap(ws.names) != 16 {
		t.Fatalf("expected names cap 16, got %d", cap(ws.names))
	}
}

func TestGetWorkspaceGrowsCapacity(t *testing.T) {
	t.Parallel()

	ws := getWorkspace(200)
	defer putWorkspace(ws)

	if len(ws.values) != 200 {
		t.Fatalf("expected values len 200, got %d", len(ws.values))
	}

	if len(ws.scan) != 200 {
		t.Fatalf("expected scan len 200, got %d", len(ws.scan))
	}

	if len(ws.names) != 200 {
		t.Fatalf("expected names len 200, got %d", len(ws.names))
	}

	if cap(ws.values) < 200 {
		t.Fatalf("expected values cap >= 200, got %d", cap(ws.values))
	}

	if cap(ws.scan) < 200 {
		t.Fatalf("expected scan cap >= 200, got %d", cap(ws.scan))
	}

	if cap(ws.names) < 200 {
		t.Fatalf("expected names cap >= 200, got %d", cap(ws.names))
	}
}

func TestPutWorkspaceClearsValues(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(3)

	ws.values[0] = "value"
	ws.values[1] = 123
	ws.values[2] = []byte("abc")

	ws.scan[0] = "scan"
	ws.scan[1] = 456
	ws.scan[2] = true

	ws.names[0] = "id"
	ws.names[1] = "name"
	ws.names[2] = "active"

	putWorkspace(ws)

	if len(ws.values) != 0 {
		t.Fatalf("expected values len 0 after put, got %d", len(ws.values))
	}

	if len(ws.scan) != 0 {
		t.Fatalf("expected scan len 0 after put, got %d", len(ws.scan))
	}

	if len(ws.names) != 0 {
		t.Fatalf("expected names len 0 after put, got %d", len(ws.names))
	}

	ws2 := getWorkspace(3)
	defer putWorkspace(ws2)

	if ws2 != ws {
		t.Skip("sync.Pool did not return same instance; this is allowed")
	}

	assertWorkspaceZeroed(t, ws2)
}

func TestPutWorkspaceResetsLengths(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(5)
	putWorkspace(ws)

	if len(ws.values) != 0 {
		t.Fatalf("expected values len 0, got %d", len(ws.values))
	}

	if len(ws.scan) != 0 {
		t.Fatalf("expected scan len 0, got %d", len(ws.scan))
	}

	if len(ws.names) != 0 {
		t.Fatalf("expected names len 0, got %d", len(ws.names))
	}
}

func TestWorkspaceReusedFromPool(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(4)

	ws.values[0] = "value"
	ws.scan[0] = "scan"
	ws.names[0] = "name"

	putWorkspace(ws)

	ws2 := getWorkspace(4)
	defer putWorkspace(ws2)

	if ws2 != ws {
		t.Skip("sync.Pool did not return same instance; this is allowed")
	}

	if len(ws2.values) != 4 {
		t.Fatalf("expected values len 4, got %d", len(ws2.values))
	}

	if len(ws2.scan) != 4 {
		t.Fatalf("expected scan len 4, got %d", len(ws2.scan))
	}

	if len(ws2.names) != 4 {
		t.Fatalf("expected names len 4, got %d", len(ws2.names))
	}

	assertWorkspaceZeroed(t, ws2)
}

func TestGetWorkspaceReusesCapacityWhenLargeEnough(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(32)

	valuesCap := cap(ws.values)
	scanCap := cap(ws.scan)
	namesCap := cap(ws.names)

	putWorkspace(ws)

	ws2 := getWorkspace(8)
	defer putWorkspace(ws2)

	if ws2 != ws {
		t.Skip("sync.Pool did not return same instance; this is allowed")
	}

	if len(ws2.values) != 8 {
		t.Fatalf("expected values len 8, got %d", len(ws2.values))
	}

	if len(ws2.scan) != 8 {
		t.Fatalf("expected scan len 8, got %d", len(ws2.scan))
	}

	if len(ws2.names) != 8 {
		t.Fatalf("expected names len 8, got %d", len(ws2.names))
	}

	if cap(ws2.values) != valuesCap {
		t.Fatalf("expected values cap %d, got %d", valuesCap, cap(ws2.values))
	}

	if cap(ws2.scan) != scanCap {
		t.Fatalf("expected scan cap %d, got %d", scanCap, cap(ws2.scan))
	}

	if cap(ws2.names) != namesCap {
		t.Fatalf("expected names cap %d, got %d", namesCap, cap(ws2.names))
	}
}

func TestGetWorkspaceAllocatesWhenCapacityTooSmall(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(16)
	putWorkspace(ws)

	ws2 := getWorkspace(32)
	defer putWorkspace(ws2)

	if len(ws2.values) != 32 {
		t.Fatalf("expected values len 32, got %d", len(ws2.values))
	}

	if len(ws2.scan) != 32 {
		t.Fatalf("expected scan len 32, got %d", len(ws2.scan))
	}

	if len(ws2.names) != 32 {
		t.Fatalf("expected names len 32, got %d", len(ws2.names))
	}

	if cap(ws2.values) < 32 {
		t.Fatalf("expected values cap >= 32, got %d", cap(ws2.values))
	}

	if cap(ws2.scan) < 32 {
		t.Fatalf("expected scan cap >= 32, got %d", cap(ws2.scan))
	}

	if cap(ws2.names) < 32 {
		t.Fatalf("expected names cap >= 32, got %d", cap(ws2.names))
	}
}

func TestPutWorkspaceDoesNotPoolLargeWorkspace(t *testing.T) {
	resetWorkspacePoolForTest(t)

	large := getWorkspace(129)

	if cap(large.values) <= 128 {
		t.Fatalf("expected large workspace cap > 128, got %d", cap(large.values))
	}

	putWorkspace(large)

	small := getWorkspace(1)
	defer putWorkspace(small)

	if small == large {
		t.Fatalf("expected large workspace not to be returned to pool")
	}
}

func TestPutWorkspacePoolsCapacity128(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(128)
	putWorkspace(ws)

	ws2 := getWorkspace(1)
	defer putWorkspace(ws2)

	if ws2 != ws {
		t.Skip("sync.Pool did not return same instance; this is allowed")
	}
}

func TestWorkspaceCanBeUsedAfterReuse(t *testing.T) {
	resetWorkspacePoolForTest(t)

	ws := getWorkspace(2)
	ws.values[0] = "old"
	ws.scan[0] = "old-scan"
	ws.names[0] = "old-name"
	putWorkspace(ws)

	ws2 := getWorkspace(2)
	defer putWorkspace(ws2)

	if ws2 != ws {
		t.Skip("sync.Pool did not return same instance; this is allowed")
	}

	ws2.values[0] = "new"
	ws2.values[1] = 123
	ws2.scan[0] = &ws2.values[0]
	ws2.scan[1] = &ws2.values[1]
	ws2.names[0] = "name"
	ws2.names[1] = "id"

	if ws2.values[0] != "new" {
		t.Fatalf("expected values[0] new, got %#v", ws2.values[0])
	}

	if ws2.values[1] != 123 {
		t.Fatalf("expected values[1] 123, got %#v", ws2.values[1])
	}

	if ws2.names[0] != "name" {
		t.Fatalf("expected names[0] name, got %q", ws2.names[0])
	}

	if ws2.names[1] != "id" {
		t.Fatalf("expected names[1] id, got %q", ws2.names[1])
	}
}

func assertWorkspaceZeroed(t *testing.T, ws *scanWorkspace) {
	t.Helper()

	for i := range ws.values {
		if ws.values[i] != nil {
			t.Fatalf("expected cleared values[%d], got %#v", i, ws.values[i])
		}
	}

	for i := range ws.scan {
		if ws.scan[i] != nil {
			t.Fatalf("expected cleared scan[%d], got %#v", i, ws.scan[i])
		}
	}

	for i := range ws.names {
		if ws.names[i] != "" {
			t.Fatalf("expected cleared names[%d], got %q", i, ws.names[i])
		}
	}
}
