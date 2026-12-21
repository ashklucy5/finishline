
# ============================================================
# FINISHLINE - WEEKLY AVAILABILITY RULES
# ============================================================

table "availability_rules" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "weekday" {
    type = integer
    null = false
  }

  column "start_time" {
    type = text
    null = false
  }

  column "end_time" {
    type = text
    null = false
  }

  column "timezone" {
    type = text
    null = false
  }

  column "effective_from" {
    type = text
    null = false
  }

  column "effective_until" {
    type = text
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

  index "idx_availability_rules_weekday_start" {
    columns = [
      column.weekday,
      column.start_time,
      column.id
    ]
    where = "deleted_at_ms IS NULL"
  }

  index "idx_availability_rules_effective_from" {
    columns = [
      column.effective_from,
      column.effective_until
    ]
    where = "deleted_at_ms IS NULL"
  }

  check "ck_availability_rules_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_availability_rules_weekday" {
    expr = "weekday BETWEEN 0 AND 6"
  }

  check "ck_availability_rules_start_time" {
    expr = "length(start_time) = 5 AND start_time GLOB '[0-2][0-9]:[0-5][0-9]' AND CAST(substr(start_time, 1, 2) AS INTEGER) BETWEEN 0 AND 23"
  }

  check "ck_availability_rules_end_time" {
    expr = "length(end_time) = 5 AND end_time GLOB '[0-2][0-9]:[0-5][0-9]' AND CAST(substr(end_time, 1, 2) AS INTEGER) BETWEEN 0 AND 23"
  }

  check "ck_availability_rules_window" {
    expr = "end_time > start_time"
  }

  check "ck_availability_rules_timezone" {
    expr = "length(trim(timezone)) > 0 AND timezone <> 'Local'"
  }

  check "ck_availability_rules_effective_from" {
    expr = "length(effective_from) = 10 AND COALESCE(date(effective_from, '+0 days') = effective_from, 0)"
  }

  check "ck_availability_rules_effective_until" {
    expr = "effective_until IS NULL OR (length(effective_until) = 10 AND COALESCE(date(effective_until, '+0 days') = effective_until, 0) AND effective_until >= effective_from)"
  }

  check "ck_availability_rules_timestamps" {
    expr = "updated_at_ms >= created_at_ms"
  }

  check "ck_availability_rules_revision" {
    expr = "revision > 0"
  }
}
