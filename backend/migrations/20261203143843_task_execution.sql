-- Disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- Create "new_tasks" table
CREATE TABLE `new_tasks` (
  `id` blob NOT NULL,
  `project_id` blob NULL,
  `life_area_id` blob NULL,
  `milestone_id` blob NULL,
  `parent_task_id` blob NULL,
  `title` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `task_type` text NOT NULL DEFAULT 'task',
  `status` text NOT NULL DEFAULT 'ready',
  `priority` integer NOT NULL DEFAULT 3,
  `estimate_minutes` integer NULL,
  `estimate_min_minutes` integer NULL,
  `estimate_max_minutes` integer NULL,
  `deadline_kind` text NOT NULL DEFAULT 'flexible',
  `due_at_ms` integer NULL,
  `due_date` text NULL,
  `flexible_until_ms` integer NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_tasks_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_tasks_life_area` FOREIGN KEY (`life_area_id`) REFERENCES `life_areas` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_tasks_milestone` FOREIGN KEY (`milestone_id`) REFERENCES `milestones` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_tasks_parent` FOREIGN KEY (`parent_task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_tasks_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_tasks_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_tasks_parent` CHECK (parent_task_id IS NULL OR parent_task_id <> id),
  CONSTRAINT `ck_tasks_milestone_project` CHECK (milestone_id IS NULL OR project_id IS NOT NULL),
  CONSTRAINT `ck_tasks_type` CHECK (task_type IN ('task', 'habit', 'event')),
  CONSTRAINT `ck_tasks_status` CHECK (status IN ('ready', 'in_progress', 'on_hold', 'completed', 'cancelled')),
  CONSTRAINT `ck_tasks_priority` CHECK (priority BETWEEN 1 AND 5),
  CONSTRAINT `ck_tasks_estimate` CHECK (estimate_minutes IS NULL OR estimate_minutes >= 0),
  CONSTRAINT `ck_tasks_estimate_min` CHECK (estimate_min_minutes IS NULL OR (estimate_min_minutes >= 0 AND estimate_minutes IS NOT NULL AND estimate_min_minutes <= estimate_minutes)),
  CONSTRAINT `ck_tasks_estimate_max` CHECK (estimate_max_minutes IS NULL OR (estimate_max_minutes >= 0 AND estimate_minutes IS NOT NULL AND estimate_minutes <= estimate_max_minutes)),
  CONSTRAINT `ck_tasks_deadline_kind` CHECK (deadline_kind IN ('hard', 'flexible')),
  CONSTRAINT `ck_tasks_deadline_representation` CHECK (NOT (due_at_ms IS NOT NULL AND due_date IS NOT NULL)),
  CONSTRAINT `ck_tasks_deadline_date` CHECK (due_date IS NULL OR (length(due_date) = 10 AND date(due_date) IS NOT NULL)),
  CONSTRAINT `ck_tasks_flexible_boundary` CHECK (flexible_until_ms IS NULL OR (deadline_kind = 'flexible' AND (due_at_ms IS NOT NULL OR due_date IS NOT NULL) AND flexible_until_ms >= COALESCE(due_at_ms, CAST(strftime('%s', due_date) AS INTEGER) * 1000))),
  CONSTRAINT `ck_tasks_revision` CHECK (revision > 0)
);
-- Copy rows from old table "tasks" to new temporary table "new_tasks"
INSERT INTO `new_tasks` (`id`, `project_id`, `milestone_id`, `parent_task_id`, `title`, `description`, `task_type`, `status`, `priority`, `estimate_minutes`, `due_at_ms`, `due_date`, `created_at_ms`, `updated_at_ms`, `revision`, `deleted_at_ms`) SELECT `id`, `project_id`, `milestone_id`, `parent_task_id`, `title`, `description`, `task_type`, `status`, `priority`, `estimate_minutes`, `due_at_ms`, `due_date`, `created_at_ms`, `updated_at_ms`, `revision`, `deleted_at_ms` FROM `tasks`;
-- Drop "tasks" table after copying rows
DROP TABLE `tasks`;
-- Rename temporary table "new_tasks" to "tasks"
ALTER TABLE `new_tasks` RENAME TO `tasks`;
-- Create index "idx_tasks_project_status_due" to table: "tasks"
CREATE INDEX `idx_tasks_project_status_due` ON `tasks` (`project_id`, `status`, `due_at_ms`) WHERE project_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_life_area_status" to table: "tasks"
CREATE INDEX `idx_tasks_life_area_status` ON `tasks` (`life_area_id`, `status`) WHERE life_area_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_inbox_status_created" to table: "tasks"
CREATE INDEX `idx_tasks_inbox_status_created` ON `tasks` (`status`, `created_at_ms`) WHERE project_id IS NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_milestone_status" to table: "tasks"
CREATE INDEX `idx_tasks_milestone_status` ON `tasks` (`milestone_id`, `status`) WHERE milestone_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_parent" to table: "tasks"
CREATE INDEX `idx_tasks_parent` ON `tasks` (`parent_task_id`) WHERE parent_task_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create "task_goal_links" table
CREATE TABLE `task_goal_links` (
  `task_id` blob NOT NULL,
  `goal_id` blob NOT NULL,
  PRIMARY KEY (`task_id`, `goal_id`),
  CONSTRAINT `fk_task_goal_links_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_task_goal_links_goal` FOREIGN KEY (`goal_id`) REFERENCES `goals` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_task_goal_links_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_task_goal_links_goal_id` CHECK (typeof(goal_id) = 'blob' AND length(goal_id) = 16)
);
-- Create index "idx_task_goal_links_goal" to table: "task_goal_links"
CREATE INDEX `idx_task_goal_links_goal` ON `task_goal_links` (`goal_id`);
-- Create "task_deliverable_links" table
CREATE TABLE `task_deliverable_links` (
  `task_id` blob NOT NULL,
  `deliverable_id` blob NOT NULL,
  `role` text NOT NULL DEFAULT 'required',
  PRIMARY KEY (`task_id`, `deliverable_id`),
  CONSTRAINT `fk_task_deliverable_links_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_task_deliverable_links_deliverable` FOREIGN KEY (`deliverable_id`) REFERENCES `deliverables` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_task_deliverable_links_role` CHECK (role IN ('required', 'supporting'))
);
-- Create index "idx_task_deliverable_links_deliverable" to table: "task_deliverable_links"
CREATE INDEX `idx_task_deliverable_links_deliverable` ON `task_deliverable_links` (`deliverable_id`);
-- Create "task_definition_items" table
CREATE TABLE `task_definition_items` (
  `id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `title` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `required` integer NOT NULL DEFAULT 1,
  `position` integer NOT NULL DEFAULT 0,
  `status` text NOT NULL DEFAULT 'open',
  `evidence` text NOT NULL DEFAULT '',
  `waiver_reason` text NOT NULL DEFAULT '',
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `completed_at_ms` integer NULL,
  `waived_at_ms` integer NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_task_definition_items_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_task_definition_items_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_task_definition_items_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_task_definition_items_required` CHECK (required IN (0, 1)),
  CONSTRAINT `ck_task_definition_items_position` CHECK (position >= 0),
  CONSTRAINT `ck_task_definition_items_status` CHECK (status IN ('open', 'completed', 'waived')),
  CONSTRAINT `ck_task_definition_items_state` CHECK ((status = 'open' AND completed_at_ms IS NULL AND waived_at_ms IS NULL AND evidence = '' AND waiver_reason = '') OR (status = 'completed' AND completed_at_ms IS NOT NULL AND waived_at_ms IS NULL AND waiver_reason = '') OR (status = 'waived' AND completed_at_ms IS NULL AND waived_at_ms IS NOT NULL AND length(trim(waiver_reason)) > 0)),
  CONSTRAINT `ck_task_definition_items_timestamps` CHECK (updated_at_ms >= created_at_ms AND (completed_at_ms IS NULL OR (completed_at_ms >= created_at_ms AND completed_at_ms <= updated_at_ms)) AND (waived_at_ms IS NULL OR (waived_at_ms >= created_at_ms AND waived_at_ms <= updated_at_ms))),
  CONSTRAINT `ck_task_definition_items_revision` CHECK (revision > 0)
);
-- Create index "idx_task_definition_items_task_position" to table: "task_definition_items"
CREATE INDEX `idx_task_definition_items_task_position` ON `task_definition_items` (`task_id`, `position`, `created_at_ms`);
-- Create "task_completion_decisions" table
CREATE TABLE `task_completion_decisions` (
  `id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `mode` text NOT NULL,
  `explanation` text NOT NULL DEFAULT '',
  `decided_at_ms` integer NOT NULL,
  `task_revision` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_task_completion_decisions_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_task_completion_decisions_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_task_completion_decisions_mode` CHECK (mode IN ('normal', 'with_exceptions')),
  CONSTRAINT `ck_task_completion_decisions_exception` CHECK (mode <> 'with_exceptions' OR length(trim(explanation)) > 0),
  CONSTRAINT `ck_task_completion_decisions_revision` CHECK (task_revision >= 2)
);
-- Create index "idx_task_completion_decisions_task" to table: "task_completion_decisions"
CREATE INDEX `idx_task_completion_decisions_task` ON `task_completion_decisions` (`task_id`, `decided_at_ms`);
-- Create "task_completion_decision_items" table
CREATE TABLE `task_completion_decision_items` (
  `decision_id` blob NOT NULL,
  `task_id` blob NOT NULL,
  `item_id` blob NOT NULL,
  `item_revision` integer NOT NULL,
  `disposition` text NOT NULL DEFAULT 'not_outstanding',
  PRIMARY KEY (`decision_id`, `item_id`),
  CONSTRAINT `fk_completion_decision_items_decision` FOREIGN KEY (`decision_id`) REFERENCES `task_completion_decisions` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_completion_decision_items_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_completion_decision_items_item` FOREIGN KEY (`item_id`) REFERENCES `task_definition_items` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_completion_decision_items_revision` CHECK (item_revision > 0),
  CONSTRAINT `ck_completion_decision_items_disposition` CHECK (disposition IN ('not_outstanding', 'outstanding_required', 'waived_required', 'optional_outstanding'))
);
-- Create index "idx_completion_decision_items_item" to table: "task_completion_decision_items"
CREATE INDEX `idx_completion_decision_items_item` ON `task_completion_decision_items` (`item_id`);
-- Enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
