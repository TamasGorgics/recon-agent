package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// TestBuildWorkerSchedulersDisabledConstructsNothing pins the demo switch: a
// disabled configuration must not construct either daily loop, so no
// report.daily or integrity.failed outbox row can be enqueued.
func TestBuildWorkerSchedulersDisabledConstructsNothing(t *testing.T) {
	constructed := 0
	enqueued := 0
	constructor := func() (schedulerLoop, error) {
		constructed++
		enqueued++
		return newFakeLoop(nil, true), nil
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))

	scheduler, err := buildWorkerSchedulers(false, logger, constructor, constructor)
	if err != nil {
		t.Fatalf("buildWorkerSchedulers disabled: %v", err)
	}
	if scheduler != nil {
		t.Fatalf("disabled scheduler = %T, want nil (caller substitutes the idle loop)", scheduler)
	}
	if constructed != 0 || enqueued != 0 {
		t.Fatalf("disabled mode constructed %d loops and enqueued %d rows, want neither", constructed, enqueued)
	}
	if got := strings.Count(strings.TrimSpace(logs.String()), "\n") + 1; got != 1 {
		t.Fatalf("disabled mode logged %d lines (%q), want one", got, logs.String())
	}
	if !strings.Contains(logs.String(), "daily schedulers disabled") {
		t.Fatalf("disabled mode log = %q, want it to name the disabled schedulers", logs.String())
	}
}

// TestBuildWorkerSchedulersEnabledBuildsBothLoops pins the production default:
// an enabled configuration constructs exactly the integrity and report loops.
func TestBuildWorkerSchedulersEnabledBuildsBothLoops(t *testing.T) {
	integrity := newFakeLoop(nil, true)
	report := newFakeLoop(nil, true)

	scheduler, err := buildWorkerSchedulers(true, quietWorkerLogger(),
		func() (schedulerLoop, error) { return integrity, nil },
		func() (schedulerLoop, error) { return report, nil },
	)
	if err != nil {
		t.Fatalf("buildWorkerSchedulers enabled: %v", err)
	}
	joined, ok := scheduler.(*workerScheduler)
	if !ok {
		t.Fatalf("enabled scheduler = %T, want *workerScheduler", scheduler)
	}
	if len(joined.loops) != 2 {
		t.Fatalf("enabled scheduler loops = %d, want 2", len(joined.loops))
	}
	if joined.loops[0] != integrity || joined.loops[1] != report {
		t.Fatal("enabled scheduler did not include the constructed integrity and report loops")
	}
}

func TestBuildWorkerSchedulersConstructionErrors(t *testing.T) {
	integrityErr := errors.New("integrity constructor failed")
	reportErr := errors.New("report constructor failed")

	t.Run("integrity", func(t *testing.T) {
		reportCalls := 0
		_, err := buildWorkerSchedulers(true, quietWorkerLogger(),
			func() (schedulerLoop, error) { return nil, integrityErr },
			func() (schedulerLoop, error) { reportCalls++; return newFakeLoop(nil, true), nil },
		)
		if !errors.Is(err, integrityErr) {
			t.Fatalf("error = %v, want integrity constructor error", err)
		}
		if reportCalls != 0 {
			t.Fatalf("report constructor called %d times after an integrity error, want 0", reportCalls)
		}
	})

	t.Run("report", func(t *testing.T) {
		_, err := buildWorkerSchedulers(true, quietWorkerLogger(),
			func() (schedulerLoop, error) { return newFakeLoop(nil, true), nil },
			func() (schedulerLoop, error) { return nil, reportErr },
		)
		if !errors.Is(err, reportErr) {
			t.Fatalf("error = %v, want report constructor error", err)
		}
	})
}

// TestIdleSchedulerBlocksUntilCancellation pins the long-running liveness
// contract: the idle substitute never returns while the process is alive and
// exits cleanly on shutdown.
func TestIdleSchedulerBlocksUntilCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- (idleScheduler{}).Run(ctx) }()

	select {
	case err := <-done:
		t.Fatalf("idle scheduler returned %v before cancellation", err)
	case <-time.After(50 * time.Millisecond):
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("idle scheduler after cancellation = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("idle scheduler did not return after cancellation")
	}
}

// TestRunJoinedIdleSchedulerKeepsPollLoopUntilCancellation proves the disabled
// daily-scheduler substitute is compatible with runJoined: the poll loop and
// the idle scheduler both stay up and stop cleanly.
func TestRunJoinedIdleSchedulerKeepsPollLoopUntilCancellation(t *testing.T) {
	poll := newFakeLoop(nil, true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- runJoined(ctx, poll, idleScheduler{}, quietWorkerLogger()) }()

	waitLoopStarted(t, poll, "poll")
	select {
	case err := <-done:
		t.Fatalf("runJoined with the idle scheduler returned %v before cancellation", err)
	case <-time.After(50 * time.Millisecond):
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runJoined with the idle scheduler after cancellation = %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runJoined with the idle scheduler did not return after cancellation")
	}
	if _, exited := poll.state(); !exited {
		t.Fatal("poll loop outlived runJoined with the idle scheduler")
	}
}
