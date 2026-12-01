
# ============================================================
# FINISHLINE - TAGS AND CLASSIFICATION
# ============================================================

table "tags" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "name" {
    type = text
    null = false
  }

  column "color" {
    type = text
    null = false
    default = ""
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [column.id]
  }

  index "uq_tags_name" {
    columns = [column.name]
    unique = true
  }

  check "ck_tags_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_tags_name" {
    expr = "length(trim(name)) > 0"
  }
}

# ------------------------------------------------------------
# Task-tag relationships
# ------------------------------------------------------------

table "task_tags" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "tag_id" {
    type = blob
    null = false
  }

  primary_key {
    columns = [
      column.task_id,
      column.tag_id
    ]
  }

  foreign_key "fk_task_tags_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_task_tags_tag" {
    columns = [column.tag_id]
    ref_columns = [table.tags.column.id]
    on_delete = RESTRICT
  }

  index "idx_task_tags_tag" {
    columns = [column.tag_id]
  }
}
