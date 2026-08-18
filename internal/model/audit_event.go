package model

// Audit action kinds recorded for traceability.
const (
	AuditActionCreate     = "create"
	AuditActionSubmit     = "submit"
	AuditActionApprove    = "approve"
	AuditActionReject     = "reject"
	AuditActionPay        = "pay"
	AuditActionArchive    = "archive"
	AuditActionRedraft    = "redraft"
	AuditActionBudgetOp   = "budget_op"
	AuditActionClubCreate = "club_create"
)

// AuditEvent is an immutable log entry describing a notable business action.
type AuditEvent struct {
	ID              int64  `json:"id"`
	ReimbursementID int64  `json:"reimbursement_id"`
	ClubID          int64  `json:"club_id"`
	ActorID         int64  `json:"actor_id"`
	Action          string `json:"action"`
	EntityType      string `json:"entity_type"`
	EntityID        int64  `json:"entity_id"`
	Detail          string `json:"detail"`
	CreatedAt       string `json:"created_at"`
}
