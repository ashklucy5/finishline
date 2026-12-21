table "schedule_plan_versions" {
  schema = schema.main

  column "project_id" {
    type = blob
    null = false
  }

  # The date the user is planning, interpreted in time_zone.
  column "plan_date" {
    type = text
    null = false
  }

  column "time_zone" {
    type = text
    null = false
  }

  # Starts at 1 for each project, local date, and time zone.
  column "version" {
    type = integer
    null = false
  }

  column "created_at_ms" {
    type = integer
    null = false
  }

  # Identifies the encoding so older snapshots can still be read.
  column "snapshot_format" {
    type = integer
    null = false
  }

  # A self-contained record of the preview, including unscheduled tasks.
  # Task titles, deadlines, and intervals are captured at save time.
  column "snapshot_json" {
    type = text
    null = false
  }

  primary_key {
    columns = [
      column.project_id,
      column.plan_date,
      column.time_zone,
      column.version
    ]
  }

  foreign_key "fk_schedule_plan_versions_project" {
    columns     = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete   = RESTRICT
  }

  check "ck_schedule_plan_versions_date" {
    expr = "plan_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'"
  }

  check "ck_schedule_plan_versions_zone" {
    expr = "time_zone = trim(time_zone) AND length(time_zone) BETWEEN 1 AND 100 AND time_zone <> 'Local'"
  }

  check "ck_schedule_plan_versions_version" {
    expr = "typeof(version) = 'integer' AND version >= 1"
  }

  check "ck_schedule_plan_versions_format" {
    expr = "typeof(snapshot_format) = 'integer' AND snapshot_format >= 1"
  }

  check "ck_schedule_plan_versions_snapshot" {
    expr = "typeof(snapshot_json) = 'text' AND length(trim(snapshot_json)) > 0"
  }
}
