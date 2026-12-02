
# ============================================================
# FINISHLINE - LIFE AREAS AND GOALS
# ============================================================

table "life_areas" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "name" {
    type = text
    null = false
  }

  column "description" {
    type = text
    null = false
    default = ""
  }

  column "color" {
    type = text
    null = false
    default = ""
  }

  column "sort_order" {
    type = integer
    null = false
    default = 0
  }

  column "archived_at_ms" {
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

  primary_key {
    columns = [column.id]
  }

  index "uq_life_areas_name" {
    columns = [column.name]
    unique = true
  }

  check "ck_life_areas_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_life_areas_name" {
    expr = "length(trim(name)) > 0"
  }

  check "ck_life_areas_revision" {
    expr = "revision > 0"
  }
}

# ------------------------------------------------------------
# Goals
# ------------------------------------------------------------

table "goals" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "area_id" {
    type = blob
    null = false
  }

  column "title" {
    type = text
    null = false
  }

  column "outcome" {
    type = text
    null = false
    default = ""
  }

  column "success_criteria" {
    type = text
    null = false
    default = ""
  }

  column "target_date" {
    type = text
    null = true
  }

  column "status" {
    type = text
    null = false
    default = "draft"
  }

  column "priority" {
    type = integer
    null = false
    default = 3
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

  foreign_key "fk_goals_life_area" {
    columns = [column.area_id]
    ref_columns = [table.life_areas.column.id]
    on_delete = RESTRICT
  }

  index "idx_goals_area_status" {
    columns = [column.area_id, column.status]
  }

  check "ck_goals_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_goals_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_goals_status" {
    expr = "status IN ('draft', 'active', 'paused', 'completed', 'cancelled')"
  }

  check "ck_goals_priority" {
    expr = "priority BETWEEN 1 AND 5"
  }

  check "ck_goals_revision" {
    expr = "revision > 0"
  }
}

# ------------------------------------------------------------
# Goal metrics
# ------------------------------------------------------------

table "goal_metrics" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "goal_id" {
    type = blob
    null = false
  }

  column "metric" {
    type = text
    null = false
  }

  column "target_value" {
    type = real
    null = false
  }

  column "current_value" {
    type = real
    null = false
    default = 0
  }

  column "unit" {
    type = text
    null = false
    default = ""
  }

  column "direction" {
    type = text
    null = false
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "baseline_value" {
    type = real
    null = true
  }

  column "maintain_min_value" {
    type = real
    null = true
  }

  column "maintain_max_value" {
    type = real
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

  foreign_key "fk_goal_metrics_goal" {
    columns = [column.goal_id]
    ref_columns = [table.goals.column.id]
    on_delete = RESTRICT
  }

  index "idx_goal_metrics_goal" {
    columns = [column.goal_id]
  }

  check "ck_goal_metrics_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_goal_metrics_direction" {
    expr = "direction IN ('increase', 'decrease', 'maintain')"
  }
}
