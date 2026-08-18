package model

// Reimbursement statuses
const (
	StatusDraft     = "draft"
	StatusSubmitted = "submitted"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusPaid      = "paid"
	StatusArchived  = "archived"
)

// AllowedTransitions defines the legal state machine.
var AllowedTransitions = map[string][]string{
	StatusDraft:     {StatusSubmitted},
	StatusSubmitted: {StatusApproved, StatusRejected},
	StatusRejected:  {StatusDraft},
	StatusApproved:  {StatusPaid},
	StatusPaid:      {StatusArchived},
}

func CanTransition(from, to string) bool {
	for _, t := range AllowedTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

type Reimbursement struct {
	ID              int64  `json:"id"`
	ReimbursementNo string `json:"reimbursement_no"`
	ClubID          int64  `json:"club_id"`
	ApplicantID     int64  `json:"applicant_id"`
	ActivityName    string `json:"activity_name"`
	ActivityDate    string `json:"activity_date"`
	Status          string `json:"status"`
	TotalAmount     int64  `json:"total_amount"`
	ReceiptURL      string `json:"receipt_url"`
	Remark          string `json:"remark"`
	Version         int    `json:"version"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}
