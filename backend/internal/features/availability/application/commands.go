package application

import (
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/availability/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type CreateAvailabilityRuleCommand struct {
	Weekday        time.Weekday
	StartTime      string
	EndTime        string
	TimeZone       string
	EffectiveFrom  string
	EffectiveUntil *string
}

type UpdateAvailabilityRuleCommand struct {
	RuleID           id.UUID
	ExpectedRevision int64
	Weekday          time.Weekday
	StartTime        string
	EndTime          string
	TimeZone         string
	EffectiveFrom    string
	EffectiveUntil   *string
}

type ArchiveAvailabilityRuleCommand struct {
	RuleID           id.UUID
	ExpectedRevision int64
}

type RestoreAvailabilityRuleCommand struct {
	RuleID           id.UUID
	ExpectedRevision int64
}

type ListAvailabilityRulesQuery struct {
	Weekday         *time.Weekday
	IncludeArchived bool
	Limit           int
	Offset          int
}

func (c CreateAvailabilityRuleCommand) Params() domain.AvailabilityRuleParams {
	return domain.AvailabilityRuleParams{
		Weekday:        c.Weekday,
		StartTime:      c.StartTime,
		EndTime:        c.EndTime,
		TimeZone:       c.TimeZone,
		EffectiveFrom:  c.EffectiveFrom,
		EffectiveUntil: c.EffectiveUntil,
	}
}

func (c UpdateAvailabilityRuleCommand) Params() domain.AvailabilityRuleParams {
	return domain.AvailabilityRuleParams{
		Weekday:        c.Weekday,
		StartTime:      c.StartTime,
		EndTime:        c.EndTime,
		TimeZone:       c.TimeZone,
		EffectiveFrom:  c.EffectiveFrom,
		EffectiveUntil: c.EffectiveUntil,
	}
}
