package reports

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
)

type enqueueCall struct {
	topic   string
	payload []byte
	idemKey string
}

type fakeEnqueuer struct {
	calls    []enqueueCall
	existing map[string]bool
	err      error
}

func newFakeEnqueuer() *fakeEnqueuer {
	return &fakeEnqueuer{existing: make(map[string]bool)}
}

func (f *fakeEnqueuer) enqueue(_ context.Context, topic string, payload []byte, idemKey string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	f.calls = append(f.calls, enqueueCall{topic: topic, payload: payload, idemKey: idemKey})
	if f.existing[idemKey] {
		return false, nil
	}
	f.existing[idemKey] = true
	return true, nil
}

func newTestScheduler(t *testing.T, now time.Time, source Source, enqueue *fakeEnqueuer) *Scheduler {
	t.Helper()
	scheduler, err := NewScheduler(SchedulerOptions{
		Source:  source,
		Enqueue: enqueue.enqueue,
		Clock:   clock.NewFake(now),
		Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	return scheduler
}

func TestDueBusinessDate(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{"midnight before tick", time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC), "2026-11-26"},
		{"one minute before tick", time.Date(2026, 11, 28, 2, 29, 59, 0, time.UTC), "2026-11-26"},
		{"exactly at tick", time.Date(2026, 11, 28, 2, 30, 0, 0, time.UTC), "2026-11-27"},
		{"after tick", time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC), "2026-11-27"},
	}
	for _, test := range cases {
		if got := DueBusinessDate(test.now); got.String() != test.want {
			t.Fatalf("%s: due date = %s, want %s", test.name, got, test.want)
		}
	}
}

func TestNextRunAt(t *testing.T) {
	if got := NextRunAt(time.Date(2026, 11, 28, 1, 0, 0, 0, time.UTC)); !got.Equal(time.Date(2026, 11, 28, 2, 30, 0, 0, time.UTC)) {
		t.Fatalf("before tick next = %v", got)
	}
	if got := NextRunAt(time.Date(2026, 11, 28, 2, 30, 0, 0, time.UTC)); !got.Equal(time.Date(2026, 11, 29, 2, 30, 0, 0, time.UTC)) {
		t.Fatalf("at tick next = %v", got)
	}
}

func TestSchedulerRunOnceBuildsDMinusOneAndIntegrityD(t *testing.T) {
	source := &fixtureSource{inputs: fixtureInputs()}
	enqueue := newFakeEnqueuer()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	scheduler := newTestScheduler(t, now, source, enqueue)

	inserted, err := scheduler.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("RunOnce: %v", err)
	}
	if !inserted {
		t.Fatal("RunOnce did not insert a new outbox row")
	}
	wantRequest := SnapshotRequest{
		BusinessDate:  NewDate(time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)),
		IntegrityDate: NewDate(time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)),
	}
	if source.got != wantRequest {
		t.Fatalf("source request = %+v, want %+v", source.got, wantRequest)
	}
	if len(enqueue.calls) != 1 {
		t.Fatalf("enqueue calls = %d, want 1", len(enqueue.calls))
	}
	call := enqueue.calls[0]
	if call.topic != TopicDailyReport {
		t.Fatalf("topic = %q", call.topic)
	}
	if call.idemKey != "report.daily:2026-11-27" {
		t.Fatalf("idempotency key = %q", call.idemKey)
	}
	var payload DailyReportPayload
	if err := json.Unmarshal(call.payload, &payload); err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if payload.Date != "2026-11-27" {
		t.Fatalf("payload date = %q", payload.Date)
	}
	if payload.IntegrityStatus != "passed" {
		t.Fatalf("payload integrity = %q", payload.IntegrityStatus)
	}
}

func TestSchedulerRunOnceIsIdempotentPerDate(t *testing.T) {
	source := &fixtureSource{inputs: fixtureInputs()}
	enqueue := newFakeEnqueuer()
	now := time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC)
	scheduler := newTestScheduler(t, now, source, enqueue)

	first, err := scheduler.RunOnce(context.Background())
	if err != nil || !first {
		t.Fatalf("first RunOnce = %v, %v", first, err)
	}
	second, err := scheduler.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("second RunOnce: %v", err)
	}
	if second {
		t.Fatal("second RunOnce inserted a duplicate row")
	}
	if len(enqueue.calls) != 2 {
		t.Fatalf("enqueue attempts = %d, want 2 dedupe attempts", len(enqueue.calls))
	}
	if enqueue.calls[0].idemKey != enqueue.calls[1].idemKey {
		t.Fatal("same-date enqueue used different idempotency keys")
	}
}

func TestSchedulerRunOnceEnqueueError(t *testing.T) {
	boom := errors.New("outbox unavailable")
	enqueue := newFakeEnqueuer()
	enqueue.err = boom
	scheduler := newTestScheduler(t, time.Date(2026, 11, 28, 9, 0, 0, 0, time.UTC),
		&fixtureSource{inputs: fixtureInputs()}, enqueue)
	if _, err := scheduler.RunOnce(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("RunOnce error = %v, want enqueue error", err)
	}
}

func TestNewSchedulerRequiresDependencies(t *testing.T) {
	if _, err := NewScheduler(SchedulerOptions{}); err == nil {
		t.Fatal("NewScheduler accepted no dependencies")
	}
}
