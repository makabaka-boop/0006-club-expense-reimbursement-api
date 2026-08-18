package model

// Club budget operation kinds.
const (
	BudgetOpRecharge = "recharge" // 预算充值
	BudgetOpFreeze   = "freeze"   // 预算冻结（扣减但不属于报销）
	BudgetOpDeduct   = "deduct"   // 报销审核通过扣减
)

// BudgetLog records every budget mutation for auditability.
type BudgetLog struct {
	ID           int64  `json:"id"`
	ClubID       int64  `json:"club_id"`
	OperatorID   int64  `json:"operator_id"`
	ChangeType   string `json:"change_type"`
	Amount       int64  `json:"amount"`
	BeforeAmount int64  `json:"before_amount"`
	AfterAmount  int64  `json:"after_amount"`
	Reason       string `json:"reason"`
	CreatedAt    string `json:"created_at"`
}
