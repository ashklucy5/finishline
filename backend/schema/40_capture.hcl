
# ============================================================
# FINISHLINE - CAPTURE INBOX
# ============================================================

table "capture_items" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "raw_text" {
    type = text
    null = false
  }

  column "source" {
    type = text
    null = false
    default = "manual"
  }

  column "captured_at_ms" {
    type = integer
    null = false
  }

  column "status" {
    type = text
    null = false
    default = "inbox"
  }

  column "processed_at_ms" {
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

  primary_key {
    columns = [column.id]
  }

  index "idx_capture_items_status_captured" {
    columns = [
      column.status,
      column.captured_at_ms
    ]
  }

  check "ck_capture_items_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_capture_items_text" {
    expr = "length(trim(raw_text)) > 0"
  }

  check "ck_capture_items_status" {
    expr = "status IN ('inbox', 'processed', 'archived')"
  }
}
