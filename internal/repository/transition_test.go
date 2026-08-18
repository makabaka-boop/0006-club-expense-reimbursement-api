package repository

import (
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/model"
)

func TestTransitionVersionConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	repo := NewDB(db)

	r := &model.Reimbursement{
		ID:              1,
		ClubID:          1,
		ApplicantID:     1,
		Status:          model.StatusSubmitted,
		TotalAmount:     100,
		Version:         2,
		ReimbursementNo: "RMB-1",
		ActivityName:    "活动",
		ActivityDate:    "2025-01-10",
		ReceiptURL:      "url",
	}

	mock.ExpectBegin()
	mock.ExpectExec("UPDATE reimbursements SET status").
		WithArgs(model.StatusApproved, int64(1), model.StatusSubmitted, 2).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err = repo.Transition(r, model.StatusApproved, 2, "x", false)
	if err != ErrVersionConflict {
		t.Fatalf("expected ErrVersionConflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
