package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/club-expense/reimbursement/internal/model"
)

// CreateReimbursement inserts a reimbursement and its items atomically.
func (db *DB) CreateReimbursement(r *model.Reimbursement, items []model.ExpenseItem) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO reimbursements
		(reimbursement_no, club_id, applicant_id, activity_name, activity_date, status, total_amount, receipt_url, remark, version)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		r.ReimbursementNo, r.ClubID, r.ApplicantID, r.ActivityName, r.ActivityDate,
		r.Status, r.TotalAmount, r.ReceiptURL, r.Remark)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	r.ID = id

	for i := range items {
		items[i].ReimbursementID = id
		res, err := tx.Exec(`INSERT INTO expense_items
			(reimbursement_id, category, amount, description, occurred_date)
			VALUES (?, ?, ?, ?, ?)`,
			items[i].ReimbursementID, items[i].Category, items[i].Amount, items[i].Description, items[i].OccurredDate)
		if err != nil {
			return err
		}
		if itemID, err := res.LastInsertId(); err == nil {
			items[i].ID = itemID
		}
	}
	return tx.Commit()
}

// GenReimbursementNo produces a unique reimbursement number.
func GenReimbursementNo(clubID int64) string {
	return fmt.Sprintf("RMB-%d-%d", clubID, time.Now().UnixNano())
}

// GetReimbursement loads one reimbursement by id.
func (db *DB) GetReimbursement(id int64) (*model.Reimbursement, error) {
	row := db.QueryRow(`SELECT id, reimbursement_no, club_id, applicant_id, activity_name,
		activity_date, status, total_amount, receipt_url, remark, version, created_at, updated_at
		FROM reimbursements WHERE id = ?`, id)
	var r model.Reimbursement
	err := row.Scan(&r.ID, &r.ReimbursementNo, &r.ClubID, &r.ApplicantID, &r.ActivityName,
		&r.ActivityDate, &r.Status, &r.TotalAmount, &r.ReceiptURL, &r.Remark, &r.Version,
		&r.CreatedAt, &r.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

// ListParams carries optional filters for listing reimbursements.
type ListParams struct {
	Page         int
	PageSize     int
	Status       string
	ClubID       int64
	ApplicantID  int64
	ActivityName string
	Remark       string
	DateFrom     string
	DateTo       string
	AmountMin    int64
	AmountMax    int64
}

// ListReimbursements returns reimbursements matching the filters.
func (db *DB) ListReimbursements(p ListParams) ([]model.Reimbursement, int, error) {
	// Reimbursement pages follow the same 1-based contract as other list APIs.
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 || p.PageSize > 100 {
		p.PageSize = 20
	}
	var where []string
	var args []interface{}
	if p.Status != "" {
		where = append(where, "status = ?")
		args = append(args, p.Status)
	}
	if p.ClubID > 0 {
		where = append(where, "club_id = ?")
		args = append(args, p.ClubID)
	}
	if p.ApplicantID > 0 {
		where = append(where, "applicant_id = ?")
		args = append(args, p.ApplicantID)
	}
	if p.ActivityName != "" {
		where = append(where, "activity_name LIKE ?")
		args = append(args, "%"+p.ActivityName+"%")
	}
	if p.Remark != "" {
		where = append(where, "remark LIKE ?")
		args = append(args, "%"+p.Remark+"%")
	}
	if p.AmountMin > 0 {
		where = append(where, "total_amount >= ?")
		args = append(args, p.AmountMin)
	}
	if p.AmountMax > 0 {
		where = append(where, "total_amount <= ?")
		args = append(args, p.AmountMax)
	}
	if p.DateFrom != "" {
		where = append(where, "activity_date >= ?")
		args = append(args, p.DateFrom)
	}
	if p.DateTo != "" {
		where = append(where, "activity_date <= ?")
		args = append(args, p.DateTo)
	}
	cond := ""
	if len(where) > 0 {
		cond = " WHERE " + strings.Join(where, " AND ")
	}

	var total int
	if err := db.QueryRow("SELECT COUNT(1) FROM reimbursements"+cond, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (p.Page - 1) * p.PageSize
	args = append(args, p.PageSize, offset)
	rows, err := db.Query("SELECT id, reimbursement_no, club_id, applicant_id, activity_name, activity_date, status, total_amount, receipt_url, remark, version, created_at, updated_at FROM reimbursements"+cond+" ORDER BY id DESC LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := make([]model.Reimbursement, 0)
	for rows.Next() {
		var r model.Reimbursement
		if err := rows.Scan(&r.ID, &r.ReimbursementNo, &r.ClubID, &r.ApplicantID, &r.ActivityName,
			&r.ActivityDate, &r.Status, &r.TotalAmount, &r.ReceiptURL, &r.Remark, &r.Version,
			&r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, r)
	}
	return list, total, rows.Err()
}
