
# ============================================================
# FINISHLINE - TASKS AND DEPENDENCIES
# ============================================================

table "tasks" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "project_id" {
    type = blob
    null = true
  }

  column "life_area_id" {
    type = blob
    null = true
  }

  column "milestone_id" {
    type = blob
    null = true
  }

  column "parent_task_id" {
    type = blob
    null = true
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

  column "task_type" {
    type = text
    null = false
    default = "task"
  }

  column "status" {
    type = text
    null = false
    default = "ready"
  }

  column "priority" {
    type = integer
    null = false
    default = 3
  }

  # Existing estimate_minutes is retained as the likely estimate.
  column "estimate_minutes" {
    type = integer
    null = true
  }

  column "estimate_min_minutes" {
    type = integer
    null = true
  }

  column "estimate_max_minutes" {
    type = integer
    null = true
  }

  # Deadline classification.
  column "deadline_kind" {
    type = text
    null = false
    default = "flexible"
  }

  column "due_at_ms" {
    type = integer
    null = true
  }

  column "due_date" {
    type = text
    null = true
  }

  column "flexible_until_ms" {
    type = integer
    null = true
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  column "deleted_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_tasks_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_tasks_life_area" {
    columns = [column.life_area_id]
    ref_columns = [table.life_areas.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_tasks_milestone" {
    columns = [column.milestone_id]
    ref_columns = [table.milestones.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_tasks_parent" {
    columns = [column.parent_task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "idx_tasks_project_status_due" {
    columns = [
      column.project_id,
      column.status,
      column.due_at_ms
    ]

    where = "project_id IS NOT NULL AND deleted_at_ms IS NULL"
  }

  index "idx_tasks_life_area_status" {
    columns = [
      column.life_area_id,
      column.status
    ]

    where = "life_area_id IS NOT NULL AND deleted_at_ms IS NULL"
  }

  index "idx_tasks_inbox_status_created" {
    columns = [
      column.status,
      column.created_at_ms
    ]

    where = "project_id IS NULL AND deleted_at_ms IS NULL"
  }

  index "idx_tasks_milestone_status" {
    columns = [
      column.milestone_id,
      column.status
    ]

    where = "milestone_id IS NOT NULL AND deleted_at_ms IS NULL"
  }

  index "idx_tasks_parent" {
    columns = [column.parent_task_id]

    where = "parent_task_id IS NOT NULL AND deleted_at_ms IS NULL"
  }

  check "ck_tasks_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_tasks_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_tasks_parent" {
    expr = "parent_task_id IS NULL OR parent_task_id <> id"
  }

  check "ck_tasks_milestone_project" {
    expr = "milestone_id IS NULL OR project_id IS NOT NULL"
  }

  check "ck_tasks_type" {
    expr = "task_type IN ('task', 'habit', 'event')"
  }

  check "ck_tasks_status" {
    expr = "status IN ('ready', 'in_progress', 'on_hold', 'completed', 'cancelled')"
  }

  check "ck_tasks_priority" {
    expr = "priority BETWEEN 1 AND 5"
  }

  check "ck_tasks_estimate" {
    expr = "estimate_minutes IS NULL OR estimate_minutes >= 0"
  }

  check "ck_tasks_estimate_min" {
    expr = "estimate_min_minutes IS NULL OR (estimate_min_minutes >= 0 AND estimate_minutes IS NOT NULL AND estimate_min_minutes <= estimate_minutes)"
  }

  check "ck_tasks_estimate_max" {
    expr = "estimate_max_minutes IS NULL OR (estimate_max_minutes >= 0 AND estimate_minutes IS NOT NULL AND estimate_minutes <= estimate_max_minutes)"
  }

  check "ck_tasks_deadline_kind" {
    expr = "deadline_kind IN ('hard', 'flexible')"
  }

  check "ck_tasks_deadline_representation" {
    expr = "NOT (due_at_ms IS NOT NULL AND due_date IS NOT NULL)"
  }

  check "ck_tasks_deadline_date" {
    expr = "due_date IS NULL OR (length(due_date) = 10 AND date(due_date) IS NOT NULL)"
  }

  check "ck_tasks_flexible_boundary" {
    expr = "flexible_until_ms IS NULL OR (deadline_kind = 'flexible' AND (due_at_ms IS NOT NULL OR due_date IS NOT NULL) AND flexible_until_ms >= COALESCE(due_at_ms, CAST(strftime('%s', due_date) AS INTEGER) * 1000))"
  }

  check "ck_tasks_revision" {
    expr = "revision > 0"
  }
}

# ------------------------------------------------------------
# Task dependencies
# ------------------------------------------------------------

table "task_dependencies" {
  schema = schema.main

  column "predecessor_task_id" {
    type = blob
    null = false
  }

  column "successor_task_id" {
    type = blob
    null = false
  }

  column "dependency_type" {
    type = text
    null = false
    default = "finish_to_start"
  }

  column "lag_minutes" {
    type = integer
    null = false
    default = 0
  }

  primary_key {
    columns = [
      column.predecessor_task_id,
      column.successor_task_id
    ]
  }

  foreign_key "fk_dependencies_predecessor" {
    columns = [column.predecessor_task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_dependencies_successor" {
    columns = [column.successor_task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "idx_dependencies_predecessor" {
    columns = [column.predecessor_task_id]
  }

  index "idx_dependencies_successor" {
    columns = [column.successor_task_id]
  }

  check "ck_dependencies_not_self" {
    expr = "predecessor_task_id <> successor_task_id"
  }

  check "ck_dependencies_type" {
    expr = "dependency_type IN ('finish_to_start', 'start_to_start', 'finish_to_finish', 'start_to_finish')"
  }

  check "ck_dependencies_lag" {
    expr = "lag_minutes >= 0"
  }
}
