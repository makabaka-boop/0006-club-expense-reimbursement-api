package service

import (
	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
	"github.com/club-expense/reimbursement/internal/repository"
	"github.com/club-expense/reimbursement/internal/validator"
)

// Approve verifies an advisor and approves a submitted reimbursement,
// deducting budget atomically.
func (s *Service) Approve(id, reviewerID int64, comment string) (*model.Reimbursement, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errcode.NotFound("报销单不存在")
	}
	if err := s.requireRole(r.ClubID, reviewerID, model.RoleAdvisor); err != nil {
		return nil, err
	}
	if r.Status != model.StatusSubmitted {
		return nil, errcode.Conflict("仅已提交状态的报销单可审核")
	}

	updated, err := s.Repo.Transition(r, model.StatusApproved, reviewerID, comment, true)
	if err != nil {
		return nil, ApplyError(err)
	}

	// Append approval record after successful transition.
	if err := s.appendApproval(id, reviewerID, model.ActionApprove, comment); err != nil {
		return nil, err
	}
	s.recordAudit(updated, reviewerID, model.AuditActionApprove, "reimbursement", id, "审核通过: "+comment)
	return updated, nil
}

// Reject verifies an advisor and rejects a submitted reimbursement.
func (s *Service) Reject(id, reviewerID int64, comment string) (*model.Reimbursement, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errcode.NotFound("报销单不存在")
	}
	if err := s.requireRole(r.ClubID, reviewerID, model.RoleAdvisor); err != nil {
		return nil, err
	}
	if r.Status != model.StatusSubmitted {
		return nil, errcode.Conflict("仅已提交状态的报销单可驳回")
	}

	updated, err := s.Repo.Transition(r, model.StatusRejected, reviewerID, comment, false)
	if err != nil {
		return nil, ApplyError(err)
	}
	if err := s.appendApproval(id, reviewerID, model.ActionReject, comment); err != nil {
		return nil, err
	}
	s.recordAudit(updated, reviewerID, model.AuditActionReject, "reimbursement", id, "审核驳回: "+comment)
	return updated, nil
}

// Pay verifies a finance operator and marks an approved reimbursement paid.
func (s *Service) Pay(id, financeID int64, paidAt, channel string) (*model.Reimbursement, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errcode.NotFound("报销单不存在")
	}
	if err := s.requireRole(r.ClubID, financeID, model.RoleFinance); err != nil {
		return nil, err
	}
	if r.Status != model.StatusApproved {
		return nil, errcode.Conflict("仅已通过状态的报销单可打款")
	}
	reason := "打款登记 channel=" + channel + " paid_at=" + paidAt
	updated, err := s.Repo.Transition(r, model.StatusPaid, financeID, reason, false)
	if err != nil {
		return nil, ApplyError(err)
	}
	s.recordAudit(updated, financeID, model.AuditActionPay, "reimbursement", id, reason)
	return updated, nil
}

// Archive verifies a finance operator and archives a paid reimbursement.
func (s *Service) Archive(id, operatorID int64) (*model.Reimbursement, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errcode.NotFound("报销单不存在")
	}
	if err := s.requireRole(r.ClubID, operatorID, model.RoleFinance); err != nil {
		return nil, err
	}
	if r.Status != model.StatusPaid {
		return nil, errcode.Conflict("仅已打款状态的报销单可归档")
	}
	updated, err := s.Repo.Transition(r, model.StatusArchived, operatorID, "归档", false)
	if err != nil {
		return nil, ApplyError(err)
	}
	s.recordAudit(updated, operatorID, model.AuditActionArchive, "reimbursement", id, "归档")
	return updated, nil
}

// Redraft reopens a rejected reimbursement back to draft with new data.
func (s *Service) Redraft(id int64, in *CreateInput) (*model.Reimbursement, []model.ExpenseItem, error) {
	r, err := s.Repo.GetReimbursement(id)
	if err != nil {
		return nil, nil, err
	}
	if r == nil {
		return nil, nil, errcode.NotFound("报销单不存在")
	}
	if r.Status != model.StatusRejected {
		return nil, nil, errcode.Conflict("仅已驳回状态的报销单可修改后重新提交")
	}
	total, items, err := validator.ValidateCreate(in)
	if err != nil {
		return nil, nil, err
	}
	// applicant is the original requester
	if in.ApplicantID != r.ApplicantID {
		return nil, nil, errcode.Forbidden("仅原申请人可修改报销单")
	}
	// apply category-limit validation on redraft as well
	if err := s.validateCategoryLimits(r.ClubID, in.Items); err != nil {
		return nil, nil, err
	}
	club, err := s.Repo.GetClub(r.ClubID)
	if err != nil {
		return nil, nil, err
	}
	if club.RemainingBudget < total {
		return nil, nil, errcode.Unprocessable("报销金额超过社团剩余预算")
	}
	no := repository.GenReimbursementNo(r.ClubID)
	updated, err := s.Repo.UpdateToDraft(r, no, in.ActivityName, in.ActivityDate, in.ReceiptURL, in.Remark, total, items)
	if err != nil {
		return nil, nil, ApplyError(err)
	}
	return updated, items, nil
}

// History returns paginated status history.
func (s *Service) History(id int64, page, pageSize int) ([]model.StatusHistory, int, error) {
	if _, err := s.Get(id); err != nil {
		return nil, 0, err
	}
	h, total, err := s.Repo.ListHistory(id, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return h, total, nil
}

func (s *Service) appendApproval(reimbursementID, reviewerID int64, action, comment string) error {
	tx, err := s.Repo.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := s.Repo.InsertApproval(tx, &model.ApprovalRecord{
		ReimbursementID: reimbursementID,
		ReviewerID:      reviewerID,
		Action:          action,
		Comment:         comment,
	}); err != nil {
		return err
	}
	return tx.Commit()
}
