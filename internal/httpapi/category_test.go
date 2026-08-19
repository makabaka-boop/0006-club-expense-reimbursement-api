package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/service"
)

// TestUpdateCategoryDeactivatesViaPut reproduces the reported defect: sending
// active=false through PUT /api/v1/categories/{id} must deactivate the category
// in the database and return active=false in the response body.
func TestUpdateCategoryDeactivatesViaPut(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	club := service.NewClubMgmtService(repository.NewDB(db))
	handler := NewAdminHandler(club)

	// The category must be written with active=0 to actually deactivate it.
	mock.ExpectExec(regexp.QuoteMeta("UPDATE expense_categories SET name = ?, limit_amount = ?, active = ?")).
		WithArgs("停车费", int64(500), 0, int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, club_id, name, code, limit_amount, active, created_at, updated_at")).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "club_id", "name", "code", "limit_amount", "active", "created_at", "updated_at",
		}).AddRow(5, 1, "停车费", "parking", 500, 0, "2025-01-01", "2025-01-01"))

	body := `{"name":"停车费","limit_amount":500,"active":false}`
	req := httptest.NewRequest(http.MethodPut, "/api/v1/categories/5", strings.NewReader(body))
	req.SetPathValue("id", "5")
	rec := httptest.NewRecorder()

	handler.UpdateCategory(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var resp Response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	data, ok := resp.Data.(map[string]interface{})
	if !ok {
		t.Fatalf("unexpected data shape: %#v", resp.Data)
	}
	active, _ := data["active"].(bool)
	if active {
		t.Errorf("active = true, want false: deactivating a category must persist active=false")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}
