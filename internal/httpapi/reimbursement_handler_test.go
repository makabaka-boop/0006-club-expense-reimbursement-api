package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/service"
)

func reimbursementColumns() []string {
	return []string{
		"id", "reimbursement_no", "club_id", "applicant_id", "activity_name",
		"activity_date", "status", "total_amount", "receipt_url", "remark", "version", "created_at", "updated_at",
	}
}

// TestReimbursementListDefaultPageOne asserts the list endpoint follows the
// project-wide 1-based page convention: an omitted page parameter must resolve
// to page 1 (not 0), and the first page starts at OFFSET 0.
func TestReimbursementListDefaultPageOne(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()
	svc := service.New(repository.NewDB(db))
	h := NewReimbursementHandler(svc)

	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(1) FROM reimbursements")).
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(25))

	rows := sqlmock.NewRows(reimbursementColumns()).
		AddRow(21, "RMB-21", 1, 1, "活动21", "2025-01-01", "draft", 100, "", "", 0, "t", "t").
		AddRow(20, "RMB-20", 1, 1, "活动20", "2025-01-01", "draft", 100, "", "", 0, "t", "t")
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, reimbursement_no, club_id, applicant_id, activity_name,")).
		WithArgs(20, 0).
		WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/reimbursements", nil)
	rec := httptest.NewRecorder()
	h.List(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	var body struct {
		Data struct {
			Page     int `json:"page"`
			PageSize int `json:"page_size"`
			Items    []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Data.Page != 1 {
		t.Errorf("page = %d, want 1 (1-based convention)", body.Data.Page)
	}
	if len(body.Data.Items) != 2 {
		t.Fatalf("len(items) = %d, want first page returned from offset 0", len(body.Data.Items))
	}
	if body.Data.Items[0].ID != 21 {
		t.Errorf("first item id = %d, want newest record 21", body.Data.Items[0].ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
