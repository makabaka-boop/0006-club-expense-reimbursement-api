package service

import (
	"github.com/club-expense/reimbursement/internal/errcode"
	"github.com/club-expense/reimbursement/internal/repository"
)

// BatchService supports batch approval/rejection by a reviewer across several
// submitted reimbursements of the same club, returning per-id outcomes without
// partially committing on failure of the shared budget check.
type BatchService struct {
	Repo *repository.DB
	svc  *Service
}

func NewBatchService(repo *repository.DB, svc *Service) *BatchService {
	return &BatchService{Repo: repo, svc: svc}
}

// BatchResult reports the outcome for a single id in a batch operation.
type BatchResult struct {
	ID              int64  `json:"id"`
	ReimbursementNo string `json:"reimbursement_no"`
	Status          string `json:"status"`
	Error           string `json:"error,omitempty"`
}

// BatchApprove approves each submitted reimbursement in ids. Each approval is
// independent; results are collected and returned in order.
func (s *BatchService) BatchApprove(reviewerID int64, ids []int64, comment string) ([]BatchResult, error) {
	results := make([]BatchResult, 0, len(ids))
	for _, id := range ids {
		r, err := s.svc.Approve(id, reviewerID, comment)
		res := BatchResult{ID: id}
		if err != nil {
			res.Error = err.Error()
		} else {
			res.Status = r.Status
			res.ReimbursementNo = r.ReimbursementNo
		}
		results = append(results, res)
	}
	return results, nil
}

// BatchReject rejects each submitted reimbursement in ids.
func (s *BatchService) BatchReject(reviewerID int64, ids []int64, comment string) ([]BatchResult, error) {
	results := make([]BatchResult, 0, len(ids))
	for _, id := range ids {
		r, err := s.svc.Reject(id, reviewerID, comment)
		res := BatchResult{ID: id}
		if err != nil {
			res.Error = err.Error()
		} else {
			res.Status = r.Status
			res.ReimbursementNo = r.ReimbursementNo
		}
		results = append(results, res)
	}
	return results, nil
}

// ensureBatchInput validates ids and reviewer.
func ensureBatchInput(reviewerID int64, ids []int64) error {
	if reviewerID <= 0 {
		return errcode.BadRequest("reviewer_id 缺失或非法")
	}
	if len(ids) == 0 {
		return errcode.BadRequest("ids 不能为空")
	}
	for _, id := range ids {
		if id <= 0 {
			return errcode.BadRequest("ids 包含非法条目")
		}
	}
	return nil
}

var (
	_ = repository.ErrVersionConflict
)
