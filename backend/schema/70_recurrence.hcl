# ============================================================
# FINISHLINE - RECURRING SERIES AND TASK OCCURRENCES
# ============================================================

table "recurrence_series" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "template_task_id" {
    type = blob
    null = false
  }

  column "frequency" {
    type = text
    null = false
  }

  column "interval" {
    type = integer
    null = false
  }

  column "weekdays_json" {
    type = text
    null = false
    default = "[]"
  }

  column "day_of_month" {
    type = integer
    null = false
    default = 0
  }

  column "start_date" {
    type = text
    null = false
  }

  column "local_time" {
    type = text
    null = false
  }

  column "time_zone" {
    type = text
    null = false
  }

  column "end_date" {
    type = text
    null = true
  }

  column "max_occurrences" {
    type = integer
    null = true
  }

  column "last_occurrence_key" {
    type = text
    null = true
  }

  column "next_occurrence_key" {
    type = text
    null = true
  }

  column "next_generation_at_ms" {
    type = integer
    null = true
  }

  column "generated_count" {
    type = integer
    null = false
    default = 0
  }

  column "status" {
    type = text
    null = false
    default = "active"
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "stopped_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_recurrence_series_template_task" {
    columns = [column.template_task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "idx_recurrence_series_status_next" {
    columns = [
      column.status,
      column.next_generation_at_ms
    ]

    where = "status = 'active'"
  }

  index "idx_recurrence_series_template" {
    columns = [column.template_task_id]
  }

  check "ck_recurrence_series_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_recurrence_series_template_id" {
    expr = "typeof(template_task_id) = 'blob' AND length(template_task_id) = 16"
  }

  check "ck_recurrence_series_frequency" {
    expr = "frequency IN ('daily', 'weekly', 'monthly')"
  }

  check "ck_recurrence_series_interval" {
    expr = "interval BETWEEN 1 AND 366"
  }

  check "ck_recurrence_series_day" {
    expr = "day_of_month = 0 OR day_of_month BETWEEN 1 AND 31"
  }

  check "ck_recurrence_series_start_date" {
    expr = "length(start_date) = 10 AND date(start_date) IS NOT NULL"
  }

  check "ck_recurrence_series_end_date" {
    expr = "end_date IS NULL OR (length(end_date) = 10 AND date(end_date) IS NOT NULL AND end_date >= start_date)"
  }

  check "ck_recurrence_series_timezone" {
    expr = "length(trim(time_zone)) > 0"
  }

  check "ck_recurrence_series_local_time" {
    expr = "length(local_time) = 5 AND substr(local_time, 3, 1) = ':'"
  }

  check "ck_recurrence_series_max_occurrences" {
    expr = "max_occurrences IS NULL OR max_occurrences > 0"
  }

  check "ck_recurrence_series_generated_count" {
    expr = "generated_count >= 0"
  }

  check "ck_recurrence_series_revision" {
    expr = "revision > 0"
  }

  check "ck_recurrence_series_status" {
    expr = "status IN ('active', 'paused', 'stopped', 'completed')"
  }

  check "ck_recurrence_series_cursor" {
    expr = "((status IN ('active', 'paused') AND next_occurrence_key IS NOT NULL AND next_generation_at_ms IS NOT NULL) OR (status IN ('stopped', 'completed') AND next_occurrence_key IS NULL AND next_generation_at_ms IS NULL))"
  }

  check "ck_recurrence_series_last_occurrence" {
    expr = "((generated_count = 0 AND last_occurrence_key IS NULL) OR (generated_count > 0 AND last_occurrence_key IS NOT NULL))"
  }

  check "ck_recurrence_series_stopped" {
    expr = "((status = 'stopped' AND stopped_at_ms IS NOT NULL) OR (status <> 'stopped' AND stopped_at_ms IS NULL))"
  }
}

# ------------------------------------------------------------
# Concrete generated occurrences
# ------------------------------------------------------------

table "task_occurrences" {
  schema = schema.main

  column "series_id" {
    type = blob
    null = false
  }

  column "occurrence_key" {
    type = text
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "scheduled_at_ms" {
    type = integer
    null = false
  }

  column "generated_at_ms" {
    type = integer
    null = false
  }

  column "sequence" {
    type = integer
    null = false
  }

  primary_key {
    columns = [
      column.series_id,
      column.occurrence_key
    ]
  }

  foreign_key "fk_task_occurrences_series" {
    columns = [column.series_id]
    ref_columns = [table.recurrence_series.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_task_occurrences_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "uq_task_occurrences_task" {
    columns = [column.task_id]
    unique = true
  }

  index "uq_task_occurrences_sequence" {
    columns = [
      column.series_id,
      column.sequence
    ]
    unique = true
  }

  check "ck_task_occurrences_series_id" {
    expr = "typeof(series_id) = 'blob' AND length(series_id) = 16"
  }

  check "ck_task_occurrences_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_task_occurrences_key" {
    expr = "length(occurrence_key) = 16"
  }

  check "ck_task_occurrences_sequence" {
    expr = "sequence > 0"
  }

  check "ck_task_occurrences_timestamps" {
    expr = "scheduled_at_ms > 0 AND generated_at_ms > 0"
  }
}
