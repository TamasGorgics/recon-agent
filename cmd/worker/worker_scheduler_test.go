package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func waitLoopStarted(t *testing.T, loop *fakeLoop, name string) {
	t.Helper()
	select {
	case <-loop.startedCh:
	case <-time.After(5 * time.Second):
		t.Fatalf("%s loop did not start", name)
	}
}

func TestWorkerSchedulerRunsBothLoopsAndStopsCleanly(t *testing.T) {
	integrity := newFakeLoop(nil, true)
	report := newFakeLoop(nil, true)
	scheduler := &workerScheduler{
		loops:  []schedulerLoop{integrity, report},
		logger: quietWorkerLogger(),
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- scheduler.Run(ctx) }()

	waitLoopStarted(t, integrity, "integrity")
	waitLoopStarted(t, report, "report")
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("workerScheduler after parent cancellation = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("workerScheduler did not return after parent cancellation")
	}
	if _, done := integrity.state(); !done {
		t.Fatal("integrity loop outlived the composite scheduler")
	}
	if _, done := report.state(); !done {
		t.Fatal("report loop outlived the composite scheduler")
	}
}

func TestWorkerSchedulerFirstErrorCancelsAndReturns(t *testing.T) {
	firstErr := errors.New("report scheduler failed")
	first := newFakeLoop(firstErr, false)
	second := newFakeLoop(nil, true)
	scheduler := &workerScheduler{
		loops:  []schedulerLoop{first, second},
		logger: quietWorkerLogger(),
	}

	err := scheduler.Run(context.Background())
	if !errors.Is(err, firstErr) {
		t.Fatalf("workerScheduler error = %v, want %v", err, firstErr)
	}
	if _, done := first.state(); !done {
		t.Fatal("failed loop did not finish")
	}
	if _, done := second.state(); !done {
		t.Fatal("sibling loop was not canceled after the first error")
	}
}

func TestWorkerSchedulerReturnsNilWhenAllLoopsFinishCleanly(t *testing.T) {
	first := newFakeLoop(nil, false)
	second := newFakeLoop(nil, false)
	scheduler := &workerScheduler{
		loops:  []schedulerLoop{first, second},
		logger: quietWorkerLogger(),
	}
	if err := scheduler.Run(context.Background()); err != nil {
		t.Fatalf("workerScheduler = %v, want nil", err)
	}
}
