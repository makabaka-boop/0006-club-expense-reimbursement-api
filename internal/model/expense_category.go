package model

// ExpenseCategory is a per-club dictionary entry describing an allowed
// expense category together with an optional per-category limit.
type ExpenseCategory struct {
	ID          int64  `json:"id"`
	ClubID      int64  `json:"club_id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	LimitAmount int64  `json:"limit_amount"`
	Active      bool   `json:"active"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}
