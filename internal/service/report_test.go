package service

import (
	"errors"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/repository"
)

func newReportSvc(t *testing.T) (*ReportService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return NewReportService(repository.NewDB(db)), mock
}

// TestMonthlyReportClubNotFound asserts a missing club yields a business error
// instead of a nil-pointer panic.
func TestMonthlyReportClubNotFound(t *testing.T) {
	svc, mock := newReportSvc(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT name, total_budget, remaining_budget FROM clubs WHERE id = ?")).
		WithArgs(int64(999)).
		WillReturnRows(sqlmock.NewRows([]string{"name", "total_budget", "remaining_budget"}))

	mock.ExpectQuery(regexp.QuoteMeta("SELECT ei.category, COALESCE(SUM(ei.amount),0), COUNT(1)")).
		WithArgs(int64(999), "2025-01-01", "2025-02-01").
		WillReturnRows(sqlmock.NewRows([]string{"category", "amount", "count"}))

	report, err := svc.MonthlyReport(999, "2025-01")
	if err == nil {
		t.Fatalf("expected error for missing club, got report=%+v", report)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

// TestMonthlyReportRepoError asserts a repository error is surfaced instead of
// causing a nil-pointer panic.
func TestMonthlyReportRepoError(t *testing.T) {
	svc, mock := newReportSvc(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT name, total_budget, remaining_budget FROM clubs WHERE id = ?")).
		WithArgs(int64(1)).
		WillReturnError(errors.New("db down"))

	report, err := svc.MonthlyReport(1, "2025-01")
	if err == nil {
		t.Fatalf("expected error for repository failure, got report=%+v", report)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
