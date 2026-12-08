
# ============================================================
# FINISHLINE - GRAPH LAYOUTS
# ============================================================

table "graph_layouts" {
  schema = schema.main

  column "project_id" {
    type = blob
    null = false
  }

  column "view_id" {
    type = text
    null = false
  }

  column "node_id" {
    type = blob
    null = false
  }

  column "x" {
    type = real
    null = false
  }

  column "y" {
    type = real
    null = false
  }

  column "pinned" {
    type = integer
    null = false
    default = 0
  }

  column "revision" {
    type = integer
    null = false
    default = 1
  }

  column "updated_at_ms" {
    type = integer
    null = false
  }

  primary_key {
    columns = [
      column.project_id,
      column.view_id,
      column.node_id
    ]
  }

  foreign_key "fk_graph_layouts_project" {
    columns = [column.project_id]
    ref_columns = [table.projects.column.id]
    on_delete = RESTRICT
  }

  check "ck_graph_layouts_project_id" {
    expr = "typeof(project_id) = 'blob' AND length(project_id) = 16"
  }

  check "ck_graph_layouts_node_id" {
    expr = "typeof(node_id) = 'blob' AND length(node_id) = 16"
  }

  check "ck_graph_layouts_view_id" {
    expr = "length(trim(view_id)) BETWEEN 1 AND 80"
  }

  check "ck_graph_layouts_coordinates" {
    expr = "x BETWEEN -1000000 AND 1000000 AND y BETWEEN -1000000 AND 1000000"
  }

  check "ck_graph_layouts_pinned" {
    expr = "pinned IN (0, 1)"
  }

  check "ck_graph_layouts_revision" {
    expr = "revision > 0"
  }
}
