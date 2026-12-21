-- Create "availability_rules" table
CREATE TABLE `availability_rules` (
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
  CONSTRAINT `ck_availability_rules_effective_from` CHECK (length(effective_from) = 10 AND date(effective_from) IS NOT NULL),
  CONSTRAINT `ck_availability_rules_effective_until` CHECK (effective_until IS NULL OR (length(effective_until) = 10 AND date(effective_until) IS NOT NULL AND effective_until >= effective_from)),
  CONSTRAINT `ck_availability_rules_timestamps` CHECK (updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_availability_rules_revision` CHECK (revision > 0)
);
-- Create index "idx_availability_rules_weekday_start" to table: "availability_rules"
CREATE INDEX `idx_availability_rules_weekday_start` ON `availability_rules` (`weekday`, `start_time`, `id`) WHERE deleted_at_ms IS NULL;
-- Create index "idx_availability_rules_effective_from" to table: "availability_rules"
CREATE INDEX `idx_availability_rules_effective_from` ON `availability_rules` (`effective_from`, `effective_until`) WHERE deleted_at_ms IS NULL;
