package migration

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
)

// EnsureDatabase connects to the MySQL server (without a target database)
// and creates the target database if it does not exist yet.
func EnsureDatabase(dsn string) error {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return err
	}
	dbName := cfg.DBName
	cfg.DBName = ""

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
	return err
}

// Migrate executes the schema and seed statements idempotently. Statements are
// split and executed one at a time so the driver does not require the risky
// multiStatements DSN flag.
func Migrate(db *sql.DB) error {
	if err := ExecStatements(db, schema); err != nil {
		return err
	}
	if err := ExecStatements(db, seed); err != nil {
		return err
	}
	return nil
}

// ExecStatements splits a SQL script on semicolons and runs each statement
// individually, skipping empty/comment-only fragments.
func ExecStatements(db *sql.DB, script string) error {
	for _, stmt := range splitStatements(script) {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func splitStatements(script string) []string {
	raw := strings.Split(script, ";")
	statements := make([]string, 0, len(raw))
	for _, s := range raw {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		statements = append(statements, s)
	}
	return statements
}
