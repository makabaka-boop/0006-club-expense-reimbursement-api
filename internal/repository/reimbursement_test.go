package repository

import (
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/model"
)

func reimbursementColumns() []string {
	return []string{
		"id", "reimbursement_no", "club_id", "applicant_id", "activity_name",
		"activity_date", "status", "total_amount", "receipt_url", "remark", "version", "created_at", "updated_at",
	}
}

// TestListReimbursementsPageOneOffset asserts that page=1 (the convention used
// by other list endpoints) maps to OFFSET 0 so the first page is not skipped.
func TestListReimbursementsPageOneOffset(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewDB(db)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM reimbursements")).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(25))

	// With page=1 and page_size=20, the query must use LIMIT 20 OFFSET 0.
	rows := sqlmock.NewRows(reimbursementColumns()).
		AddRow(21, "RMB-21", 1, 1, "活动21", "2025-01-01", model.StatusDraft, 100, "", "", 0, "t", "t")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, reimbursement_no, club_id, applicant_id, activity_name,")).
		WithArgs(20, 0).
		WillReturnRows(rows)

	list, total, err := repo.ListReimbursements(ListParams{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatalf("ListReimbursements: %v", err)
	}
	if total != 25 {
		t.Errorf("total = %d, want 25", total)
	}
	if len(list) != 1 {
		t.Fatalf("len(list) = %d, want 1", len(list))
	}
	if list[0].ID != 21 {
		t.Errorf("first id = %d, want 21", list[0].ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
