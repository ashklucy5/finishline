
# ============================================================
# FINISHLINE - PROJECTS AND MILESTONES
# ============================================================

table "projects" {
  schema = schema.main

  column "id" {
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

  column "status" {
    type = text
    null = false
    default = "planning"
  }

  column "priority" {
    type = integer
    null = false
    default = 3
  }

  column "start_date" {
    type = text
    null = true
  }

  column "target_date" {
    type = text
    null = true
  }

  column "timezone" {
    type = text
    null = false
    default = "UTC"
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

  column "graph_revision" {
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

  index "idx_projects_status_target" {
    columns = [column.status, column.target_date]
  }

  check "ck_projects_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_projects_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_projects_status" {
    expr = "status IN ('planning', 'active', 'on_hold', 'completed', 'cancelled')"
  }

  check "ck_projects_priority" {
    expr = "priority BETWEEN 1 AND 5"
  }

  check "ck_projects_revision" {
    expr = "revision > 0"
  }

  check "ck_projects_graph_revision" {
    expr = "graph_revision > 0"
  }
}

# ------------------------------------------------------------
# Goal-project associations
# ------------------------------------------------------------

table "goal_projects" {
  schema = schema.main

  column "goal_id" {
    type = blob
    null = false
  }

  column "project_id" {
    type = blob
    null = false
  }

  column "contribution_weight" {
    type = real
    null = false
    default = 1.0
  }

  primary_key {
    columns = [column.goal_id, column.project_id]
  }

  foreign_key "fk_goal_projects_goal" {
    columns = [column.goal_id]
    ref_columns = [table.goals.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_goal_projects_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  index "idx_goal_projects_project" {
    columns = [column.project_id]
  }

  check "ck_goal_projects_weight" {
    expr = "contribution_weight >= 0"
  }
}

# ------------------------------------------------------------
# Milestones
# ------------------------------------------------------------

table "milestones" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "project_id" {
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

  column "target_at_ms" {
    type = integer
    null = true
  }

  column "sequence" {
    type = integer
    null = false
    default = 0
  }

  column "status" {
    type = text
    null = false
    default = "planned"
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

  foreign_key "fk_milestones_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  index "uq_milestones_project_sequence" {
    columns = [column.project_id, column.sequence]
    unique = true
  }

  check "ck_milestones_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_milestones_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_milestones_status" {
    expr = "status IN ('planned', 'in_progress', 'completed', 'missed', 'cancelled')"
  }
}

# ------------------------------------------------------------
# Deliverables
# ------------------------------------------------------------

table "deliverables" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "project_id" {
    type = blob
    null = false
  }

  column "milestone_id" {
    type = blob
    null = true
  }

  column "title" {
    type = text
    null = false
  }

  column "acceptance_criteria" {
    type = text
    null = false
    default = ""
  }

  column "status" {
    type = text
    null = false
    default = "planned"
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

  foreign_key "fk_deliverables_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_deliverables_milestone" {
    columns = [column.milestone_id]
    ref_columns = [table.milestones.column.id]
    on_delete = RESTRICT
  }

  index "idx_deliverables_project_status" {
    columns = [column.project_id, column.status]
  }

  check "ck_deliverables_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_deliverables_status" {
    expr = "status IN ('planned', 'in_progress', 'accepted', 'rejected')"
  }
}
