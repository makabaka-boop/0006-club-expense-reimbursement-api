package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/club-expense/reimbursement/internal/config"
	"github.com/club-expense/reimbursement/internal/httpapi"
	"github.com/club-expense/reimbursement/internal/migration"
	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/service"
)

func main() {
	cfg := config.Load()

	if err := waitForDB(cfg.DSN); err != nil {
		log.Fatalf("db not ready: %v", err)
	}

	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	if cfg.RunMigrate {
		if err := migration.Migrate(db); err != nil {
			log.Fatalf("migrate: %v", err)
		}
	}

	repo := repository.NewDB(db)
	svc := service.New(repo)
	club := service.NewClubMgmtService(repo)
	batch := service.NewBatchService(repo, svc)
	report := service.NewReportService(repo)
	audit := service.NewAuditService(repo)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           httpapi.Router(svc, club, batch, report, audit),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server: %v", err)
	}
}

// waitForDB ensures the target database exists and becomes reachable,
// retrying until MySQL is up (e.g. during container startup).
func waitForDB(dsn string) error {
	var err error
	for i := 0; i < 30; i++ {
		if err = migration.EnsureDatabase(dsn); err == nil {
			if err = pingDSN(dsn); err == nil {
				return nil
			}
		}
		time.Sleep(time.Second)
	}
	return err
}

// pingDSN verifies the database can be reached with the full DSN.
func pingDSN(dsn string) error {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	return db.Ping()
}
