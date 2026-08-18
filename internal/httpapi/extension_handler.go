package httpapi

import (
	"net/http"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/service"
)

// ExtensionHandler exposes batch approval, reports and audit-event endpoints.
type ExtensionHandler struct {
	batch  *service.BatchService
	report *service.ReportService
	audit  *service.AuditService
}

func NewExtensionHandler(batch *service.BatchService, report *service.ReportService, audit *service.AuditService) *ExtensionHandler {
	return &ExtensionHandler{batch: batch, report: report, audit: audit}
}

type batchInput struct {
	ReviewerID int64   `json:"reviewer_id"`
	IDs        []int64 `json:"ids"`
	Comment    string  `json:"comment"`
}

func (h *ExtensionHandler) BatchApprove(w http.ResponseWriter, r *http.Request) {
	var in batchInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if err := ensureBatch(in); err != nil {
		fail(w, err)
		return
	}
	results, err := h.batch.BatchApprove(in.ReviewerID, in.IDs, in.Comment)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, results)
}

func (h *ExtensionHandler) BatchReject(w http.ResponseWriter, r *http.Request) {
	var in batchInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if err := ensureBatch(in); err != nil {
		fail(w, err)
		return
	}
	results, err := h.batch.BatchReject(in.ReviewerID, in.IDs, in.Comment)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, results)
}

func ensureBatch(in batchInput) error {
	if in.ReviewerID <= 0 {
		return errcode.BadRequest("reviewer_id 缺失或非法")
	}
	if len(in.IDs) == 0 {
		return errcode.BadRequest("ids 不能为空")
	}
	for _, id := range in.IDs {
		if id <= 0 {
			return errcode.BadRequest("ids 包含非法条目")
		}
	}
	return nil
}

// MonthlyReport handles GET /api/v1/reports/monthly.
func (h *ExtensionHandler) MonthlyReport(w http.ResponseWriter, r *http.Request) {
	clubID := queryInt64(r, "club_id", 0)
	month := r.URL.Query().Get("month")
	if clubID <= 0 {
		fail(w, errcode.BadRequest("club_id 必须提供"))
		return
	}
	if month == "" {
		fail(w, errcode.BadRequest("month 必须提供，格式 YYYY-MM"))
		return
	}
	report, err := h.report.MonthlyReport(clubID, month)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, report)
}

// ListAuditEvents handles GET /api/v1/audit-events.
func (h *ExtensionHandler) ListAuditEvents(w http.ResponseWriter, r *http.Request) {
	clubID := queryInt64(r, "club_id", 0)
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 20)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	list, total, err := h.audit.List(clubID, page, pageSize)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": list, "total": total, "page": page, "page_size": pageSize})
}
