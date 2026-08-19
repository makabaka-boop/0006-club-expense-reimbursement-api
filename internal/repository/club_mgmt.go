package repository

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// CreateClub inserts a new club with the given budget.
func (db *DB) CreateClub(name string, totalBudget int64) (*model.Club, error) {
	res, err := db.Exec(`INSERT INTO clubs (name, total_budget, remaining_budget)
		VALUES (?, ?, ?)`, name, totalBudget, totalBudget)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return db.GetClub(id)
}

// ListClubs returns all clubs ordered by id.
func (db *DB) ListClubs() ([]model.Club, error) {
	rows, err := db.Query(`SELECT id, name, total_budget, remaining_budget, created_at, updated_at
		FROM clubs ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := make([]model.Club, 0)
	for rows.Next() {
		var c model.Club
		if err := rows.Scan(&c.ID, &c.Name, &c.TotalBudget, &c.RemainingBudget, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// GetClubByIDOrName returns a club by id (or name when id <= 0).
func (db *DB) GetClubByIDOrName(id int64, name string) (*model.Club, error) {
	if id > 0 {
		return db.GetClub(id)
	}
	row := db.QueryRow(`SELECT id, name, total_budget, remaining_budget, created_at, updated_at
		FROM clubs WHERE name = ?`, name)
	var c model.Club
	if err := row.Scan(&c.ID, &c.Name, &c.TotalBudget, &c.RemainingBudget, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// BudgetOperation atomically mutates a club budget (recharge or freeze),
// returning the before/after amounts. It also writes a budget log row.
func (db *DB) BudgetOperation(clubID, operatorID int64, changeType string, amount int64, reason string) (*model.BudgetLog, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var before, totalBudget int64
	err = tx.QueryRow(`SELECT remaining_budget, total_budget FROM clubs WHERE id = ? FOR UPDATE`, clubID).
		Scan(&before, &totalBudget)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClubNotFound
		}
		return nil, err
	}

	var after int64
	switch changeType {
	case model.BudgetOpRecharge:
		after = before + amount
		if _, err := tx.Exec(`UPDATE clubs SET remaining_budget = ?, total_budget = total_budget + ?
			WHERE id = ?`, after, amount, clubID); err != nil {
			return nil, err
		}
	case model.BudgetOpFreeze:
		if amount > before {
			err := ErrInsufficientBudget
			return nil, err
		}
		after = before - amount
		if _, err := tx.Exec(`UPDATE clubs SET remaining_budget = ? WHERE id = ?`, after, clubID); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("unknown budget change type")
	}

	if _, err := tx.Exec(`INSERT INTO club_budget_logs
		(club_id, operator_id, change_type, amount, before_amount, after_amount, reason)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		clubID, operatorID, changeType, amount, before, after, reason); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &model.BudgetLog{
		ClubID:       clubID,
		OperatorID:   operatorID,
		ChangeType:   changeType,
		Amount:       amount,
		BeforeAmount: before,
		AfterAmount:  after,
		Reason:       reason,
	}, nil
}

// ListBudgetLogs returns a page of budget logs for a club.
func (db *DB) ListBudgetLogs(clubID int64, page, pageSize int) ([]model.BudgetLog, int, error) {
	var total int
	if err := db.QueryRow(`SELECT COUNT(1) FROM club_budget_logs WHERE club_id = ?`, clubID).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	rows, err := db.Query(`SELECT id, club_id, operator_id, change_type, amount, before_amount, after_amount, reason, created_at
		FROM club_budget_logs WHERE club_id = ? ORDER BY id DESC LIMIT ? OFFSET ?`, clubID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]model.BudgetLog, 0)
	for rows.Next() {
		var b model.BudgetLog
		if err := rows.Scan(&b.ID, &b.ClubID, &b.OperatorID, &b.ChangeType, &b.Amount,
			&b.BeforeAmount, &b.AfterAmount, &b.Reason, &b.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, b)
	}
	return list, total, rows.Err()
}

var ErrClubNotFound = errors.New("club not found")
