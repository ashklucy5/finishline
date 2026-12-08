-- Create "notes" table
CREATE TABLE `notes` (
  `id` blob NOT NULL,
  `owner_type` text NOT NULL,
  `project_id` blob NULL,
  `task_id` blob NULL,
  `title` text NOT NULL,
  `body` text NOT NULL,
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `archived_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_notes_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `fk_notes_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_notes_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_notes_owner` CHECK ((owner_type = 'project' AND project_id IS NOT NULL AND task_id IS NULL) OR (owner_type = 'task' AND task_id IS NOT NULL AND project_id IS NULL)),
  CONSTRAINT `ck_notes_project_id` CHECK (project_id IS NULL OR (typeof(project_id) = 'blob' AND length(project_id) = 16)),
  CONSTRAINT `ck_notes_task_id` CHECK (task_id IS NULL OR (typeof(task_id) = 'blob' AND length(task_id) = 16)),
  CONSTRAINT `ck_notes_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_notes_body` CHECK (length(trim(body)) > 0),
  CONSTRAINT `ck_notes_timestamps` CHECK (updated_at_ms >= created_at_ms AND (archived_at_ms IS NULL OR (archived_at_ms >= created_at_ms AND archived_at_ms <= updated_at_ms))),
  CONSTRAINT `ck_notes_revision` CHECK (revision > 0)
);
-- Create index "idx_notes_project_updated" to table: "notes"
CREATE INDEX `idx_notes_project_updated` ON `notes` (`project_id`, `updated_at_ms`, `id`) WHERE archived_at_ms IS NULL;
-- Create index "idx_notes_task_updated" to table: "notes"
CREATE INDEX `idx_notes_task_updated` ON `notes` (`task_id`, `updated_at_ms`, `id`) WHERE archived_at_ms IS NULL;
-- Create index "idx_notes_owner_updated" to table: "notes"
CREATE INDEX `idx_notes_owner_updated` ON `notes` (`owner_type`, `updated_at_ms`, `id`);
-- Create "project_decisions" table
CREATE TABLE `project_decisions` (
  `id` blob NOT NULL,
  `project_id` blob NOT NULL,
  `title` text NOT NULL,
  `context` text NOT NULL DEFAULT '',
  `decision` text NOT NULL,
  `rationale` text NOT NULL,
  `consequences` text NOT NULL DEFAULT '',
  `created_at_ms` integer NOT NULL,
  `updated_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  `archived_at_ms` integer NULL,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_project_decisions_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_project_decisions_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_project_decisions_project_id` CHECK (typeof(project_id) = 'blob' AND length(project_id) = 16),
  CONSTRAINT `ck_project_decisions_title` CHECK (length(trim(title)) > 0),
  CONSTRAINT `ck_project_decisions_decision` CHECK (length(trim(decision)) > 0),
  CONSTRAINT `ck_project_decisions_rationale` CHECK (length(trim(rationale)) > 0),
  CONSTRAINT `ck_project_decisions_timestamps` CHECK (updated_at_ms >= created_at_ms AND (archived_at_ms IS NULL OR (archived_at_ms >= created_at_ms AND archived_at_ms <= updated_at_ms))),
  CONSTRAINT `ck_project_decisions_revision` CHECK (revision > 0)
);
-- Create index "idx_project_decisions_project_updated" to table: "project_decisions"
CREATE INDEX `idx_project_decisions_project_updated` ON `project_decisions` (`project_id`, `updated_at_ms`, `id`);
-- Create "attachment_metadata" table
CREATE TABLE `attachment_metadata` (
  `id` blob NOT NULL,
  `note_id` blob NOT NULL,
  `file_name` text NOT NULL,
  `relative_path` text NOT NULL,
  `mime_type` text NOT NULL,
  `size_bytes` integer NOT NULL,
  `sha256` text NOT NULL,
  `encryption_version` integer NOT NULL DEFAULT 1,
  `lifecycle_state` text NOT NULL DEFAULT 'active',
  `created_at_ms` integer NOT NULL,
  `revision` integer NOT NULL DEFAULT 1,
  PRIMARY KEY (`id`),
  CONSTRAINT `fk_attachment_metadata_note` FOREIGN KEY (`note_id`) REFERENCES `notes` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_attachment_metadata_id` CHECK (typeof(id) = 'blob' AND length(id) = 16),
  CONSTRAINT `ck_attachment_metadata_note_id` CHECK (typeof(note_id) = 'blob' AND length(note_id) = 16),
  CONSTRAINT `ck_attachment_metadata_file_name` CHECK (length(trim(file_name)) > 0),
  CONSTRAINT `ck_attachment_metadata_relative_path` CHECK (relative_path LIKE 'attachments/%.flatt' AND instr(relative_path, '..') = 0),
  CONSTRAINT `ck_attachment_metadata_mime_type` CHECK (length(trim(mime_type)) > 0),
  CONSTRAINT `ck_attachment_metadata_size` CHECK (size_bytes >= 0),
  CONSTRAINT `ck_attachment_metadata_sha256` CHECK (length(sha256) = 64),
  CONSTRAINT `ck_attachment_metadata_encryption_version` CHECK (encryption_version > 0),
  CONSTRAINT `ck_attachment_metadata_lifecycle_state` CHECK (lifecycle_state IN ('active', 'deleting', 'missing')),
  CONSTRAINT `ck_attachment_metadata_revision` CHECK (revision > 0)
);
-- Create index "idx_attachment_metadata_note_created" to table: "attachment_metadata"
CREATE INDEX `idx_attachment_metadata_note_created` ON `attachment_metadata` (`note_id`, `created_at_ms`, `id`);
