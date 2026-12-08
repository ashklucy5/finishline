package app

import (
	"context"
	"errors"
	"testing"
)

type recurrenceSchedulerTestDouble struct {
	generated int
	err       error
}

func (s recurrenceSchedulerTestDouble) Run(context.Context) error {
	return nil
}

func (s recurrenceSchedulerTestDouble) RunDueOnce(context.Context) (int, error) {
	return s.generated, s.err
}

func TestRunRecurrenceOnceReturnsGeneratedCount(t *testing.T) {
	application := &Application{
		recurrenceScheduler: recurrenceSchedulerTestDouble{
			generated: 3,
		},
	}

	generated, err := application.RunRecurrenceOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if generated != 3 {
		t.Fatalf("generated = %d, want 3", generated)
	}
}

func TestRunRecurrenceOnceRejectsClosedApplication(t *testing.T) {
	application := &Application{
		recurrenceScheduler: recurrenceSchedulerTestDouble{},
		backgroundClosed:    true,
	}

	if _, err := application.RunRecurrenceOnce(context.Background()); err == nil {
		t.Fatal("expected closed application error")
	}
}

func TestRunRecurrenceOncePropagatesSchedulerFailure(t *testing.T) {
	wantErr := errors.New("test scheduling failure")
	application := &Application{
		recurrenceScheduler: recurrenceSchedulerTestDouble{
			err: wantErr,
		},
	}

	if _, err := application.RunRecurrenceOnce(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}
