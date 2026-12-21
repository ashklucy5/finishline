-- Create "cognitive_proposals" table
CREATE TABLE `cognitive_proposals` (
  `task_id` blob NOT NULL,
  `proposal_digest` blob NOT NULL,
  `proposal_format` integer NOT NULL,
  `proposal_json` text NOT NULL,
  `status` text NOT NULL,
  `created_at_ms` integer NOT NULL,
  `resolved_at_ms` integer NULL,
  PRIMARY KEY (`task_id`, `proposal_digest`),
  CONSTRAINT `fk_cognitive_proposals_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE RESTRICT,
  CONSTRAINT `ck_cognitive_proposals_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_cognitive_proposals_digest` CHECK (typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32),
  CONSTRAINT `ck_cognitive_proposals_format` CHECK (typeof(proposal_format) = 'integer' AND proposal_format >= 1),
  CONSTRAINT `ck_cognitive_proposals_payload` CHECK (typeof(proposal_json) = 'text' AND length(CAST(proposal_json AS BLOB)) BETWEEN 1 AND 33554432),
  CONSTRAINT `ck_cognitive_proposals_status` CHECK (status IN ('pending', 'approved', 'rejected', 'stale')),
  CONSTRAINT `ck_cognitive_proposals_resolution` CHECK (CASE WHEN status = 'pending' THEN resolved_at_ms IS NULL WHEN status IN ('approved', 'rejected', 'stale') THEN typeof(resolved_at_ms) = 'integer' ELSE 0 END),
  CONSTRAINT `ck_cognitive_proposals_created_at` CHECK (typeof(created_at_ms) = 'integer')
);
-- Create index "idx_cognitive_proposals_pending" to table: "cognitive_proposals"
CREATE INDEX `idx_cognitive_proposals_pending` ON `cognitive_proposals` (`task_id`, `status`, `created_at_ms`, `proposal_digest`);
-- Create "cognitive_proposal_decisions" table
CREATE TABLE `cognitive_proposal_decisions` (
  `task_id` blob NOT NULL,
  `proposal_digest` blob NOT NULL,
  `action` text NOT NULL,
  `actor` text NOT NULL,
  `reason` text NOT NULL,
  `decided_at_ms` integer NOT NULL,
  `history_sequence` integer NOT NULL,
  `receipt_format` integer NOT NULL,
  `receipt_json` text NOT NULL,
  PRIMARY KEY (`task_id`, `proposal_digest`),
  CONSTRAINT `fk_cognitive_proposal_decisions_proposal` FOREIGN KEY (`task_id`, `proposal_digest`) REFERENCES `cognitive_proposals` (`task_id`, `proposal_digest`) ON DELETE RESTRICT,
  CONSTRAINT `ck_cognitive_proposal_decisions_task_id` CHECK (typeof(task_id) = 'blob' AND length(task_id) = 16),
  CONSTRAINT `ck_cognitive_proposal_decisions_digest` CHECK (typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32),
  CONSTRAINT `ck_cognitive_proposal_decisions_action` CHECK (action IN ('approve', 'reject')),
  CONSTRAINT `ck_cognitive_proposal_decisions_actor` CHECK (typeof(actor) = 'text' AND length(trim(actor)) BETWEEN 1 AND 128),
  CONSTRAINT `ck_cognitive_proposal_decisions_reason` CHECK (typeof(reason) = 'text' AND length(trim(reason)) BETWEEN 1 AND 2048),
  CONSTRAINT `ck_cognitive_proposal_decisions_timestamp` CHECK (typeof(decided_at_ms) = 'integer'),
  CONSTRAINT `ck_cognitive_proposal_decisions_history_sequence` CHECK (typeof(history_sequence) = 'integer' AND history_sequence >= 0),
  CONSTRAINT `ck_cognitive_proposal_decisions_format` CHECK (typeof(receipt_format) = 'integer' AND receipt_format >= 1),
  CONSTRAINT `ck_cognitive_proposal_decisions_payload` CHECK (typeof(receipt_json) = 'text' AND length(CAST(receipt_json AS BLOB)) BETWEEN 1 AND 65536)
);
-- Create index "idx_cognitive_proposal_decisions_task_time" to table: "cognitive_proposal_decisions"
CREATE INDEX `idx_cognitive_proposal_decisions_task_time` ON `cognitive_proposal_decisions` (`task_id`, `decided_at_ms`, `proposal_digest`);
