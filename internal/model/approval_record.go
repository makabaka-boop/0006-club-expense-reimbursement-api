package model

// Approval actions
const (
	ActionApprove = "approve"
	ActionReject  = "reject"
)

type ApprovalRecord struct {
	ID              int64  `json:"id"`
	ReimbursementID int64  `json:"reimbursement_id"`
	ReviewerID      int64  `json:"reviewer_id"`
	Action          string `json:"action"`
	Comment         string `json:"comment"`
	CreatedAt       string `json:"created_at"`
}
