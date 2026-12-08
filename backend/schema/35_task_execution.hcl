
# ============================================================
# FINISHLINE - TASK EXECUTION RELATIONSHIPS
# DEFINITION OF DONE AND COMPLETION HISTORY
# ============================================================

# ------------------------------------------------------------
# Direct Task-Goal associations
# ------------------------------------------------------------

table "task_goal_links" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "goal_id" {
    type = blob
    null = false
  }

  primary_key {
    columns = [
      column.task_id,
      column.goal_id
    ]
  }

  foreign_key "fk_task_goal_links_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_task_goal_links_goal" {
    columns = [column.goal_id]
    ref_columns = [table.goals.column.id]
    on_delete = RESTRICT
  }

  index "idx_task_goal_links_goal" {
    columns = [column.goal_id]
  }

  check "ck_task_goal_links_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_task_goal_links_goal_id" {
    expr = "typeof(goal_id) = 'blob' AND length(goal_id) = 16"
  }
}

# ------------------------------------------------------------
# Task-Deliverable associations
# ------------------------------------------------------------

table "task_deliverable_links" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "deliverable_id" {
    type = blob
    null = false
  }

  column "role" {
    type = text
    null = false
    default = "required"
  }

  primary_key {
    columns = [
      column.task_id,
      column.deliverable_id
    ]
  }

  foreign_key "fk_task_deliverable_links_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_task_deliverable_links_deliverable" {
    columns = [column.deliverable_id]
    ref_columns = [table.deliverables.column.id]
    on_delete = RESTRICT
  }

  index "idx_task_deliverable_links_deliverable" {
    columns = [column.deliverable_id]
  }

  check "ck_task_deliverable_links_role" {
    expr = "role IN ('required', 'supporting')"
  }
}

# ------------------------------------------------------------
# Definition of Done checklist
# ------------------------------------------------------------

table "task_definition_items" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "title" {
    type = text
    null = false
  }

  column "description" {
    type = text
    null = false
    default = ""
  }

  column "required" {
    type = integer
    null = false
    default = 1
  }

  column "position" {
    type = integer
    null = false
    default = 0
  }

  column "status" {
    type = text
    null = false
    default = "open"
  }

  column "evidence" {
    type = text
    null = false
    default = ""
  }

  column "waiver_reason" {
    type = text
    null = false
    default = ""
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "completed_at_ms" {
    type = integer
    null = true
  }

  column "waived_at_ms" {
    type = integer
    null = true
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_task_definition_items_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "idx_task_definition_items_task_position" {
    columns = [
      column.task_id,
      column.position,
      column.created_at_ms
    ]
  }

  check "ck_task_definition_items_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_task_definition_items_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_task_definition_items_required" {
    expr = "required IN (0, 1)"
  }

  check "ck_task_definition_items_position" {
    expr = "position >= 0"
  }

  check "ck_task_definition_items_status" {
    expr = "status IN ('open', 'completed', 'waived')"
  }

  check "ck_task_definition_items_state" {
    expr = "((status = 'open' AND completed_at_ms IS NULL AND waived_at_ms IS NULL AND evidence = '' AND waiver_reason = '') OR (status = 'completed' AND completed_at_ms IS NOT NULL AND waived_at_ms IS NULL AND waiver_reason = '') OR (status = 'waived' AND completed_at_ms IS NULL AND waived_at_ms IS NOT NULL AND length(trim(waiver_reason)) > 0))"
  }

  check "ck_task_definition_items_timestamps" {
    expr = "updated_at_ms >= created_at_ms AND (completed_at_ms IS NULL OR (completed_at_ms >= created_at_ms AND completed_at_ms <= updated_at_ms)) AND (waived_at_ms IS NULL OR (waived_at_ms >= created_at_ms AND waived_at_ms <= updated_at_ms))"
  }

  check "ck_task_definition_items_revision" {
    expr = "revision > 0"
  }
}

# ------------------------------------------------------------
# Immutable Task completion decisions
# ------------------------------------------------------------

table "task_completion_decisions" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "mode" {
    type = text
    null = false
  }

  column "explanation" {
    type = text
    null = false
    default = ""
  }

  column "decided_at_ms" {
    type = integer
    null = false
  }

  # Revision of the Task after the completion transition.
  column "task_revision" {
    type = integer
    null = false
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_task_completion_decisions_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "idx_task_completion_decisions_task" {
    columns = [
      column.task_id,
      column.decided_at_ms
    ]
  }

  check "ck_task_completion_decisions_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_task_completion_decisions_mode" {
    expr = "mode IN ('normal', 'with_exceptions')"
  }

  check "ck_task_completion_decisions_exception" {
    expr = "mode <> 'with_exceptions' OR length(trim(explanation)) > 0"
  }

  check "ck_task_completion_decisions_revision" {
    expr = "task_revision >= 2"
  }
}

# ------------------------------------------------------------
# Immutable checklist snapshot for each completion decision
# ------------------------------------------------------------

table "task_completion_decision_items" {
  schema = schema.main

  column "decision_id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "item_id" {
    type = blob
    null = false
  }

  column "item_revision" {
    type = integer
    null = false
  }

  # not_outstanding, outstanding_required,
  # waived_required, optional_outstanding
  column "disposition" {
    type = text
    null = false
    default = "not_outstanding"
  }

  primary_key {
    columns = [
      column.decision_id,
      column.item_id
    ]
  }

  foreign_key "fk_completion_decision_items_decision" {
    columns = [column.decision_id]
    ref_columns = [table.task_completion_decisions.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_completion_decision_items_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_completion_decision_items_item" {
    columns = [column.item_id]
    ref_columns = [table.task_definition_items.column.id]
    on_delete = RESTRICT
  }

  index "idx_completion_decision_items_item" {
    columns = [column.item_id]
  }

  check "ck_completion_decision_items_revision" {
    expr = "item_revision > 0"
  }

  check "ck_completion_decision_items_disposition" {
    expr = "disposition IN ('not_outstanding', 'outstanding_required', 'waived_required', 'optional_outstanding')"
  }
}
