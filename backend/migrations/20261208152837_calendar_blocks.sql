-- Create "calendar_blocks" table
CREATE TABLE `calendar_blocks` (
  `id` blob NOT NULL,
  `title` text NOT NULL,
  `description` text NOT NULL DEFAULT '',
  `block_type` text NOT NULL,
  `source` text NOT NULL DEFAULT 'manual',
  `start_at_ms` integer NOT NULL,
  `end_at_ms` integer NOT NULL,
  `time_zone` text NOT NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `deleted_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `ck_calendar_blocks_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_calendar_blocks_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_calendar_blocks_type` CHECK (block_type IN ('external_commitment', 'protected_time', 'break', 'unavailable')),
  CONSTRAINT `ck_calendar_blocks_source` CHECK (source IN ('manual', 'system')),
  CONSTRAINT `ck_calendar_blocks_interval` CHECK (end_at_ms > start_at_ms),
  CONSTRAINT `ck_calendar_blocks_time_zone` CHECK (length(trim(time_zone)) BETWEEN 1 AND 100 AND time_zone <> 'Local'),
  CONSTRAINT `ck_calendar_blocks_timestamps` CHECK (updated_at_ms >= created_at_ms),
  CONSTRAINT `ck_calendar_blocks_revision` CHECK (revision > 0),
  CONSTRAINT `ck_calendar_blocks_deleted_at` CHECK (deleted_at_ms IS NULL OR (deleted_at_ms >= created_at_ms AND deleted_at_ms <= updated_at_ms))
);
-- Create index "idx_calendar_blocks_active_window" to table: "calendar_blocks"
CREATE INDEX `idx_calendar_blocks_active_window` ON `calendar_blocks` (`start_at_ms`, `end_at_ms`, `id`) WHERE deleted_at_ms IS NULL;
-- Create index "idx_calendar_blocks_active_type_start" to table: "calendar_blocks"
CREATE INDEX `idx_calendar_blocks_active_type_start` ON `calendar_blocks` (`block_type`, `start_at_ms`, `id`) WHERE deleted_at_ms IS NULL;
