package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func newCalendarBlockForTest(
	t *testing.T,
	params CreateParams,
	now time.Time,
) *CalendarBlock {
	t.Helper()

	blockID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatalf("generate calendar block ID: %v", err)
	}

	block, err := NewCalendarBlock(blockID, params, now)
	if err != nil {
		t.Fatalf("NewCalendarBlock: %v", err)
	}

	return block
}

func validCalendarBlockParams() CreateParams {
	return CreateParams{
		Title:       "Doctor appointment",
		Description: "Annual checkup",
		BlockType:   CalendarBlockTypeExternalCommitment,
		Source:      CalendarBlockSourceManual,
		StartAt:     time.Date(2026, time.December, 14, 9, 0, 0, 123456789, time.UTC),
		EndAt:       time.Date(2026, time.December, 14, 10, 0, 0, 987654321, time.UTC),
		TimeZone:    "Asia/Tokyo",
	}
}

func calendarBlockTestNow() time.Time {
	return time.Date(2026, time.December, 8, 10, 0, 0, 123456789, time.UTC)
}

func TestNewCalendarBlockNormalizesAndPreservesDetails(t *testing.T) {
	params := validCalendarBlockParams()
	params.Title = "  Doctor appointment  "
	params.Description = "  Annual checkup  "

	block := newCalendarBlockForTest(t, params, calendarBlockTestNow())

	if block.Title() != "Doctor appointment" {
		t.Fatalf("title = %q", block.Title())
	}
	if block.Description() != "Annual checkup" {
		t.Fatalf("description = %q", block.Description())
	}
	if block.BlockType() != CalendarBlockTypeExternalCommitment {
		t.Fatalf("block type = %q", block.BlockType())
	}
	if block.Source() != CalendarBlockSourceManual {
		t.Fatalf("source = %q", block.Source())
	}
	if block.TimeZone() != "Asia/Tokyo" {
		t.Fatalf("time zone = %q", block.TimeZone())
	}
	if block.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", block.Revision())
	}

	wantStart := time.UnixMilli(params.StartAt.UnixMilli()).UTC()
	wantEnd := time.UnixMilli(params.EndAt.UnixMilli()).UTC()
	if !block.StartAt().Equal(wantStart) {
		t.Fatalf("start = %s, want %s", block.StartAt(), wantStart)
	}
	if !block.EndAt().Equal(wantEnd) {
		t.Fatalf("end = %s, want %s", block.EndAt(), wantEnd)
	}
	if block.StartAt().Location() != time.UTC || block.EndAt().Location() != time.UTC {
		t.Fatal("calendar block instants must be normalized to UTC")
	}
}

func TestNewCalendarBlockAcceptsAllSupportedBlockTypes(t *testing.T) {
	types := []CalendarBlockType{
		CalendarBlockTypeExternalCommitment,
		CalendarBlockTypeProtectedTime,
		CalendarBlockTypeBreak,
		CalendarBlockTypeUnavailable,
	}

	for _, blockType := range types {
		t.Run(string(blockType), func(t *testing.T) {
			params := validCalendarBlockParams()
			params.BlockType = blockType
			newCalendarBlockForTest(t, params, calendarBlockTestNow())
		})
	}
}

func TestNewCalendarBlockAcceptsSupportedSources(t *testing.T) {
	for _, source := range []CalendarBlockSource{
		CalendarBlockSourceManual,
		CalendarBlockSourceSystem,
	} {
		t.Run(string(source), func(t *testing.T) {
			params := validCalendarBlockParams()
			params.Source = source
			newCalendarBlockForTest(t, params, calendarBlockTestNow())
		})
	}
}

func TestNewCalendarBlockRejectsInvalidDetails(t *testing.T) {
	cases := []struct {
		name string
		edit func(*CreateParams)
		want error
	}{
		{
			name: "empty title",
			edit: func(p *CreateParams) { p.Title = "  " },
			want: ErrCalendarBlockTitleRequired,
		},
		{
			name: "invalid type",
			edit: func(p *CreateParams) { p.BlockType = "meeting" },
			want: ErrInvalidCalendarBlockType,
		},
		{
			name: "invalid source",
			edit: func(p *CreateParams) { p.Source = "google_calendar" },
			want: ErrInvalidCalendarBlockSource,
		},
		{
			name: "zero start",
			edit: func(p *CreateParams) { p.StartAt = time.Time{} },
			want: ErrInvalidCalendarBlockWindow,
		},
		{
			name: "zero end",
			edit: func(p *CreateParams) { p.EndAt = time.Time{} },
			want: ErrInvalidCalendarBlockWindow,
		},
		{
			name: "equal endpoints",
			edit: func(p *CreateParams) { p.EndAt = p.StartAt },
			want: ErrInvalidCalendarBlockWindow,
		},
		{
			name: "reversed interval",
			edit: func(p *CreateParams) { p.StartAt, p.EndAt = p.EndAt, p.StartAt },
			want: ErrInvalidCalendarBlockWindow,
		},
		{
			name: "empty time zone",
			edit: func(p *CreateParams) { p.TimeZone = " " },
			want: ErrInvalidCalendarBlockTimeZone,
		},
		{
			name: "machine local time zone",
			edit: func(p *CreateParams) { p.TimeZone = "Local" },
			want: ErrInvalidCalendarBlockTimeZone,
		},
		{
			name: "unknown time zone",
			edit: func(p *CreateParams) { p.TimeZone = "Mars/Olympus_Mons" },
			want: ErrInvalidCalendarBlockTimeZone,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			params := validCalendarBlockParams()
			test.edit(&params)

			blockID, err := id.NewUUIDv7At(calendarBlockTestNow())
			if err != nil {
				t.Fatal(err)
			}

			_, err = NewCalendarBlock(blockID, params, calendarBlockTestNow())
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestNewCalendarBlockRejectsInvalidIdentityAndTimestamp(t *testing.T) {
	params := validCalendarBlockParams()

	if _, err := NewCalendarBlock(id.UUID{}, params, calendarBlockTestNow()); !errors.Is(
		err,
		ErrInvalidCalendarBlockID,
	) {
		t.Fatalf("zero ID error = %v", err)
	}

	blockID, err := id.NewUUIDv7At(calendarBlockTestNow())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewCalendarBlock(blockID, params, time.Time{}); !errors.Is(
		err,
		ErrInvalidCalendarBlockTimestamp,
	) {
		t.Fatalf("zero timestamp error = %v", err)
	}
}

func TestCalendarBlockUpdateNoOpAndRevision(t *testing.T) {
	now := calendarBlockTestNow()
	params := validCalendarBlockParams()
	block := newCalendarBlockForTest(t, params, now)

	noOp := UpdateParams(params)
	if err := block.UpdateDetails(noOp, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if block.Revision() != 1 {
		t.Fatalf("no-op update revision = %d, want 1", block.Revision())
	}

	updated := UpdateParams(params)
	updated.Title = "  Personal appointment  "
	updated.StartAt = params.StartAt.Add(30 * time.Minute)
	updated.EndAt = params.EndAt.Add(30 * time.Minute)

	if err := block.UpdateDetails(updated, now.Add(time.Minute)); err != nil {
		t.Fatalf("UpdateDetails: %v", err)
	}
	if block.Title() != "Personal appointment" {
		t.Fatalf("updated title = %q", block.Title())
	}
	if block.Revision() != 2 {
		t.Fatalf("revision = %d, want 2", block.Revision())
	}
	if !block.UpdatedAt().Equal(normalizeTimestamp(now.Add(time.Minute))) {
		t.Fatalf("updated timestamp = %s", block.UpdatedAt())
	}
}

func TestCalendarBlockArchiveAndRestore(t *testing.T) {
	now := calendarBlockTestNow()
	block := newCalendarBlockForTest(t, validCalendarBlockParams(), now)

	if err := block.Archive(now.Add(time.Minute)); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	if !block.IsArchived() || block.Revision() != 2 {
		t.Fatalf("archive state = %t revision = %d", block.IsArchived(), block.Revision())
	}

	if err := block.Archive(now.Add(2 * time.Minute)); err != nil {
		t.Fatalf("repeated Archive: %v", err)
	}
	if block.Revision() != 2 {
		t.Fatalf("repeated archive revision = %d, want 2", block.Revision())
	}

	if err := block.UpdateDetails(UpdateParams(validCalendarBlockParams()), now.Add(3*time.Minute)); !errors.Is(
		err,
		ErrCalendarBlockArchived,
	) {
		t.Fatalf("archived update error = %v", err)
	}

	if err := block.Restore(now.Add(4 * time.Minute)); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if block.IsArchived() || block.Revision() != 3 {
		t.Fatalf("restore state = %t revision = %d", block.IsArchived(), block.Revision())
	}

	if err := block.Restore(now.Add(5 * time.Minute)); !errors.Is(
		err,
		ErrCalendarBlockNotArchived,
	) {
		t.Fatalf("repeated restore error = %v", err)
	}
}

func TestReconstituteCalendarBlockValidatesPersistenceState(t *testing.T) {
	now := calendarBlockTestNow()
	block := newCalendarBlockForTest(t, validCalendarBlockParams(), now)
	valid := block.Snapshot()

	cases := []struct {
		name string
		edit func(*Snapshot)
		want error
	}{
		{
			name: "zero ID",
			edit: func(s *Snapshot) { s.ID = id.UUID{} },
			want: ErrInvalidCalendarBlockID,
		},
		{
			name: "zero revision",
			edit: func(s *Snapshot) { s.Revision = 0 },
			want: ErrInvalidCalendarBlockRevision,
		},
		{
			name: "zero creation timestamp",
			edit: func(s *Snapshot) { s.CreatedAt = time.Time{} },
			want: ErrInvalidCalendarBlockTimestamp,
		},
		{
			name: "updated before created",
			edit: func(s *Snapshot) { s.UpdatedAt = s.CreatedAt.Add(-time.Millisecond) },
			want: ErrInvalidCalendarBlockTimestamp,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			snapshot := valid
			test.edit(&snapshot)
			_, err := ReconstituteCalendarBlock(snapshot)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestCalendarBlockSnapshotDoesNotExposeDeletedAtPointer(t *testing.T) {
	now := calendarBlockTestNow()
	block := newCalendarBlockForTest(t, validCalendarBlockParams(), now)

	if err := block.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	snapshot := block.Snapshot()
	if snapshot.DeletedAt == nil {
		t.Fatal("archived snapshot must contain deleted timestamp")
	}

	*snapshot.DeletedAt = snapshot.DeletedAt.Add(time.Hour)

	if !block.DeletedAt().Equal(block.UpdatedAt()) {
		t.Fatal("snapshot mutation changed aggregate deleted timestamp")
	}
}

func TestCalendarBlockIntervalsUseHalfOpenSemantics(t *testing.T) {
	base := time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)

	cases := []struct {
		name string
		a0   time.Time
		a1   time.Time
		b0   time.Time
		b1   time.Time
		want bool
	}{
		{
			name: "adjacent intervals",
			a0:   base, a1: base.Add(time.Hour),
			b0: base.Add(time.Hour), b1: base.Add(2 * time.Hour),
			want: false,
		},
		{
			name: "partial overlap",
			a0:   base, a1: base.Add(time.Hour),
			b0: base.Add(30 * time.Minute), b1: base.Add(90 * time.Minute),
			want: true,
		},
		{
			name: "nested interval",
			a0:   base, a1: base.Add(2 * time.Hour),
			b0: base.Add(30 * time.Minute), b1: base.Add(time.Hour),
			want: true,
		},
		{
			name: "disjoint intervals",
			a0:   base, a1: base.Add(time.Hour),
			b0: base.Add(2 * time.Hour), b1: base.Add(3 * time.Hour),
			want: false,
		},
		{
			name: "invalid interval",
			a0:   base, a1: base,
			b0: base, b1: base.Add(time.Hour),
			want: false,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := IntervalsOverlap(test.a0, test.a1, test.b0, test.b1); got != test.want {
				t.Fatalf("IntervalsOverlap = %t, want %t", got, test.want)
			}
		})
	}
}

func TestArchivedCalendarBlockDoesNotOverlap(t *testing.T) {
	now := calendarBlockTestNow()
	block := newCalendarBlockForTest(t, validCalendarBlockParams(), now)

	if err := block.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}

	if block.OverlapsInterval(block.StartAt(), block.EndAt()) {
		t.Fatal("archived block must not block scheduling")
	}
}

func TestCalendarBlockDuration(t *testing.T) {
	block := newCalendarBlockForTest(t, validCalendarBlockParams(), calendarBlockTestNow())
	want := block.EndAt().Sub(block.StartAt())

	if got := block.Duration(); got != want {
		t.Fatalf("Duration = %s, want %s", got, want)
	}
}
