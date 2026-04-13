package sqlite

import (
	"database/sql"
)

func (c *Client) Exec(query string, args ...any) (sql.Result, error) {
	return c.db.Exec(query, args...)
}

func (c *Client) Query(query string, args ...any) (*sql.Rows, error) {
	return c.db.Query(query, args...)
}

func (c *Client) QueryRow(query string, args ...any) *sql.Row {
	return c.db.QueryRow(query, args...)
}

func (c *Client) Prepare(query string) (*sql.Stmt, error) {
	return c.db.Prepare(query)
}

func (c *Client) ExecStmt(stmt *sql.Stmt, args ...any) (sql.Result, error) {
	return stmt.Exec(args...)
}

func (c *Client) QueryStmt(stmt *sql.Stmt, args ...any) (*sql.Rows, error) {
	return stmt.Query(args...)
}

func (c *Client) QueryRowStmt(stmt *sql.Stmt, args ...any) *sql.Row {
	return stmt.QueryRow(args...)
}
