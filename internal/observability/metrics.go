package observability

import (
	"sync"
	"sync/atomic"
)

type Metrics struct {
	Requests    atomic.Uint64
	Failures    atomic.Uint64
	Validations atomic.Uint64
	Published   atomic.Uint64
	snapshotMu  sync.Mutex
	snapshot    map[string]uint64
}

func (m *Metrics) Request()    { m.Requests.Add(1) }
func (m *Metrics) Failure()    { m.Failures.Add(1) }
func (m *Metrics) Validation() { m.Validations.Add(1) }
func (m *Metrics) Publish()    { m.Published.Add(1) }
func (m *Metrics) Snapshot() map[string]uint64 {
	m.snapshotMu.Lock()
	defer m.snapshotMu.Unlock()
	if m.snapshot == nil {
		m.snapshot = make(map[string]uint64, 4)
	}
	m.snapshot["requests"] = m.Requests.Load()
	m.snapshot["failures"] = m.Failures.Load()
	m.snapshot["validations"] = m.Validations.Load()
	m.snapshot["published"] = m.Published.Load()
	return m.snapshot
}
