package ports

import (
	"context"
	"errors"

	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

var ErrLifeAreaNotFound = errors.New(
	"life area not found",
)

// LifeAreaReference contains only the information Goals
// needs to validate ownership.
type LifeAreaReference struct {
	ID       id.UUID
	Archived bool
}

// LifeAreaReader is the Goals-owned boundary for reading
// the owning Life Area.
type LifeAreaReader interface {
	FindLifeArea(
		ctx context.Context,
		areaID id.UUID,
	) (LifeAreaReference, error)
}
