package sqlite

import (
	"context"
	"database/sql/driver"

	sqlite3 "github.com/0xCarbon/go-sqlite3"
)

type connector struct {
	sqliteDriver *sqlite3.SQLiteDriver
	dsn          string
}

func (c *connector) Connect(
	ctx context.Context,
) (driver.Conn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	return c.sqliteDriver.Open(c.dsn)
}

func (c *connector) Driver() driver.Driver {
	return c.sqliteDriver
}
