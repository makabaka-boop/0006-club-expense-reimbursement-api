package service

import (
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/repository"
)

// TestUpdateCategoryDeactivates verifies the service layer persists active=false
// when an administrator disables an expense category.
func TestUpdateCategoryDeactivates(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	svc := NewClubMgmtService(repository.NewDB(db))

	// Expect the category to be written with active=0.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE expense_categories SET name = ?, limit_amount = ?, active = ?")).
		WithArgs("停车费", int64(500), 0, int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, club_id, name, code, limit_amount, active, created_at, updated_at")).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "club_id", "name", "code", "limit_amount", "active", "created_at", "updated_at",
		}).AddRow(5, 1, "停车费", "parking", 500, 0, "2025-01-01", "2025-01-01"))

	c, err := svc.UpdateCategory(5, "停车费", 500, false)
	if err != nil {
		t.Fatalf("UpdateCategory() error = %v", err)
	}
	if c.Active {
		t.Errorf("active = true, want false: deactivating a category must persist active=false")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
