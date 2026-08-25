package observability

import "testing"

func TestMetricsSnapshotDoesNotReuseCallerMap(t *testing.T) {
	metrics := &Metrics{}
	metrics.Request()

	first := metrics.Snapshot()
	first["caller-only"] = 99
	second := metrics.Snapshot()

	if _, ok := second["caller-only"]; ok {
		t.Fatal("a caller mutation leaked into the next metrics snapshot")
	}
	if got := second["requests"]; got != 1 {
		t.Fatalf("requests=%d, want 1", got)
	}
}
