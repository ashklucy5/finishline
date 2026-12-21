
# ============================================================
# FINISHLINE - CALENDAR BLOCKS
# ============================================================

# Calendar blocks represent time unavailable for ordinary task allocation.
# They exist independently of Tasks and Projects.

table "calendar_blocks" {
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

  column "block_type" {
    type = text
    null = false
  }

  column "source" {
    type = text
    null = false
    default = "manual"
  }

  column "start_at_ms" {
    type = integer
    null = false
  }

  column "end_at_ms" {
    type = integer
    null = false
  }

  column "time_zone" {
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

  # Efficient range queries for the scheduling engine.
  index "idx_calendar_blocks_active_window" {
    columns = [
      column.start_at_ms,
      column.end_at_ms,
      column.id
    ]
    where = "deleted_at_ms IS NULL"
  }

  index "idx_calendar_blocks_active_type_start" {
    columns = [
      column.block_type,
      column.start_at_ms,
      column.id
    ]
    where = "deleted_at_ms IS NULL"
  }

  check "ck_calendar_blocks_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_calendar_blocks_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_calendar_blocks_type" {
    expr = "block_type IN ('external_commitment', 'protected_time', 'break', 'unavailable')"
  }

  check "ck_calendar_blocks_source" {
    expr = "source IN ('manual', 'system')"
  }

  check "ck_calendar_blocks_interval" {
    expr = "end_at_ms > start_at_ms"
  }

  check "ck_calendar_blocks_time_zone" {
    expr = "length(trim(time_zone)) BETWEEN 1 AND 100 AND time_zone <> 'Local'"
  }

  check "ck_calendar_blocks_timestamps" {
    expr = "updated_at_ms >= created_at_ms"
  }

  check "ck_calendar_blocks_revision" {
    expr = "revision > 0"
  }

  check "ck_calendar_blocks_deleted_at" {
    expr = "deleted_at_ms IS NULL OR (deleted_at_ms >= created_at_ms AND deleted_at_ms <= updated_at_ms)"
  }
}
