# ============================================================
# FINISHLINE - OBJECTIVE INTELLIGENCE JOURNAL
# ============================================================

table "objective_journal_entries" {
  schema = schema.main

  # Existing canonical Task identity.
  column "task_id" {
    type = blob
    null = false
  }

  # Monotonically increasing journal revision per Task.
  # The first journal entry has sequence 1.
  column "sequence" {
    type = integer
    null = false
  }

  # Identifies the persisted journal encoding and replay rules.
  column "entry_format" {
    type = integer
    null = false
  }

  # Versioned objective change and resulting-state digest.
  #
  # Contains the original human answer, reviewed assessment
  # or clarification response, depending on the entry type.
  #
  # Application-layer validation owns the detailed JSON
  # structure and transition rules.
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

  foreign_key "fk_objective_journal_entries_task" {
    columns     = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete   = RESTRICT
  }

  check "ck_objective_journal_entries_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_objective_journal_entries_sequence" {
    expr = "typeof(sequence) = 'integer' AND sequence >= 1"
  }

  check "ck_objective_journal_entries_format" {
    expr = "typeof(entry_format) = 'integer' AND entry_format >= 1"
  }

  check "ck_objective_journal_entries_payload" {
    expr = "typeof(entry_json) = 'text' AND length(CAST(entry_json AS BLOB)) BETWEEN 1 AND 4194304"
  }
}
