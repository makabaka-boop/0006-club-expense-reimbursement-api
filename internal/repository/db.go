package repository

import "database/sql"

// DB wraps the shared database handle used by all repositories.
type DB struct {
	*sql.DB
}

func NewDB(db *sql.DB) *DB {
	return &DB{DB: db}
}
