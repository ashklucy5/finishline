-- Disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- Create "new_projects" table
CREATE TABLE `new_projects` (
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
  `graph_revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_projects_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_projects_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_projects_status` CHECK (status IN ('planning', 'active', 'on_hold', 'completed', 'cancelled')),
  CONSTRAINT `ck_projects_priority` CHECK (priority BETWEEN 1 AND 5),
  CONSTRAINT `ck_projects_revision` CHECK (revision > 0),
  CONSTRAINT `ck_projects_graph_revision` CHECK (graph_revision > 0)
);
-- Copy rows from old table "projects" to new temporary table "new_projects"
INSERT INTO `new_projects` (`id`, `title`, `description`, `status`, `priority`, `start_date`, `target_date`, `timezone`, `created_at_ms`, `updated_at_ms`, `revision`, `deleted_at_ms`) SELECT `id`, `title`, `description`, `status`, `priority`, `start_date`, `target_date`, `timezone`, `created_at_ms`, `updated_at_ms`, `revision`, `deleted_at_ms` FROM `projects`;
-- Drop "projects" table after copying rows
DROP TABLE `projects`;
-- Rename temporary table "new_projects" to "projects"
ALTER TABLE `new_projects` RENAME TO `projects`;
-- Create index "idx_projects_status_target" to table: "projects"
CREATE INDEX `idx_projects_status_target` ON `projects` (`status`, `target_date`);
-- Create "graph_layouts" table
CREATE TABLE `graph_layouts` (
  `project_id` blob NOT NULL,
  `view_id` text NOT NULL,
  `node_id` blob NOT NULL,
  `x` real NOT NULL,
  `y` real NOT NULL,
  `pinned` integer NOT NULL DEFAULT 0,
  `revision` integer NOT NULL DEFAULT 1,
  `updated_at_ms` integer NOT NULL,
  PRIMARY KEY (`project_id`, `view_id`, `node_id`),
  CONSTRAINT `fk_graph_layouts_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_graph_layouts_project_id` CHECK (typeof(project_id) = 'blob' AND length(project_id) = 16),
  CONSTRAINT `ck_graph_layouts_node_id` CHECK (typeof(node_id) = 'blob' AND length(node_id) = 16),
  CONSTRAINT `ck_graph_layouts_view_id` CHECK (length(trim(view_id)) BETWEEN 1 AND 80),
  CONSTRAINT `ck_graph_layouts_coordinates` CHECK (x BETWEEN -1000000 AND 1000000 AND y BETWEEN -1000000 AND 1000000),
  CONSTRAINT `ck_graph_layouts_pinned` CHECK (pinned IN (0, 1)),
  CONSTRAINT `ck_graph_layouts_revision` CHECK (revision > 0)
);
-- Enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
