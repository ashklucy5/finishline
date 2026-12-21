# ============================================================
# FINISHLINE
# AI OBJECTIVE OPERATIONS, REVISION AND REQUEST ALLOCATION
# ============================================================
#
# LOCKED POLICY
#
# OBJECTIVE CREATION:
#   Maximum 2 dispatched provider requests per objective.
#   Groq is the primary provider when configured.
#   At most one alternative provider request.
#
# AFTER CREATION:
#   Maximum 1 dispatched provider request per objective
#   per local calendar day.
#   Daily provider routing excludes Groq.
#
# AI TRIGGERS:
#   Initial objective creation.
#   Manually changed objective/task.
#   Explicit user-requested deadline suggestion.
#
# LOCAL OPERATIONS:
#   Deadline transitions require no AI request.
#   Reminders require no AI request.
#   Unchanged tasks require no AI request.
#   Silence requires no AI request.
#
# ACCOUNTING:
#   Reserve before dispatch.
#   Dispatched failures consume allocation.
#   Unconfirmed timeouts consume allocation.
#   Confirmed not_sent requests release allocation.
#
# IMPORTANT:
#   One objective owns one allocation ledger.
#   Tasks and subtasks share that allocation.
#
#   Go must enforce provider priority, fallback safety,
#   transactional approval and revision immutability.
#
# ============================================================


# ------------------------------------------------------------
# 1. OBJECTIVE DRAFTS
# ------------------------------------------------------------

table "ai_objective_drafts" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "current_revision" {
    type = integer
    null = false
  }

  column "status" {
    type = text
    null = false
  }

  # IANA timezone snapshot.
  # Examples: Asia/Tokyo, Europe/Berlin.
  column "timezone" {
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

  column "resolved_at_ms" {
    type = integer
    null = true
  }

  column "resolved_by" {
    type = text
    null = true
  }

  column "resolution_reason" {
    type = text
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  # Used by composite budget-owner relationships.
  index "uq_ai_objective_drafts_timezone_owner" {
    unique = true

    columns = [
      column.id,
      column.timezone
    ]
  }

  index "idx_ai_objective_drafts_status_updated" {
    columns = [
      column.status,
      column.updated_at_ms,
      column.id
    ]
  }

  check "ck_ai_objective_drafts_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_ai_objective_drafts_revision" {
    expr = "typeof(current_revision) = 'integer' AND current_revision >= 1"
  }

  check "ck_ai_objective_drafts_status" {
    expr = "status IN ('open', 'approved', 'rejected')"
  }

  check "ck_ai_objective_drafts_timezone" {
    expr = "typeof(timezone) = 'text' AND length(trim(timezone)) BETWEEN 1 AND 64"
  }

  check "ck_ai_objective_drafts_timestamps" {
    expr = "typeof(created_at_ms) = 'integer' AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= created_at_ms"
  }

  # No approved_project_id column exists or is required here.
  # Project ownership is recorded in ai_objective_draft_approvals.
  check "ck_ai_objective_drafts_resolution" {
    expr = "CASE WHEN status = 'open' THEN resolved_at_ms IS NULL AND resolved_by IS NULL AND resolution_reason IS NULL WHEN status = 'approved' THEN typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND typeof(resolved_by) = 'text' AND length(trim(resolved_by)) BETWEEN 1 AND 128 AND (resolution_reason IS NULL OR (typeof(resolution_reason) = 'text' AND length(resolution_reason) <= 2048)) WHEN status = 'rejected' THEN typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND typeof(resolved_by) = 'text' AND length(trim(resolved_by)) BETWEEN 1 AND 128 AND typeof(resolution_reason) = 'text' AND length(trim(resolution_reason)) BETWEEN 1 AND 2048 ELSE 0 END"
  }
}


# ------------------------------------------------------------
# 2. IMMUTABLE OBJECTIVE REVISIONS
# ------------------------------------------------------------

table "ai_objective_draft_revisions" {
  schema = schema.main

  column "draft_id" {
    type = blob
    null = false
  }

  column "revision" {
    type = integer
    null = false
  }

  column "parent_revision" {
    type = integer
    null = true
  }

  column "change_kind" {
    type = text
    null = false
  }

  column "actor" {
    type = text
    null = false
  }

  column "change_summary" {
    type = text
    null = true
  }

  # Snapshot of objective and planning input.
  column "input_json" {
    type = text
    null = false
  }

  column "input_digest" {
    type = blob
    null = false
  }

  # Proposed result.
  # It is not automatically an approved canonical change.
  column "proposal_json" {
    type = text
    null = true
  }

  column "proposal_digest" {
    type = blob
    null = true
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [
      column.draft_id,
      column.revision
    ]
  }

  foreign_key "fk_ai_objective_draft_revisions_draft" {
    columns = [column.draft_id]

    ref_columns = [
      table.ai_objective_drafts.column.id
    ]

    on_delete = RESTRICT
  }

  foreign_key "fk_ai_objective_draft_revisions_parent" {
    columns = [
      column.draft_id,
      column.parent_revision
    ]

    ref_columns = [
      table.ai_objective_draft_revisions.column.draft_id,
      table.ai_objective_draft_revisions.column.revision
    ]

    on_delete = RESTRICT
  }

  index "idx_ai_objective_draft_revisions_created" {
    columns = [
      column.draft_id,
      column.created_at_ms,
      column.revision
    ]
  }

  # Exact parent key for approval verification.
  index "uq_ai_objective_draft_revisions_approval" {
    unique = true

    columns = [
      column.draft_id,
      column.revision,
      column.proposal_digest
    ]
  }

  check "ck_ai_objective_draft_revisions_id" {
    expr = "typeof(draft_id) = 'blob' AND length(draft_id) = 16"
  }

  check "ck_ai_objective_draft_revisions_revision" {
    expr = "typeof(revision) = 'integer' AND revision >= 1"
  }

  check "ck_ai_objective_draft_revisions_parent" {
    expr = "CASE WHEN revision = 1 THEN parent_revision IS NULL ELSE typeof(parent_revision) = 'integer' AND parent_revision = revision - 1 END"
  }

  check "ck_ai_objective_draft_revisions_change_kind" {
    expr = "change_kind IN ('created', 'input_edited', 'proposal_edited', 'initial_ai_evaluated', 'manual_change', 'daily_ai_updated', 'deadline_suggestion', 'combined_update')"
  }

  check "ck_ai_objective_draft_revisions_actor" {
    expr = "typeof(actor) = 'text' AND length(trim(actor)) BETWEEN 1 AND 128"
  }

  check "ck_ai_objective_draft_revisions_summary" {
    expr = "change_summary IS NULL OR (typeof(change_summary) = 'text' AND length(change_summary) <= 1024)"
  }

  check "ck_ai_objective_draft_revisions_input" {
    expr = "typeof(input_json) = 'text' AND length(CAST(input_json AS BLOB)) BETWEEN 1 AND 16777216"
  }

  check "ck_ai_objective_draft_revisions_input_digest" {
    expr = "typeof(input_digest) = 'blob' AND length(input_digest) = 32"
  }

  check "ck_ai_objective_draft_revisions_proposal" {
    expr = "CASE WHEN proposal_json IS NULL THEN proposal_digest IS NULL ELSE typeof(proposal_json) = 'text' AND length(CAST(proposal_json AS BLOB)) BETWEEN 1 AND 8388608 AND typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32 END"
  }

  check "ck_ai_objective_draft_revisions_created_at" {
    expr = "typeof(created_at_ms) = 'integer'"
  }
}


# ------------------------------------------------------------
# 3. EXACT OBJECTIVE APPROVAL
# ------------------------------------------------------------

table "ai_objective_draft_approvals" {
  schema = schema.main

  column "draft_id" {
    type = blob
    null = false
  }

  column "approved_revision" {
    type = integer
    null = false
  }

  column "approved_proposal_digest" {
    type = blob
    null = false
  }

  column "project_id" {
    type = blob
    null = false
  }

  column "approved_by" {
    type = text
    null = false
  }

  column "approved_at_ms" {
    type = integer
    null = false
  }

  # One initial approval record per objective draft.
  primary_key {
    columns = [column.draft_id]
  }

  foreign_key "fk_ai_objective_draft_approvals_draft" {
    columns = [column.draft_id]

    ref_columns = [
      table.ai_objective_drafts.column.id
    ]

    on_delete = RESTRICT
  }

  # Exact revision AND exact proposal digest.
  foreign_key "fk_ai_objective_draft_approvals_revision" {
    columns = [
      column.draft_id,
      column.approved_revision,
      column.approved_proposal_digest
    ]

    ref_columns = [
      table.ai_objective_draft_revisions.column.draft_id,
      table.ai_objective_draft_revisions.column.revision,
      table.ai_objective_draft_revisions.column.proposal_digest
    ]

    on_delete = RESTRICT
  }

  foreign_key "fk_ai_objective_draft_approvals_project" {
    columns = [column.project_id]

    ref_columns = [
      table.projects.column.id
    ]

    on_delete = RESTRICT
  }

  # A Project may have multiple objective drafts.
  # Therefore project_id is deliberately NOT unique.
  index "idx_ai_objective_draft_approvals_project" {
    columns = [column.project_id]
  }

  check "ck_ai_objective_draft_approvals_draft_id" {
    expr = "typeof(draft_id) = 'blob' AND length(draft_id) = 16"
  }

  check "ck_ai_objective_draft_approvals_revision" {
    expr = "typeof(approved_revision) = 'integer' AND approved_revision >= 1"
  }

  check "ck_ai_objective_draft_approvals_digest" {
    expr = "typeof(approved_proposal_digest) = 'blob' AND length(approved_proposal_digest) = 32"
  }

  check "ck_ai_objective_draft_approvals_project" {
    expr = "typeof(project_id) = 'blob' AND length(project_id) = 16"
  }

  check "ck_ai_objective_draft_approvals_actor" {
    expr = "typeof(approved_by) = 'text' AND length(trim(approved_by)) BETWEEN 1 AND 128"
  }

  check "ck_ai_objective_draft_approvals_timestamp" {
    expr = "typeof(approved_at_ms) = 'integer'"
  }
}


# ------------------------------------------------------------
# 4. LOGICAL AI OPERATIONS
# ------------------------------------------------------------

table "ai_operations" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "draft_id" {
    type = blob
    null = false
  }

  column "draft_revision" {
    type = integer
    null = false
  }

  column "operation_kind" {
    type = text
    null = false
  }

  column "trigger_kind" {
    type = text
    null = false
  }

  column "actor" {
    type = text
    null = false
  }

  column "idempotency_key" {
    type = text
    null = false
  }

  column "request_digest" {
    type = blob
    null = false
  }

  # Identifies the exact eligible manual change or
  # explicit deadline-suggestion event.
  column "trigger_digest" {
    type = blob
    null = true
  }

  # Local calendar date of the daily allocation.
  column "budget_local_date" {
    type = text
    null = true
  }

  # IANA timezone snapshot used for that allocation.
  column "budget_timezone" {
    type = text
    null = true
  }

  column "status" {
    type = text
    null = false
  }

  column "requested_provider" {
    type = text
    null = false
  }

  column "used_provider" {
    type = text
    null = true
  }

  column "response_digest" {
    type = blob
    null = true
  }

  column "result_revision" {
    type = integer
    null = true
  }

  column "failure_code" {
    type = text
    null = true
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "started_at_ms" {
    type = integer
    null = true
  }

  column "lease_expires_at_ms" {
    type = integer
    null = true
  }

  column "completed_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_ai_operations_draft" {
    columns = [column.draft_id]

    ref_columns = [
      table.ai_objective_drafts.column.id
    ]

    on_delete = RESTRICT
  }

  # Enforce the objective's original timezone for daily operations.
  # Initial evaluations have NULL budget_timezone and skip this composite FK.
  foreign_key "fk_ai_operations_budget_timezone" {
    columns = [
      column.draft_id,
      column.budget_timezone
    ]

    ref_columns = [
      table.ai_objective_drafts.column.id,
      table.ai_objective_drafts.column.timezone
    ]

    on_delete = RESTRICT
  }

  foreign_key "fk_ai_operations_input_revision" {
    columns = [
      column.draft_id,
      column.draft_revision
    ]

    ref_columns = [
      table.ai_objective_draft_revisions.column.draft_id,
      table.ai_objective_draft_revisions.column.revision
    ]

    on_delete = RESTRICT
  }

  foreign_key "fk_ai_operations_result_revision" {
    columns = [
      column.draft_id,
      column.result_revision
    ]

    ref_columns = [
      table.ai_objective_draft_revisions.column.draft_id,
      table.ai_objective_draft_revisions.column.revision
    ]

    on_delete = RESTRICT
  }

  # Parent key for the basic attempt-owner relationship.
  index "uq_ai_operations_attempt_owner" {
    unique = true

    columns = [
      column.id,
      column.draft_id,
      column.operation_kind
    ]
  }

  # Parent key for the STRICT daily-budget relationship.
  # Daily attempts must match the operation's date and timezone.
  index "uq_ai_operations_attempt_budget_owner" {
    unique = true

    columns = [
      column.id,
      column.draft_id,
      column.operation_kind,
      column.budget_local_date,
      column.budget_timezone
    ]
  }

  index "idx_ai_operations_idempotency" {
    unique = true

    columns = [
      column.draft_id,
      column.idempotency_key
    ]
  }

  # Only one active logical operation per objective.
  index "idx_ai_operations_active_draft" {
    unique = true

    columns = [column.draft_id]

    where = "status IN ('reserved', 'in_progress') OR (operation_kind = 'initial_evaluation' AND status = 'uncertain')"
  }

  # Only one successful initial evaluation per objective.
  index "idx_ai_operations_initial_success" {
    unique = true

    columns = [column.draft_id]

    where = "operation_kind = 'initial_evaluation' AND status = 'succeeded'"
  }

  # Only one active daily operation per objective and local date.
  index "idx_ai_operations_daily_active" {
    unique = true

    columns = [
      column.draft_id,
      column.budget_local_date
    ]

    where = "operation_kind = 'daily_update' AND status IN ('reserved', 'in_progress', 'uncertain')"
  }

  # Prevent a successful suggestion from being generated
  # repeatedly for the same triggering event.
  index "idx_ai_operations_daily_success_trigger" {
    unique = true

    columns = [
      column.draft_id,
      column.trigger_digest
    ]

    where = "operation_kind = 'daily_update' AND status = 'succeeded'"
  }

  index "idx_ai_operations_status_lease" {
    columns = [
      column.status,
      column.lease_expires_at_ms
    ]
  }

  index "idx_ai_operations_draft_created" {
    columns = [
      column.draft_id,
      column.created_at_ms,
      column.id
    ]
  }

  check "ck_ai_operations_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_ai_operations_draft_id" {
    expr = "typeof(draft_id) = 'blob' AND length(draft_id) = 16"
  }

  check "ck_ai_operations_draft_revision" {
    expr = "typeof(draft_revision) = 'integer' AND draft_revision >= 1"
  }

  check "ck_ai_operations_kind" {
    expr = "operation_kind IN ('initial_evaluation', 'daily_update')"
  }

  check "ck_ai_operations_trigger" {
    expr = "trigger_kind IN ('creation', 'manual_change', 'deadline_suggestion', 'combined_update')"
  }

  check "ck_ai_operations_actor" {
    expr = "typeof(actor) = 'text' AND length(trim(actor)) BETWEEN 1 AND 128"
  }

  check "ck_ai_operations_idempotency" {
    expr = "typeof(idempotency_key) = 'text' AND length(trim(idempotency_key)) BETWEEN 1 AND 128"
  }

  check "ck_ai_operations_request_digest" {
    expr = "typeof(request_digest) = 'blob' AND length(request_digest) = 32"
  }

  # Initial operations are Groq-first.
  # The Go router handles automatic fallback.
  #
  # Daily operations use auto routing that explicitly
  # excludes Groq, or a selected alternative provider.
  check "ck_ai_operations_requested_provider" {
    expr = "CASE WHEN operation_kind = 'initial_evaluation' THEN requested_provider IN ('auto', 'groq') ELSE requested_provider IN ('auto', 'openrouter', 'deepseek', 'huggingface') END"
  }

  check "ck_ai_operations_used_provider" {
    expr = "used_provider IS NULL OR used_provider IN ('groq', 'openrouter', 'deepseek', 'huggingface')"
  }

  # Daily updates require an explicit eligible trigger.
  # Initial evaluation has no daily budget date.
  check "ck_ai_operations_budget_policy" {
    expr = "CASE WHEN operation_kind = 'initial_evaluation' THEN trigger_kind = 'creation' AND trigger_digest IS NULL AND budget_local_date IS NULL AND budget_timezone IS NULL WHEN operation_kind = 'daily_update' THEN trigger_kind IN ('manual_change', 'deadline_suggestion', 'combined_update') AND typeof(trigger_digest) = 'blob' AND length(trigger_digest) = 32 AND typeof(budget_local_date) = 'text' AND date(budget_local_date) IS NOT NULL AND date(budget_local_date) = budget_local_date AND typeof(budget_timezone) = 'text' AND length(trim(budget_timezone)) BETWEEN 1 AND 64 ELSE 0 END"
  }

  check "ck_ai_operations_daily_provider" {
    expr = "operation_kind <> 'daily_update' OR used_provider IS NULL OR used_provider IN ('openrouter', 'deepseek', 'huggingface')"
  }

  check "ck_ai_operations_status" {
    expr = "status IN ('reserved', 'in_progress', 'succeeded', 'failed', 'uncertain', 'cancelled')"
  }

  check "ck_ai_operations_response_digest" {
    expr = "response_digest IS NULL OR (typeof(response_digest) = 'blob' AND length(response_digest) = 32)"
  }

  check "ck_ai_operations_result_revision" {
    expr = "result_revision IS NULL OR (typeof(result_revision) = 'integer' AND result_revision > draft_revision)"
  }

  check "ck_ai_operations_failure_code" {
    expr = "failure_code IS NULL OR (typeof(failure_code) = 'text' AND length(trim(failure_code)) BETWEEN 1 AND 80)"
  }

  check "ck_ai_operations_created_at" {
    expr = "typeof(created_at_ms) = 'integer'"
  }

  check "ck_ai_operations_started_at" {
    expr = "started_at_ms IS NULL OR (typeof(started_at_ms) = 'integer' AND started_at_ms >= created_at_ms)"
  }

  check "ck_ai_operations_lease" {
    expr = "lease_expires_at_ms IS NULL OR (typeof(lease_expires_at_ms) = 'integer' AND started_at_ms IS NOT NULL AND lease_expires_at_ms > started_at_ms)"
  }

  check "ck_ai_operations_completed_at" {
    expr = "completed_at_ms IS NULL OR (typeof(completed_at_ms) = 'integer' AND completed_at_ms >= COALESCE(started_at_ms, created_at_ms))"
  }

  check "ck_ai_operations_lifecycle" {
    expr = "CASE WHEN status = 'reserved' THEN started_at_ms IS NULL AND lease_expires_at_ms IS NULL AND completed_at_ms IS NULL AND used_provider IS NULL AND response_digest IS NULL AND result_revision IS NULL AND failure_code IS NULL WHEN status = 'in_progress' THEN typeof(started_at_ms) = 'integer' AND typeof(lease_expires_at_ms) = 'integer' AND lease_expires_at_ms > started_at_ms AND completed_at_ms IS NULL AND used_provider IS NULL AND response_digest IS NULL AND result_revision IS NULL AND failure_code IS NULL WHEN status = 'succeeded' THEN typeof(started_at_ms) = 'integer' AND lease_expires_at_ms IS NULL AND typeof(completed_at_ms) = 'integer' AND used_provider IS NOT NULL AND response_digest IS NOT NULL AND result_revision IS NOT NULL AND failure_code IS NULL WHEN status IN ('failed', 'uncertain', 'cancelled') THEN lease_expires_at_ms IS NULL AND typeof(completed_at_ms) = 'integer' AND used_provider IS NULL AND response_digest IS NULL AND result_revision IS NULL AND typeof(failure_code) = 'text' AND length(trim(failure_code)) BETWEEN 1 AND 80 ELSE 0 END"
  }
}


# ------------------------------------------------------------
# 5. PHYSICAL PROVIDER REQUESTS
# ------------------------------------------------------------

# One row represents one provider-request reservation.
#
# Creation:
#   Maximum two consumed slots per objective.
#
# Daily:
#   Maximum one consumed slot per objective per local date.
#
# A not_sent outcome releases the corresponding slot.
# Every dispatched outcome permanently consumes its slot.
#
# Go must verify fallback_safe before dispatching slot 2.
# Daily operations must never dispatch a second provider.
#
# attempt_number is the reservation sequence within one
# logical operation. budget_slot is the objective allocation.
# They are intentionally separate.

table "ai_operation_attempts" {
  schema = schema.main

  column "operation_id" {
    type = blob
    null = false
  }

  column "attempt_number" {
    type = integer
    null = false
  }

  column "draft_id" {
    type = blob
    null = false
  }

  column "operation_kind" {
    type = text
    null = false
  }

  column "budget_slot" {
    type = integer
    null = false
  }

  column "budget_local_date" {
    type = text
    null = true
  }

  column "budget_timezone" {
    type = text
    null = true
  }

  column "provider" {
    type = text
    null = false
  }

  column "model" {
    type = text
    null = false
  }

  column "outcome" {
    type = text
    null = false
  }

  column "fallback_safe" {
    type = integer
    null = false
    default = 0
  }

  column "http_status" {
    type = integer
    null = true
  }

  column "provider_request_id" {
    type = text
    null = true
  }

  column "prompt_tokens" {
    type = integer
    null = true
  }

  column "completion_tokens" {
    type = integer
    null = true
  }

  column "total_tokens" {
    type = integer
    null = true
  }

  column "reported_cost_microunits" {
    type = integer
    null = true
  }

  column "reported_cost_currency" {
    type = text
    null = true
  }

  column "reserved_at_ms" {
    type = integer
    null = false
  }

  column "request_dispatched_at_ms" {
    type = integer
    null = true
  }

  column "completed_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [
      column.operation_id,
      column.attempt_number
    ]
  }

  # Basic ownership relationship.
  foreign_key "fk_ai_operation_attempts_operation" {
    columns = [
      column.operation_id,
      column.draft_id,
      column.operation_kind
    ]

    ref_columns = [
      table.ai_operations.column.id,
      table.ai_operations.column.draft_id,
      table.ai_operations.column.operation_kind
    ]

    on_delete = RESTRICT
  }

  # STRICT budget relationship.
  #
  # For daily updates, both date and timezone are non-NULL.
  # SQLite therefore verifies that they match the parent
  # logical operation exactly.
  #
  # Creation operations use NULL budget dates and are
  # protected by the basic ownership relationship above.
  foreign_key "fk_ai_operation_attempts_budget_owner" {
    columns = [
      column.operation_id,
      column.draft_id,
      column.operation_kind,
      column.budget_local_date,
      column.budget_timezone
    ]

    ref_columns = [
      table.ai_operations.column.id,
      table.ai_operations.column.draft_id,
      table.ai_operations.column.operation_kind,
      table.ai_operations.column.budget_local_date,
      table.ai_operations.column.budget_timezone
    ]

    on_delete = RESTRICT
  }

  # ----------------------------------------------------------
  # CREATION ALLOCATION
  # ----------------------------------------------------------

  # One consumed creation slot per objective.
  index "uq_ai_operation_attempts_creation_slot" {
    unique = true

    columns = [
      column.draft_id,
      column.budget_slot
    ]

    where = "operation_kind = 'initial_evaluation' AND outcome <> 'not_sent'"
  }

  # The same provider cannot consume both creation slots.
  index "uq_ai_operation_attempts_creation_provider" {
    unique = true

    columns = [
      column.draft_id,
      column.provider
    ]

    where = "operation_kind = 'initial_evaluation' AND outcome <> 'not_sent'"
  }

  # At most one dispatched alternative-provider request per objective.
  # Confirmed not_sent reservations do not consume this allocation.
  index "uq_ai_operation_attempts_creation_alternative" {
    unique = true

    columns = [column.draft_id]

    where = "operation_kind = 'initial_evaluation' AND provider <> 'groq' AND outcome <> 'not_sent'"
  }

  # ----------------------------------------------------------
  # DAILY ALLOCATION
  # ----------------------------------------------------------

  # One consumed daily slot per objective and local date.
  index "uq_ai_operation_attempts_daily_slot" {
    unique = true

    columns = [
      column.draft_id,
      column.budget_local_date
    ]

    where = "operation_kind = 'daily_update' AND outcome <> 'not_sent'"
  }

  index "idx_ai_operation_attempts_provider_time" {
    columns = [
      column.provider,
      column.reserved_at_ms
    ]
  }

  check "ck_ai_operation_attempts_operation_id" {
    expr = "typeof(operation_id) = 'blob' AND length(operation_id) = 16"
  }

  check "ck_ai_operation_attempts_draft_id" {
    expr = "typeof(draft_id) = 'blob' AND length(draft_id) = 16"
  }

  check "ck_ai_operation_attempts_number" {
    expr = "typeof(attempt_number) = 'integer' AND attempt_number >= 1"
  }

  check "ck_ai_operation_attempts_kind" {
    expr = "operation_kind IN ('initial_evaluation', 'daily_update')"
  }

  # Creation has two slots.
  # Daily updates have exactly one slot.
  # Reservation numbers remain independent of allocation slots.
  check "ck_ai_operation_attempts_budget" {
    expr = "CASE WHEN operation_kind = 'initial_evaluation' THEN budget_slot IN (1, 2) AND budget_local_date IS NULL AND budget_timezone IS NULL WHEN operation_kind = 'daily_update' THEN budget_slot = 1 AND typeof(budget_local_date) = 'text' AND date(budget_local_date) IS NOT NULL AND date(budget_local_date) = budget_local_date AND typeof(budget_timezone) = 'text' AND length(trim(budget_timezone)) BETWEEN 1 AND 64 ELSE 0 END"
  }

  check "ck_ai_operation_attempts_provider" {
    expr = "CASE WHEN operation_kind = 'initial_evaluation' THEN provider IN ('groq', 'openrouter', 'deepseek', 'huggingface') ELSE provider IN ('openrouter', 'deepseek', 'huggingface') END"
  }

  # Slot 2 must be an alternative provider.
  # Slot 1 may also be an alternative if Groq is unavailable.
  # Go enforces Groq priority whenever Groq is configured.
  check "ck_ai_operation_attempts_fallback_provider" {
    expr = "operation_kind <> 'initial_evaluation' OR budget_slot <> 2 OR provider <> 'groq'"
  }

  check "ck_ai_operation_attempts_model" {
    expr = "typeof(model) = 'text' AND length(trim(model)) BETWEEN 1 AND 200"
  }

  check "ck_ai_operation_attempts_outcome" {
    expr = "outcome IN ('reserved', 'started', 'not_sent', 'success', 'transport', 'access_denied', 'credits_exhausted', 'rate_limited', 'refused', 'truncated', 'redirect', 'rejected', 'invalid_response', 'digest_mismatch', 'unsupported_evidence', 'timeout_or_uncertain', 'cancelled', 'evaluation_failed')"
  }

  # Only explicitly safe failure categories can permit fallback.
  # Timeouts and uncertain outcomes never permit automatic retry.
  check "ck_ai_operation_attempts_fallback_safe" {
    expr = "fallback_safe IN (0, 1) AND (outcome <> 'success' OR fallback_safe = 0) AND (fallback_safe = 0 OR (operation_kind = 'initial_evaluation' AND budget_slot = 1 AND provider = 'groq' AND (outcome IN ('transport', 'access_denied', 'credits_exhausted', 'rate_limited') OR (outcome = 'rejected' AND http_status IN (400, 404, 422)))))"
  }

  check "ck_ai_operation_attempts_http_status" {
    expr = "http_status IS NULL OR (typeof(http_status) = 'integer' AND http_status BETWEEN 100 AND 599)"
  }

  check "ck_ai_operation_attempts_request_id" {
    expr = "provider_request_id IS NULL OR (typeof(provider_request_id) = 'text' AND length(provider_request_id) <= 256)"
  }

  check "ck_ai_operation_attempts_tokens" {
    expr = "((prompt_tokens IS NULL OR (typeof(prompt_tokens) = 'integer' AND prompt_tokens >= 0)) AND (completion_tokens IS NULL OR (typeof(completion_tokens) = 'integer' AND completion_tokens >= 0)) AND (total_tokens IS NULL OR (typeof(total_tokens) = 'integer' AND total_tokens >= 0)))"
  }

  check "ck_ai_operation_attempts_cost" {
    expr = "CASE WHEN reported_cost_microunits IS NULL THEN reported_cost_currency IS NULL ELSE typeof(reported_cost_microunits) = 'integer' AND reported_cost_microunits >= 0 AND typeof(reported_cost_currency) = 'text' AND length(trim(reported_cost_currency)) = 3 END"
  }

  check "ck_ai_operation_attempts_reserved_at" {
    expr = "typeof(reserved_at_ms) = 'integer'"
  }

  check "ck_ai_operation_attempts_dispatch_time" {
    expr = "request_dispatched_at_ms IS NULL OR (typeof(request_dispatched_at_ms) = 'integer' AND request_dispatched_at_ms >= reserved_at_ms)"
  }

  check "ck_ai_operation_attempts_completed_at" {
    expr = "completed_at_ms IS NULL OR (typeof(completed_at_ms) = 'integer' AND completed_at_ms >= COALESCE(request_dispatched_at_ms, reserved_at_ms))"
  }

  check "ck_ai_operation_attempts_lifecycle" {
    expr = "CASE WHEN outcome = 'reserved' THEN request_dispatched_at_ms IS NULL AND completed_at_ms IS NULL AND fallback_safe = 0 WHEN outcome = 'not_sent' THEN request_dispatched_at_ms IS NULL AND typeof(completed_at_ms) = 'integer' AND fallback_safe = 0 WHEN outcome = 'started' THEN typeof(request_dispatched_at_ms) = 'integer' AND completed_at_ms IS NULL AND fallback_safe = 0 ELSE typeof(request_dispatched_at_ms) = 'integer' AND typeof(completed_at_ms) = 'integer' END"
  }
}
