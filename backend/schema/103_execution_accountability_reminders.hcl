# FINISHLINE - PHASE 7B: EXECUTION, ACCOUNTABILITY AND LOCAL REMINDERS
# Additive schema only. Existing task, calendar, planning and AI tables are unchanged.
# The service validates temporal transitions, overlap, and exact plan allocations;
# SQL constraints protect relational identity and structural lifecycle integrity.

# An explicit promise, never created by a tentative schedule preview.
# The optional composite foreign key identifies the exact saved planning version.
# Postponement closes the original and creates a new commitment linked to it.
# Dated commitment intervals are not duplicate calendar blocks.
table "commitments" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "supersedes_id" {
    type = blob
    null = true
  }

  column "plan_project_id" {
    type = blob
    null = true
  }

  column "plan_date" {
    type = text
    null = true
  }

  column "plan_time_zone" {
    type = text
    null = true
  }

  column "plan_version" {
    type = integer
    null = true
  }

  column "time_zone" {
    type = text
    null = false
  }

  column "start_at_ms" {
    type = integer
    null = false
  }

  column "end_at_ms" {
    type = integer
    null = false
  }

  column "status" {
    type = text
    null = false
  }

  column "resolution_reason" {
    type = text
    null = true
  }

  column "resolved_at_ms" {
    type = integer
    null = true
  }

  column "remaining_minutes" {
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

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_commitments_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_commitments_previous" {
    columns = [column.supersedes_id, column.task_id]
    ref_columns = [table.commitments.column.id, table.commitments.column.task_id]
    on_delete = RESTRICT
  }

  foreign_key "fk_commitments_plan" {
    columns = [column.plan_project_id, column.plan_date, column.plan_time_zone, column.plan_version]
    ref_columns = [table.schedule_plan_versions.column.project_id, table.schedule_plan_versions.column.plan_date, table.schedule_plan_versions.column.time_zone, table.schedule_plan_versions.column.version]
    on_delete = RESTRICT
  }

  index "uq_commitments_id_task" {
    columns = [column.id, column.task_id]
    unique = true
  }

  index "uq_commitments_previous" {
    columns = [column.supersedes_id]
    unique = true
    where = "supersedes_id IS NOT NULL"
  }

  index "idx_commitments_active_window" {
    columns = [column.start_at_ms, column.end_at_ms]
    where = "status = 'committed'"
  }

  index "idx_commitments_task_history" {
    columns = [column.task_id, column.created_at_ms, column.id]
  }

  index "idx_commitments_status_end" {
    columns = [column.status, column.end_at_ms, column.id]
  }

  check "ck_commitments_id" {
    expr = "(typeof(id) = 'blob' AND length(id) = 16)"
  }

  check "ck_commitments_task_id" {
    expr = "(typeof(task_id) = 'blob' AND length(task_id) = 16)"
  }

  check "ck_commitments_previous" {
    expr = "((supersedes_id IS NULL OR (typeof(supersedes_id) = 'blob' AND length(supersedes_id) = 16)) AND (supersedes_id IS NULL OR supersedes_id <> id))"
  }

  check "ck_commitments_plan_identity" {
    expr = "((plan_project_id IS NULL AND plan_date IS NULL AND plan_time_zone IS NULL AND plan_version IS NULL) OR (plan_project_id IS NOT NULL AND plan_date IS NOT NULL AND plan_time_zone IS NOT NULL AND plan_version IS NOT NULL AND typeof(plan_project_id) = 'blob' AND length(plan_project_id) = 16 AND typeof(plan_version) = 'integer' AND plan_version >= 1))"
  }

  check "ck_commitments_time_zone" {
    expr = "(time_zone = trim(time_zone) AND length(time_zone) BETWEEN 1 AND 100 AND time_zone <> 'Local')"
  }

  check "ck_commitments_window" {
    expr = "(typeof(start_at_ms) = 'integer' AND start_at_ms >= 0 AND typeof(end_at_ms) = 'integer' AND end_at_ms >= 0 AND end_at_ms > start_at_ms)"
  }

  check "ck_commitments_status" {
    expr = "(status IN ('committed', 'fulfilled', 'missed', 'postponed', 'cancelled'))"
  }

  check "ck_commitments_reason" {
    expr = "((resolution_reason IS NULL OR (typeof(resolution_reason) = 'text' AND length(trim(resolution_reason)) BETWEEN 1 AND 2000)))"
  }

  check "ck_commitments_resolution" {
    expr = "((status = 'committed' AND resolved_at_ms IS NULL AND resolution_reason IS NULL AND remaining_minutes IS NULL) OR (status <> 'committed' AND resolved_at_ms IS NOT NULL AND typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND resolved_at_ms <= updated_at_ms AND (status = 'fulfilled' OR resolution_reason IS NOT NULL)))"
  }

  check "ck_commitments_remaining" {
    expr = "((remaining_minutes IS NULL OR (typeof(remaining_minutes) = 'integer' AND remaining_minutes >= 0)) AND (remaining_minutes IS NULL OR status IN ('missed','postponed')))"
  }

  check "ck_commitments_timestamps" {
    expr = "(typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND updated_at_ms >= created_at_ms)"
  }

  check "ck_commitments_revision" {
    expr = "(typeof(revision) = 'integer' AND revision >= 1)"
  }

}

# At most one locally active focus session; session completion is not task completion.
# The category and task type capture historic comparison context.
# A renewable lease prevents another process from recovering a live session.
table "focus_sessions" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "commitment_id" {
    type = blob
    null = true
  }

  column "life_area_id" {
    type = blob
    null = true
  }

  column "task_type" {
    type = text
    null = false
  }

  column "planned_minutes" {
    type = integer
    null = true
  }

  column "status" {
    type = text
    null = false
  }

  column "active_slot" {
    type = integer
    null = true
  }

  column "lease_token" {
    type = blob
    null = true
  }

  column "lease_expires_at_ms" {
    type = integer
    null = true
  }

  column "started_at_ms" {
    type = integer
    null = false
  }

  column "ended_at_ms" {
    type = integer
    null = true
  }

  column "last_observed_at_ms" {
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

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_focus_sessions_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_focus_sessions_commitment" {
    columns = [column.commitment_id, column.task_id]
    ref_columns = [table.commitments.column.id, table.commitments.column.task_id]
    on_delete = RESTRICT
  }

  foreign_key "fk_focus_sessions_category" {
    columns = [column.life_area_id]
    ref_columns = [table.life_areas.column.id]
    on_delete = RESTRICT
  }

  index "uq_focus_sessions_id_task" {
    columns = [column.id, column.task_id]
    unique = true
  }

  index "uq_focus_sessions_one_active" {
    columns = [column.active_slot]
    unique = true
    where = "active_slot IS NOT NULL"
  }

  index "idx_focus_sessions_task_history" {
    columns = [column.task_id, column.started_at_ms, column.id]
  }

  index "idx_focus_sessions_commitment" {
    columns = [column.commitment_id, column.started_at_ms]
  }

  index "idx_focus_sessions_category_history" {
    columns = [column.life_area_id, column.task_type, column.status, column.ended_at_ms]
  }

  check "ck_focus_sessions_id" {
    expr = "(typeof(id) = 'blob' AND length(id) = 16)"
  }

  check "ck_focus_sessions_task" {
    expr = "(typeof(task_id) = 'blob' AND length(task_id) = 16)"
  }

  check "ck_focus_sessions_commitment" {
    expr = "((commitment_id IS NULL OR (typeof(commitment_id) = 'blob' AND length(commitment_id) = 16)))"
  }

  check "ck_focus_sessions_category" {
    expr = "((life_area_id IS NULL OR (typeof(life_area_id) = 'blob' AND length(life_area_id) = 16)))"
  }

  check "ck_focus_sessions_task_type" {
    expr = "(task_type IN ('task', 'habit', 'event'))"
  }

  check "ck_focus_sessions_planned" {
    expr = "((planned_minutes IS NULL OR (typeof(planned_minutes) = 'integer' AND planned_minutes >= 1)))"
  }

  check "ck_focus_sessions_status" {
    expr = "(status IN ('running', 'paused', 'ended', 'interrupted'))"
  }

  check "ck_focus_sessions_lifecycle" {
    expr = "((status IN ('running','paused') AND active_slot IS NOT NULL AND typeof(active_slot) = 'integer' AND active_slot = 1 AND ended_at_ms IS NULL) OR (status IN ('ended','interrupted') AND active_slot IS NULL AND ended_at_ms IS NOT NULL AND typeof(ended_at_ms) = 'integer' AND ended_at_ms >= started_at_ms AND ended_at_ms <= updated_at_ms AND last_observed_at_ms <= ended_at_ms))"
  }

  check "ck_focus_sessions_lease" {
    expr = "((status IN ('running','paused') AND lease_token IS NOT NULL AND typeof(lease_token) = 'blob' AND length(lease_token) = 16 AND lease_expires_at_ms IS NOT NULL AND typeof(lease_expires_at_ms) = 'integer' AND lease_expires_at_ms > updated_at_ms) OR (status IN ('ended','interrupted') AND lease_token IS NULL AND lease_expires_at_ms IS NULL))"
  }

  check "ck_focus_sessions_clock" {
    expr = "(typeof(started_at_ms) = 'integer' AND started_at_ms >= 0 AND typeof(last_observed_at_ms) = 'integer' AND last_observed_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND last_observed_at_ms >= started_at_ms AND updated_at_ms >= last_observed_at_ms)"
  }

  check "ck_focus_sessions_revision" {
    expr = "(typeof(revision) = 'integer' AND revision >= 1)"
  }

}

# Working intervals exclude paused time. Heartbeats only confirm measured active time.
# After a crash close at the last observed heartbeat, not the restart time.
table "focus_segments" {
  schema = schema.main

  column "session_id" {
    type = blob
    null = false
  }

  column "sequence" {
    type = integer
    null = false
  }

  column "started_at_ms" {
    type = integer
    null = false
  }

  column "observed_through_ms" {
    type = integer
    null = false
  }

  column "ended_at_ms" {
    type = integer
    null = true
  }

  column "end_reason" {
    type = text
    null = true
  }

  primary_key {
    columns = [column.session_id, column.sequence]
  }

  foreign_key "fk_focus_segments_session" {
    columns = [column.session_id]
    ref_columns = [table.focus_sessions.column.id]
    on_delete = RESTRICT
  }

  index "uq_focus_segments_one_open" {
    columns = [column.session_id]
    unique = true
    where = "ended_at_ms IS NULL"
  }

  check "ck_focus_segments_session" {
    expr = "(typeof(session_id) = 'blob' AND length(session_id) = 16)"
  }

  check "ck_focus_segments_sequence" {
    expr = "(typeof(sequence) = 'integer' AND sequence >= 1)"
  }

  check "ck_focus_segments_clock" {
    expr = "(typeof(started_at_ms) = 'integer' AND started_at_ms >= 0 AND typeof(observed_through_ms) = 'integer' AND observed_through_ms >= 0 AND observed_through_ms >= started_at_ms)"
  }

  check "ck_focus_segments_end" {
    expr = "((ended_at_ms IS NULL AND end_reason IS NULL) OR (ended_at_ms IS NOT NULL AND typeof(ended_at_ms) = 'integer' AND ended_at_ms >= started_at_ms AND ended_at_ms = observed_through_ms AND end_reason IS NOT NULL AND end_reason IN ('paused','ended','interrupted')))"
  }

}

# Append-only explicit session review; the latest version provides evidence.
# The service verifies confirmed effort against segment observations.
# Only canonically completed Tasks with trustworthy reviews enter the estimator.
table "focus_session_reviews" {
  schema = schema.main

  column "session_id" {
    type = blob
    null = false
  }

  column "version" {
    type = integer
    null = false
  }

  column "outcome" {
    type = text
    null = false
  }

  column "confirmed_effort_ms" {
    type = integer
    null = false
  }

  column "remaining_minutes" {
    type = integer
    null = true
  }

  column "obstacles" {
    type = text
    null = false
    default = ""
  }

  column "progress_note" {
    type = text
    null = false
    default = ""
  }

  column "next_action" {
    type = text
    null = false
    default = ""
  }

  column "reviewed_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [column.session_id, column.version]
  }

  foreign_key "fk_focus_session_reviews_session" {
    columns = [column.session_id]
    ref_columns = [table.focus_sessions.column.id]
    on_delete = RESTRICT
  }

  check "ck_focus_session_reviews_session" {
    expr = "(typeof(session_id) = 'blob' AND length(session_id) = 16)"
  }

  check "ck_focus_session_reviews_version" {
    expr = "(typeof(version) = 'integer' AND version >= 1)"
  }

  check "ck_focus_session_reviews_outcome" {
    expr = "(outcome IN ('progressed', 'blocked', 'finished_work', 'abandoned', 'interrupted'))"
  }

  check "ck_focus_session_reviews_effort" {
    expr = "(typeof(confirmed_effort_ms) = 'integer' AND confirmed_effort_ms >= 0)"
  }

  check "ck_focus_session_reviews_remaining" {
    expr = "((remaining_minutes IS NULL OR (typeof(remaining_minutes) = 'integer' AND remaining_minutes >= 0)))"
  }

  check "ck_focus_session_reviews_notes" {
    expr = "(length(obstacles) <= 4000 AND length(progress_note) <= 4000 AND length(next_action) <= 2000)"
  }

  check "ck_focus_session_reviews_reviewed" {
    expr = "(typeof(reviewed_at_ms) = 'integer' AND reviewed_at_ms >= 0)"
  }

}

# A review records a user decision, not authority to change a plan automatically.
# Repeated postponement counts derive from original commitment history.
table "accountability_reviews" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "commitment_id" {
    type = blob
    null = true
  }

  column "decision" {
    type = text
    null = false
  }

  column "reason" {
    type = text
    null = false
  }

  column "next_action" {
    type = text
    null = false
    default = ""
  }

  column "reviewed_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_accountability_reviews_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_accountability_reviews_commitment" {
    columns = [column.commitment_id, column.task_id]
    ref_columns = [table.commitments.column.id, table.commitments.column.task_id]
    on_delete = RESTRICT
  }

  index "idx_accountability_reviews_task_history" {
    columns = [column.task_id, column.reviewed_at_ms, column.id]
  }

  check "ck_accountability_reviews_id" {
    expr = "(typeof(id) = 'blob' AND length(id) = 16)"
  }

  check "ck_accountability_reviews_task" {
    expr = "(typeof(task_id) = 'blob' AND length(task_id) = 16)"
  }

  check "ck_accountability_reviews_commitment" {
    expr = "((commitment_id IS NULL OR (typeof(commitment_id) = 'blob' AND length(commitment_id) = 16)))"
  }

  check "ck_accountability_reviews_decision" {
    expr = "(decision IN ('continue', 'reduce_scope', 'renegotiate', 'defer', 'cancel', 'revise_plan'))"
  }

  check "ck_accountability_reviews_reason" {
    expr = "(typeof(reason) = 'text' AND length(trim(reason)) BETWEEN 1 AND 4000)"
  }

  check "ck_accountability_reviews_next_action" {
    expr = "(length(next_action) <= 2000)"
  }

  check "ck_accountability_reviews_reviewed" {
    expr = "(typeof(reviewed_at_ms) = 'integer' AND reviewed_at_ms >= 0)"
  }

}

# Mandatory root-deadline policies are ten minutes before and next local day after.
# The service reconciles mandatory rules from canonical root deadlines.
# Subtasks get only explicitly requested ordinary rules. No AI calls.
table "reminder_rules" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "commitment_id" {
    type = blob
    null = true
  }

  column "kind" {
    type = text
    null = false
  }

  column "time_zone" {
    type = text
    null = false
  }

  column "custom_due_at_ms" {
    type = integer
    null = true
  }

  column "commitment_offset_minutes" {
    type = integer
    null = true
  }

  column "enabled" {
    type = integer
    null = false
    default = 1
  }

  column "quiet_start_minute" {
    type = integer
    null = true
  }

  column "quiet_end_minute" {
    type = integer
    null = true
  }

  column "max_retries" {
    type = integer
    null = false
    default = 3
  }

  column "max_escalations" {
    type = integer
    null = false
    default = 0
  }

  column "escalation_minutes" {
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

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_reminder_rules_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_reminder_rules_commitment" {
    columns = [column.commitment_id, column.task_id]
    ref_columns = [table.commitments.column.id, table.commitments.column.task_id]
    on_delete = RESTRICT
  }

  index "uq_reminder_rules_id_task" {
    columns = [column.id, column.task_id]
    unique = true
  }

  index "uq_reminder_rules_mandatory_rule" {
    columns = [column.task_id, column.kind]
    unique = true
    where = "kind IN ('deadline_before','deadline_after')"
  }

  index "idx_reminder_rules_task_enabled" {
    columns = [column.task_id, column.enabled, column.id]
  }

  index "idx_reminder_rules_commitment" {
    columns = [column.commitment_id, column.enabled]
    where = "commitment_id IS NOT NULL"
  }

  check "ck_reminder_rules_id" {
    expr = "(typeof(id) = 'blob' AND length(id) = 16)"
  }

  check "ck_reminder_rules_task" {
    expr = "(typeof(task_id) = 'blob' AND length(task_id) = 16)"
  }

  check "ck_reminder_rules_commitment" {
    expr = "((commitment_id IS NULL OR (typeof(commitment_id) = 'blob' AND length(commitment_id) = 16)))"
  }

  check "ck_reminder_rules_kind" {
    expr = "(kind IN ('deadline_before', 'deadline_after', 'custom', 'commitment_before'))"
  }

  check "ck_reminder_rules_zone" {
    expr = "(time_zone = trim(time_zone) AND length(time_zone) BETWEEN 1 AND 100 AND time_zone <> 'Local')"
  }

  check "ck_reminder_rules_schedule" {
    expr = "((kind IN ('deadline_before','deadline_after') AND commitment_id IS NULL AND custom_due_at_ms IS NULL AND commitment_offset_minutes IS NULL) OR (kind = 'custom' AND commitment_id IS NULL AND custom_due_at_ms IS NOT NULL AND typeof(custom_due_at_ms) = 'integer' AND custom_due_at_ms >= 0 AND commitment_offset_minutes IS NULL) OR (kind = 'commitment_before' AND commitment_id IS NOT NULL AND custom_due_at_ms IS NULL AND commitment_offset_minutes IS NOT NULL AND typeof(commitment_offset_minutes) = 'integer' AND commitment_offset_minutes >= 0))"
  }

  check "ck_reminder_rules_enabled" {
    expr = "(typeof(enabled) = 'integer' AND enabled IN (0,1))"
  }

  check "ck_reminder_rules_quiet" {
    expr = "((quiet_start_minute IS NULL AND quiet_end_minute IS NULL) OR (quiet_start_minute IS NOT NULL AND quiet_end_minute IS NOT NULL AND typeof(quiet_start_minute) = 'integer' AND typeof(quiet_end_minute) = 'integer' AND quiet_start_minute BETWEEN 0 AND 1439 AND quiet_end_minute BETWEEN 0 AND 1439 AND quiet_start_minute <> quiet_end_minute))"
  }

  check "ck_reminder_rules_retries" {
    expr = "(typeof(max_retries) = 'integer' AND max_retries BETWEEN 0 AND 10)"
  }

  check "ck_reminder_rules_escalation" {
    expr = "(typeof(max_escalations) = 'integer' AND max_escalations BETWEEN 0 AND 10 AND ((max_escalations = 0 AND escalation_minutes IS NULL) OR (max_escalations > 0 AND escalation_minutes IS NOT NULL AND typeof(escalation_minutes) = 'integer' AND escalation_minutes > 0)))"
  }

  check "ck_reminder_rules_timestamps" {
    expr = "(typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND updated_at_ms >= created_at_ms)"
  }

  check "ck_reminder_rules_revision" {
    expr = "(typeof(revision) = 'integer' AND revision >= 1)"
  }

}

# Occurrence identity derives from rule, exact deadline/ordinary occurrence and escalation.
# The instance UUID is the platform idempotency key; platform registration is not delivery.
# Snooze, retry, acknowledgement, dismissal and cancellation are durable transitions.
# Transition/action audit events use the existing domain_events table in the same transaction.
table "reminder_instances" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "rule_id" {
    type = blob
    null = false
  }

  column "task_id" {
    type = blob
    null = false
  }

  column "occurrence_key" {
    type = text
    null = false
  }

  column "rule_revision" {
    type = integer
    null = false
  }

  column "due_at_ms" {
    type = integer
    null = false
  }

  column "available_at_ms" {
    type = integer
    null = false
  }

  column "status" {
    type = text
    null = false
  }

  column "lease_token" {
    type = blob
    null = true
  }

  column "lease_expires_at_ms" {
    type = integer
    null = true
  }

  column "attempt_count" {
    type = integer
    null = false
    default = 0
  }

  column "escalation_level" {
    type = integer
    null = false
    default = 0
  }

  column "registered_at_ms" {
    type = integer
    null = true
  }

  column "delivered_at_ms" {
    type = integer
    null = true
  }

  column "resolved_at_ms" {
    type = integer
    null = true
  }

  column "last_error" {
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

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_reminder_instances_rule" {
    columns = [column.rule_id, column.task_id]
    ref_columns = [table.reminder_rules.column.id, table.reminder_rules.column.task_id]
    on_delete = RESTRICT
  }

  foreign_key "fk_reminder_instances_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "uq_reminder_instances_occurrence" {
    columns = [column.rule_id, column.occurrence_key, column.escalation_level]
    unique = true
  }

  index "idx_reminder_instances_due" {
    columns = [column.status, column.available_at_ms, column.id]
    where = "status IN ('pending','snoozed','retry')"
  }

  index "idx_reminder_instances_lease" {
    columns = [column.lease_expires_at_ms, column.id]
    where = "status = 'leased'"
  }

  index "idx_reminder_instances_task_status" {
    columns = [column.task_id, column.status, column.due_at_ms, column.id]
  }

  index "idx_reminder_instances_rule_status" {
    columns = [column.rule_id, column.status]
  }

  check "ck_reminder_instances_id" {
    expr = "(typeof(id) = 'blob' AND length(id) = 16)"
  }

  check "ck_reminder_instances_rule" {
    expr = "(typeof(rule_id) = 'blob' AND length(rule_id) = 16)"
  }

  check "ck_reminder_instances_task" {
    expr = "(typeof(task_id) = 'blob' AND length(task_id) = 16)"
  }

  check "ck_reminder_instances_occurrence" {
    expr = "(typeof(occurrence_key) = 'text' AND length(trim(occurrence_key)) BETWEEN 1 AND 200)"
  }

  check "ck_reminder_instances_rule_revision" {
    expr = "(typeof(rule_revision) = 'integer' AND rule_revision >= 1)"
  }

  check "ck_reminder_instances_due" {
    expr = "(typeof(due_at_ms) = 'integer' AND due_at_ms >= 0 AND typeof(available_at_ms) = 'integer' AND available_at_ms >= 0 AND available_at_ms >= due_at_ms)"
  }

  check "ck_reminder_instances_status" {
    expr = "(status IN ('pending', 'leased', 'registered', 'delivered', 'snoozed', 'retry', 'acknowledged', 'dismissed', 'cancelled', 'failed'))"
  }

  check "ck_reminder_instances_lease" {
    expr = "((status = 'leased' AND lease_token IS NOT NULL AND typeof(lease_token) = 'blob' AND length(lease_token) = 16 AND lease_expires_at_ms IS NOT NULL AND typeof(lease_expires_at_ms) = 'integer' AND lease_expires_at_ms > updated_at_ms) OR (status <> 'leased' AND lease_token IS NULL AND lease_expires_at_ms IS NULL))"
  }

  check "ck_reminder_instances_attempts" {
    expr = "(typeof(attempt_count) = 'integer' AND attempt_count >= 0 AND typeof(escalation_level) = 'integer' AND escalation_level >= 0)"
  }

  check "ck_reminder_instances_registered" {
    expr = "((registered_at_ms IS NULL OR (typeof(registered_at_ms) = 'integer' AND registered_at_ms >= 0)) AND (status <> 'registered' OR registered_at_ms IS NOT NULL))"
  }

  check "ck_reminder_instances_delivered" {
    expr = "((delivered_at_ms IS NULL OR (typeof(delivered_at_ms) = 'integer' AND delivered_at_ms >= 0)) AND (status <> 'delivered' OR delivered_at_ms IS NOT NULL))"
  }

  check "ck_reminder_instances_resolution" {
    expr = "((status IN ('acknowledged','dismissed','cancelled','failed') AND resolved_at_ms IS NOT NULL AND typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND resolved_at_ms <= updated_at_ms) OR (status NOT IN ('acknowledged','dismissed','cancelled','failed') AND resolved_at_ms IS NULL))"
  }

  check "ck_reminder_instances_error" {
    expr = "((last_error IS NULL OR (typeof(last_error) = 'text' AND length(trim(last_error)) BETWEEN 1 AND 1000)))"
  }

  check "ck_reminder_instances_timestamps" {
    expr = "(typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND updated_at_ms >= created_at_ms)"
  }

  check "ck_reminder_instances_revision" {
    expr = "(typeof(revision) = 'integer' AND revision >= 1)"
  }

}

