package model

type ExpenseItem struct {
	ID              int64  `json:"id"`
	ReimbursementID int64  `json:"reimbursement_id"`
	Category        string `json:"category"`
	Amount          int64  `json:"amount"`
	Description     string `json:"description"`
	OccurredDate    string `json:"occurred_date"`
}
