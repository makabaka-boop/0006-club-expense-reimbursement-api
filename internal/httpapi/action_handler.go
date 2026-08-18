package httpapi

import (
	"net/http"

	"github.com/club-expense/reimbursement/internal/service"
)

// ActionHandler exposes approval, pay and archive endpoints.
type ActionHandler struct {
	svc *service.Service
}

func NewActionHandler(svc *service.Service) *ActionHandler {
	return &ActionHandler{svc: svc}
}

type reviewInput struct {
	ReviewerID int64  `json:"reviewer_id"`
	Comment    string `json:"comment"`
}

func (h *ActionHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in reviewInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reimb, err := h.svc.Approve(id, in.ReviewerID, in.Comment)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, reimb)
}

func (h *ActionHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in reviewInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reimb, err := h.svc.Reject(id, in.ReviewerID, in.Comment)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, reimb)
}

type payInput struct {
	FinanceID int64  `json:"finance_id"`
	PaidAt    string `json:"paid_at"`
	Channel   string `json:"channel"`
}

func (h *ActionHandler) Pay(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in payInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reimb, err := h.svc.Pay(id, in.FinanceID, in.PaidAt, in.Channel)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, reimb)
}

type opInput struct {
	OperatorID int64 `json:"operator_id"`
}

func (h *ActionHandler) Archive(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in opInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reimb, err := h.svc.Archive(id, in.OperatorID)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, reimb)
}

// Redraft handles rejected -> draft editing.
func (h *ActionHandler) Redraft(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in service.CreateInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reimb, items, err := h.svc.Redraft(id, &in)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"reimbursement": reimb, "items": items})
}
