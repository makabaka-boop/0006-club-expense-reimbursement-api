package model

// Member roles
const (
	RoleMember  = "member"
	RoleAdvisor = "advisor"
	RoleFinance = "finance"
)

type Member struct {
	ID        int64  `json:"id"`
	ClubID    int64  `json:"club_id"`
	Name      string `json:"name"`
	StudentNo string `json:"student_no"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}
