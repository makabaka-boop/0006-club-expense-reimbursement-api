package service

import (
	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/validator"
)

// validateCategoryLimits enforces per-category limits defined in the club's
// expense category dictionary. Categories that are not defined are allowed
// (backward compatible); only defined categories with a positive limit are
// enforced, and the total amount per category must not exceed that limit.
func (s *Service) validateCategoryLimits(clubID int64, items []validator.CreateItemInput) error {
	byCategory := make(map[string]int64)
	for _, it := range items {
		byCategory[it.Category] += it.Amount
	}
	for category, amt := range byCategory {
		cat, err := s.Repo.GetCategoryByCode(clubID, category)
		if err != nil {
			return err
		}
		if cat == nil || !cat.Active || cat.LimitAmount <= 0 {
			continue
		}
		if amt > cat.LimitAmount {
			return errcode.Unprocessable("费用类别 " + category + " 超过限额 " + itoa(cat.LimitAmount))
		}
	}
	return nil
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// ReportService provides monthly/club expense reports and statistics.
type ReportService struct {
	Repo *repository.DB
}

func NewReportService(repo *repository.DB) *ReportService {
	return &ReportService{Repo: repo}
}

// MonthlyReport returns a club's monthly spend report with category breakdown.
func (s *ReportService) MonthlyReport(clubID int64, month string) (*model.ClubReport, error) {
	head, err := s.Repo.MonthlyClubReport(clubID, month)
	if err != nil {
		return nil, err
	}
	cats, err := s.Repo.CategorySpend(clubID, month)
	if err != nil {
		return nil, err
	}
	// MonthlyClubReport returns (nil, nil) when the club does not exist; surface
	// a clear business error instead of dereferencing a nil headline below.
	if head == nil {
		return nil, errcode.NotFound("社团不存在")
	}
	return &model.ClubReport{
		MonthlyClubReport: *head,
		Categories:        cats,
	}, nil
}

// AuditService exposes audit event queries.
type AuditService struct {
	Repo *repository.DB
}

func NewAuditService(repo *repository.DB) *AuditService {
	return &AuditService{Repo: repo}
}

// List returns a page of audit events optionally filtered by club.
func (s *AuditService) List(clubID int64, page, pageSize int) ([]model.AuditEvent, int, error) {
	return s.Repo.ListAuditEvents(clubID, page, pageSize)
}
