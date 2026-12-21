-- Create "commitments" table
CREATE TABLE `commitments` (
  `id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `supersedes_id` blob NULL,
  `plan_project_id` blob NULL,
  `plan_date` text NULL,
  `plan_time_zone` text NULL,
  `plan_version` integer NULL,
  `time_zone` text NOT NULL,
  `start_at_ms` integer NOT NULL,
  `end_at_ms` integer NOT NULL,
  `status` text NOT NULL,
  `resolution_reason` text NULL,
  `resolved_at_ms` integer NULL,
  `remaining_minutes` integer NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_commitments_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_commitments_previous` FOREIGN KEY (`supersedes_id`, `task_id`) REFERENCES `commitments` (`id`, `task_id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_commitments_plan` FOREIGN KEY (`plan_project_id`, `plan_date`, `plan_time_zone`, `plan_version`) REFERENCES `schedule_plan_versions` (`project_id`, `plan_date`, `time_zone`, `version`) ON DELETE RESTRICT,
  CONSTRAINT `ck_commitments_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_commitments_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_commitments_previous` CHECK ((supersedes_id IS NULL OR (typeof(supersedes_id) = 'blob' AND length(supersedes_id) = 16)) AND (supersedes_id IS NULL OR supersedes_id <> id)),
  CONSTRAINT `ck_commitments_plan_identity` CHECK ((plan_project_id IS NULL AND plan_date IS NULL AND plan_time_zone IS NULL AND plan_version IS NULL) OR (plan_project_id IS NOT NULL AND plan_date IS NOT NULL AND plan_time_zone IS NOT NULL AND plan_version IS NOT NULL AND typeof(plan_project_id) = 'blob' AND length(plan_project_id) = 16 AND typeof(plan_version) = 'integer' AND plan_version >= 1)),
  CONSTRAINT `ck_commitments_time_zone` CHECK (time_zone = trim(time_zone) AND length(time_zone) BETWEEN 1 AND 100 AND time_zone <> 'Local'),
  CONSTRAINT `ck_commitments_window` CHECK (typeof(start_at_ms) = 'integer' AND start_at_ms >= 0 AND typeof(end_at_ms) = 'integer' AND end_at_ms >= 0 AND end_at_ms > start_at_ms),
  CONSTRAINT `ck_commitments_status` CHECK (status IN ('committed', 'fulfilled', 'missed', 'postponed', 'cancelled')),
  CONSTRAINT `ck_commitments_reason` CHECK ((resolution_reason IS NULL OR (typeof(resolution_reason) = 'text' AND length(trim(resolution_reason)) BETWEEN 1 AND 2000))),
  CONSTRAINT `ck_commitments_resolution` CHECK ((status = 'committed' AND resolved_at_ms IS NULL AND resolution_reason IS NULL AND remaining_minutes IS NULL) OR (status <> 'committed' AND resolved_at_ms IS NOT NULL AND typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND resolved_at_ms <= updated_at_ms AND (status = 'fulfilled' OR resolution_reason IS NOT NULL))),
  CONSTRAINT `ck_commitments_remaining` CHECK ((remaining_minutes IS NULL OR (typeof(remaining_minutes) = 'integer' AND remaining_minutes >= 0)) AND (remaining_minutes IS NULL OR status IN ('missed','postponed'))),
  CONSTRAINT `ck_commitments_timestamps` CHECK (typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_commitments_revision` CHECK (typeof(revision) = 'integer' AND revision >= 1)
);
-- Create index "uq_commitments_id_task" to table: "commitments"
CREATE UNIQUE INDEX `uq_commitments_id_task` ON `commitments` (`id`, `task_id`);
-- Create index "uq_commitments_previous" to table: "commitments"
CREATE UNIQUE INDEX `uq_commitments_previous` ON `commitments` (`supersedes_id`) WHERE supersedes_id IS NOT NULL;
-- Create index "idx_commitments_active_window" to table: "commitments"
CREATE INDEX `idx_commitments_active_window` ON `commitments` (`start_at_ms`, `end_at_ms`) WHERE status = 'committed';
-- Create index "idx_commitments_task_history" to table: "commitments"
CREATE INDEX `idx_commitments_task_history` ON `commitments` (`task_id`, `created_at_ms`, `id`);
-- Create index "idx_commitments_status_end" to table: "commitments"
CREATE INDEX `idx_commitments_status_end` ON `commitments` (`status`, `end_at_ms`, `id`);
-- Create "focus_sessions" table
CREATE TABLE `focus_sessions` (
  `id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `commitment_id` blob NULL,
  `life_area_id` blob NULL,
  `task_type` text NOT NULL,
  `planned_minutes` integer NULL,
  `status` text NOT NULL,
  `active_slot` integer NULL,
  `lease_token` blob NULL,
  `lease_expires_at_ms` integer NULL,
  `started_at_ms` integer NOT NULL,
  `ended_at_ms` integer NULL,
  `last_observed_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_focus_sessions_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_focus_sessions_commitment` FOREIGN KEY (`commitment_id`, `task_id`) REFERENCES `commitments` (`id`, `task_id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_focus_sessions_category` FOREIGN KEY (`life_area_id`) REFERENCES `life_areas` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_focus_sessions_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_focus_sessions_task` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_focus_sessions_commitment` CHECK ((commitment_id IS NULL OR (typeof(commitment_id) = 'blob' AND length(commitment_id) = 16))),
  CONSTRAINT `ck_focus_sessions_category` CHECK ((life_area_id IS NULL OR (typeof(life_area_id) = 'blob' AND length(life_area_id) = 16))),
  CONSTRAINT `ck_focus_sessions_task_type` CHECK (task_type IN ('task', 'habit', 'event')),
  CONSTRAINT `ck_focus_sessions_planned` CHECK ((planned_minutes IS NULL OR (typeof(planned_minutes) = 'integer' AND planned_minutes >= 1))),
  CONSTRAINT `ck_focus_sessions_status` CHECK (status IN ('running', 'paused', 'ended', 'interrupted')),
  CONSTRAINT `ck_focus_sessions_lifecycle` CHECK ((status IN ('running','paused') AND active_slot IS NOT NULL AND typeof(active_slot) = 'integer' AND active_slot = 1 AND ended_at_ms IS NULL) OR (status IN ('ended','interrupted') AND active_slot IS NULL AND ended_at_ms IS NOT NULL AND typeof(ended_at_ms) = 'integer' AND ended_at_ms >= started_at_ms AND ended_at_ms <= updated_at_ms AND last_observed_at_ms <= ended_at_ms)),
  CONSTRAINT `ck_focus_sessions_lease` CHECK ((status IN ('running','paused') AND lease_token IS NOT NULL AND typeof(lease_token) = 'blob' AND length(lease_token) = 16 AND lease_expires_at_ms IS NOT NULL AND typeof(lease_expires_at_ms) = 'integer' AND lease_expires_at_ms > updated_at_ms) OR (status IN ('ended','interrupted') AND lease_token IS NULL AND lease_expires_at_ms IS NULL)),
  CONSTRAINT `ck_focus_sessions_clock` CHECK (typeof(started_at_ms) = 'integer' AND started_at_ms >= 0 AND typeof(last_observed_at_ms) = 'integer' AND last_observed_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND last_observed_at_ms >= started_at_ms AND updated_at_ms >= last_observed_at_ms),
  CONSTRAINT `ck_focus_sessions_revision` CHECK (typeof(revision) = 'integer' AND revision >= 1)
);
-- Create index "uq_focus_sessions_id_task" to table: "focus_sessions"
CREATE UNIQUE INDEX `uq_focus_sessions_id_task` ON `focus_sessions` (`id`, `task_id`);
-- Create index "uq_focus_sessions_one_active" to table: "focus_sessions"
CREATE UNIQUE INDEX `uq_focus_sessions_one_active` ON `focus_sessions` (`active_slot`) WHERE active_slot IS NOT NULL;
-- Create index "idx_focus_sessions_task_history" to table: "focus_sessions"
CREATE INDEX `idx_focus_sessions_task_history` ON `focus_sessions` (`task_id`, `started_at_ms`, `id`);
-- Create index "idx_focus_sessions_commitment" to table: "focus_sessions"
CREATE INDEX `idx_focus_sessions_commitment` ON `focus_sessions` (`commitment_id`, `started_at_ms`);
-- Create index "idx_focus_sessions_category_history" to table: "focus_sessions"
CREATE INDEX `idx_focus_sessions_category_history` ON `focus_sessions` (`life_area_id`, `task_type`, `status`, `ended_at_ms`);
-- Create "focus_segments" table
CREATE TABLE `focus_segments` (
  `session_id` blob NOT NULL,
  `sequence` integer NOT NULL,
  `started_at_ms` integer NOT NULL,
  `observed_through_ms` integer NOT NULL,
  `ended_at_ms` integer NULL,
  `end_reason` text NULL,
  PRIMARY KEY (`session_id`, `sequence`),
  CONSTRAINT `fk_focus_segments_session` FOREIGN KEY (`session_id`) REFERENCES `focus_sessions` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_focus_segments_session` CHECK (typeof(session_id) = 'blob' AND length(session_id) = 16),
  CONSTRAINT `ck_focus_segments_sequence` CHECK (typeof(sequence) = 'integer' AND sequence >= 1),
  CONSTRAINT `ck_focus_segments_clock` CHECK (typeof(started_at_ms) = 'integer' AND started_at_ms >= 0 AND typeof(observed_through_ms) = 'integer' AND observed_through_ms >= 0 AND observed_through_ms >= started_at_ms),
  CONSTRAINT `ck_focus_segments_end` CHECK ((ended_at_ms IS NULL AND end_reason IS NULL) OR (ended_at_ms IS NOT NULL AND typeof(ended_at_ms) = 'integer' AND ended_at_ms >= started_at_ms AND ended_at_ms = observed_through_ms AND end_reason IS NOT NULL AND end_reason IN ('paused','ended','interrupted')))
);
-- Create index "uq_focus_segments_one_open" to table: "focus_segments"
CREATE UNIQUE INDEX `uq_focus_segments_one_open` ON `focus_segments` (`session_id`) WHERE ended_at_ms IS NULL;
-- Create "focus_session_reviews" table
CREATE TABLE `focus_session_reviews` (
  `session_id` blob NOT NULL,
  `version` integer NOT NULL,
  `outcome` text NOT NULL,
  `confirmed_effort_ms` integer NOT NULL,
  `remaining_minutes` integer NULL,
  `obstacles` text NOT NULL DEFAULT '',
  `progress_note` text NOT NULL DEFAULT '',
  `next_action` text NOT NULL DEFAULT '',
  `reviewed_at_ms` integer NOT NULL,
  PRIMARY KEY (`session_id`, `version`),
  CONSTRAINT `fk_focus_session_reviews_session` FOREIGN KEY (`session_id`) REFERENCES `focus_sessions` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_focus_session_reviews_session` CHECK (typeof(session_id) = 'blob' AND length(session_id) = 16),
  CONSTRAINT `ck_focus_session_reviews_version` CHECK (typeof(version) = 'integer' AND version >= 1),
  CONSTRAINT `ck_focus_session_reviews_outcome` CHECK (outcome IN ('progressed', 'blocked', 'finished_work', 'abandoned', 'interrupted')),
  CONSTRAINT `ck_focus_session_reviews_effort` CHECK (typeof(confirmed_effort_ms) = 'integer' AND confirmed_effort_ms >= 0),
  CONSTRAINT `ck_focus_session_reviews_remaining` CHECK ((remaining_minutes IS NULL OR (typeof(remaining_minutes) = 'integer' AND remaining_minutes >= 0))),
  CONSTRAINT `ck_focus_session_reviews_notes` CHECK (length(obstacles) <= 4000 AND length(progress_note) <= 4000 AND length(next_action) <= 2000),
  CONSTRAINT `ck_focus_session_reviews_reviewed` CHECK (typeof(reviewed_at_ms) = 'integer' AND reviewed_at_ms >= 0)
);
-- Create "accountability_reviews" table
CREATE TABLE `accountability_reviews` (
  `id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `commitment_id` blob NULL,
  `decision` text NOT NULL,
  `reason` text NOT NULL,
  `next_action` text NOT NULL DEFAULT '',
  `reviewed_at_ms` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_accountability_reviews_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_accountability_reviews_commitment` FOREIGN KEY (`commitment_id`, `task_id`) REFERENCES `commitments` (`id`, `task_id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_accountability_reviews_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_accountability_reviews_task` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_accountability_reviews_commitment` CHECK ((commitment_id IS NULL OR (typeof(commitment_id) = 'blob' AND length(commitment_id) = 16))),
  CONSTRAINT `ck_accountability_reviews_decision` CHECK (decision IN ('continue', 'reduce_scope', 'renegotiate', 'defer', 'cancel', 'revise_plan')),
  CONSTRAINT `ck_accountability_reviews_reason` CHECK (typeof(reason) = 'text' AND length(trim(reason)) BETWEEN 1 AND 4000),
  CONSTRAINT `ck_accountability_reviews_next_action` CHECK (length(next_action) <= 2000),
  CONSTRAINT `ck_accountability_reviews_reviewed` CHECK (typeof(reviewed_at_ms) = 'integer' AND reviewed_at_ms >= 0)
);
-- Create index "idx_accountability_reviews_task_history" to table: "accountability_reviews"
CREATE INDEX `idx_accountability_reviews_task_history` ON `accountability_reviews` (`task_id`, `reviewed_at_ms`, `id`);
-- Create "reminder_rules" table
CREATE TABLE `reminder_rules` (
  `id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `commitment_id` blob NULL,
  `kind` text NOT NULL,
  `time_zone` text NOT NULL,
  `custom_due_at_ms` integer NULL,
  `commitment_offset_minutes` integer NULL,
  `enabled` integer NOT NULL DEFAULT 1,
  `quiet_start_minute` integer NULL,
  `quiet_end_minute` integer NULL,
  `max_retries` integer NOT NULL DEFAULT 3,
  `max_escalations` integer NOT NULL DEFAULT 0,
  `escalation_minutes` integer NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_reminder_rules_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_reminder_rules_commitment` FOREIGN KEY (`commitment_id`, `task_id`) REFERENCES `commitments` (`id`, `task_id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_reminder_rules_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_reminder_rules_task` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_reminder_rules_commitment` CHECK ((commitment_id IS NULL OR (typeof(commitment_id) = 'blob' AND length(commitment_id) = 16))),
  CONSTRAINT `ck_reminder_rules_kind` CHECK (kind IN ('deadline_before', 'deadline_after', 'custom', 'commitment_before')),
  CONSTRAINT `ck_reminder_rules_zone` CHECK (time_zone = trim(time_zone) AND length(time_zone) BETWEEN 1 AND 100 AND time_zone <> 'Local'),
  CONSTRAINT `ck_reminder_rules_schedule` CHECK ((kind IN ('deadline_before','deadline_after') AND commitment_id IS NULL AND custom_due_at_ms IS NULL AND commitment_offset_minutes IS NULL) OR (kind = 'custom' AND commitment_id IS NULL AND custom_due_at_ms IS NOT NULL AND typeof(custom_due_at_ms) = 'integer' AND custom_due_at_ms >= 0 AND commitment_offset_minutes IS NULL) OR (kind = 'commitment_before' AND commitment_id IS NOT NULL AND custom_due_at_ms IS NULL AND commitment_offset_minutes IS NOT NULL AND typeof(commitment_offset_minutes) = 'integer' AND commitment_offset_minutes >= 0)),
  CONSTRAINT `ck_reminder_rules_enabled` CHECK (typeof(enabled) = 'integer' AND enabled IN (0,1)),
  CONSTRAINT `ck_reminder_rules_quiet` CHECK ((quiet_start_minute IS NULL AND quiet_end_minute IS NULL) OR (quiet_start_minute IS NOT NULL AND quiet_end_minute IS NOT NULL AND typeof(quiet_start_minute) = 'integer' AND typeof(quiet_end_minute) = 'integer' AND quiet_start_minute BETWEEN 0 AND 1439 AND quiet_end_minute BETWEEN 0 AND 1439 AND quiet_start_minute <> quiet_end_minute)),
  CONSTRAINT `ck_reminder_rules_retries` CHECK (typeof(max_retries) = 'integer' AND max_retries BETWEEN 0 AND 10),
  CONSTRAINT `ck_reminder_rules_escalation` CHECK (typeof(max_escalations) = 'integer' AND max_escalations BETWEEN 0 AND 10 AND ((max_escalations = 0 AND escalation_minutes IS NULL) OR (max_escalations > 0 AND escalation_minutes IS NOT NULL AND typeof(escalation_minutes) = 'integer' AND escalation_minutes > 0))),
  CONSTRAINT `ck_reminder_rules_timestamps` CHECK (typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_reminder_rules_revision` CHECK (typeof(revision) = 'integer' AND revision >= 1)
);
-- Create index "uq_reminder_rules_id_task" to table: "reminder_rules"
CREATE UNIQUE INDEX `uq_reminder_rules_id_task` ON `reminder_rules` (`id`, `task_id`);
-- Create index "uq_reminder_rules_mandatory_rule" to table: "reminder_rules"
CREATE UNIQUE INDEX `uq_reminder_rules_mandatory_rule` ON `reminder_rules` (`task_id`, `kind`) WHERE kind IN ('deadline_before','deadline_after');
-- Create index "idx_reminder_rules_task_enabled" to table: "reminder_rules"
CREATE INDEX `idx_reminder_rules_task_enabled` ON `reminder_rules` (`task_id`, `enabled`, `id`);
-- Create index "idx_reminder_rules_commitment" to table: "reminder_rules"
CREATE INDEX `idx_reminder_rules_commitment` ON `reminder_rules` (`commitment_id`, `enabled`) WHERE commitment_id IS NOT NULL;
-- Create "reminder_instances" table
CREATE TABLE `reminder_instances` (
  `id` blob NOT NULL,
  `rule_id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `occurrence_key` text NOT NULL,
  `rule_revision` integer NOT NULL,
  `due_at_ms` integer NOT NULL,
  `available_at_ms` integer NOT NULL,
  `status` text NOT NULL,
  `lease_token` blob NULL,
  `lease_expires_at_ms` integer NULL,
  `attempt_count` integer NOT NULL DEFAULT 0,
  `escalation_level` integer NOT NULL DEFAULT 0,
  `registered_at_ms` integer NULL,
  `delivered_at_ms` integer NULL,
  `resolved_at_ms` integer NULL,
  `last_error` text NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_reminder_instances_rule` FOREIGN KEY (`rule_id`, `task_id`) REFERENCES `reminder_rules` (`id`, `task_id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_reminder_instances_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_reminder_instances_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_reminder_instances_rule` CHECK (typeof(rule_id) = 'blob' AND length(rule_id) = 16),
  CONSTRAINT `ck_reminder_instances_task` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_reminder_instances_occurrence` CHECK (typeof(occurrence_key) = 'text' AND length(trim(occurrence_key)) BETWEEN 1 AND 200),
  CONSTRAINT `ck_reminder_instances_rule_revision` CHECK (typeof(rule_revision) = 'integer' AND rule_revision >= 1),
  CONSTRAINT `ck_reminder_instances_due` CHECK (typeof(due_at_ms) = 'integer' AND due_at_ms >= 0 AND typeof(available_at_ms) = 'integer' AND available_at_ms >= 0 AND available_at_ms >= due_at_ms),
  CONSTRAINT `ck_reminder_instances_status` CHECK (status IN ('pending', 'leased', 'registered', 'delivered', 'snoozed', 'retry', 'acknowledged', 'dismissed', 'cancelled', 'failed')),
  CONSTRAINT `ck_reminder_instances_lease` CHECK ((status = 'leased' AND lease_token IS NOT NULL AND typeof(lease_token) = 'blob' AND length(lease_token) = 16 AND lease_expires_at_ms IS NOT NULL AND typeof(lease_expires_at_ms) = 'integer' AND lease_expires_at_ms > updated_at_ms) OR (status <> 'leased' AND lease_token IS NULL AND lease_expires_at_ms IS NULL)),
  CONSTRAINT `ck_reminder_instances_attempts` CHECK (typeof(attempt_count) = 'integer' AND attempt_count >= 0 AND typeof(escalation_level) = 'integer' AND escalation_level >= 0),
  CONSTRAINT `ck_reminder_instances_registered` CHECK ((registered_at_ms IS NULL OR (typeof(registered_at_ms) = 'integer' AND registered_at_ms >= 0)) AND (status <> 'registered' OR registered_at_ms IS NOT NULL)),
  CONSTRAINT `ck_reminder_instances_delivered` CHECK ((delivered_at_ms IS NULL OR (typeof(delivered_at_ms) = 'integer' AND delivered_at_ms >= 0)) AND (status <> 'delivered' OR delivered_at_ms IS NOT NULL)),
  CONSTRAINT `ck_reminder_instances_resolution` CHECK ((status IN ('acknowledged','dismissed','cancelled','failed') AND resolved_at_ms IS NOT NULL AND typeof(resolved_at_ms) = 'integer' AND resolved_at_ms >= created_at_ms AND resolved_at_ms <= updated_at_ms) OR (status NOT IN ('acknowledged','dismissed','cancelled','failed') AND resolved_at_ms IS NULL)),
  CONSTRAINT `ck_reminder_instances_error` CHECK ((last_error IS NULL OR (typeof(last_error) = 'text' AND length(trim(last_error)) BETWEEN 1 AND 1000))),
  CONSTRAINT `ck_reminder_instances_timestamps` CHECK (typeof(created_at_ms) = 'integer' AND created_at_ms >= 0 AND typeof(updated_at_ms) = 'integer' AND updated_at_ms >= 0 AND updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_reminder_instances_revision` CHECK (typeof(revision) = 'integer' AND revision >= 1)
);
-- Create index "uq_reminder_instances_occurrence" to table: "reminder_instances"
CREATE UNIQUE INDEX `uq_reminder_instances_occurrence` ON `reminder_instances` (`rule_id`, `occurrence_key`, `escalation_level`);
-- Create index "idx_reminder_instances_due" to table: "reminder_instances"
CREATE INDEX `idx_reminder_instances_due` ON `reminder_instances` (`status`, `available_at_ms`, `id`) WHERE status IN ('pending','snoozed','retry');
-- Create index "idx_reminder_instances_lease" to table: "reminder_instances"
CREATE INDEX `idx_reminder_instances_lease` ON `reminder_instances` (`lease_expires_at_ms`, `id`) WHERE status = 'leased';
-- Create index "idx_reminder_instances_task_status" to table: "reminder_instances"
CREATE INDEX `idx_reminder_instances_task_status` ON `reminder_instances` (`task_id`, `status`, `due_at_ms`, `id`);
-- Create index "idx_reminder_instances_rule_status" to table: "reminder_instances"
CREATE INDEX `idx_reminder_instances_rule_status` ON `reminder_instances` (`rule_id`, `status`);
