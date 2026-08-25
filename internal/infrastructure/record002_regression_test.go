package infrastructure

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestRetryStopsBeforeFirstAttemptWhenCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls atomic.Int32
	err := (RetryPolicy{Attempts: 3, InitialDelay: time.Millisecond}).Do(ctx, func(context.Context) error {
		calls.Add(1)
		return errors.New("retry")
	})
	if !errors.Is(err, context.Canceled) || calls.Load() != 0 {
		t.Fatalf("err=%v calls=%d", err, calls.Load())
	}
}

func TestReadinessDoesNotHoldRegistryLockDuringChecks(t *testing.T) {
	r := NewReadiness()
	started := make(chan struct{})
	release := make(chan struct{})
	r.Register("slow", func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	done := make(chan struct{})
	go func() {
		r.Run(context.Background())
		close(done)
	}()
	<-started
	registered := make(chan struct{})
	go func() {
		r.Register("fast", func(context.Context) error { return nil })
		close(registered)
	}()
	select {
	case <-registered:
	case <-time.After(200 * time.Millisecond):
		close(release)
		t.Fatal("register blocked behind a running check")
	}
	close(release)
	<-done
}

func TestCanceledReadinessReturnsPromptly(t *testing.T) {
	r := NewReadiness()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls atomic.Int32
	r.Register("after", func(context.Context) error {
		calls.Add(1)
		return nil
	})
	results := r.Run(ctx)
	if calls.Load() != 0 {
		t.Fatalf("check ran after cancellation: %d", calls.Load())
	}
	if !errors.Is(results["after"], context.Canceled) {
		t.Fatalf("missing cancellation result: %v", results["after"])
	}
}

func TestReadyRejectsCanceledContextWithoutRunningChecks(t *testing.T) {
	r := NewReadiness()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var calls atomic.Int32
	r.Register("probe", func(context.Context) error {
		calls.Add(1)
		return nil
	})
	if r.Ready(ctx) {
		panic("canceled readiness reported ready")
	}
	if calls.Load() != 0 {
		t.Fatalf("ready invoked a check after cancellation: %d", calls.Load())
	}
}

func TestMigratorDownRespectsCanceledContext(t *testing.T) {
	m := &NoopMigrator{AppliedAt: time.Now()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := m.Down(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.AppliedAt.IsZero() {
		t.Fatal("canceled down changed migration state")
	}
}
