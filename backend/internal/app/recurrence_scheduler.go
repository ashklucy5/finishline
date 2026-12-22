package app

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const backgroundServiceShutdownTimeout = 10 * time.Second

type RecurrenceScheduler interface {
	Run(context.Context) error
	RunDueOnce(context.Context) (int, error)
}

func (a *Application) SetRecurrenceScheduler(
	scheduler RecurrenceScheduler,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if scheduler == nil {
		return errors.New("recurrence scheduler is required")
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	if a.backgroundClosed {
		return errors.New("application is already closing")
	}
	if a.recurrenceService == nil {
		return errors.New("recurrence service is required")
	}
	if a.recurrenceScheduler != nil {
		return errors.New("recurrence scheduler is already registered")
	}
	if a.backgroundStarted {
		return errors.New("background services have already started")
	}

	a.recurrenceScheduler = scheduler
	return nil
}

// RunRecurrenceOnce executes one bounded recurrence scheduling cycle.
// Android WorkManager uses this entry point instead of keeping a Go
// scheduler goroutine alive for the entire worker lifetime.
func (a *Application) RunRecurrenceOnce(ctx context.Context) (int, error) {
	if a == nil {
		return 0, errors.New("application is required")
	}
	if ctx == nil {
		return 0, errors.New("recurrence scheduling context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	a.backgroundMu.Lock()
	scheduler := a.recurrenceScheduler
	closed := a.backgroundClosed
	a.backgroundMu.Unlock()

	if closed {
		return 0, errors.New("application is already closing")
	}
	if scheduler == nil {
		return 0, errors.New("recurrence scheduler is not configured")
	}

	return scheduler.RunDueOnce(ctx)
}

func (a *Application) StartBackgroundServices(
	ctx context.Context,
) error {
	if a == nil {
		return errors.New("application is required")
	}
	if ctx == nil {
		return errors.New("background service context cannot be nil")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	a.backgroundMu.Lock()
	defer a.backgroundMu.Unlock()

	if a.backgroundClosed {
		return errors.New("application is already closing")
	}

	if a.backgroundStarted || a.recurrenceScheduler == nil {
		return nil
	}

	serviceCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)

	a.backgroundCancel = cancel
	a.backgroundDone = done
	a.backgroundStarted = true

	go func() {
		aiDone := make(chan struct{})
		go func() {
			defer close(aiDone)
			a.runDurableObjectiveDaily(serviceCtx)
		}()
		executionDone := make(chan struct{})
		go func() {
			defer close(executionDone)
			a.runExecution(serviceCtx)
		}()
		jobsDone := make(chan struct{})

		go func() {
			defer close(jobsDone)
			a.runLocalJobs(serviceCtx)
		}()

		backupDone := make(chan struct{})

		go func() {
			defer close(backupDone)

			a.runAutomaticBackups(serviceCtx)
		}()

		err := a.recurrenceScheduler.Run(serviceCtx)

		cancel()

		<-aiDone
		<-executionDone
		<-backupDone
		<-jobsDone
		done <- err
		close(done)
	}()

	return nil
}

func (a *Application) stopBackgroundServices() error {
	if a == nil {
		return nil
	}

	a.backgroundMu.Lock()
	a.backgroundClosed = true

	if !a.backgroundStarted {
		a.backgroundMu.Unlock()
		return nil
	}

	cancel := a.backgroundCancel
	done := a.backgroundDone

	a.backgroundMu.Unlock()

	if cancel != nil {
		cancel()
	}

	if done == nil {
		return nil
	}

	timer := time.NewTimer(backgroundServiceShutdownTimeout)
	defer timer.Stop()

	select {
	case err, ok := <-done:
		if !ok || err == nil || errors.Is(err, context.Canceled) {
			return nil
		}
		return fmt.Errorf("background service shutdown: %w", err)

	case <-timer.C:
		return errors.New(
			"background services did not stop within shutdown timeout",
		)
	}
}
