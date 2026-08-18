package repository

import (
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// Transition performs an atomic status transition using optimistic locking.
// It validates the expected current version, updates status to the target
// with version+1, and writes a status history row within the same transaction.
// When the club budget must be deducted (on approve), deduct is called.
func (db *DB) Transition(r *model.Reimbursement, toStatus string, operatorID int64, reason string, deduct bool) (*model.Reimbursement, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	fromStatus := r.Status
	expectedVersion := r.Version

	if deduct {
		// Atomically check and deduct budget; negative remaining means overflow.
		res, err := tx.Exec(`UPDATE clubs SET remaining_budget = remaining_budget - ?
			WHERE id = ? AND remaining_budget >= ?`, r.TotalAmount, r.ClubID, r.TotalAmount)
		if err != nil {
			return nil, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return nil, err
		}
		if affected == 0 {
			return nil, ErrInsufficientBudget
		}
	}

	res, err := tx.Exec(`UPDATE reimbursements SET status = ?, version = version + 1
		WHERE id = ? AND status = ? AND version = ?`,
		toStatus, r.ID, fromStatus, expectedVersion)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrVersionConflict
	}

	if err := db.InsertHistory(tx, &model.StatusHistory{
		ReimbursementID: r.ID,
		FromStatus:      fromStatus,
		ToStatus:        toStatus,
		OperatorID:      operatorID,
		Reason:          reason,
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	updated, err := db.GetReimbursement(r.ID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

var ErrInsufficientBudget = errors.New("insufficient budget")

// UpdateToDraft reopens a rejected reimbursement back to draft for editing.
func (db *DB) UpdateToDraft(r *model.Reimbursement, no string, activityName, activityDate, receiptURL, remark string, total int64, items []model.ExpenseItem) (*model.Reimbursement, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`UPDATE reimbursements SET reimbursement_no = ?, activity_name = ?, activity_date = ?,
		receipt_url = ?, remark = ?, total_amount = ?, status = ?, version = version + 1
		WHERE id = ? AND status = ? AND version = ?`,
		no, activityName, activityDate, receiptURL, remark, total, model.StatusDraft,
		r.ID, model.StatusRejected, r.Version)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrVersionConflict
	}

	// Replace items: only allowed when transitioning rejected -> draft.
	if _, err := tx.Exec(`DELETE FROM expense_items WHERE reimbursement_id = ?`, r.ID); err != nil {
		return nil, err
	}
	for i := range items {
		items[i].ReimbursementID = r.ID
		if _, err := tx.Exec(`INSERT INTO expense_items (reimbursement_id, category, amount, description, occurred_date)
			VALUES (?, ?, ?, ?, ?)`,
			items[i].ReimbursementID, items[i].Category, items[i].Amount, items[i].Description, items[i].OccurredDate); err != nil {
			return nil, err
		}
	}

	if err := db.InsertHistory(tx, &model.StatusHistory{
		ReimbursementID: r.ID,
		FromStatus:      model.StatusRejected,
		ToStatus:        model.StatusDraft,
		OperatorID:      r.ApplicantID,
		Reason:          "修改后重新提交",
	}); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return db.GetReimbursement(r.ID)
}
