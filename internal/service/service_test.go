package service

import (
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
	"github.com/club-expense/reimbursement/internal/repository"
)

func newSvc(t *testing.T) (*Service, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return New(repository.NewDB(db)), mock
}

func newClubSvc(t *testing.T) (*ClubMgmtService, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return NewClubMgmtService(repository.NewDB(db)), mock
}

func expectGet(mock sqlmock.Sqlmock, id int64, status string) {
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, reimbursement_no, club_id, applicant_id, activity_name,")).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "reimbursement_no", "club_id", "applicant_id", "activity_name",
			"activity_date", "status", "total_amount", "receipt_url", "remark", "version", "created_at", "updated_at",
		}).AddRow(id, "RMB-1", 1, 1, "活动", "2025-01-10", status, 15000, "url", "", 0, "t", "t"))
}

func TestSubmitDuplicateRejected(t *testing.T) {
	svc, mock := newSvc(t)
	expectGet(mock, 10, model.StatusSubmitted)

	_, err := svc.Submit(10)
	if err == nil {
		t.Fatal("expected conflict error for non-draft submit")
	}
	if err.Error() != "仅草稿状态的报销单可提交，重复提交被拒绝" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestSubmitBudgetOvershoot(t *testing.T) {
	svc, mock := newSvc(t)
	expectGet(mock, 11, model.StatusDraft)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT remaining_budget FROM clubs WHERE id = ?")).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"remaining_budget"}).AddRow(100))

	_, err := svc.Submit(11)
	if err == nil {
		t.Fatal("expected budget overshoot error")
	}
	if err.Error() != "报销金额超过社团剩余预算" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestApproveSuccessDeductAndLog(t *testing.T) {
	svc, mock := newSvc(t)
	expectGet(mock, 12, model.StatusSubmitted)

	// membership
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM members WHERE id = ? AND club_id = ?")).
		WithArgs(int64(2), int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role FROM members WHERE id = ?")).
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow(model.RoleAdvisor))

	// transition with budget deduct
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE clubs SET remaining_budget = remaining_budget - ?")).
		WithArgs(int64(15000), int64(1), int64(15000)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE reimbursements SET status = ?, version = version + 1")).
		WithArgs(model.StatusApproved, int64(12), model.StatusSubmitted, 0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO status_histories")).
		WithArgs(int64(12), model.StatusSubmitted, model.StatusApproved, int64(2), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	// re-read after transition
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, reimbursement_no, club_id, applicant_id, activity_name,")).
		WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "reimbursement_no", "club_id", "applicant_id", "activity_name",
			"activity_date", "status", "total_amount", "receipt_url", "remark", "version", "created_at", "updated_at",
		}).AddRow(12, "RMB-1", 1, 1, "活动", "2025-01-10", model.StatusApproved, 15000, "url", "", 1, "t", "t"))

	// append approval
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO approval_records")).
		WithArgs(int64(12), int64(2), model.ActionApprove, "同意").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	reimb, err := svc.Approve(12, 2, "同意")
	if err != nil {
		t.Fatalf("approve failed: %v", err)
	}
	if reimb.Status != model.StatusApproved {
		t.Errorf("status = %s, want approved", reimb.Status)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestApproveNonAdvisorForbidden(t *testing.T) {
	svc, mock := newSvc(t)
	expectGet(mock, 13, model.StatusSubmitted)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM members WHERE id = ? AND club_id = ?")).
		WithArgs(int64(3), int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role FROM members WHERE id = ?")).
		WithArgs(int64(3)).
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow(model.RoleFinance))

	_, err := svc.Approve(13, 3, "x")
	if err == nil {
		t.Fatal("expected forbidden for non-advisor")
	}
}

func TestApproveInsufficientBudgetReturnsUnprocessable(t *testing.T) {
	svc, mock := newSvc(t)
	expectGet(mock, 14, model.StatusSubmitted)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM members WHERE id = ? AND club_id = ?")).
		WithArgs(int64(2), int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role FROM members WHERE id = ?")).
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow(model.RoleAdvisor))

	// budget deduct affects 0 rows => insufficient budget
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("UPDATE clubs SET remaining_budget = remaining_budget - ?")).
		WithArgs(int64(15000), int64(1), int64(15000)).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err := svc.Approve(14, 2, "同意")
	if err == nil {
		t.Fatal("expected budget overflow error")
	}
	ce, ok := err.(*errcode.CodeError)
	if !ok {
		t.Fatalf("expected CodeError, got %T: %v", err, err)
	}
	if ce.HTTPStatus != 422 {
		t.Errorf("HTTPStatus = %d, want 422", ce.HTTPStatus)
	}
}

func TestFreezeInsufficientBudgetReturnsUnprocessable(t *testing.T) {
	svc, mock := newClubSvc(t)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM members WHERE id = ? AND club_id = ?")).
		WithArgs(int64(2), int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT role FROM members WHERE id = ?")).
		WithArgs(int64(2)).
		WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow(model.RoleFinance))

	// remaining budget 100, freeze 150 => insufficient budget
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT remaining_budget, total_budget FROM clubs WHERE id = ? FOR UPDATE")).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"remaining_budget", "total_budget"}).AddRow(int64(100), int64(100)))
	mock.ExpectRollback()

	_, err := svc.Freeze(1, 2, 150, "冻结")
	if err == nil {
		t.Fatal("expected budget overflow error")
	}
	ce, ok := err.(*errcode.CodeError)
	if !ok {
		t.Fatalf("expected CodeError, got %T: %v", err, err)
	}
	if ce.HTTPStatus != 422 {
		t.Errorf("HTTPStatus = %d, want 422", ce.HTTPStatus)
	}
}
