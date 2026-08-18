package httpapi

import (
	"net/http"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/service"
)

// AdminHandler exposes club/member/category management endpoints.
type AdminHandler struct {
	club *service.ClubMgmtService
}

func NewAdminHandler(club *service.ClubMgmtService) *AdminHandler {
	return &AdminHandler{club: club}
}

// CreateClub handles POST /api/v1/clubs.
func (h *AdminHandler) CreateClub(w http.ResponseWriter, r *http.Request) {
	var in service.CreateClubInput
	if !decodeJSON(w, r, &in) {
		return
	}
	club, err := h.club.CreateClub(&in)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, club)
}

// ListClubs handles GET /api/v1/clubs.
func (h *AdminHandler) ListClubs(w http.ResponseWriter, r *http.Request) {
	clubs, err := h.club.ListClubs()
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": clubs, "total": len(clubs)})
}

// Recharge handles POST /api/v1/clubs/{id}/recharge.
func (h *AdminHandler) Recharge(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in struct {
		OperatorID int64  `json:"operator_id"`
		Amount     int64  `json:"amount"`
		Reason     string `json:"reason"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	log, err := h.club.Recharge(id, in.OperatorID, in.Amount, in.Reason)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, log)
}

// Freeze handles POST /api/v1/clubs/{id}/freeze.
func (h *AdminHandler) Freeze(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in struct {
		OperatorID int64  `json:"operator_id"`
		Amount     int64  `json:"amount"`
		Reason     string `json:"reason"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	log, err := h.club.Freeze(id, in.OperatorID, in.Amount, in.Reason)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, log)
}

// ListBudgetLogs handles GET /api/v1/clubs/{id}/budget-logs.
func (h *AdminHandler) ListBudgetLogs(w http.ResponseWriter, r *http.Request) {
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
	list, total, err := h.club.ListBudgetLogs(id, page, pageSize)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": list, "total": total, "page": page, "page_size": pageSize})
}

// AddMember handles POST /api/v1/members.
func (h *AdminHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	var in service.MembershipInput
	if !decodeJSON(w, r, &in) {
		return
	}
	m, err := h.club.AddMember(&in)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, m)
}

// ListMembers handles GET /api/v1/members.
func (h *AdminHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	clubID := queryInt64(r, "club_id", 0)
	role := r.URL.Query().Get("role")
	page := queryInt(r, "page", 1)
	pageSize := queryInt(r, "page_size", 20)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	list, total, err := h.club.ListMembers(clubID, role, page, pageSize)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": list, "total": total, "page": page, "page_size": pageSize})
}

// RemoveMember handles DELETE /api/v1/members/{id}.
func (h *AdminHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	if err := h.club.RemoveMember(id); err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"deleted": id})
}

// CreateCategory handles POST /api/v1/categories.
func (h *AdminHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var in service.CategoryInput
	if !decodeJSON(w, r, &in) {
		return
	}
	c, err := h.club.CreateCategory(&in)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, c)
}

// ListCategories handles GET /api/v1/categories.
func (h *AdminHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	clubID := queryInt64(r, "club_id", 0)
	if clubID <= 0 {
		fail(w, errcode.BadRequest("club_id 必须提供"))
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
	list, total, err := h.club.ListCategories(clubID, page, pageSize)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, map[string]interface{}{"items": list, "total": total, "page": page, "page_size": pageSize})
}

// UpdateCategory handles PUT /api/v1/categories/{id}.
func (h *AdminHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	id, cerr := pathID(r, "id")
	if cerr != nil {
		fail(w, cerr)
		return
	}
	var in struct {
		Name   string `json:"name"`
		Limit  int64  `json:"limit_amount"`
		Active *bool  `json:"active"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	active := true
	if in.Active != nil {
		active = *in.Active
	}
	c, err := h.club.UpdateCategory(id, in.Name, in.Limit, active)
	if err != nil {
		fail(w, err)
		return
	}
	ok(w, c)
}
