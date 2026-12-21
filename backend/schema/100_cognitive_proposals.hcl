# ============================================================
# FINISHLINE - COGNITIVE PROPOSALS AND HUMAN DECISIONS
# ============================================================

table "cognitive_proposals" {
  schema = schema.main

  column "task_id" {
    type = blob
    null = false
  }

  column "proposal_digest" {
    type = blob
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

  column "status" {
    type = text
    null = false
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "resolved_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [
      column.task_id,
      column.proposal_digest
    ]
  }

  foreign_key "fk_cognitive_proposals_task" {
    columns     = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete   = RESTRICT
  }

  index "idx_cognitive_proposals_pending" {
    columns = [
      column.task_id,
      column.status,
      column.created_at_ms,
      column.proposal_digest
    ]
  }

  check "ck_cognitive_proposals_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_cognitive_proposals_digest" {
    expr = "typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32"
  }

  check "ck_cognitive_proposals_format" {
    expr = "typeof(proposal_format) = 'integer' AND proposal_format >= 1"
  }

  check "ck_cognitive_proposals_payload" {
    expr = "typeof(proposal_json) = 'text' AND length(CAST(proposal_json AS BLOB)) BETWEEN 1 AND 33554432"
  }

  check "ck_cognitive_proposals_status" {
    expr = "status IN ('pending', 'approved', 'rejected', 'stale')"
  }

  check "ck_cognitive_proposals_resolution" {
  expr = "CASE WHEN status = 'pending' THEN resolved_at_ms IS NULL WHEN status IN ('approved', 'rejected', 'stale') THEN typeof(resolved_at_ms) = 'integer' ELSE 0 END"
}

  check "ck_cognitive_proposals_created_at" {
    expr = "typeof(created_at_ms) = 'integer'"
  }
}

table "cognitive_proposal_decisions" {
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

  column "actor" {
    type = text
    null = false
  }

  column "reason" {
    type = text
    null = false
  }

  column "decided_at_ms" {
    type = integer
    null = false
  }

  column "history_sequence" {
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

  primary_key {
    columns = [
      column.task_id,
      column.proposal_digest
    ]
  }

  foreign_key "fk_cognitive_proposal_decisions_proposal" {
    columns = [
      column.task_id,
      column.proposal_digest
    ]

    ref_columns = [
      table.cognitive_proposals.column.task_id,
      table.cognitive_proposals.column.proposal_digest
    ]

    on_delete = RESTRICT
  }

  index "idx_cognitive_proposal_decisions_task_time" {
    columns = [
      column.task_id,
      column.decided_at_ms,
      column.proposal_digest
    ]
  }

  check "ck_cognitive_proposal_decisions_task_id" {
    expr = "typeof(task_id) = 'blob' AND length(task_id) = 16"
  }

  check "ck_cognitive_proposal_decisions_digest" {
    expr = "typeof(proposal_digest) = 'blob' AND length(proposal_digest) = 32"
  }

  check "ck_cognitive_proposal_decisions_action" {
    expr = "action IN ('approve', 'reject')"
  }

  check "ck_cognitive_proposal_decisions_actor" {
    expr = "typeof(actor) = 'text' AND length(trim(actor)) BETWEEN 1 AND 128"
  }

  check "ck_cognitive_proposal_decisions_reason" {
    expr = "typeof(reason) = 'text' AND length(trim(reason)) BETWEEN 1 AND 2048"
  }

  check "ck_cognitive_proposal_decisions_timestamp" {
    expr = "typeof(decided_at_ms) = 'integer'"
  }

  check "ck_cognitive_proposal_decisions_history_sequence" {
    expr = "typeof(history_sequence) = 'integer' AND history_sequence >= 0"
  }

  check "ck_cognitive_proposal_decisions_format" {
    expr = "typeof(receipt_format) = 'integer' AND receipt_format >= 1"
  }

  check "ck_cognitive_proposal_decisions_payload" {
    expr = "typeof(receipt_json) = 'text' AND length(CAST(receipt_json AS BLOB)) BETWEEN 1 AND 65536"
  }
}
