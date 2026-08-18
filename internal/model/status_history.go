package model

type StatusHistory struct {
	ID              int64  `json:"id"`
	ReimbursementID int64  `json:"reimbursement_id"`
	FromStatus      string `json:"from_status"`
	ToStatus        string `json:"to_status"`
	OperatorID      int64  `json:"operator_id"`
	Reason          string `json:"reason"`
	CreatedAt       string `json:"created_at"`
}
