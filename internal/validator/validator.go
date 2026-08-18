package validator

import (
	"strings"
	"time"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
)

type CreateItemInput struct {
	Category     string `json:"category"`
	Amount       int64  `json:"amount"`
	Description  string `json:"description"`
	OccurredDate string `json:"occurred_date"`
}

type CreateInput struct {
	ClubID       int64             `json:"club_id"`
	ApplicantID  int64             `json:"applicant_id"`
	ActivityName string            `json:"activity_name"`
	ActivityDate string            `json:"activity_date"`
	ReceiptURL   string            `json:"receipt_url"`
	Remark       string            `json:"remark"`
	Items        []CreateItemInput `json:"items"`
}

// ValidateCreate checks the draft creation payload and returns the total
// amount (in cents) plus a slice of parsed items.
func ValidateCreate(in *CreateInput) (int64, []model.ExpenseItem, error) {
	if in.ClubID <= 0 {
		return 0, nil, errcode.BadRequest("club_id 缺失或非法")
	}
	if in.ApplicantID <= 0 {
		return 0, nil, errcode.BadRequest("applicant_id 缺失或非法")
	}
	if strings.TrimSpace(in.ActivityName) == "" {
		return 0, nil, errcode.BadRequest("activity_name 必填")
	}
	if strings.TrimSpace(in.ActivityDate) == "" {
		return 0, nil, errcode.BadRequest("activity_date 必填")
	}
	if _, err := time.Parse("2006-01-02", in.ActivityDate); err != nil {
		return 0, nil, errcode.BadRequest("activity_date 格式非法，须为 YYYY-MM-DD")
	}
	if strings.TrimSpace(in.ReceiptURL) == "" {
		return 0, nil, errcode.BadRequest("receipt_url 票据凭证必填")
	}
	if len(in.Items) == 0 {
		return 0, nil, errcode.BadRequest("items 至少包含一条费用明细")
	}

	items := make([]model.ExpenseItem, 0, len(in.Items))
	var total int64
	for i, it := range in.Items {
		if strings.TrimSpace(it.Category) == "" {
			return 0, nil, errcode.BadRequest("items[" + string(rune('0'+i)) + "].category 必填")
		}
		if it.Amount <= 0 {
			return 0, nil, errcode.Unprocessable("明细金额必须为正")
		}
		if strings.TrimSpace(it.OccurredDate) == "" {
			return 0, nil, errcode.BadRequest("明细费用日期必填")
		}
		if _, err := time.Parse("2006-01-02", it.OccurredDate); err != nil {
			return 0, nil, errcode.BadRequest("明细费用日期格式非法，须为 YYYY-MM-DD")
		}
		total += it.Amount
		items = append(items, model.ExpenseItem{
			Category:     it.Category,
			Amount:       it.Amount,
			Description:  it.Description,
			OccurredDate: it.OccurredDate,
		})
	}
	if total <= 0 {
		return 0, nil, errcode.Unprocessable("报销总金额必须为正")
	}
	return total, items, nil
}

// ValidStatuses is the set of allowed reimbursement statuses.
var ValidStatuses = map[string]bool{
	model.StatusDraft:     true,
	model.StatusSubmitted: true,
	model.StatusApproved:  true,
	model.StatusRejected:  true,
	model.StatusPaid:      true,
	model.StatusArchived:  true,
}

// ValidateStatus returns nil when status is empty or a valid enum value.
func ValidateStatus(status string) error {
	if status == "" {
		return nil
	}
	if !ValidStatuses[status] {
		return errcode.BadRequest("status 非法，合法值：draft/submitted/approved/rejected/paid/archived")
	}
	return nil
}

// ValidateDate returns nil when s is empty or a valid YYYY-MM-DD date.
func ValidateDate(s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return errcode.BadRequest("日期格式非法，须为 YYYY-MM-DD")
	}
	return nil
}
