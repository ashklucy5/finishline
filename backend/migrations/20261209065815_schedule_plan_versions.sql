-- Create "schedule_plan_versions" table
CREATE TABLE `schedule_plan_versions` (
  `project_id` blob NOT NULL,
  `plan_date` text NOT NULL,
  `time_zone` text NOT NULL,
  `version` integer NOT NULL,
  `created_at_ms` integer NOT NULL,
  `snapshot_format` integer NOT NULL,
  `snapshot_json` text NOT NULL,
  PRIMARY KEY (`project_id`, `plan_date`, `time_zone`, `version`),
  CONSTRAINT `fk_schedule_plan_versions_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_schedule_plan_versions_date` CHECK (plan_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
  CONSTRAINT `ck_schedule_plan_versions_zone` CHECK (time_zone = trim(time_zone) AND length(time_zone) BETWEEN 1 AND 100 AND time_zone <> 'Local'),
  CONSTRAINT `ck_schedule_plan_versions_version` CHECK (typeof(version) = 'integer' AND version >= 1),
  CONSTRAINT `ck_schedule_plan_versions_format` CHECK (typeof(snapshot_format) = 'integer' AND snapshot_format >= 1),
  CONSTRAINT `ck_schedule_plan_versions_snapshot` CHECK (typeof(snapshot_json) = 'text' AND length(trim(snapshot_json)) > 0)
);
