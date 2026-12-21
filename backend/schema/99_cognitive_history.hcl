# ============================================================
# FINISHLINE - COGNITIVE NETWORK AND NODE HISTORY
# ============================================================

table "cognitive_history_entries" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "sequence" {
    type = integer
    null = false
  }

  column "objective_sequence" {
    type = integer
    null = false
  }

  column "entry_format" {
    type = integer
    null = false
  }

  column "entry_json" {
    type = text
    null = false
  }

  primary_key {
    columns = [
      column.task_id,
      column.sequence
    ]
  }

  foreign_key "fk_cognitive_history_objective" {
    columns = [
      column.task_id,
      column.objective_sequence
    ]

    ref_columns = [
      table.objective_journal_entries.column.task_id,
      table.objective_journal_entries.column.sequence
    ]

    on_delete = RESTRICT
  }

  index "idx_cognitive_history_objective" {
    columns = [
      column.task_id,
      column.objective_sequence
    ]
  }

  check "ck_cognitive_history_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_cognitive_history_sequence" {
    expr = "typeof(sequence) = 'integer' AND sequence >= 1"
  }

  check "ck_cognitive_history_objective_sequence" {
    expr = "typeof(objective_sequence) = 'integer' AND objective_sequence >= 1"
  }

  check "ck_cognitive_history_format" {
    expr = "typeof(entry_format) = 'integer' AND entry_format >= 1"
  }

  check "ck_cognitive_history_payload" {
    expr = "typeof(entry_json) = 'text' AND length(CAST(entry_json AS BLOB)) BETWEEN 1 AND 33554432"
  }
}
