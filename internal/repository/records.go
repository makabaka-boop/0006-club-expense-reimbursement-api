package repository

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// ListExpenseItems returns the items of a reimbursement.
func (db *DB) ListExpenseItems(reimbursementID int64) ([]model.ExpenseItem, error) {
	rows, err := db.Query(`SELECT id, reimbursement_id, category, amount, description, occurred_date
		FROM expense_items WHERE reimbursement_id = ? ORDER BY id`, reimbursementID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]model.ExpenseItem, 0)
	for rows.Next() {
		var it model.ExpenseItem
		if err := rows.Scan(&it.ID, &it.ReimbursementID, &it.Category, &it.Amount, &it.Description, &it.OccurredDate); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

// ListApprovals returns approval records ordered by creation ascending.
func (db *DB) ListApprovals(reimbursementID int64) ([]model.ApprovalRecord, error) {
	rows, err := db.Query(`SELECT id, reimbursement_id, reviewer_id, action, comment, created_at
		FROM approval_records WHERE reimbursement_id = ? ORDER BY id`, reimbursementID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	recs := make([]model.ApprovalRecord, 0)
	for rows.Next() {
		var a model.ApprovalRecord
		if err := rows.Scan(&a.ID, &a.ReimbursementID, &a.ReviewerID, &a.Action, &a.Comment, &a.CreatedAt); err != nil {
			return nil, err
		}
		recs = append(recs, a)
	}
	return recs, rows.Err()
}

// InsertApproval appends an approval record (append-only).
func (db *DB) InsertApproval(tx *sql.Tx, r *model.ApprovalRecord) error {
	_, err := tx.Exec(`INSERT INTO approval_records (reimbursement_id, reviewer_id, action, comment)
		VALUES (?, ?, ?, ?)`, r.ReimbursementID, r.ReviewerID, r.Action, r.Comment)
	return err
}

// InsertHistory appends a status history row (append-only).
func (db *DB) InsertHistory(tx *sql.Tx, h *model.StatusHistory) error {
	_, err := tx.Exec(`INSERT INTO status_histories (reimbursement_id, from_status, to_status, operator_id, reason)
		VALUES (?, ?, ?, ?, ?)`, h.ReimbursementID, h.FromStatus, h.ToStatus, h.OperatorID, h.Reason)
	return err
}

// ListHistory returns a page of status history entries.
func (db *DB) ListHistory(reimbursementID int64, page, pageSize int) ([]model.StatusHistory, int, error) {
	var total int
	if err := db.QueryRow(`SELECT COUNT(1) FROM status_histories WHERE reimbursement_id = ?`, reimbursementID).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	rows, err := db.Query(`SELECT id, reimbursement_id, from_status, to_status, operator_id, reason, created_at
		FROM status_histories WHERE reimbursement_id = ? ORDER BY id LIMIT ? OFFSET ?`,
		reimbursementID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]model.StatusHistory, 0)
	for rows.Next() {
		var h model.StatusHistory
		if err := rows.Scan(&h.ID, &h.ReimbursementID, &h.FromStatus, &h.ToStatus, &h.OperatorID, &h.Reason, &h.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, h)
	}
	return list, total, rows.Err()
}

var ErrVersionConflict = errors.New("version conflict")
