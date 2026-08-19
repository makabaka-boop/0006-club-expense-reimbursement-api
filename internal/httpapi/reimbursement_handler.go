package httpapi

import (
	"net/http"

	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/service"
	"github.com/club-expense/reimbursement/internal/validator"
)

// ReimbursementHandler exposes reimbursement endpoints.
type ReimbursementHandler struct {
	svc *service.Service
}

func NewReimbursementHandler(svc *service.Service) *ReimbursementHandler {
	return &ReimbursementHandler{svc: svc}
}

func (h *ReimbursementHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in service.CreateInput
	if !decodeJSON(w, r, &in) {
		return
	}
	idempotencyKey := r.Header.Get("Idempotency-Key")
	reimb, items, err := h.svc.CreateIdempotent(&in, idempotencyKey)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"reimbursement": reimb, "items": items})
}

func (h *ReimbursementHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if err := validator.ValidateStatus(status); err != nil {
		fail(w, err)
		return
	}
	dateFrom := r.URL.Query().Get("date_from")
	if err := validator.ValidateDate(dateFrom); err != nil {
		fail(w, err)
		return
	}
	dateTo := r.URL.Query().Get("date_to")
	if err := validator.ValidateDate(dateTo); err != nil {
		fail(w, err)
		return
	}
	p := repository.ListParams{
		Page:         queryInt(r, "page", 0),
		PageSize:     queryInt(r, "page_size", 20),
		Status:       status,
		ClubID:       queryInt64(r, "club_id", 0),
		ApplicantID:  queryInt64(r, "applicant_id", 0),
		ActivityName: r.URL.Query().Get("activity_name"),
		DateFrom:     dateFrom,
		DateTo:       dateTo,
	}
	if p.Page < 0 {
		p.Page = 0
	}
	if p.PageSize < 1 || p.PageSize > 100 {
		p.PageSize = 20
	}
	list, total, err := h.svc.List(p)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": list, "total": total, "page": p.Page, "page_size": p.PageSize})
}

func (h *ReimbursementHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	reimb, items, approvals, histories, err := h.svc.Detail(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{
		"reimbursement": reimb,
		"items":         items,
		"approvals":     approvals,
		"histories":     histories,
	})
}

func (h *ReimbursementHandler) Submit(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	reimb, err := h.svc.Submit(id)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, reimb)
}

func (h *ReimbursementHandler) History(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 20)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	list, total, err := h.svc.History(id, page, pageSize)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": list, "total": total, "page": page, "page_size": pageSize})
}
