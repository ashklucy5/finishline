-- Create "objective_journal_entries" table
CREATE TABLE `objective_journal_entries` (
  `task_id` blob NOT NULL,
  `sequence` integer NOT NULL,
  `entry_format` integer NOT NULL,
  `entry_json` text NOT NULL,
  PRIMARY KEY (`task_id`, `sequence`),
  CONSTRAINT `fk_objective_journal_entries_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_objective_journal_entries_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_objective_journal_entries_sequence` CHECK (typeof(sequence) = 'integer' AND sequence >= 1),
  CONSTRAINT `ck_objective_journal_entries_format` CHECK (typeof(entry_format) = 'integer' AND entry_format >= 1),
  CONSTRAINT `ck_objective_journal_entries_payload` CHECK (typeof(entry_json) = 'text' AND length(CAST(entry_json AS BLOB)) BETWEEN 1 AND 4194304)
);
