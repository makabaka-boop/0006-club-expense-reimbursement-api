package service

import (
	"errors"
	"strings"

	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/model"
	"github.com/club-expense/reimbursement/internal/repository"
)

// CreateClubInput carries club creation fields.
type CreateClubInput struct {
	Name        string `json:"name"`
	TotalBudget int64  `json:"total_budget"`
}

// MembershipInput carries member creation fields.
type MembershipInput struct {
	ClubID    int64  `json:"club_id"`
	Name      string `json:"name"`
	StudentNo string `json:"student_no"`
	Role      string `json:"role"`
}

// ClubMgmtService provides club and member management plus budget operations.
type ClubMgmtService struct {
	Repo *repository.DB
}

func NewClubMgmtService(repo *repository.DB) *ClubMgmtService {
	return &ClubMgmtService{Repo: repo}
}

// requireRole ensures a member has one of the allowed roles within the club.
func (s *ClubMgmtService) requireRole(clubID, memberID int64, roles ...string) error {
	ok, err := s.Repo.IsMemberOf(clubID, memberID)
	if err != nil {
		return err
	}
	if !ok {
		return errcode.Forbidden("操作人非该社团成员")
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

// CreateClub validates and creates a club.
func (s *ClubMgmtService) CreateClub(in *CreateClubInput) (*model.Club, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, errcode.BadRequest("name 必填")
	}
	if in.TotalBudget <= 0 {
		return nil, errcode.Unprocessable("社团总预算必须为正")
	}
	club, err := s.Repo.CreateClub(in.Name, in.TotalBudget)
	if err != nil {
		return nil, err
	}
	_ = s.Repo.InsertAuditEventStandalone(&model.AuditEvent{
		ClubID:     club.ID,
		ActorID:    0,
		Action:     model.AuditActionClubCreate,
		EntityType: "club",
		EntityID:   club.ID,
		Detail:     "创建社团: " + in.Name,
	})
	return club, nil
}

// ListClubs lists all clubs.
func (s *ClubMgmtService) ListClubs() ([]model.Club, error) {
	return s.Repo.ListClubs()
}

// Recharge adds budget to a club.
func (s *ClubMgmtService) Recharge(clubID, operatorID, amount int64, reason string) (*model.BudgetLog, error) {
	if amount <= 0 {
		return nil, errcode.Unprocessable("充值金额必须为正")
	}
	if err := s.requireRole(clubID, operatorID, model.RoleFinance); err != nil {
		return nil, err
	}
	return s.Repo.BudgetOperation(clubID, operatorID, model.BudgetOpRecharge, amount, reason)
}

// Freeze deducts budget from a club (freeze reserved funds).
func (s *ClubMgmtService) Freeze(clubID, operatorID, amount int64, reason string) (*model.BudgetLog, error) {
	if amount <= 0 {
		return nil, errcode.Unprocessable("冻结金额必须为正")
	}
	if err := s.requireRole(clubID, operatorID, model.RoleFinance); err != nil {
		return nil, err
	}
	log, err := s.Repo.BudgetOperation(clubID, operatorID, model.BudgetOpFreeze, amount, reason)
	if err != nil {
		if errors.Is(err, repository.ErrInsufficientBudget) {
			return nil, errcode.FreezeBudgetExceeded()
		}
		return nil, ApplyError(err)
	}
	return log, nil
}

// ListBudgetLogs lists budget change history for a club.
func (s *ClubMgmtService) ListBudgetLogs(clubID int64, page, pageSize int) ([]model.BudgetLog, int, error) {
	return s.Repo.ListBudgetLogs(clubID, page, pageSize)
}

// AddMember validates and adds a member to a club.
func (s *ClubMgmtService) AddMember(in *MembershipInput) (*model.Member, error) {
	if in.ClubID <= 0 {
		return nil, errcode.BadRequest("club_id 缺失或非法")
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, errcode.BadRequest("name 必填")
	}
	if strings.TrimSpace(in.StudentNo) == "" {
		return nil, errcode.BadRequest("student_no 必填")
	}
	if !validRole(in.Role) {
		return nil, errcode.BadRequest("role 非法，须为 member/advisor/finance")
	}
	club, err := s.Repo.GetClub(in.ClubID)
	if err != nil || club == nil {
		return nil, errcode.NotFound("社团不存在")
	}
	exists, err := s.Repo.MemberExistsByStudentNo(in.ClubID, in.StudentNo)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errcode.Conflict("学号在该社团已存在")
	}
	return s.Repo.CreateMember(in.ClubID, in.Name, in.StudentNo, in.Role)
}

// ListMembers lists club members with optional role filter.
func (s *ClubMgmtService) ListMembers(clubID int64, role string, page, pageSize int) ([]model.Member, int, error) {
	return s.Repo.ListMembers(clubID, role, page, pageSize)
}

// RemoveMember removes a member unless they authored reimbursements.
func (s *ClubMgmtService) RemoveMember(memberID int64) error {
	m, err := s.Repo.GetMember(memberID)
	if err != nil {
		return err
	}
	if m == nil {
		return errcode.NotFound("成员不存在")
	}
	if err := s.Repo.RemoveMember(memberID); err != nil {
		if errors.Is(err, repository.ErrMemberInUse) {
			return errcode.Conflict("成员存在报销记录，不可移除")
		}
		return err
	}
	return nil
}

func validRole(role string) bool {
	return role == model.RoleMember || role == model.RoleAdvisor || role == model.RoleFinance
}

// category service methods ---------------------------------------------------

type CategoryInput struct {
	ClubID      int64  `json:"club_id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	LimitAmount int64  `json:"limit_amount"`
}

// CreateCategory creates an expense category for a club.
func (s *ClubMgmtService) CreateCategory(in *CategoryInput) (*model.ExpenseCategory, error) {
	if in.ClubID <= 0 {
		return nil, errcode.BadRequest("club_id 缺失或非法")
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, errcode.BadRequest("name 必填")
	}
	if strings.TrimSpace(in.Code) == "" {
		return nil, errcode.BadRequest("code 必填")
	}
	if in.LimitAmount < 0 {
		return nil, errcode.Unprocessable("限额不能为负")
	}
	club, err := s.Repo.GetClub(in.ClubID)
	if err != nil || club == nil {
		return nil, errcode.NotFound("社团不存在")
	}
	existing, err := s.Repo.GetCategoryByCode(in.ClubID, in.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errcode.Conflict("类别编码已存在")
	}
	return s.Repo.CreateCategory(in.ClubID, in.Name, in.Code, in.LimitAmount)
}

// ListCategories lists a club's categories.
func (s *ClubMgmtService) ListCategories(clubID int64, page, pageSize int) ([]model.ExpenseCategory, int, error) {
	return s.Repo.ListCategories(clubID, page, pageSize)
}

// UpdateCategory updates a category.
func (s *ClubMgmtService) UpdateCategory(id int64, name string, limit int64, active bool) (*model.ExpenseCategory, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errcode.BadRequest("name 必填")
	}
	if limit < 0 {
		return nil, errcode.Unprocessable("限额不能为负")
	}
	c, err := s.Repo.UpdateCategory(id, name, limit, active)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, errcode.NotFound("类别不存在")
		}
		return nil, err
	}
	return c, nil
}
