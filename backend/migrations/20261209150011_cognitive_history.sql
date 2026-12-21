-- Create "cognitive_history_entries" table
CREATE TABLE `cognitive_history_entries` (
  `task_id` blob NOT NULL,
  `sequence` integer NOT NULL,
  `objective_sequence` integer NOT NULL,
  `entry_format` integer NOT NULL,
  `entry_json` text NOT NULL,
  PRIMARY KEY (`task_id`, `sequence`),
  CONSTRAINT `fk_cognitive_history_objective` FOREIGN KEY (`task_id`, `objective_sequence`) REFERENCES `objective_journal_entries` (`task_id`, `sequence`) ON DELETE RESTRICT,
  CONSTRAINT `ck_cognitive_history_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_cognitive_history_sequence` CHECK (typeof(sequence) = 'integer' AND sequence >= 1),
  CONSTRAINT `ck_cognitive_history_objective_sequence` CHECK (typeof(objective_sequence) = 'integer' AND objective_sequence >= 1),
  CONSTRAINT `ck_cognitive_history_format` CHECK (typeof(entry_format) = 'integer' AND entry_format >= 1),
  CONSTRAINT `ck_cognitive_history_payload` CHECK (typeof(entry_json) = 'text' AND length(CAST(entry_json AS BLOB)) BETWEEN 1 AND 33554432)
);
-- Create index "idx_cognitive_history_objective" to table: "cognitive_history_entries"
CREATE INDEX `idx_cognitive_history_objective` ON `cognitive_history_entries` (`task_id`, `objective_sequence`);
