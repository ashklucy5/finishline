
env "local" {
  # Desired schema: all HCL files in schema/
  src = "file://schema"

  # Isolated temporary SQLite target for Atlas.
  url = "sqlite://atlas-target?mode=memory&_fk=1"

  # Temporary development database.
  dev = "sqlite://atlas-dev?mode=memory&_fk=1"

  # Versioned migration directory.
  migration {
    dir = "file://migrations"
  }
}
