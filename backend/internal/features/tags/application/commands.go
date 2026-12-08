package application

import "github.com/ashklucy5/finishline/backend/internal/shared/id"

type CreateTagCommand struct {
	Name  string
	Color string
}

type LinkTaskTagCommand struct {
	TaskID id.UUID
	TagID  id.UUID
}

type UnlinkTaskTagCommand struct {
	TaskID id.UUID
	TagID  id.UUID
}
