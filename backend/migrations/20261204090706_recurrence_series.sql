-- Create "recurrence_series" table
CREATE TABLE `recurrence_series` (
  `id` blob NOT NULL,
  `template_task_id` blob NOT NULL,
  `frequency` text NOT NULL,
  `interval` integer NOT NULL,
  `weekdays_json` text NOT NULL DEFAULT '[]',
  `day_of_month` integer NOT NULL DEFAULT 0,
  `start_date` text NOT NULL,
  `local_time` text NOT NULL,
  `time_zone` text NOT NULL,
  `end_date` text NULL,
  `max_occurrences` integer NULL,
  `last_occurrence_key` text NULL,
  `next_occurrence_key` text NULL,
  `next_generation_at_ms` integer NULL,
  `generated_count` integer NOT NULL DEFAULT 0,
  `status` text NOT NULL DEFAULT 'active',
  `revision` integer NOT NULL DEFAULT 1,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `stopped_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_recurrence_series_template_task` FOREIGN KEY (`template_task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_recurrence_series_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_recurrence_series_template_id` CHECK (typeof(template_task_id) = 'blob' AND length(template_task_id) = 16),
  CONSTRAINT `ck_recurrence_series_frequency` CHECK (frequency IN ('daily', 'weekly', 'monthly')),
  CONSTRAINT `ck_recurrence_series_interval` CHECK (interval BETWEEN 1 AND 366),
  CONSTRAINT `ck_recurrence_series_day` CHECK (day_of_month = 0 OR day_of_month BETWEEN 1 AND 31),
  CONSTRAINT `ck_recurrence_series_start_date` CHECK (length(start_date) = 10 AND date(start_date) IS NOT NULL),
  CONSTRAINT `ck_recurrence_series_end_date` CHECK (end_date IS NULL OR (length(end_date) = 10 AND date(end_date) IS NOT NULL AND end_date >= start_date)),
  CONSTRAINT `ck_recurrence_series_timezone` CHECK (length(trim(time_zone)) > 0),
  CONSTRAINT `ck_recurrence_series_local_time` CHECK (length(local_time) = 5 AND substr(local_time, 3, 1) = ':'),
  CONSTRAINT `ck_recurrence_series_max_occurrences` CHECK (max_occurrences IS NULL OR max_occurrences > 0),
  CONSTRAINT `ck_recurrence_series_generated_count` CHECK (generated_count >= 0),
  CONSTRAINT `ck_recurrence_series_revision` CHECK (revision > 0),
  CONSTRAINT `ck_recurrence_series_status` CHECK (status IN ('active', 'paused', 'stopped', 'completed')),
  CONSTRAINT `ck_recurrence_series_cursor` CHECK ((status IN ('active', 'paused') AND next_occurrence_key IS NOT NULL AND next_generation_at_ms IS NOT NULL) OR (status IN ('stopped', 'completed') AND next_occurrence_key IS NULL AND next_generation_at_ms IS NULL)),
  CONSTRAINT `ck_recurrence_series_last_occurrence` CHECK ((generated_count = 0 AND last_occurrence_key IS NULL) OR (generated_count > 0 AND last_occurrence_key IS NOT NULL)),
  CONSTRAINT `ck_recurrence_series_stopped` CHECK ((status = 'stopped' AND stopped_at_ms IS NOT NULL) OR (status <> 'stopped' AND stopped_at_ms IS NULL))
);
-- Create index "idx_recurrence_series_status_next" to table: "recurrence_series"
CREATE INDEX `idx_recurrence_series_status_next` ON `recurrence_series` (`status`, `next_generation_at_ms`) WHERE status = 'active';
-- Create index "idx_recurrence_series_template" to table: "recurrence_series"
CREATE INDEX `idx_recurrence_series_template` ON `recurrence_series` (`template_task_id`);
-- Create "task_occurrences" table
CREATE TABLE `task_occurrences` (
  `series_id` blob NOT NULL,
  `occurrence_key` text NOT NULL,
  `task_id` blob NOT NULL,
  `scheduled_at_ms` integer NOT NULL,
  `generated_at_ms` integer NOT NULL,
  `sequence` integer NOT NULL,
  PRIMARY KEY (`series_id`, `occurrence_key`),
  CONSTRAINT `fk_task_occurrences_series` FOREIGN KEY (`series_id`) REFERENCES `recurrence_series` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_task_occurrences_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_task_occurrences_series_id` CHECK (typeof(series_id) = 'blob' AND length(series_id) = 16),
  CONSTRAINT `ck_task_occurrences_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_task_occurrences_key` CHECK (length(occurrence_key) = 16),
  CONSTRAINT `ck_task_occurrences_sequence` CHECK (sequence > 0),
  CONSTRAINT `ck_task_occurrences_timestamps` CHECK (scheduled_at_ms > 0 AND generated_at_ms > 0)
);
-- Create index "uq_task_occurrences_task" to table: "task_occurrences"
CREATE UNIQUE INDEX `uq_task_occurrences_task` ON `task_occurrences` (`task_id`);
-- Create index "uq_task_occurrences_sequence" to table: "task_occurrences"
CREATE UNIQUE INDEX `uq_task_occurrences_sequence` ON `task_occurrences` (`series_id`, `sequence`);
