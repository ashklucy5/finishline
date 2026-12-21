-- Create "cognitive_route_proposals" table
CREATE TABLE `cognitive_route_proposals` (
  `task_id` blob NOT NULL,
  `proposal_digest` blob NOT NULL,
  `objective_sequence` integer NOT NULL,
  `history_sequence` integer NOT NULL,
  `base_approval_sequence` integer NOT NULL,
  `proposal_format` integer NOT NULL,
  `proposal_json` text NOT NULL,
  `created_at_ms` integer NOT NULL,
  PRIMARY KEY (`task_id`, `proposal_digest`),
  CONSTRAINT `fk_cognitive_route_proposals_objective` FOREIGN KEY (`task_id`, `objective_sequence`) REFERENCES `objective_journal_entries` (`task_id`, `sequence`) ON DELETE RESTRICT,
  CONSTRAINT `fk_cognitive_route_proposals_history` FOREIGN KEY (`task_id`, `history_sequence`) REFERENCES `cognitive_history_entries` (`task_id`, `sequence`) ON DELETE RESTRICT,
  CONSTRAINT `ck_cognitive_route_proposals_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_cognitive_route_proposals_digest` CHECK (typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32),
  CONSTRAINT `ck_cognitive_route_proposals_objective_sequence` CHECK (typeof(objective_sequence) = 'integer' AND objective_sequence >= 1),
  CONSTRAINT `ck_cognitive_route_proposals_history_sequence` CHECK (typeof(history_sequence) = 'integer' AND history_sequence >= 1),
  CONSTRAINT `ck_cognitive_route_proposals_base_approval` CHECK (typeof(base_approval_sequence) = 'integer' AND base_approval_sequence >= 0),
  CONSTRAINT `ck_cognitive_route_proposals_format` CHECK (typeof(proposal_format) = 'integer' AND proposal_format >= 1),
  CONSTRAINT `ck_cognitive_route_proposals_payload` CHECK (typeof(proposal_json) = 'text' AND length(CAST(proposal_json AS BLOB)) BETWEEN 1 AND 4194304),
  CONSTRAINT `ck_cognitive_route_proposals_created_at` CHECK (typeof(created_at_ms) = 'integer')
);
-- Create index "idx_cognitive_route_proposals_objective" to table: "cognitive_route_proposals"
CREATE INDEX `idx_cognitive_route_proposals_objective` ON `cognitive_route_proposals` (`task_id`, `objective_sequence`);
-- Create index "idx_cognitive_route_proposals_history" to table: "cognitive_route_proposals"
CREATE INDEX `idx_cognitive_route_proposals_history` ON `cognitive_route_proposals` (`task_id`, `history_sequence`);
-- Create index "idx_cognitive_route_proposals_created" to table: "cognitive_route_proposals"
CREATE INDEX `idx_cognitive_route_proposals_created` ON `cognitive_route_proposals` (`task_id`, `created_at_ms`, `proposal_digest`);
-- Create "cognitive_route_decisions" table
CREATE TABLE `cognitive_route_decisions` (
  `task_id` blob NOT NULL,
  `proposal_digest` blob NOT NULL,
  `action` text NOT NULL,
  `approval_sequence` integer NULL,
  `decided_at_ms` integer NOT NULL,
  `receipt_format` integer NOT NULL,
  `receipt_json` text NOT NULL,
  PRIMARY KEY (`task_id`, `proposal_digest`),
  CONSTRAINT `fk_cognitive_route_decisions_proposal` FOREIGN KEY (`task_id`, `proposal_digest`) REFERENCES `cognitive_route_proposals` (`task_id`, `proposal_digest`) ON DELETE RESTRICT,
  CONSTRAINT `ck_cognitive_route_decisions_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_cognitive_route_decisions_digest` CHECK (typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32),
  CONSTRAINT `ck_cognitive_route_decisions_action` CHECK (action IN ('approve', 'reject')),
  CONSTRAINT `ck_cognitive_route_decisions_approval_sequence` CHECK (CASE WHEN action = 'approve' THEN typeof(approval_sequence) = 'integer' AND approval_sequence >= 1 WHEN action = 'reject' THEN approval_sequence IS NULL ELSE 0 END),
  CONSTRAINT `ck_cognitive_route_decisions_timestamp` CHECK (typeof(decided_at_ms) = 'integer'),
  CONSTRAINT `ck_cognitive_route_decisions_format` CHECK (typeof(receipt_format) = 'integer' AND receipt_format >= 1),
  CONSTRAINT `ck_cognitive_route_decisions_payload` CHECK (typeof(receipt_json) = 'text' AND length(CAST(receipt_json AS BLOB)) BETWEEN 1 AND 65536)
);
-- Create index "idx_cognitive_route_decisions_approval" to table: "cognitive_route_decisions"
CREATE UNIQUE INDEX `idx_cognitive_route_decisions_approval` ON `cognitive_route_decisions` (`task_id`, `approval_sequence`);
-- Create index "idx_cognitive_route_decisions_time" to table: "cognitive_route_decisions"
CREATE INDEX `idx_cognitive_route_decisions_time` ON `cognitive_route_decisions` (`task_id`, `decided_at_ms`, `proposal_digest`);
