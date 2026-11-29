package reports

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/TamasGorgics/recon-agent/internal/clock"
)

// Schedule time: the daily report runs at 02:30 UTC, after the 02:00 UTC
// integrity job. No configuration key is added; operations can revisit the
// constant only with a measured need.
const (
	ScheduleHourUTC   = 2
	ScheduleMinuteUTC = 30
	// schedulerRetryDelay bounds the catch-up retry after an operational error.
	schedulerRetryDelay = 30 * time.Second
)

// Sleeper is the context-aware wait between schedule ticks.
type Sleeper interface {
	Sleep(ctx context.Context, d time.Duration) error
}

// TimerSleeper is the production interruptible wait.
type TimerSleeper struct{}

// Sleep waits for d or until ctx is canceled.
func (TimerSleeper) Sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// SchedulerOptions wires the report scheduler. Source and Enqueue are
// required; Clock defaults to clock.Real, Sleeper to TimerSleeper, and Logger
// to slog.Default.
type SchedulerOptions struct {
	// Source reads the report snapshot used to build the bounded payload.
	Source Source
	// Enqueue writes one report.daily outbox row in a short write transaction
	// and returns false when the idempotency key already exists.
	Enqueue func(ctx context.Context, topic string, payload []byte, idemKey string) (bool, error)
	// Clock supplies UTC due-date logic.
	Clock clock.Clock
	// Sleeper waits between ticks. Nil means TimerSleeper.
	Sleeper Sleeper
	// Logger receives bounded scheduler diagnostics.
	Logger *slog.Logger
}

// Scheduler builds the D-1 report at 02:30 UTC and enqueues a bounded Slack
// summary. It never backfills more than the single current due date.
type Scheduler struct {
	source  Source
	enqueue func(ctx context.Context, topic string, payload []byte, idemKey string) (bool, error)
	clock   clock.Clock
	sleeper Sleeper
	logger  *slog.Logger
}

// NewScheduler validates the dependency set and applies defaults.
func NewScheduler(opts SchedulerOptions) (*Scheduler, error) {
	if opts.Source == nil {
		return nil, fmt.Errorf("%w: scheduler source is required", ErrInvalidReport)
	}
	if opts.Enqueue == nil {
		return nil, fmt.Errorf("%w: scheduler enqueue function is required", ErrInvalidReport)
	}
	clk := opts.Clock
	if clk == nil {
		clk = clock.Real{}
	}
	sleeper := opts.Sleeper
	if sleeper == nil {
		sleeper = TimerSleeper{}
	}
	logger := opts.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Scheduler{
		source:  opts.Source,
		enqueue: opts.Enqueue,
		clock:   clk,
		sleeper: sleeper,
		logger:  logger,
	}, nil
}

// DueBusinessDate returns the business date of the most recent scheduled tick.
// Before today's 02:30 UTC tick the latest report covers today-2; at or after
// it, the latest report covers today-1. Only one due date is ever computed, so
// a restart cannot backfill many days.
func DueBusinessDate(now time.Time) Date {
	utc := now.UTC()
	today := NewDate(utc)
	tick := time.Date(today.Year(), today.Month(), today.Day(),
		ScheduleHourUTC, ScheduleMinuteUTC, 0, 0, time.UTC)
	if utc.Before(tick) {
		return today.AddDays(-2)
	}
	return today.AddDays(-1)
}

// NextRunAt returns the next 02:30 UTC instant strictly after now.
func NextRunAt(now time.Time) time.Time {
	utc := now.UTC()
	today := NewDate(utc)
	tick := time.Date(today.Year(), today.Month(), today.Day(),
		ScheduleHourUTC, ScheduleMinuteUTC, 0, 0, time.UTC)
	if utc.Before(tick) {
		return tick
	}
	return tick.AddDate(0, 0, 1)
}

// RunOnce builds and enqueues the current due report. The returned bool is
// true only when a new outbox row was inserted; the unique idempotency key
// makes a repeated call a no-op.
func (s *Scheduler) RunOnce(ctx context.Context) (bool, error) {
	now := s.clock.Now().UTC()
	businessDate := DueBusinessDate(now)
	integrityDate := businessDate.AddDays(1)

	report, err := Build(ctx, s.source, BuildOptions{
		BusinessDate:  businessDate,
		IntegrityDate: integrityDate,
		Clock:         s.clock,
	})
	if err != nil {
		return false, fmt.Errorf("reports: scheduled build: %w", err)
	}
	payload, err := json.Marshal(NewDailyReportPayload(report))
	if err != nil {
		return false, fmt.Errorf("reports: encode scheduled payload: %w", err)
	}
	inserted, err := s.enqueue(ctx, TopicDailyReport, payload,
		TopicDailyReport+":"+businessDate.String())
	if err != nil {
		return false, fmt.Errorf("reports: enqueue scheduled report: %w", err)
	}
	if inserted {
		s.logger.Info("reports: enqueued daily report",
			"date", businessDate.String(),
			"integrity_date", integrityDate.String())
	}
	return inserted, nil
}

// Run catches up the single current due date and then enqueues at each 02:30
// UTC tick until the context is canceled. Operational failures are retried
// after schedulerRetryDelay rather than stopping the host worker.
func (s *Scheduler) Run(ctx context.Context) error {
	if err := s.runDue(ctx); err != nil {
		return err
	}
	for {
		now := s.clock.Now().UTC()
		if err := s.sleeper.Sleep(ctx, NextRunAt(now).Sub(now)); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if err := s.runDue(ctx); err != nil {
			return err
		}
	}
}

// runDue makes one due attempt, retrying operational failures with a bounded
// delay until the attempt succeeds or the context ends.
func (s *Scheduler) runDue(ctx context.Context) error {
	for {
		_, err := s.RunOnce(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return nil
		}
		s.logger.Error("reports: scheduled report failed; retrying", "error", err)
		if sleepErr := s.sleeper.Sleep(ctx, schedulerRetryDelay); sleepErr != nil {
			if ctx.Err() != nil {
				return nil
			}
			return sleepErr
		}
	}
}
