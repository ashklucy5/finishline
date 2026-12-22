package dispatcher

import (
	"context"

	"github.com/ashklucy5/finishline/backend/internal/app"
	"github.com/ashklucy5/finishline/backend/internal/bridge/protocol"
	"github.com/ashklucy5/finishline/backend/internal/features/tasks"
	"github.com/ashklucy5/finishline/backend/internal/shared/id"
)

type definitionCreateInput struct {
	TaskID      string `json:"task_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Position    int    `json:"position"`
}

type definitionUpdateInput struct {
	TaskID      string  `json:"task_id"`
	ItemID      string  `json:"item_id"`
	Revision    int64   `json:"revision"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Required    *bool   `json:"required"`
	Position    *int    `json:"position"`
}

type definitionResolveInput struct {
	TaskID   string `json:"task_id"`
	ItemID   string `json:"item_id"`
	Revision int64  `json:"revision"`
	Evidence string `json:"evidence"`
	Reason   string `json:"reason"`
}

type completeTaskInput struct {
	revisionInput
	Mode        tasks.TaskCompletionMode `json:"mode"`
	Explanation string                   `json:"explanation"`
	Confirmed   bool                     `json:"confirmed"`
}

func stringIDs(values []id.UUID) []string {
	result := make([]string, 0, len(values))

	for _, value := range values {
		result = append(result, value.String())
	}

	return result
}

func definitionOutput(
	item *tasks.DefinitionOfDoneItem,
) object {
	s := item.Snapshot()

	return object{
		"id":            s.ID.String(),
		"task_id":       s.TaskID.String(),
		"title":         s.Title,
		"description":   s.Description,
		"required":      s.Required,
		"position":      s.Position,
		"status":        s.Status,
		"evidence":      s.Evidence,
		"waiver_reason": s.WaiverReason,
		"created_at":    s.CreatedAt,
		"updated_at":    s.UpdatedAt,
		"completed_at":  s.CompletedAt,
		"waived_at":     s.WaivedAt,
		"revision":      s.Revision,
	}
}

func completionReviewOutput(
	r tasks.TaskCompletionReview,
) object {
	return object{
		"task_id":                      r.TaskID.String(),
		"total_items":                  r.TotalItems,
		"required_items":               r.RequiredItems,
		"completed_required_items":     r.CompletedRequiredItems,
		"outstanding_required_ids":     stringIDs(r.OutstandingRequiredIDs),
		"waived_required_ids":          stringIDs(r.WaivedRequiredIDs),
		"optional_outstanding_ids":     stringIDs(r.OptionalOutstandingIDs),
		"can_complete_normally":        r.CanCompleteNormally,
		"can_complete_with_exceptions": r.CanCompleteWithExceptions,
	}
}

func registerCompletion(
	handlers map[string]Handler,
	a *app.Application,
) {
	definition := a.TaskDefinitionOfDone()
	completion := a.TaskCompletion()

	if definition != nil {
		handlers["definition.list"] = typed(
			func(ctx context.Context, input identityInput) ([]object, error) {
				key, err := parseID(input.ID)
				if err != nil {
					return nil, err
				}

				items, err := definition.ListItems(ctx, key)
				if err != nil {
					return nil, err
				}

				return convertList(items, definitionOutput), nil
			},
		)

		handlers["definition.create"] = typed(
			func(ctx context.Context, input definitionCreateInput) (object, error) {
				key, err := parseID(input.TaskID)
				if err != nil {
					return nil, err
				}

				item, err := definition.CreateItem(
					ctx,
					tasks.CreateDefinitionItemCommand{
						TaskID:      key,
						Title:       input.Title,
						Description: input.Description,
						Required:    input.Required,
						Position:    input.Position,
					},
				)

				if err != nil {
					return nil, err
				}

				return definitionOutput(item), nil
			},
		)

		handlers["definition.update"] = typed(
			func(ctx context.Context, input definitionUpdateInput) (object, error) {
				taskID, err := parseID(input.TaskID)
				if err != nil {
					return nil, err
				}

				itemID, err := parseID(input.ItemID)
				if err != nil || input.Revision < 1 {
					return nil, errInvalidArgument
				}

				item, err := definition.UpdateItem(
					ctx,
					tasks.UpdateDefinitionItemCommand{
						TaskID:           taskID,
						ItemID:           itemID,
						ExpectedRevision: input.Revision,
						Title:            input.Title,
						Description:      input.Description,
						Required:         input.Required,
						Position:         input.Position,
					},
				)

				if err != nil {
					return nil, err
				}

				return definitionOutput(item), nil
			},
		)

		for _, action := range []string{
			"definition.complete",
			"definition.waive",
			"definition.reopen",
		} {
			handlers[action] = typed(
				func(ctx context.Context, input definitionResolveInput) (object, error) {
					taskID, err := parseID(input.TaskID)
					if err != nil {
						return nil, err
					}

					itemID, err := parseID(input.ItemID)
					if err != nil || input.Revision < 1 {
						return nil, errInvalidArgument
					}

					var item *tasks.DefinitionOfDoneItem

					switch action {
					case "definition.complete":
						item, err = definition.CompleteItem(
							ctx,
							tasks.CompleteDefinitionItemCommand{
								TaskID:           taskID,
								ItemID:           itemID,
								ExpectedRevision: input.Revision,
								Evidence:         input.Evidence,
							},
						)

					case "definition.waive":
						item, err = definition.WaiveItem(
							ctx,
							tasks.WaiveDefinitionItemCommand{
								TaskID:           taskID,
								ItemID:           itemID,
								ExpectedRevision: input.Revision,
								Reason:           input.Reason,
							},
						)

					case "definition.reopen":
						item, err = definition.ReopenItem(
							ctx,
							tasks.ReopenDefinitionItemCommand{
								TaskID:           taskID,
								ItemID:           itemID,
								ExpectedRevision: input.Revision,
							},
						)
					}

					if err != nil {
						return nil, err
					}

					return definitionOutput(item), nil
				},
			)
		}
	}

	if completion == nil {
		return
	}

	handlers["task.completion_review"] = typed(
		func(ctx context.Context, input identityInput) (object, error) {
			key, err := parseID(input.ID)
			if err != nil {
				return nil, err
			}

			review, err := completion.ReviewTaskCompletion(
				ctx,
				tasks.ReviewTaskCompletionQuery{
					TaskID: key,
				},
			)

			if err != nil {
				return nil, err
			}

			return completionReviewOutput(review), nil
		},
	)

	handlers["task.complete"] = typed(
		func(ctx context.Context, input completeTaskInput) (object, error) {
			if !input.Confirmed {
				return nil, bridgeFailure(
					protocol.CodeFailedPrecondition,
				)
			}

			key, err := validateRevision(input.revisionInput)
			if err != nil {
				return nil, err
			}

			result, err := completion.CompleteTask(
				ctx,
				tasks.CompleteTaskCommand{
					TaskID:           key,
					ExpectedRevision: input.Revision,
					Mode:             input.Mode,
					Explanation:      input.Explanation,
				},
			)

			if err != nil {
				return nil, err
			}

			decision := result.Decision.Snapshot()

			return object{
				"task":   taskOutput(result.Task),
				"review": completionReviewOutput(result.Review),
				"decision": object{
					"id":          decision.ID.String(),
					"task_id":     decision.TaskID.String(),
					"mode":        decision.Mode,
					"explanation": decision.Explanation,
					"decided_at":  decision.DecidedAt,
					"outstanding_required_ids": stringIDs(
						decision.OutstandingRequiredIDs,
					),
					"waived_required_ids": stringIDs(
						decision.WaivedRequiredIDs,
					),
					"optional_outstanding_ids": stringIDs(
						decision.OptionalOutstandingIDs,
					),
				},
			}, nil
		},
	)
}
