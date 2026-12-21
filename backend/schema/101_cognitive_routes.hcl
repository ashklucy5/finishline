# ============================================================
# FINISHLINE - DURABLE COGNITIVE ROUTE APPROVAL
# ============================================================

table "cognitive_route_proposals" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "proposal_digest" {
    type = blob
    null = false
  }

  column "objective_sequence" {
    type = integer
    null = false
  }

  column "history_sequence" {
    type = integer
    null = false
  }

  # Zero means no route has previously been approved.
  # Otherwise this identifies the latest approved route
  # observed when the proposal was created.
  column "base_approval_sequence" {
    type = integer
    null = false
  }

  column "proposal_format" {
    type = integer
    null = false
  }

  column "proposal_json" {
    type = text
    null = false
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [
      column.task_id,
      column.proposal_digest
    ]
  }

  foreign_key "fk_cognitive_route_proposals_objective" {
    columns = [
      column.task_id,
      column.objective_sequence
    ]

    ref_columns = [
      table.objective_journal_entries.column.task_id,
      table.objective_journal_entries.column.sequence
    ]

    on_delete = RESTRICT
  }

  foreign_key "fk_cognitive_route_proposals_history" {
    columns = [
      column.task_id,
      column.history_sequence
    ]

    ref_columns = [
      table.cognitive_history_entries.column.task_id,
      table.cognitive_history_entries.column.sequence
    ]

    on_delete = RESTRICT
  }

  index "idx_cognitive_route_proposals_objective" {
    columns = [
      column.task_id,
      column.objective_sequence
    ]
  }

  index "idx_cognitive_route_proposals_history" {
    columns = [
      column.task_id,
      column.history_sequence
    ]
  }

  index "idx_cognitive_route_proposals_created" {
    columns = [
      column.task_id,
      column.created_at_ms,
      column.proposal_digest
    ]
  }

  check "ck_cognitive_route_proposals_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_cognitive_route_proposals_digest" {
    expr = "typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32"
  }

  check "ck_cognitive_route_proposals_objective_sequence" {
    expr = "typeof(objective_sequence) = 'integer' AND objective_sequence >= 1"
  }

  check "ck_cognitive_route_proposals_history_sequence" {
    expr = "typeof(history_sequence) = 'integer' AND history_sequence >= 1"
  }

  check "ck_cognitive_route_proposals_base_approval" {
    expr = "typeof(base_approval_sequence) = 'integer' AND base_approval_sequence >= 0"
  }

  check "ck_cognitive_route_proposals_format" {
    expr = "typeof(proposal_format) = 'integer' AND proposal_format >= 1"
  }

  check "ck_cognitive_route_proposals_payload" {
    expr = "typeof(proposal_json) = 'text' AND length(CAST(proposal_json AS BLOB)) BETWEEN 1 AND 4194304"
  }

  check "ck_cognitive_route_proposals_created_at" {
    expr = "typeof(created_at_ms) = 'integer'"
  }
}

table "cognitive_route_decisions" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "proposal_digest" {
    type = blob
    null = false
  }

  column "action" {
    type = text
    null = false
  }

  # Positive sequence for approvals.
  # NULL for rejected proposals.
  column "approval_sequence" {
    type = integer
    null = true
  }

  column "decided_at_ms" {
    type = integer
    null = false
  }

  column "receipt_format" {
    type = integer
    null = false
  }

  column "receipt_json" {
    type = text
    null = false
  }

  # Exactly one terminal human decision per proposal.
  primary_key {
    columns = [
      column.task_id,
      column.proposal_digest
    ]
  }

  foreign_key "fk_cognitive_route_decisions_proposal" {
    columns = [
      column.task_id,
      column.proposal_digest
    ]

    ref_columns = [
      table.cognitive_route_proposals.column.task_id,
      table.cognitive_route_proposals.column.proposal_digest
    ]

    on_delete = RESTRICT
  }

  # Each approved version is unique per objective.
  # SQLite permits multiple NULL values for rejected proposals.
  index "idx_cognitive_route_decisions_approval" {
    unique = true

    columns = [
      column.task_id,
      column.approval_sequence
    ]
  }

  index "idx_cognitive_route_decisions_time" {
    columns = [
      column.task_id,
      column.decided_at_ms,
      column.proposal_digest
    ]
  }

  check "ck_cognitive_route_decisions_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_cognitive_route_decisions_digest" {
    expr = "typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32"
  }

  check "ck_cognitive_route_decisions_action" {
    expr = "action IN ('approve', 'reject')"
  }

  check "ck_cognitive_route_decisions_approval_sequence" {
    expr = "CASE WHEN action = 'approve' THEN typeof(approval_sequence) = 'integer' AND approval_sequence >= 1 WHEN action = 'reject' THEN approval_sequence IS NULL ELSE 0 END"
  }

  check "ck_cognitive_route_decisions_timestamp" {
    expr = "typeof(decided_at_ms) = 'integer'"
  }

  check "ck_cognitive_route_decisions_format" {
    expr = "typeof(receipt_format) = 'integer' AND receipt_format >= 1"
  }

  check "ck_cognitive_route_decisions_payload" {
    expr = "typeof(receipt_json) = 'text' AND length(CAST(receipt_json AS BLOB)) BETWEEN 1 AND 65536"
  }
}
