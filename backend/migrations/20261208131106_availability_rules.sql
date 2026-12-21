-- Disable the enforcement of foreign-keys constraints
PRAGMA foreign_keys = off;
-- Create "new_availability_rules" table
CREATE TABLE `new_availability_rules` (
  `id` blob NOT NULL,
  `weekday` integer NOT NULL,
  `start_time` text NOT NULL,
  `end_time` text NOT NULL,
  `timezone` text NOT NULL,
  `effective_from` text NOT NULL,
  `effective_until` text NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_availability_rules_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_availability_rules_weekday` CHECK (weekday BETWEEN 0 AND 6),
  CONSTRAINT `ck_availability_rules_start_time` CHECK (length(start_time) = 5 AND start_time GLOB '[0-2][0-9]:[0-5][0-9]' AND CAST(substr(start_time, 1, 2) AS INTEGER) BETWEEN 0 AND 23),
  CONSTRAINT `ck_availability_rules_end_time` CHECK (length(end_time) = 5 AND end_time GLOB '[0-2][0-9]:[0-5][0-9]' AND CAST(substr(end_time, 1, 2) AS INTEGER) BETWEEN 0 AND 23),
  CONSTRAINT `ck_availability_rules_window` CHECK (end_time > start_time),
  CONSTRAINT `ck_availability_rules_timezone` CHECK (length(trim(timezone)) > 0 AND timezone <> 'Local'),
  CONSTRAINT `ck_availability_rules_effective_from` CHECK (length(effective_from) = 10 AND COALESCE(date(effective_from, '+0 days') = effective_from, 0)),
  CONSTRAINT `ck_availability_rules_effective_until` CHECK (effective_until IS NULL OR (length(effective_until) = 10 AND COALESCE(date(effective_until, '+0 days') = effective_until, 0) AND effective_until >= effective_from)),
  CONSTRAINT `ck_availability_rules_timestamps` CHECK (updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_availability_rules_revision` CHECK (revision > 0)
);
-- Copy rows from old table "availability_rules" to new temporary table "new_availability_rules"
INSERT INTO `new_availability_rules` (`id`, `weekday`, `start_time`, `end_time`, `timezone`, `effective_from`, `effective_until`, `created_at_ms`, `updated_at_ms`, `revision`, `deleted_at_ms`) SELECT `id`, `weekday`, `start_time`, `end_time`, `timezone`, `effective_from`, `effective_until`, `created_at_ms`, `updated_at_ms`, `revision`, `deleted_at_ms` FROM `availability_rules`;
-- Drop "availability_rules" table after copying rows
DROP TABLE `availability_rules`;
-- Rename temporary table "new_availability_rules" to "availability_rules"
ALTER TABLE `new_availability_rules` RENAME TO `availability_rules`;
-- Create index "idx_availability_rules_weekday_start" to table: "availability_rules"
CREATE INDEX `idx_availability_rules_weekday_start` ON `availability_rules` (`weekday`, `start_time`, `id`) WHERE deleted_at_ms IS NULL;
-- Create index "idx_availability_rules_effective_from" to table: "availability_rules"
CREATE INDEX `idx_availability_rules_effective_from` ON `availability_rules` (`effective_from`, `effective_until`) WHERE deleted_at_ms IS NULL;
-- Enable back the enforcement of foreign-keys constraints
PRAGMA foreign_keys = on;
