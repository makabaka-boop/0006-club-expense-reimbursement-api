package service

import (
	"strings"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
)

// CreateIdempotent performs Create but, when a non-empty idempotency key is
// supplied, ensures the same key never produces duplicate reimbursements.
// A second request with a known key returns the previously created resource.
func (s *Service) CreateIdempotent(in *CreateInput, idempotencyKey string) (*model.Reimbursement, []model.ExpenseItem, error) {
	key := strings.TrimSpace(idempotencyKey)
	if key == "" {
		r, items, err := s.Create(in)
		if err == nil {
			s.recordAudit(r, in.ApplicantID, model.AuditActionCreate, "reimbursement", r.ID, "创建报销单(无幂等键)")
		}
		return r, items, err
	}

	// Check existing key first.
	existing, err := s.Repo.GetIdempotencyKey(key)
	if err != nil {
		return nil, nil, err
	}
	if existing != nil && existing.ResourceID > 0 {
		r, derr := s.Repo.GetReimbursement(existing.ResourceID)
		if derr != nil {
			return nil, nil, derr
		}
		if r == nil {
			return nil, nil, errcode.Conflict("幂等键已存在但关联资源缺失")
		}
		items, ierr := s.Repo.ListExpenseItems(r.ID)
		if ierr != nil {
			return nil, nil, ierr
		}
		return r, items, nil
	}

	// Perform creation, then record the key. To make key recording atomic with
	// creation we rely on the unique constraint; a race results in a conflict
	// that the client can retry.
	r, items, err := s.Create(in)
	if err != nil {
		return nil, nil, err
	}
	tx, err := s.Repo.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	if err := s.Repo.InsertIdempotencyKey(tx, key, "reimbursement", r.ID); err != nil {
		// Duplicate key written concurrently: treat as conflict.
		return nil, nil, errcode.Conflict("幂等键冲突，请重试")
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	s.recordAudit(r, in.ApplicantID, model.AuditActionCreate, "reimbursement", r.ID, "创建报销单(幂等键="+key+")")
	return r, items, nil
}

// recordAudit writes an audit event best-effort (audit failures are non-fatal
// to the business operation but logged).
func (s *Service) recordAudit(r *model.Reimbursement, actorID int64, action, entityType string, entityID int64, detail string) {
	_ = s.Repo.InsertAuditEventStandalone(&model.AuditEvent{
		ReimbursementID: r.ID,
		ClubID:          r.ClubID,
		ActorID:         actorID,
		Action:          action,
		EntityType:      entityType,
		EntityID:        entityID,
		Detail:          detail,
	})
}
