package service

import (
	"errors"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/repository"
)

// Service aggregates business logic over repositories.
type Service struct {
	Repo *repository.DB
}

func New(repo *repository.DB) *Service {
	return &Service{Repo: repo}
}

// requireMember ensures a member exists and belongs to the given club.
func (s *Service) requireMember(clubID, memberID int64) error {
	ok, err := s.Repo.IsMemberOf(clubID, memberID)
	if err != nil {
		return err
	}
	if !ok {
		return errcode.Forbidden("操作人非该社团成员")
	}
	return nil
}

// requireRole ensures a member has one of the allowed roles within the club.
func (s *Service) requireRole(clubID, memberID int64, roles ...string) error {
	if err := s.requireMember(clubID, memberID); err != nil {
		return err
	}
	role, err := s.Repo.MemberRole(memberID)
	if err != nil {
		return err
	}
	for _, r := range roles {
		if role == r {
			return nil
		}
	}
	return errcode.Forbidden("操作人无该角色权限")
}

// ApplyError normalizes a repository error into a domain code error.
func ApplyError(err error) error {
	switch {
	case errors.Is(err, repository.ErrInsufficientBudget):
		return errcode.ReimbursementBudgetExceeded()
	case errors.Is(err, repository.ErrVersionConflict):
		return errcode.Conflict("并发冲突或资源状态已变化")
	default:
		return err
	}
}
