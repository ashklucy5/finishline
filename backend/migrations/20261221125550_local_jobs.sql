-- Create "local_jobs" table
CREATE TABLE `local_jobs` (
  `id` blob NOT NULL,
  `job_type` text NOT NULL,
  `payload_version` integer NOT NULL,
  `subject_id` blob NOT NULL,
  `source_revision` integer NOT NULL,
  `processor_version` integer NOT NULL,
  `status` text NOT NULL,
  `available_at_ms` integer NOT NULL,
  `lease_token` blob NULL,
  `lease_until_ms` integer NULL,
  `attempt_count` integer NOT NULL DEFAULT 0,
  `max_attempts` integer NOT NULL DEFAULT 5,
  `last_error_code` text NOT NULL DEFAULT '',
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `finished_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_local_jobs_ids` CHECK (typeof(id) = 'blob' AND length(id) = 16 AND id <> zeroblob(16) AND typeof(subject_id) = 'blob' AND length(subject_id) = 16 AND subject_id <> zeroblob(16)),
  CONSTRAINT `ck_local_jobs_type` CHECK (typeof(job_type) = 'text' AND length(job_type) BETWEEN 1 AND 64 AND job_type NOT GLOB '*[^a-z0-9_]*'),
  CONSTRAINT `ck_local_jobs_versions` CHECK (typeof(payload_version) = 'integer' AND payload_version >= 1 AND typeof(source_revision) = 'integer' AND source_revision >= 1 AND typeof(processor_version) = 'integer' AND processor_version >= 1),
  CONSTRAINT `ck_local_jobs_attempts` CHECK (typeof(attempt_count) = 'integer' AND typeof(max_attempts) = 'integer' AND max_attempts BETWEEN 1 AND 10 AND attempt_count BETWEEN 0 AND max_attempts),
  CONSTRAINT `ck_local_jobs_times` CHECK (typeof(available_at_ms) = 'integer' AND available_at_ms >= 0 AND typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND (finished_at_ms IS NULL OR (typeof(finished_at_ms) = 'integer' AND finished_at_ms >= 0))),
  CONSTRAINT `ck_local_jobs_reason` CHECK (last_error_code IN ('', 'lease_expired', 'source_unavailable', 'source_changed', 'unsupported_payload', 'handler_failed', 'handler_timeout', 'attachment_read', 'attachment_integrity')),
  CONSTRAINT `ck_local_jobs_state` CHECK ((status = 'pending' AND attempt_count < max_attempts AND lease_token IS NULL AND lease_until_ms IS NULL AND finished_at_ms IS NULL) OR (status = 'leased' AND attempt_count > 0 AND lease_token IS NOT NULL AND typeof(lease_token) = 'blob' AND length(lease_token) = 16 AND lease_token <> zeroblob(16) AND lease_until_ms IS NOT NULL AND typeof(lease_until_ms) = 'integer' AND lease_until_ms > updated_at_ms AND finished_at_ms IS NULL AND last_error_code = '') OR (status = 'completed' AND lease_token IS NULL AND lease_until_ms IS NULL AND finished_at_ms IS NOT NULL AND last_error_code = '') OR (status IN ('failed', 'cancelled') AND lease_token IS NULL AND lease_until_ms IS NULL AND finished_at_ms IS NOT NULL AND last_error_code <> ''))
);
-- Create index "uq_local_jobs_identity" to table: "local_jobs"
CREATE UNIQUE INDEX `uq_local_jobs_identity` ON `local_jobs` (`job_type`, `payload_version`, `subject_id`, `source_revision`, `processor_version`);
-- Create index "idx_local_jobs_due" to table: "local_jobs"
CREATE INDEX `idx_local_jobs_due` ON `local_jobs` (`job_type`, `status`, `available_at_ms`, `id`);
-- Create index "idx_local_jobs_lease" to table: "local_jobs"
CREATE INDEX `idx_local_jobs_lease` ON `local_jobs` (`job_type`, `status`, `lease_until_ms`, `id`);
