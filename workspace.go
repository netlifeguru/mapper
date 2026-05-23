package mapper

import "sync"

type scanWorkspace struct {
	values []any
	scan   []any
	names  []string
}

var workspacePool = sync.Pool{
	New: func() any {
		return &scanWorkspace{
			values: make([]any, 0, 16),
			scan:   make([]any, 0, 16),
			names:  make([]string, 0, 16),
		}
	},
}

func getWorkspace(size int) *scanWorkspace {
	ws := workspacePool.Get().(*scanWorkspace)

	if cap(ws.values) < size {
		ws.values = make([]any, size)
		ws.scan = make([]any, size)
		ws.names = make([]string, size)
	} else {
		ws.values = ws.values[:size]
		ws.scan = ws.scan[:size]
		ws.names = ws.names[:size]
	}

	return ws
}

func putWorkspace(ws *scanWorkspace) {
	if cap(ws.values) > 128 {
		return
	}

	for i := range ws.values {
		ws.values[i] = nil
		ws.scan[i] = nil
		ws.names[i] = ""
	}

	ws.values = ws.values[:0]
	ws.scan = ws.scan[:0]
	ws.names = ws.names[:0]

	workspacePool.Put(ws)
}
