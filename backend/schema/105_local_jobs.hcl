# Durable local work.
# Identity fields carry references, never document content.

table "local_jobs" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "job_type" {
    type = text
    null = false
  }

  column "payload_version" {
    type = integer
    null = false
  }

  column "subject_id" {
    type = blob
    null = false
  }

  column "source_revision" {
    type = integer
    null = false
  }

  column "processor_version" {
    type = integer
    null = false
  }

  column "status" {
    type = text
    null = false
  }

  column "available_at_ms" {
    type = integer
    null = false
  }

  column "lease_token" {
    type = blob
    null = true
  }

  column "lease_until_ms" {
    type = integer
    null = true
  }

  column "attempt_count" {
    type = integer
    null = false
    default = 0
  }

  column "max_attempts" {
    type = integer
    null = false
    default = 5
  }

  column "last_error_code" {
    type = text
    null = false
    default = ""
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "finished_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  index "uq_local_jobs_identity" {
    unique = true

    columns = [
      column.job_type,
      column.payload_version,
      column.subject_id,
      column.source_revision,
      column.processor_version
    ]
  }

  index "idx_local_jobs_due" {
    columns = [
      column.job_type,
      column.status,
      column.available_at_ms,
      column.id
    ]
  }

  index "idx_local_jobs_lease" {
    columns = [
      column.job_type,
      column.status,
      column.lease_until_ms,
      column.id
    ]
  }

  check "ck_local_jobs_ids" {
    expr = "typeof(id) = 'blob' AND length(id) = 16 AND id <> zeroblob(16) AND typeof(subject_id) = 'blob' AND length(subject_id) = 16 AND subject_id <> zeroblob(16)"
  }

  check "ck_local_jobs_type" {
    expr = "typeof(job_type) = 'text' AND length(job_type) BETWEEN 1 AND 64 AND job_type NOT GLOB '*[^a-z0-9_]*'"
  }

  check "ck_local_jobs_versions" {
    expr = "typeof(payload_version) = 'integer' AND payload_version >= 1 AND typeof(source_revision) = 'integer' AND source_revision >= 1 AND typeof(processor_version) = 'integer' AND processor_version >= 1"
  }

  check "ck_local_jobs_attempts" {
    expr = "typeof(attempt_count) = 'integer' AND typeof(max_attempts) = 'integer' AND max_attempts BETWEEN 1 AND 10 AND attempt_count BETWEEN 0 AND max_attempts"
  }

  check "ck_local_jobs_times" {
    expr = "typeof(available_at_ms) = 'integer' AND available_at_ms >= 0 AND typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND (finished_at_ms IS NULL OR (typeof(finished_at_ms) = 'integer' AND finished_at_ms >= 0))"
  }

  check "ck_local_jobs_reason" {
    expr = "last_error_code IN ('', 'lease_expired', 'source_unavailable', 'source_changed', 'unsupported_payload', 'handler_failed', 'handler_timeout', 'attachment_read', 'attachment_integrity')"
  }

  check "ck_local_jobs_state" {
    expr = "((status = 'pending' AND attempt_count < max_attempts AND lease_token IS NULL AND lease_until_ms IS NULL AND finished_at_ms IS NULL) OR (status = 'leased' AND attempt_count > 0 AND lease_token IS NOT NULL AND typeof(lease_token) = 'blob' AND length(lease_token) = 16 AND lease_token <> zeroblob(16) AND lease_until_ms IS NOT NULL AND typeof(lease_until_ms) = 'integer' AND lease_until_ms > updated_at_ms AND finished_at_ms IS NULL AND last_error_code = '') OR (status = 'completed' AND lease_token IS NULL AND lease_until_ms IS NULL AND finished_at_ms IS NOT NULL AND last_error_code = '') OR (status IN ('failed', 'cancelled') AND lease_token IS NULL AND lease_until_ms IS NULL AND finished_at_ms IS NOT NULL AND last_error_code <> ''))"
  }
}
