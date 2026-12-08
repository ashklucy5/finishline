
table "notes" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "owner_type" {
    type = text
    null = false
  }

  column "project_id" {
    type = blob
    null = true
  }

  column "task_id" {
    type = blob
    null = true
  }

  column "title" {
    type = text
    null = false
  }

  column "body" {
    type = text
    null = false
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  column "archived_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_notes_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  foreign_key "fk_notes_task" {
    columns = [column.task_id]
    ref_columns = [table.tasks.column.id]
    on_delete = RESTRICT
  }

  index "idx_notes_project_updated" {
    columns = [column.project_id, column.updated_at_ms, column.id]
    where = "archived_at_ms IS NULL"
  }

  index "idx_notes_task_updated" {
    columns = [column.task_id, column.updated_at_ms, column.id]
    where = "archived_at_ms IS NULL"
  }

  index "idx_notes_owner_updated" {
    columns = [column.owner_type, column.updated_at_ms, column.id]
  }

  check "ck_notes_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_notes_owner" {
    expr = "((owner_type = 'project' AND project_id IS NOT NULL AND task_id IS NULL) OR (owner_type = 'task' AND task_id IS NOT NULL AND project_id IS NULL))"
  }

  check "ck_notes_project_id" {
    expr = "project_id IS NULL OR (typeof(project_id) = 'blob' AND length(project_id) = 16)"
  }

  check "ck_notes_task_id" {
    expr = "task_id IS NULL OR (typeof(task_id) = 'blob' AND length(task_id) = 16)"
  }

  check "ck_notes_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_notes_body" {
    expr = "length(trim(body)) > 0"
  }

  check "ck_notes_timestamps" {
    expr = "updated_at_ms >= created_at_ms AND (archived_at_ms IS NULL OR (archived_at_ms >= created_at_ms AND archived_at_ms <= updated_at_ms))"
  }

  check "ck_notes_revision" {
    expr = "revision > 0"
  }
}

table "project_decisions" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "project_id" {
    type = blob
    null = false
  }

  column "title" {
    type = text
    null = false
  }

  column "context" {
    type = text
    null = false
    default = ""
  }

  column "decision" {
    type = text
    null = false
  }

  column "rationale" {
    type = text
    null = false
  }

  column "consequences" {
    type = text
    null = false
    default = ""
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  column "archived_at_ms" {
    type = integer
    null = true
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_project_decisions_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  index "idx_project_decisions_project_updated" {
    columns = [column.project_id, column.updated_at_ms, column.id]
  }

  check "ck_project_decisions_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_project_decisions_project_id" {
    expr = "typeof(project_id) = 'blob' AND length(project_id) = 16"
  }

  check "ck_project_decisions_title" {
    expr = "length(trim(title)) > 0"
  }

  check "ck_project_decisions_decision" {
    expr = "length(trim(decision)) > 0"
  }

  check "ck_project_decisions_rationale" {
    expr = "length(trim(rationale)) > 0"
  }

  check "ck_project_decisions_timestamps" {
    expr = "updated_at_ms >= created_at_ms AND (archived_at_ms IS NULL OR (archived_at_ms >= created_at_ms AND archived_at_ms <= updated_at_ms))"
  }

  check "ck_project_decisions_revision" {
    expr = "revision > 0"
  }
}

table "attachment_metadata" {
  schema = schema.main

  column "id" {
    type = blob
    null = false
  }

  column "note_id" {
    type = blob
    null = false
  }

  column "file_name" {
    type = text
    null = false
  }

  column "relative_path" {
    type = text
    null = false
  }

  column "mime_type" {
    type = text
    null = false
  }

  column "size_bytes" {
    type = integer
    null = false
  }

  column "sha256" {
    type = text
    null = false
  }

  column "encryption_version" {
    type = integer
    null = false
    default = 1
  }

  column "lifecycle_state" {
    type = text
    null = false
    default = "active"
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  primary_key {
    columns = [column.id]
  }

  foreign_key "fk_attachment_metadata_note" {
    columns = [column.note_id]
    ref_columns = [table.notes.column.id]
    on_delete = RESTRICT
  }

  index "idx_attachment_metadata_note_created" {
    columns = [column.note_id, column.created_at_ms, column.id]
  }

  check "ck_attachment_metadata_id" {
    expr = "typeof(id) = 'blob' AND length(id) = 16"
  }

  check "ck_attachment_metadata_note_id" {
    expr = "typeof(note_id) = 'blob' AND length(note_id) = 16"
  }

  check "ck_attachment_metadata_file_name" {
    expr = "length(trim(file_name)) > 0"
  }

  check "ck_attachment_metadata_relative_path" {
    expr = "relative_path LIKE 'attachments/%.flatt' AND instr(relative_path, '..') = 0"
  }

  check "ck_attachment_metadata_mime_type" {
    expr = "length(trim(mime_type)) > 0"
  }

  check "ck_attachment_metadata_size" {
    expr = "size_bytes >= 0"
  }

  check "ck_attachment_metadata_sha256" {
    expr = "length(sha256) = 64"
  }

  check "ck_attachment_metadata_encryption_version" {
    expr = "encryption_version > 0"
  }

  check "ck_attachment_metadata_lifecycle_state" {
    expr = "lifecycle_state IN ('active', 'deleting', 'missing')"
  }

  check "ck_attachment_metadata_revision" {
    expr = "revision > 0"
  }
}
