package sqlite

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

type Client struct {
	db *sql.DB
}

var (
	DB       *Client
	initOnce sync.Once
)

func init() {
	DB = &Client{}
	_, filename, _, _ := runtime.Caller(0)
	dir := filepath.Dir(filename)
	dsn := filepath.Join(dir, "data.db")
	_ = DB.Init(dsn)
}

func (c *Client) Init(dsn string) error {
	return c.InitWithDriver("sqlite3", dsn)
}

func (c *Client) InitWithDriver(driver, dsn string) error {
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	c.db = db
	return nil
}

func (c *Client) DB() *sql.DB {
	return c.db
}

func (c *Client) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

func Close() error {
	return DB.Close()
}
