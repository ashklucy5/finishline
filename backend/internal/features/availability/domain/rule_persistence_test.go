package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

func TestNewPersistedAvailabilityRuleStartsAtRevisionOne(t *testing.T) {
	now := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)

	ruleID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	rule, err := NewPersistedAvailabilityRule(ruleID, AvailabilityRuleParams{
		Weekday:       time.Monday,
		StartTime:     "09:00",
		EndTime:       "17:00",
		TimeZone:      "UTC",
		EffectiveFrom: "2026-12-01",
	}, now)
	if err != nil {
		t.Fatalf("NewPersistedAvailabilityRule: %v", err)
	}

	if rule.ID() != ruleID {
		t.Fatal("persisted rule ID mismatch")
	}
	if rule.Revision() != 1 {
		t.Fatalf("revision = %d, want 1", rule.Revision())
	}
	if !rule.CreatedAt().Equal(now) ||
		!rule.UpdatedAt().Equal(now) {
		t.Fatal("creation timestamps do not match supplied clock")
	}
}

func TestReconstituteAvailabilityRuleRejectsInvalidPersistenceMetadata(
	t *testing.T,
) {
	now := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)

	ruleID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	valid := Snapshot{
		ID:            ruleID,
		Weekday:       time.Monday,
		StartTime:     "09:00",
		EndTime:       "17:00",
		TimeZone:      "UTC",
		EffectiveFrom: "2026-12-01",
		CreatedAt:     now,
		UpdatedAt:     now,
		Revision:      1,
	}

	cases := []struct {
		name string
		edit func(*Snapshot)
		want error
	}{
		{
			name: "zero identifier",
			edit: func(s *Snapshot) {
				s.ID = id.UUID{}
			},
			want: ErrInvalidAvailabilityRuleID,
		},
		{
			name: "zero creation timestamp",
			edit: func(s *Snapshot) {
				s.CreatedAt = time.Time{}
			},
			want: ErrInvalidAvailabilityTimestamp,
		},
		{
			name: "updated before creation",
			edit: func(s *Snapshot) {
				s.UpdatedAt = now.Add(-time.Second)
			},
			want: ErrInvalidAvailabilityTimestamp,
		},
		{
			name: "zero revision",
			edit: func(s *Snapshot) {
				s.Revision = 0
			},
			want: ErrInvalidAvailabilityRevision,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			snapshot := valid
			test.edit(&snapshot)

			_, err := ReconstituteAvailabilityRule(snapshot)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestAvailabilityRuleArchiveAndRestoreAdvanceRevision(t *testing.T) {
	now := time.Date(2026, time.December, 8, 10, 0, 0, 0, time.UTC)

	ruleID, err := id.NewUUIDv7At(now)
	if err != nil {
		t.Fatal(err)
	}

	rule, err := NewPersistedAvailabilityRule(ruleID, AvailabilityRuleParams{
		Weekday:       time.Monday,
		StartTime:     "09:00",
		EndTime:       "17:00",
		TimeZone:      "UTC",
		EffectiveFrom: "2026-12-01",
	}, now)
	if err != nil {
		t.Fatal(err)
	}

	if err := rule.Archive(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if !rule.IsArchived() || rule.Revision() != 2 {
		t.Fatalf(
			"archived = %t, revision = %d",
			rule.IsArchived(),
			rule.Revision(),
		)
	}

	if err := rule.Restore(now.Add(2 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	if rule.IsArchived() || rule.Revision() != 3 {
		t.Fatalf(
			"archived = %t, revision = %d",
			rule.IsArchived(),
			rule.Revision(),
		)
	}
}
