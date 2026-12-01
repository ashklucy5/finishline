package clock

import (
	"testing"
	"time"
)

func TestSystemClockReturnsUTC(t *testing.T) {
	before := time.Now().UTC()

	got := SystemClock{}.Now()

	after := time.Now().UTC()

	if got.IsZero() {
		t.Fatal("SystemClock returned zero time")
	}

	if got.Location() != time.UTC {
		t.Fatalf(
			"location = %v, want UTC",
			got.Location(),
		)
	}

	if got.Before(before) || got.After(after) {
		t.Fatalf(
			"clock time %v outside call interval",
			got,
		)
	}
}

func TestClockInterfaceAcceptsDeterministicImplementation(
	t *testing.T,
) {
	fixed := time.Date(
		2026,
		time.November,
		30,
		12,
		0,
		0,
		0,
		time.UTC,
	)

	clock := fixedClock{
		value: fixed,
	}

	var _ Clock = clock

	if got := clock.Now(); !got.Equal(fixed) {
		t.Fatalf(
			"clock.Now() = %v, want %v",
			got,
			fixed,
		)
	}
}

type fixedClock struct {
	value time.Time
}

func (c fixedClock) Now() time.Time {
	return c.value
}
