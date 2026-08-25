package observability

import "sync/atomic"

type Metrics struct {
	Requests    atomic.Uint64
	Failures    atomic.Uint64
	Validations atomic.Uint64
	Published   atomic.Uint64
}

func (m *Metrics) Request()    { m.Requests.Add(1) }
func (m *Metrics) Failure()    { m.Failures.Add(1) }
func (m *Metrics) Validation() { m.Validations.Add(1) }
func (m *Metrics) Publish()    { m.Published.Add(1) }
func (m *Metrics) Snapshot() map[string]uint64 {
	return map[string]uint64{"requests": m.Requests.Load(), "failures": m.Failures.Load(), "validations": m.Validations.Load(), "published": m.Published.Load()}
}
