
# ============================================================
# FINISHLINE - DOMAIN EVENT HISTORY
# ============================================================

table "domain_events" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "aggregate_type" {
    type = text
    null = false
  }

  column "aggregate_id" {
    type = blob
    null = false
  }

  column "event_type" {
    type = text
    null = false
  }

  column "event_version" {
    type = integer
    null = false
    default = 1
  }

  column "source_revision" {
    type = integer
    null = false
    default = 1
  }

  column "payload_json" {
    type = text
    null = false
    default = "{}"
  }

  column "occurred_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [column.id]
  }

  index "idx_domain_events_aggregate_time" {
    columns = [
      column.aggregate_type,
      column.aggregate_id,
      column.occurred_at_ms
    ]
  }

  check "ck_domain_events_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_domain_events_aggregate_id" {
    expr = "typeof(aggregate_id) = 'blob' AND length(aggregate_id) = 16"
  }

  check "ck_domain_events_version" {
    expr = "event_version > 0 AND source_revision > 0"
  }
}
