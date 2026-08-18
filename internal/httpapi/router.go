package httpapi

import (
	"net/http"

	"github.com/club-expense/reimbursement/internal/service"
)

// Router builds the full HTTP handler with middleware.
func Router(svc *service.Service, club *service.ClubMgmtService, batch *service.BatchService, report *service.ReportService, audit *service.AuditService) http.Handler {
	rh := NewReimbursementHandler(svc)
	ah := NewActionHandler(svc)
	admin := NewAdminHandler(club)
	ext := NewExtensionHandler(batch, report, audit)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", healthz)

	mux.HandleFunc("POST /api/v1/reimbursements", rh.Create)
	mux.HandleFunc("GET /api/v1/reimbursements", rh.List)
	mux.HandleFunc("GET /api/v1/reimbursements/{id}", rh.Detail)
	mux.HandleFunc("POST /api/v1/reimbursements/{id}/submit", rh.Submit)
	mux.HandleFunc("POST /api/v1/reimbursements/{id}/approve", ah.Approve)
	mux.HandleFunc("POST /api/v1/reimbursements/{id}/reject", ah.Reject)
	mux.HandleFunc("POST /api/v1/reimbursements/{id}/pay", ah.Pay)
	mux.HandleFunc("POST /api/v1/reimbursements/{id}/archive", ah.Archive)
	mux.HandleFunc("POST /api/v1/reimbursements/{id}/redraft", ah.Redraft)
	mux.HandleFunc("GET /api/v1/reimbursements/{id}/history", rh.History)

	mux.HandleFunc("POST /api/v1/reimbursements/batch-approve", ext.BatchApprove)
	mux.HandleFunc("POST /api/v1/reimbursements/batch-reject", ext.BatchReject)

	mux.HandleFunc("POST /api/v1/clubs", admin.CreateClub)
	mux.HandleFunc("GET /api/v1/clubs", admin.ListClubs)
	mux.HandleFunc("POST /api/v1/clubs/{id}/recharge", admin.Recharge)
	mux.HandleFunc("POST /api/v1/clubs/{id}/freeze", admin.Freeze)
	mux.HandleFunc("GET /api/v1/clubs/{id}/budget-logs", admin.ListBudgetLogs)

	mux.HandleFunc("POST /api/v1/members", admin.AddMember)
	mux.HandleFunc("GET /api/v1/members", admin.ListMembers)
	mux.HandleFunc("DELETE /api/v1/members/{id}", admin.RemoveMember)

	mux.HandleFunc("POST /api/v1/categories", admin.CreateCategory)
	mux.HandleFunc("GET /api/v1/categories", admin.ListCategories)
	mux.HandleFunc("PUT /api/v1/categories/{id}", admin.UpdateCategory)

	mux.HandleFunc("GET /api/v1/reports/monthly", ext.MonthlyReport)
	mux.HandleFunc("GET /api/v1/audit-events", ext.ListAuditEvents)

	return recoverMiddleware(logMiddleware(mux))
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
