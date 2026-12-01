package application

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

type CreateLifeAreaCommand struct {
	Name        string
	Description string
	Color       string
	SortOrder   int64
}

type UpdateLifeAreaCommand struct {
	LifeAreaID       id.UUID
	ExpectedRevision int64

	Name        string
	Description string
	Color       string
	SortOrder   int64
}

type ArchiveLifeAreaCommand struct {
	LifeAreaID       id.UUID
	ExpectedRevision int64
}

type RestoreLifeAreaCommand struct {
	LifeAreaID       id.UUID
	ExpectedRevision int64
}

type ListLifeAreasQuery struct {
	IncludeArchived bool
	Limit           int
	Offset          int
}
