package capture

import (
	"context"

	captureapp "github.com/ashklucy5/finishline/backend/internal/features/capture/application"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/domain"
	"github.com/ashklucy5/finishline/backend/internal/features/capture/ports"
	sharedclock "github.com/ashklucy5/finishline/backend/internal/shared/clock"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

// Public domain types.
type CaptureItem = domain.CaptureItem
type Source = domain.Source
type Status = domain.Status

// Capture source constants.
const (
	SourceManual    = domain.SourceManual
	SourceVoice     = domain.SourceVoice
	SourceFile      = domain.SourceFile
	SourceLink      = domain.SourceLink
	SourceQuickTask = domain.SourceQuickTask
)

// Capture status constants.
const (
	StatusInbox     = domain.StatusInbox
	StatusProcessed = domain.StatusProcessed
	StatusArchived  = domain.StatusArchived
)

// Public application commands and queries.
type CreateCaptureItemCommand = captureapp.CreateCaptureItemCommand
type ListCaptureItemsQuery = captureapp.ListCaptureItemsQuery
type CaptureItemIDQuery = captureapp.CaptureItemIDQuery

// Service defines the public application contract.
type Service interface {
	CreateCaptureItem(
		ctx context.Context,
		command CreateCaptureItemCommand,
	) (*CaptureItem, error)

	GetCaptureItem(
		ctx context.Context,
		captureID id.UUID,
	) (*CaptureItem, error)

	ListCaptureItems(
		ctx context.Context,
		query ListCaptureItemsQuery,
	) ([]*CaptureItem, error)

	ProcessCaptureItem(
		ctx context.Context,
		query CaptureItemIDQuery,
	) (*CaptureItem, error)

	ArchiveCaptureItem(
		ctx context.Context,
		query CaptureItemIDQuery,
	) (*CaptureItem, error)
}

type Module struct {
	service Service
}

var _ Service = (*captureapp.Service)(nil)

func NewModule(
	repository ports.Repository,
	clock sharedclock.Clock,
) (*Module, error) {
	service, err := captureapp.NewService(repository, clock)
	if err != nil {
		return nil, err
	}

	return &Module{service: service}, nil
}

func (m *Module) Service() Service {
	if m == nil {
		return nil
	}

	return m.service
}
