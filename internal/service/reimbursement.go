package service

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/validator"
)

// CreateInput aliases the validator input for handler ergonomics.
type CreateInput = validator.CreateInput

// Create builds a draft reimbursement with its items, validating membership
// and budget positivity.
func (s *Service) Create(in *CreateInput) (*model.Reimbursement, []model.ExpenseItem, error) {
	total, items, err := validator.ValidateCreate(in)
	if err != nil {
		return nil, nil, err
	}
	// applicant must belong to the club
	if err := s.requireMember(in.ClubID, in.ApplicantID); err != nil {
		return nil, nil, err
	}
	// ensure club exists and budget is positive
	club, err := s.Repo.GetClub(in.ClubID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, errcode.NotFound("社团不存在")
	}
	if err != nil {
		return nil, nil, err
	}
	if club.RemainingBudget < total {
		return nil, nil, errcode.Unprocessable("报销金额超过社团剩余预算")
	}
	// per-category limit validation against the club's category dictionary
	if err := s.validateCategoryLimits(in.ClubID, in.Items); err != nil {
		return nil, nil, err
	}

	no := repository.GenReimbursementNo(in.ClubID)
	r := &model.Reimbursement{
		ReimbursementNo: no,
		ClubID:          in.ClubID,
		ApplicantID:     in.ApplicantID,
		ActivityName:    in.ActivityName,
		ActivityDate:    in.ActivityDate,
		Status:          model.StatusDraft,
		TotalAmount:     total,
		ReceiptURL:      in.ReceiptURL,
		Remark:          in.Remark,
	}
	if err := s.Repo.CreateReimbursement(r, items); err != nil {
		return nil, nil, err
	}
	return r, items, nil
}

// Get returns a reimbursement by id or 404.
func (s *Service) Get(id int64) (*model.Reimbursement, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errcode.NotFound("报销单不存在")
	}
	return r, nil
}

// Detail returns reimbursement plus items, approvals and history.
func (s *Service) Detail(id int64) (*model.Reimbursement, []model.ExpenseItem, []model.ApprovalRecord, []model.StatusHistory, error) {
	r, err := s.Get(id)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	items, err := s.Repo.ListExpenseItems(id)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	approvals, err := s.Repo.ListApprovals(id)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	histories, _, err := s.Repo.ListHistory(id, 1, 100)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return r, items, approvals, histories, nil
}

// List returns a page of reimbursements matching filters.
func (s *Service) List(p repository.ListParams) ([]model.Reimbursement, int, error) {
	return s.Repo.ListReimbursements(p)
}

// Submit transitions a draft (or edited rejected->draft) into submitted.
func (s *Service) Submit(id int64) (*model.Reimbursement, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errcode.NotFound("报销单不存在")
	}
	if r.Status != model.StatusDraft {
		return nil, errcode.Conflict("仅草稿状态的报销单可提交，重复提交被拒绝")
	}
	// budget check on submit
	budget, err := s.Repo.RemainingBudget(r.ClubID)
	if err != nil {
		return nil, err
	}
	if r.TotalAmount > budget {
		return nil, errcode.Unprocessable("报销金额超过社团剩余预算")
	}
	updated, err := s.Repo.Transition(r, model.StatusSubmitted, r.ApplicantID, "提交审批", false)
	if err != nil {
		return nil, ApplyError(err)
	}
	s.recordAudit(updated, r.ApplicantID, model.AuditActionSubmit, "reimbursement", r.ID, "提交审批")
	return updated, nil
}
