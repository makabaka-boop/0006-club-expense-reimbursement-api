package model

// MonthlyClubReport aggregates reimbursement spend for a club within a month.
type MonthlyClubReport struct {
	ClubID          int64  `json:"club_id"`
	ClubName        string `json:"club_name"`
	TotalBudget     int64  `json:"total_budget"`
	RemainingBudget int64  `json:"remaining_budget"`
	SpentAmount     int64  `json:"spent_amount"`
	ReimbCount      int64  `json:"reimbursement_count"`
	ApprovedCnt     int64  `json:"approved_count"`
	ArchivedCnt     int64  `json:"archived_count"`
	Month           string `json:"month"`
	UpdatedAt       string `json:"updated_at"`
}

// CategoryStat breaks down spend by expense category.
type CategoryStat struct {
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
	Count    int64  `json:"count"`
}

// ClubReport combines the monthly headline with a category breakdown.
type ClubReport struct {
	MonthlyClubReport
	Categories []CategoryStat `json:"categories"`
}
