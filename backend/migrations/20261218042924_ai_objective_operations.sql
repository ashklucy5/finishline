-- Create "ai_objective_drafts" table
CREATE TABLE `ai_objective_drafts` (
  `id` blob NOT NULL,
  `current_revision` integer NOT NULL,
  `status` text NOT NULL,
  `timezone` text NOT NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `resolved_at_ms` integer NULL,
  `resolved_by` text NULL,
  `resolution_reason` text NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_ai_objective_drafts_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_ai_objective_drafts_revision` CHECK (typeof(current_revision) = 'integer' AND current_revision >= 1),
  CONSTRAINT `ck_ai_objective_drafts_status` CHECK (status IN ('open', 'approved', 'rejected')),
  CONSTRAINT `ck_ai_objective_drafts_timezone` CHECK (typeof(timezone) = 'text' AND length(trim(timezone)) BETWEEN 1 AND 64),
  CONSTRAINT `ck_ai_objective_drafts_timestamps` CHECK (typeof(created_at_ms) = 'integer' AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_ai_objective_drafts_resolution` CHECK (CASE WHEN status = 'open' THEN resolved_at_ms IS NULL AND resolved_by IS NULL AND resolution_reason IS NULL WHEN status = 'approved' THEN typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND typeof(resolved_by) = 'text' AND length(trim(resolved_by)) BETWEEN 1 AND 128 AND (resolution_reason IS NULL OR (typeof(resolution_reason) = 'text' AND length(resolution_reason) <= 2048)) WHEN status = 'rejected' THEN typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND typeof(resolved_by) = 'text' AND length(trim(resolved_by)) BETWEEN 1 AND 128 AND typeof(resolution_reason) = 'text' AND length(trim(resolution_reason)) BETWEEN 1 AND 2048 ELSE 0 END)
);
-- Create index "uq_ai_objective_drafts_timezone_owner" to table: "ai_objective_drafts"
CREATE UNIQUE INDEX `uq_ai_objective_drafts_timezone_owner` ON `ai_objective_drafts` (`id`, `timezone`);
-- Create index "idx_ai_objective_drafts_status_updated" to table: "ai_objective_drafts"
CREATE INDEX `idx_ai_objective_drafts_status_updated` ON `ai_objective_drafts` (`status`, `updated_at_ms`, `id`);
-- Create "ai_objective_draft_revisions" table
CREATE TABLE `ai_objective_draft_revisions` (
  `draft_id` blob NOT NULL,
  `revision` integer NOT NULL,
  `parent_revision` integer NULL,
  `change_kind` text NOT NULL,
  `actor` text NOT NULL,
  `change_summary` text NULL,
  `input_json` text NOT NULL,
  `input_digest` blob NOT NULL,
  `proposal_json` text NULL,
  `proposal_digest` blob NULL,
  `created_at_ms` integer NOT NULL,
  PRIMARY KEY (`draft_id`, `revision`),
  CONSTRAINT `fk_ai_objective_draft_revisions_draft` FOREIGN KEY (`draft_id`) REFERENCES `ai_objective_drafts` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_objective_draft_revisions_parent` FOREIGN KEY (`draft_id`, `parent_revision`) REFERENCES `ai_objective_draft_revisions` (`draft_id`, `revision`) ON DELETE RESTRICT,
  CONSTRAINT `ck_ai_objective_draft_revisions_id` CHECK (typeof(draft_id) = 'blob' AND length(draft_id) = 16),
  CONSTRAINT `ck_ai_objective_draft_revisions_revision` CHECK (typeof(revision) = 'integer' AND revision >= 1),
  CONSTRAINT `ck_ai_objective_draft_revisions_parent` CHECK (CASE WHEN revision = 1 THEN parent_revision IS NULL ELSE typeof(parent_revision) = 'integer' AND parent_revision = revision - 1 END),
  CONSTRAINT `ck_ai_objective_draft_revisions_change_kind` CHECK (change_kind IN ('created', 'input_edited', 'proposal_edited', 'initial_ai_evaluated', 'manual_change', 'daily_ai_updated', 'deadline_suggestion', 'combined_update')),
  CONSTRAINT `ck_ai_objective_draft_revisions_actor` CHECK (typeof(actor) = 'text' AND length(trim(actor)) BETWEEN 1 AND 128),
  CONSTRAINT `ck_ai_objective_draft_revisions_summary` CHECK (change_summary IS NULL OR (typeof(change_summary) = 'text' AND length(change_summary) <= 1024)),
  CONSTRAINT `ck_ai_objective_draft_revisions_input` CHECK (typeof(input_json) = 'text' AND length(CAST(input_json AS BLOB)) BETWEEN 1 AND 16777216),
  CONSTRAINT `ck_ai_objective_draft_revisions_input_digest` CHECK (typeof(input_digest) = 'blob' AND length(input_digest) = 32),
  CONSTRAINT `ck_ai_objective_draft_revisions_proposal` CHECK (CASE WHEN proposal_json IS NULL THEN proposal_digest IS NULL ELSE typeof(proposal_json) = 'text' AND length(CAST(proposal_json AS BLOB)) BETWEEN 1 AND 8388608 AND typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32 END),
  CONSTRAINT `ck_ai_objective_draft_revisions_created_at` CHECK (typeof(created_at_ms) = 'integer')
);
-- Create index "idx_ai_objective_draft_revisions_created" to table: "ai_objective_draft_revisions"
CREATE INDEX `idx_ai_objective_draft_revisions_created` ON `ai_objective_draft_revisions` (`draft_id`, `created_at_ms`, `revision`);
-- Create index "uq_ai_objective_draft_revisions_approval" to table: "ai_objective_draft_revisions"
CREATE UNIQUE INDEX `uq_ai_objective_draft_revisions_approval` ON `ai_objective_draft_revisions` (`draft_id`, `revision`, `proposal_digest`);
-- Create "ai_objective_draft_approvals" table
CREATE TABLE `ai_objective_draft_approvals` (
  `draft_id` blob NOT NULL,
  `approved_revision` integer NOT NULL,
  `approved_proposal_digest` blob NOT NULL,
  `project_id` blob NOT NULL,
  `approved_by` text NOT NULL,
  `approved_at_ms` integer NOT NULL,
  PRIMARY KEY (`draft_id`),
  CONSTRAINT `fk_ai_objective_draft_approvals_draft` FOREIGN KEY (`draft_id`) REFERENCES `ai_objective_drafts` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_objective_draft_approvals_revision` FOREIGN KEY (`draft_id`, `approved_revision`, `approved_proposal_digest`) REFERENCES `ai_objective_draft_revisions` (`draft_id`, `revision`, `proposal_digest`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_objective_draft_approvals_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_ai_objective_draft_approvals_draft_id` CHECK (typeof(draft_id) = 'blob' AND length(draft_id) = 16),
  CONSTRAINT `ck_ai_objective_draft_approvals_revision` CHECK (typeof(approved_revision) = 'integer' AND approved_revision >= 1),
  CONSTRAINT `ck_ai_objective_draft_approvals_digest` CHECK (typeof(approved_proposal_digest) = 'blob' AND length(approved_proposal_digest) = 32),
  CONSTRAINT `ck_ai_objective_draft_approvals_project` CHECK (typeof(project_id) = 'blob' AND length(project_id) = 16),
  CONSTRAINT `ck_ai_objective_draft_approvals_actor` CHECK (typeof(approved_by) = 'text' AND length(trim(approved_by)) BETWEEN 1 AND 128),
  CONSTRAINT `ck_ai_objective_draft_approvals_timestamp` CHECK (typeof(approved_at_ms) = 'integer')
);
-- Create index "idx_ai_objective_draft_approvals_project" to table: "ai_objective_draft_approvals"
CREATE INDEX `idx_ai_objective_draft_approvals_project` ON `ai_objective_draft_approvals` (`project_id`);
-- Create "ai_operations" table
CREATE TABLE `ai_operations` (
  `id` blob NOT NULL,
  `draft_id` blob NOT NULL,
  `draft_revision` integer NOT NULL,
  `operation_kind` text NOT NULL,
  `trigger_kind` text NOT NULL,
  `actor` text NOT NULL,
  `idempotency_key` text NOT NULL,
  `request_digest` blob NOT NULL,
  `trigger_digest` blob NULL,
  `budget_local_date` text NULL,
  `budget_timezone` text NULL,
  `status` text NOT NULL,
  `requested_provider` text NOT NULL,
  `used_provider` text NULL,
  `response_digest` blob NULL,
  `result_revision` integer NULL,
  `failure_code` text NULL,
  `created_at_ms` integer NOT NULL,
  `started_at_ms` integer NULL,
  `lease_expires_at_ms` integer NULL,
  `completed_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_ai_operations_draft` FOREIGN KEY (`draft_id`) REFERENCES `ai_objective_drafts` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_operations_budget_timezone` FOREIGN KEY (`draft_id`, `budget_timezone`) REFERENCES `ai_objective_drafts` (`id`, `timezone`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_operations_input_revision` FOREIGN KEY (`draft_id`, `draft_revision`) REFERENCES `ai_objective_draft_revisions` (`draft_id`, `revision`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_operations_result_revision` FOREIGN KEY (`draft_id`, `result_revision`) REFERENCES `ai_objective_draft_revisions` (`draft_id`, `revision`) ON DELETE RESTRICT,
  CONSTRAINT `ck_ai_operations_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_ai_operations_draft_id` CHECK (typeof(draft_id) = 'blob' AND length(draft_id) = 16),
  CONSTRAINT `ck_ai_operations_draft_revision` CHECK (typeof(draft_revision) = 'integer' AND draft_revision >= 1),
  CONSTRAINT `ck_ai_operations_kind` CHECK (operation_kind IN ('initial_evaluation', 'daily_update')),
  CONSTRAINT `ck_ai_operations_trigger` CHECK (trigger_kind IN ('creation', 'manual_change', 'deadline_suggestion', 'combined_update')),
  CONSTRAINT `ck_ai_operations_actor` CHECK (typeof(actor) = 'text' AND length(trim(actor)) BETWEEN 1 AND 128),
  CONSTRAINT `ck_ai_operations_idempotency` CHECK (typeof(idempotency_key) = 'text' AND length(trim(idempotency_key)) BETWEEN 1 AND 128),
  CONSTRAINT `ck_ai_operations_request_digest` CHECK (typeof(request_digest) = 'blob' AND length(request_digest) = 32),
  CONSTRAINT `ck_ai_operations_requested_provider` CHECK (CASE WHEN operation_kind = 'initial_evaluation' THEN requested_provider IN ('auto', 'groq') ELSE requested_provider IN ('auto', 'openrouter', 'deepseek', 'huggingface') END),
  CONSTRAINT `ck_ai_operations_used_provider` CHECK (used_provider IS NULL OR used_provider IN ('groq', 'openrouter', 'deepseek', 'huggingface')),
  CONSTRAINT `ck_ai_operations_budget_policy` CHECK (CASE WHEN operation_kind = 'initial_evaluation' THEN trigger_kind = 'creation' AND trigger_digest IS NULL AND budget_local_date IS NULL AND budget_timezone IS NULL WHEN operation_kind = 'daily_update' THEN trigger_kind IN ('manual_change', 'deadline_suggestion', 'combined_update') AND typeof(trigger_digest) = 'blob' AND length(trigger_digest) = 32 AND typeof(budget_local_date) = 'text' AND date(budget_local_date) IS NOT NULL AND date(budget_local_date) = budget_local_date AND typeof(budget_timezone) = 'text' AND length(trim(budget_timezone)) BETWEEN 1 AND 64 ELSE 0 END),
  CONSTRAINT `ck_ai_operations_daily_provider` CHECK (operation_kind <> 'daily_update' OR used_provider IS NULL OR used_provider IN ('openrouter', 'deepseek', 'huggingface')),
  CONSTRAINT `ck_ai_operations_status` CHECK (status IN ('reserved', 'in_progress', 'succeeded', 'failed', 'uncertain', 'cancelled')),
  CONSTRAINT `ck_ai_operations_response_digest` CHECK (response_digest IS NULL OR (typeof(response_digest) = 'blob' AND length(response_digest) = 32)),
  CONSTRAINT `ck_ai_operations_result_revision` CHECK (result_revision IS NULL OR (typeof(result_revision) = 'integer' AND result_revision > draft_revision)),
  CONSTRAINT `ck_ai_operations_failure_code` CHECK (failure_code IS NULL OR (typeof(failure_code) = 'text' AND length(trim(failure_code)) BETWEEN 1 AND 80)),
  CONSTRAINT `ck_ai_operations_created_at` CHECK (typeof(created_at_ms) = 'integer'),
  CONSTRAINT `ck_ai_operations_started_at` CHECK (started_at_ms IS NULL OR (typeof(started_at_ms) = 'integer' AND started_at_ms >= created_at_ms)),
  CONSTRAINT `ck_ai_operations_lease` CHECK (lease_expires_at_ms IS NULL OR (typeof(lease_expires_at_ms) = 'integer' AND started_at_ms IS NOT NULL AND lease_expires_at_ms > started_at_ms)),
  CONSTRAINT `ck_ai_operations_completed_at` CHECK (completed_at_ms IS NULL OR (typeof(completed_at_ms) = 'integer' AND completed_at_ms >= COALESCE(started_at_ms, created_at_ms))),
  CONSTRAINT `ck_ai_operations_lifecycle` CHECK (CASE WHEN status = 'reserved' THEN started_at_ms IS NULL AND lease_expires_at_ms IS NULL AND completed_at_ms IS NULL AND used_provider IS NULL AND response_digest IS NULL AND result_revision IS NULL AND failure_code IS NULL WHEN status = 'in_progress' THEN typeof(started_at_ms) = 'integer' AND typeof(lease_expires_at_ms) = 'integer' AND lease_expires_at_ms > started_at_ms AND completed_at_ms IS NULL AND used_provider IS NULL AND response_digest IS NULL AND result_revision IS NULL AND failure_code IS NULL WHEN status = 'succeeded' THEN typeof(started_at_ms) = 'integer' AND lease_expires_at_ms IS NULL AND typeof(completed_at_ms) = 'integer' AND used_provider IS NOT NULL AND response_digest IS NOT NULL AND result_revision IS NOT NULL AND failure_code IS NULL WHEN status IN ('failed', 'uncertain', 'cancelled') THEN lease_expires_at_ms IS NULL AND typeof(completed_at_ms) = 'integer' AND used_provider IS NULL AND response_digest IS NULL AND result_revision IS NULL AND typeof(failure_code) = 'text' AND length(trim(failure_code)) BETWEEN 1 AND 80 ELSE 0 END)
);
-- Create index "uq_ai_operations_attempt_owner" to table: "ai_operations"
CREATE UNIQUE INDEX `uq_ai_operations_attempt_owner` ON `ai_operations` (`id`, `draft_id`, `operation_kind`);
-- Create index "uq_ai_operations_attempt_budget_owner" to table: "ai_operations"
CREATE UNIQUE INDEX `uq_ai_operations_attempt_budget_owner` ON `ai_operations` (`id`, `draft_id`, `operation_kind`, `budget_local_date`, `budget_timezone`);
-- Create index "idx_ai_operations_idempotency" to table: "ai_operations"
CREATE UNIQUE INDEX `idx_ai_operations_idempotency` ON `ai_operations` (`draft_id`, `idempotency_key`);
-- Create index "idx_ai_operations_active_draft" to table: "ai_operations"
CREATE UNIQUE INDEX `idx_ai_operations_active_draft` ON `ai_operations` (`draft_id`) WHERE status IN ('reserved', 'in_progress', 'uncertain');
-- Create index "idx_ai_operations_initial_success" to table: "ai_operations"
CREATE UNIQUE INDEX `idx_ai_operations_initial_success` ON `ai_operations` (`draft_id`) WHERE operation_kind = 'initial_evaluation' AND status = 'succeeded';
-- Create index "idx_ai_operations_daily_active" to table: "ai_operations"
CREATE UNIQUE INDEX `idx_ai_operations_daily_active` ON `ai_operations` (`draft_id`, `budget_local_date`) WHERE operation_kind = 'daily_update' AND status IN ('reserved', 'in_progress', 'uncertain');
-- Create index "idx_ai_operations_daily_success_trigger" to table: "ai_operations"
CREATE UNIQUE INDEX `idx_ai_operations_daily_success_trigger` ON `ai_operations` (`draft_id`, `trigger_digest`) WHERE operation_kind = 'daily_update' AND status = 'succeeded';
-- Create index "idx_ai_operations_status_lease" to table: "ai_operations"
CREATE INDEX `idx_ai_operations_status_lease` ON `ai_operations` (`status`, `lease_expires_at_ms`);
-- Create index "idx_ai_operations_draft_created" to table: "ai_operations"
CREATE INDEX `idx_ai_operations_draft_created` ON `ai_operations` (`draft_id`, `created_at_ms`, `id`);
-- Create "ai_operation_attempts" table
CREATE TABLE `ai_operation_attempts` (
  `operation_id` blob NOT NULL,
  `attempt_number` integer NOT NULL,
  `draft_id` blob NOT NULL,
  `operation_kind` text NOT NULL,
  `budget_slot` integer NOT NULL,
  `budget_local_date` text NULL,
  `budget_timezone` text NULL,
  `provider` text NOT NULL,
  `model` text NOT NULL,
  `outcome` text NOT NULL,
  `fallback_safe` integer NOT NULL DEFAULT 0,
  `http_status` integer NULL,
  `provider_request_id` text NULL,
  `prompt_tokens` integer NULL,
  `completion_tokens` integer NULL,
  `total_tokens` integer NULL,
  `reported_cost_microunits` integer NULL,
  `reported_cost_currency` text NULL,
  `reserved_at_ms` integer NOT NULL,
  `request_dispatched_at_ms` integer NULL,
  `completed_at_ms` integer NULL,
  PRIMARY KEY (`operation_id`, `attempt_number`),
  CONSTRAINT `fk_ai_operation_attempts_operation` FOREIGN KEY (`operation_id`, `draft_id`, `operation_kind`) REFERENCES `ai_operations` (`id`, `draft_id`, `operation_kind`) ON DELETE RESTRICT,
  CONSTRAINT `fk_ai_operation_attempts_budget_owner` FOREIGN KEY (`operation_id`, `draft_id`, `operation_kind`, `budget_local_date`, `budget_timezone`) REFERENCES `ai_operations` (`id`, `draft_id`, `operation_kind`, `budget_local_date`, `budget_timezone`) ON DELETE RESTRICT,
  CONSTRAINT `ck_ai_operation_attempts_operation_id` CHECK (typeof(operation_id) = 'blob' AND length(operation_id) = 16),
  CONSTRAINT `ck_ai_operation_attempts_draft_id` CHECK (typeof(draft_id) = 'blob' AND length(draft_id) = 16),
  CONSTRAINT `ck_ai_operation_attempts_number` CHECK (typeof(attempt_number) = 'integer' AND attempt_number >= 1),
  CONSTRAINT `ck_ai_operation_attempts_kind` CHECK (operation_kind IN ('initial_evaluation', 'daily_update')),
  CONSTRAINT `ck_ai_operation_attempts_budget` CHECK (CASE WHEN operation_kind = 'initial_evaluation' THEN budget_slot IN (1, 2) AND budget_local_date IS NULL AND budget_timezone IS NULL WHEN operation_kind = 'daily_update' THEN budget_slot = 1 AND typeof(budget_local_date) = 'text' AND date(budget_local_date) IS NOT NULL AND date(budget_local_date) = budget_local_date AND typeof(budget_timezone) = 'text' AND length(trim(budget_timezone)) BETWEEN 1 AND 64 ELSE 0 END),
  CONSTRAINT `ck_ai_operation_attempts_provider` CHECK (CASE WHEN operation_kind = 'initial_evaluation' THEN provider IN ('groq', 'openrouter', 'deepseek', 'huggingface') ELSE provider IN ('openrouter', 'deepseek', 'huggingface') END),
  CONSTRAINT `ck_ai_operation_attempts_fallback_provider` CHECK (operation_kind <> 'initial_evaluation' OR budget_slot <> 2 OR provider <> 'groq'),
  CONSTRAINT `ck_ai_operation_attempts_model` CHECK (typeof(model) = 'text' AND length(trim(model)) BETWEEN 1 AND 200),
  CONSTRAINT `ck_ai_operation_attempts_outcome` CHECK (outcome IN ('reserved', 'started', 'not_sent', 'success', 'transport', 'access_denied', 'credits_exhausted', 'rate_limited', 'refused', 'truncated', 'redirect', 'rejected', 'invalid_response', 'digest_mismatch', 'unsupported_evidence', 'timeout_or_uncertain', 'cancelled', 'evaluation_failed')),
  CONSTRAINT `ck_ai_operation_attempts_fallback_safe` CHECK (fallback_safe IN (0, 1) AND (outcome <> 'success' OR fallback_safe = 0) AND (fallback_safe = 0 OR (operation_kind = 'initial_evaluation' AND budget_slot = 1 AND provider = 'groq' AND outcome IN ('transport', 'access_denied', 'credits_exhausted', 'rate_limited')))),
  CONSTRAINT `ck_ai_operation_attempts_http_status` CHECK (http_status IS NULL OR (typeof(http_status) = 'integer' AND http_status BETWEEN 100 AND 599)),
  CONSTRAINT `ck_ai_operation_attempts_request_id` CHECK (provider_request_id IS NULL OR (typeof(provider_request_id) = 'text' AND length(provider_request_id) <= 256)),
  CONSTRAINT `ck_ai_operation_attempts_tokens` CHECK ((prompt_tokens IS NULL OR (typeof(prompt_tokens) = 'integer' AND prompt_tokens >= 0)) AND (completion_tokens IS NULL OR (typeof(completion_tokens) = 'integer' AND completion_tokens >= 0)) AND (total_tokens IS NULL OR (typeof(total_tokens) = 'integer' AND total_tokens >= 0))),
  CONSTRAINT `ck_ai_operation_attempts_cost` CHECK (CASE WHEN reported_cost_microunits IS NULL THEN reported_cost_currency IS NULL ELSE typeof(reported_cost_microunits) = 'integer' AND reported_cost_microunits >= 0 AND typeof(reported_cost_currency) = 'text' AND length(trim(reported_cost_currency)) = 3 END),
  CONSTRAINT `ck_ai_operation_attempts_reserved_at` CHECK (typeof(reserved_at_ms) = 'integer'),
  CONSTRAINT `ck_ai_operation_attempts_dispatch_time` CHECK (request_dispatched_at_ms IS NULL OR (typeof(request_dispatched_at_ms) = 'integer' AND request_dispatched_at_ms >= reserved_at_ms)),
  CONSTRAINT `ck_ai_operation_attempts_completed_at` CHECK (completed_at_ms IS NULL OR (typeof(completed_at_ms) = 'integer' AND completed_at_ms >= COALESCE(request_dispatched_at_ms, reserved_at_ms))),
  CONSTRAINT `ck_ai_operation_attempts_lifecycle` CHECK (CASE WHEN outcome = 'reserved' THEN request_dispatched_at_ms IS NULL AND completed_at_ms IS NULL AND fallback_safe = 0 WHEN outcome = 'not_sent' THEN request_dispatched_at_ms IS NULL AND typeof(completed_at_ms) = 'integer' AND fallback_safe = 0 WHEN outcome = 'started' THEN typeof(request_dispatched_at_ms) = 'integer' AND completed_at_ms IS NULL AND fallback_safe = 0 ELSE typeof(request_dispatched_at_ms) = 'integer' AND typeof(completed_at_ms) = 'integer' END)
);
-- Create index "uq_ai_operation_attempts_creation_slot" to table: "ai_operation_attempts"
CREATE UNIQUE INDEX `uq_ai_operation_attempts_creation_slot` ON `ai_operation_attempts` (`draft_id`, `budget_slot`) WHERE operation_kind = 'initial_evaluation' AND outcome <> 'not_sent';
-- Create index "uq_ai_operation_attempts_creation_provider" to table: "ai_operation_attempts"
CREATE UNIQUE INDEX `uq_ai_operation_attempts_creation_provider` ON `ai_operation_attempts` (`draft_id`, `provider`) WHERE operation_kind = 'initial_evaluation' AND outcome <> 'not_sent';
-- Create index "uq_ai_operation_attempts_creation_alternative" to table: "ai_operation_attempts"
CREATE UNIQUE INDEX `uq_ai_operation_attempts_creation_alternative` ON `ai_operation_attempts` (`draft_id`) WHERE operation_kind = 'initial_evaluation' AND provider <> 'groq' AND outcome <> 'not_sent';
-- Create index "uq_ai_operation_attempts_daily_slot" to table: "ai_operation_attempts"
CREATE UNIQUE INDEX `uq_ai_operation_attempts_daily_slot` ON `ai_operation_attempts` (`draft_id`, `budget_local_date`) WHERE operation_kind = 'daily_update' AND outcome <> 'not_sent';
-- Create index "idx_ai_operation_attempts_provider_time" to table: "ai_operation_attempts"
CREATE INDEX `idx_ai_operation_attempts_provider_time` ON `ai_operation_attempts` (`provider`, `reserved_at_ms`);
