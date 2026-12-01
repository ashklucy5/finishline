package application

import "errors"

var (
	ErrGoalLifeAreaNotFound = errors.New(
		"goal life area not found",
	)

	ErrGoalLifeAreaArchived = errors.New(
		"goal life area is archived",
	)

	ErrInvalidLifeAreaServiceResult = errors.New(
		"life area service returned an invalid result",
	)
)
