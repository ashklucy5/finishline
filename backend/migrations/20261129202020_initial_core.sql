-- Create "life_areas" table
CREATE TABLE `life_areas` (
  `id` blob NOT NULL,
  `name` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `color` text NOT NULL DEFAULT '',
  `sort_order` integer NOT NULL DEFAULT 0,
  `archived_at_ms` integer NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_life_areas_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_life_areas_name` CHECK (length(trim(name)) > 0),
  CONSTRAINT `ck_life_areas_revision` CHECK (revision > 0)
);
-- Create index "uq_life_areas_name" to table: "life_areas"
CREATE UNIQUE INDEX `uq_life_areas_name` ON `life_areas` (`name`);
-- Create "goals" table
CREATE TABLE `goals` (
  `id` blob NOT NULL,
  `area_id` blob NOT NULL,
  `title` text NOT NULL,
  `outcome` text NOT NULL DEFAULT '',
  `success_criteria` text NOT NULL DEFAULT '',
  `target_date` text NULL,
  `status` text NOT NULL DEFAULT 'draft',
  `priority` integer NOT NULL DEFAULT 3,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_goals_life_area` FOREIGN KEY (`area_id`) REFERENCES `life_areas` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_goals_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_goals_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_goals_status` CHECK (status IN ('draft', 'active', 'paused', 'completed', 'cancelled')),
  CONSTRAINT `ck_goals_priority` CHECK (priority BETWEEN 1 AND 5),
  CONSTRAINT `ck_goals_revision` CHECK (revision > 0)
);
-- Create index "idx_goals_area_status" to table: "goals"
CREATE INDEX `idx_goals_area_status` ON `goals` (`area_id`, `status`);
-- Create "goal_metrics" table
CREATE TABLE `goal_metrics` (
  `id` blob NOT NULL,
  `goal_id` blob NOT NULL,
  `metric` text NOT NULL,
  `target_value` real NOT NULL,
  `current_value` real NOT NULL DEFAULT 0,
  `unit` text NOT NULL DEFAULT '',
  `direction` text NOT NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_goal_metrics_goal` FOREIGN KEY (`goal_id`) REFERENCES `goals` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_goal_metrics_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_goal_metrics_direction` CHECK (direction IN ('increase', 'decrease', 'maintain'))
);
-- Create index "idx_goal_metrics_goal" to table: "goal_metrics"
CREATE INDEX `idx_goal_metrics_goal` ON `goal_metrics` (`goal_id`);
-- Create "projects" table
CREATE TABLE `projects` (
  `id` blob NOT NULL,
  `title` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `status` text NOT NULL DEFAULT 'planning',
  `priority` integer NOT NULL DEFAULT 3,
  `start_date` text NULL,
  `target_date` text NULL,
  `timezone` text NOT NULL DEFAULT 'UTC',
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_projects_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_projects_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_projects_status` CHECK (status IN ('planning', 'active', 'on_hold', 'completed', 'cancelled')),
  CONSTRAINT `ck_projects_priority` CHECK (priority BETWEEN 1 AND 5),
  CONSTRAINT `ck_projects_revision` CHECK (revision > 0)
);
-- Create index "idx_projects_status_target" to table: "projects"
CREATE INDEX `idx_projects_status_target` ON `projects` (`status`, `target_date`);
-- Create "goal_projects" table
CREATE TABLE `goal_projects` (
  `goal_id` blob NOT NULL,
  `project_id` blob NOT NULL,
  `contribution_weight` real NOT NULL DEFAULT 1,
  PRIMARY KEY (`goal_id`, `project_id`),
  CONSTRAINT `fk_goal_projects_goal` FOREIGN KEY (`goal_id`) REFERENCES `goals` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_goal_projects_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_goal_projects_weight` CHECK (contribution_weight >= 0)
);
-- Create index "idx_goal_projects_project" to table: "goal_projects"
CREATE INDEX `idx_goal_projects_project` ON `goal_projects` (`project_id`);
-- Create "milestones" table
CREATE TABLE `milestones` (
  `id` blob NOT NULL,
  `project_id` blob NOT NULL,
  `title` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `target_at_ms` integer NULL,
  `sequence` integer NOT NULL DEFAULT 0,
  `status` text NOT NULL DEFAULT 'planned',
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_milestones_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_milestones_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_milestones_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_milestones_status` CHECK (status IN ('planned', 'in_progress', 'completed', 'missed', 'cancelled'))
);
-- Create index "uq_milestones_project_sequence" to table: "milestones"
CREATE UNIQUE INDEX `uq_milestones_project_sequence` ON `milestones` (`project_id`, `sequence`);
-- Create "deliverables" table
CREATE TABLE `deliverables` (
  `id` blob NOT NULL,
  `project_id` blob NOT NULL,
  `milestone_id` blob NULL,
  `title` text NOT NULL,
  `acceptance_criteria` text NOT NULL DEFAULT '',
  `status` text NOT NULL DEFAULT 'planned',
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_deliverables_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_deliverables_milestone` FOREIGN KEY (`milestone_id`) REFERENCES `milestones` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_deliverables_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_deliverables_status` CHECK (status IN ('planned', 'in_progress', 'accepted', 'rejected'))
);
-- Create index "idx_deliverables_project_status" to table: "deliverables"
CREATE INDEX `idx_deliverables_project_status` ON `deliverables` (`project_id`, `status`);
-- Create "capture_items" table
CREATE TABLE `capture_items` (
  `id` blob NOT NULL,
  `raw_text` text NOT NULL,
  `source` text NOT NULL DEFAULT 'manual',
  `captured_at_ms` integer NOT NULL,
  `status` text NOT NULL DEFAULT 'inbox',
  `processed_at_ms` integer NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_capture_items_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_capture_items_text` CHECK (length(trim(raw_text)) > 0),
  CONSTRAINT `ck_capture_items_status` CHECK (status IN ('inbox', 'processed', 'archived'))
);
-- Create index "idx_capture_items_status_captured" to table: "capture_items"
CREATE INDEX `idx_capture_items_status_captured` ON `capture_items` (`status`, `captured_at_ms`);
-- Create "tasks" table
CREATE TABLE `tasks` (
  `id` blob NOT NULL,
  `project_id` blob NULL,
  `milestone_id` blob NULL,
  `parent_task_id` blob NULL,
  `title` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `task_type` text NOT NULL DEFAULT 'task',
  `status` text NOT NULL DEFAULT 'ready',
  `priority` integer NOT NULL DEFAULT 3,
  `estimate_minutes` integer NULL,
  `due_at_ms` integer NULL,
  `due_date` text NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_tasks_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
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
  CONSTRAINT `ck_tasks_revision` CHECK (revision > 0)
);
-- Create index "idx_tasks_project_status_due" to table: "tasks"
CREATE INDEX `idx_tasks_project_status_due` ON `tasks` (`project_id`, `status`, `due_at_ms`) WHERE project_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_inbox_status_created" to table: "tasks"
CREATE INDEX `idx_tasks_inbox_status_created` ON `tasks` (`status`, `created_at_ms`) WHERE project_id IS NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_milestone_status" to table: "tasks"
CREATE INDEX `idx_tasks_milestone_status` ON `tasks` (`milestone_id`, `status`) WHERE milestone_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create index "idx_tasks_parent" to table: "tasks"
CREATE INDEX `idx_tasks_parent` ON `tasks` (`parent_task_id`) WHERE parent_task_id IS NOT NULL AND deleted_at_ms IS NULL;
-- Create "task_dependencies" table
CREATE TABLE `task_dependencies` (
  `predecessor_task_id` blob NOT NULL,
  `successor_task_id` blob NOT NULL,
  `dependency_type` text NOT NULL DEFAULT 'finish_to_start',
  `lag_minutes` integer NOT NULL DEFAULT 0,
  PRIMARY KEY (`predecessor_task_id`, `successor_task_id`),
  CONSTRAINT `fk_dependencies_predecessor` FOREIGN KEY (`predecessor_task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_dependencies_successor` FOREIGN KEY (`successor_task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_dependencies_not_self` CHECK (predecessor_task_id <> successor_task_id),
  CONSTRAINT `ck_dependencies_type` CHECK (dependency_type IN ('finish_to_start', 'start_to_start', 'finish_to_finish', 'start_to_finish')),
  CONSTRAINT `ck_dependencies_lag` CHECK (lag_minutes >= 0)
);
-- Create index "idx_dependencies_predecessor" to table: "task_dependencies"
CREATE INDEX `idx_dependencies_predecessor` ON `task_dependencies` (`predecessor_task_id`);
-- Create index "idx_dependencies_successor" to table: "task_dependencies"
CREATE INDEX `idx_dependencies_successor` ON `task_dependencies` (`successor_task_id`);
-- Create "tags" table
CREATE TABLE `tags` (
  `id` blob NOT NULL,
  `name` text NOT NULL,
  `color` text NOT NULL DEFAULT '',
  `created_at_ms` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_tags_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_tags_name` CHECK (length(trim(name)) > 0)
);
-- Create index "uq_tags_name" to table: "tags"
CREATE UNIQUE INDEX `uq_tags_name` ON `tags` (`name`);
-- Create "task_tags" table
CREATE TABLE `task_tags` (
  `task_id` blob NOT NULL,
  `tag_id` blob NOT NULL,
  PRIMARY KEY (`task_id`, `tag_id`),
  CONSTRAINT `fk_task_tags_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_task_tags_tag` FOREIGN KEY (`tag_id`) REFERENCES `tags` (`id`) ON DELETE RESTRICT
);
-- Create index "idx_task_tags_tag" to table: "task_tags"
CREATE INDEX `idx_task_tags_tag` ON `task_tags` (`tag_id`);
-- Create "domain_events" table
CREATE TABLE `domain_events` (
  `id` blob NOT NULL,
  `aggregate_type` text NOT NULL,
  `aggregate_id` blob NOT NULL,
  `event_type` text NOT NULL,
  `event_version` integer NOT NULL DEFAULT 1,
  `source_revision` integer NOT NULL DEFAULT 1,
  `payload_json` text NOT NULL DEFAULT '{}',
  `occurred_at_ms` integer NOT NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_domain_events_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_domain_events_aggregate_id` CHECK (typeof(aggregate_id) = 'blob' AND length(aggregate_id) = 16),
  CONSTRAINT `ck_domain_events_version` CHECK (event_version > 0 AND source_revision > 0)
);
-- Create index "idx_domain_events_aggregate_time" to table: "domain_events"
CREATE INDEX `idx_domain_events_aggregate_time` ON `domain_events` (`aggregate_type`, `aggregate_id`, `occurred_at_ms`);
