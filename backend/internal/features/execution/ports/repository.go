package ports

import (
	"context"
	"time"

	execution "github.com/ashklucy5/finishline/backend/internal/features/execution/domain"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type Repository interface {
	Analytics(context.Context, execution.AnalyticsQuery) (execution.AnalyticsSnapshot, error)

	CreateCommitment(context.Context, execution.CommitCommand) (execution.Commitment, error)
	GetCommitment(context.Context, id.UUID) (execution.Commitment, error)
	ListCommitments(context.Context, *id.UUID, int) ([]execution.Commitment, error)
	ActiveCommitments(context.Context, time.Time, time.Time) ([]execution.Commitment, error)
	ResolveCommitment(context.Context, execution.ResolveCommand) (execution.Commitment, error)
	PostponeCommitment(context.Context, execution.PostponeCommand) (execution.Commitment, error)
	ResolveExpiredCommitments(context.Context) (int, error)

	StartFocus(context.Context, execution.StartFocusCommand) (execution.FocusSession, error)
	GetFocus(context.Context, id.UUID) (execution.FocusSession, error)
	ListFocus(context.Context, *id.UUID, int) ([]execution.FocusSession, error)
	ChangeFocus(context.Context, execution.FocusCommand) (execution.FocusSession, error)
	RecoverExpiredFocus(context.Context) (int, error)
	ReviewFocus(context.Context, execution.ReviewCommand) (execution.SessionReview, error)
	ListReviews(context.Context, id.UUID) ([]execution.SessionReview, error)

	LatestCommitmentRemaining(context.Context, id.UUID, id.UUID) (*int, time.Time, error)
	CompletedEffort(context.Context) ([]execution.EffortObservation, error)

	AddAccountability(context.Context, execution.AccountabilityCommand) (execution.AccountabilityReview, error)
	Accountability(context.Context, id.UUID) (execution.AccountabilitySummary, error)

	AddReminderRules(context.Context, execution.ReminderRuleCommand) ([]execution.ReminderRule, error)
	ListRules(context.Context, *id.UUID, int) ([]execution.ReminderRule, error)
	SetRuleEnabled(context.Context, id.UUID, int64, bool) (execution.ReminderRule, error)
	ReconcileReminders(context.Context, string) (int, error)
	GetReminder(context.Context, id.UUID) (execution.Reminder, error)
	ListReminders(context.Context, *id.UUID, string, int) ([]execution.Reminder, error)
	ClaimReminders(context.Context, time.Time, int) ([]execution.Reminder, error)
	ChangeReminder(context.Context, execution.ReminderCommand) (execution.Reminder, error)
}
