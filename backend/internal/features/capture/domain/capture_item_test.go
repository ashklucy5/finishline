package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func testCaptureTime() time.Time {
	return time.Date(
		2026,
		time.December,
		2,
		10,
		0,
		0,
		123_000_000,
		time.UTC,
	)
}

func newTestCaptureItem(t *testing.T) *CaptureItem {
	t.Helper()

	now := testCaptureTime()
	captureID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate capture ID: %v", err)
	}

	item, err := NewCaptureItem(
		captureID,
		CreateParams{
			RawText: "  finish the research paper  ",
			Source:  SourceManual,
		},
		now,
	)
	if err != nil {
		t.Fatalf("create capture item: %v", err)
	}

	return item
}

func TestNewCaptureItemPreservesRawTextAndDefaultsSource(t *testing.T) {
	now := testCaptureTime()
	captureID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	item, err := NewCaptureItem(
		captureID,
		CreateParams{
			RawText: "  original text\nwith spacing  ",
		},
		now,
	)
	if err != nil {
		t.Fatalf("create capture item: %v", err)
	}

	if got, want := item.RawText(), "  original text\nwith spacing  "; got != want {
		t.Fatalf("raw text = %q, want %q", got, want)
	}

	if item.Source() != SourceManual {
		t.Fatalf("source = %q, want %q", item.Source(), SourceManual)
	}

	if item.Status() != StatusInbox {
		t.Fatalf("status = %q, want %q", item.Status(), StatusInbox)
	}

	if item.ProcessedAt() != nil {
		t.Fatal("new inbox item must not have a processed timestamp")
	}
}

func TestNewCaptureItemRejectsInvalidInput(t *testing.T) {
	now := testCaptureTime()
	captureID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		id     id.UUID
		params CreateParams
		now    time.Time
		want   error
	}{
		{
			name:   "zero ID",
			params: CreateParams{RawText: "text"},
			now:    now,
			want:   ErrInvalidCaptureItemID,
		},
		{
			name:   "blank text",
			id:     captureID,
			params: CreateParams{RawText: " \n\t "},
			now:    now,
			want:   ErrCaptureTextRequired,
		},
		{
			name:   "invalid source",
			id:     captureID,
			params: CreateParams{RawText: "text", Source: Source("unknown")},
			now:    now,
			want:   ErrInvalidCaptureSource,
		},
		{
			name:   "zero timestamp",
			id:     captureID,
			params: CreateParams{RawText: "text"},
			want:   ErrInvalidCaptureTimestamp,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewCaptureItem(test.id, test.params, test.now)
			if !errors.Is(err, test.want) {
				t.Fatalf("got %v, want %v", err, test.want)
			}
		})
	}
}

func TestCaptureItemStatusTransitions(t *testing.T) {
	item := newTestCaptureItem(t)
	capturedAt := item.CapturedAt()

	processedAt := capturedAt.Add(time.Hour)
	if err := item.ChangeStatus(StatusProcessed, processedAt); err != nil {
		t.Fatalf("process item: %v", err)
	}

	if item.Status() != StatusProcessed {
		t.Fatalf("status = %q, want processed", item.Status())
	}

	if got := item.ProcessedAt(); got == nil || !got.Equal(processedAt) {
		t.Fatalf("processed timestamp = %v, want %v", got, processedAt)
	}

	archivedAt := processedAt.Add(time.Hour)
	if err := item.ChangeStatus(StatusArchived, archivedAt); err != nil {
		t.Fatalf("archive item: %v", err)
	}

	if item.Status() != StatusArchived {
		t.Fatalf("status = %q, want archived", item.Status())
	}

	if got := item.ProcessedAt(); got == nil || !got.Equal(processedAt) {
		t.Fatalf("archive must preserve processed timestamp; got %v", got)
	}

	if err := item.ChangeStatus(StatusInbox, archivedAt.Add(time.Hour)); !errors.Is(
		err,
		ErrInvalidCaptureTransition,
	) {
		t.Fatalf("got %v, want invalid transition", err)
	}
}

func TestCaptureItemArchiveFromInbox(t *testing.T) {
	item := newTestCaptureItem(t)

	if err := item.ChangeStatus(
		StatusArchived,
		item.CapturedAt().Add(time.Minute),
	); err != nil {
		t.Fatalf("archive inbox item: %v", err)
	}

	if item.ProcessedAt() != nil {
		t.Fatal("archiving an inbox item must not mark it processed")
	}
}

func TestCaptureItemUpdateTimestampIsMonotonicAtMillisecondPrecision(t *testing.T) {
	item := newTestCaptureItem(t)
	previous := item.UpdatedAt()

	if err := item.ChangeStatus(StatusProcessed, previous); err != nil {
		t.Fatalf("process item: %v", err)
	}

	if item.UpdatedAt().UnixMilli() <= previous.UnixMilli() {
		t.Fatalf(
			"updated timestamp did not advance: previous=%v updated=%v",
			previous,
			item.UpdatedAt(),
		)
	}
}

func TestReconstituteRejectsProcessedItemWithoutTimestamp(t *testing.T) {
	item := newTestCaptureItem(t)
	snapshot := item.Snapshot()
	snapshot.Status = StatusProcessed

	_, err := ReconstituteCaptureItem(snapshot)
	if !errors.Is(err, ErrInvalidCaptureTimestamp) {
		t.Fatalf("got %v, want invalid capture timestamp", err)
	}
}
