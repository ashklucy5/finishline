package bootstrap

import (
	"context"
	"errors"
	"fmt"

	goalsports "github.com/ashklucy5/finishline/backend/internal/features/goals/ports"
	lifeareasmodule "github.com/ashklucy5/finishline/backend/internal/features/lifeareas"
	lifeareasports "github.com/ashklucy5/finishline/backend/internal/features/lifeareas/ports"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type lifeAreaReaderAdapter struct {
	service lifeareasmodule.Service
}

func (a lifeAreaReaderAdapter) FindLifeArea(
	ctx context.Context,
	areaID id.UUID,
) (goalsports.LifeAreaReference, error) {
	if a.service == nil {
		return goalsports.LifeAreaReference{},
			errors.New("life areas service is required")
	}

	area, err := a.service.GetLifeArea(
		ctx,
		areaID,
	)

	if errors.Is(err, lifeareasports.ErrLifeAreaNotFound) {
		return goalsports.LifeAreaReference{},
			goalsports.ErrLifeAreaNotFound
	}

	if err != nil {
		return goalsports.LifeAreaReference{},
			fmt.Errorf("read life area: %w", err)
	}

	if area == nil {
		return goalsports.LifeAreaReference{},
			errors.New("life areas service returned nil area")
	}

	return goalsports.LifeAreaReference{
		ID:       area.ID(),
		Archived: area.IsArchived(),
	}, nil
}

var _ goalsports.LifeAreaReader = lifeAreaReaderAdapter{}
