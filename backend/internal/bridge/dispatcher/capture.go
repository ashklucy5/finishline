package dispatcher

import (
	"context"
	"time"

	"github.com/ashklucy5/finishline/backend/internal/features/capture"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type captureCreateInput struct {
	RawText string         `json:"raw_text"`
	Source  capture.Source `json:"source"`
}

type captureListInput struct {
	pageInput
	Status *capture.Status `json:"status"`
	Source *capture.Source `json:"source"`
}

type captureResult struct {
	ID          string         `json:"id"`
	RawText     string         `json:"raw_text"`
	Source      capture.Source `json:"source"`
	Status      capture.Status `json:"status"`
	CapturedAt  time.Time      `json:"captured_at"`
	ProcessedAt *time.Time     `json:"processed_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

func captureOutput(item *capture.CaptureItem) captureResult {
	snapshot := item.Snapshot()

	return captureResult{
		ID:          snapshot.ID.String(),
		RawText:     snapshot.RawText,
		Source:      snapshot.Source,
		Status:      snapshot.Status,
		CapturedAt:  snapshot.CapturedAt,
		ProcessedAt: snapshot.ProcessedAt,
		CreatedAt:   snapshot.CreatedAt,
		UpdatedAt:   snapshot.UpdatedAt,
	}
}

func registerCapture(
	handlers map[string]Handler,
	service capture.Service,
) {
	handlers["capture.create"] = typed(
		func(ctx context.Context, input captureCreateInput) (captureResult, error) {
			item, err := service.CreateCaptureItem(
				ctx,
				capture.CreateCaptureItemCommand{
					RawText: input.RawText,
					Source:  input.Source,
				},
			)

			if err != nil {
				return captureResult{}, err
			}

			return captureOutput(item), nil
		},
	)

	handlers["capture.get"] = entityHandler(
		service.GetCaptureItem,
		captureOutput,
	)

	handlers["capture.list"] = typed(
		func(ctx context.Context, input captureListInput) ([]captureResult, error) {
			limit, offset, err := input.bounds()
			if err != nil {
				return nil, err
			}

			items, err := service.ListCaptureItems(
				ctx,
				capture.ListCaptureItemsQuery{
					Status:          input.Status,
					Source:          input.Source,
					IncludeArchived: input.IncludeArchived,
					Limit:           limit,
					Offset:          offset,
				},
			)

			if err != nil {
				return nil, err
			}

			return convertList(items, captureOutput), nil
		},
	)

	handlers["capture.process"] = entityHandler(
		func(ctx context.Context, key id.UUID) (*capture.CaptureItem, error) {
			return service.ProcessCaptureItem(
				ctx,
				capture.CaptureItemIDQuery{
					CaptureItemID: key,
				},
			)
		},
		captureOutput,
	)

	handlers["capture.archive"] = entityHandler(
		func(ctx context.Context, key id.UUID) (*capture.CaptureItem, error) {
			return service.ArchiveCaptureItem(
				ctx,
				capture.CaptureItemIDQuery{
					CaptureItemID: key,
				},
			)
		},
		captureOutput,
	)
}
