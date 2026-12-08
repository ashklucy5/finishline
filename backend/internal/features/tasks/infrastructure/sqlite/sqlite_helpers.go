package sqlite

import (
	"database/sql"
	"errors"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
)

func rollbackTaskTx(tx *sql.Tx) {
	if tx != nil {
		_ = tx.Rollback()
	}
}

func isSQLiteUniqueOrPrimaryKey(err error) bool {
	var sqliteError sqlite3.Error
	if !errors.As(err, &sqliteError) {
		return false
	}
	return sqliteError.ExtendedCode == sqlite3.ErrConstraintUnique ||
		sqliteError.ExtendedCode == sqlite3.ErrConstraintPrimaryKey
}
