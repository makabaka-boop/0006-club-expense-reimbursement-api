package repository

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// CreateCategory inserts a per-club expense category.
func (db *DB) CreateCategory(clubID int64, name, code string, limit int64) (*model.ExpenseCategory, error) {
	res, err := db.Exec(`INSERT INTO expense_categories (club_id, name, code, limit_amount, active)
		VALUES (?, ?, ?, ?, 1)`, clubID, name, code, limit)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return db.GetCategory(id)
}

// GetCategory returns a category by id or nil.
func (db *DB) GetCategory(id int64) (*model.ExpenseCategory, error) {
	row := db.QueryRow(`SELECT id, club_id, name, code, limit_amount, active, created_at, updated_at
		FROM expense_categories WHERE id = ?`, id)
	var c model.ExpenseCategory
	var active int
	if err := row.Scan(&c.ID, &c.ClubID, &c.Name, &c.Code, &c.LimitAmount, &active, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	c.Active = active == 1
	return &c, nil
}

// GetCategoryByCode looks up an active category by club id and code.
func (db *DB) GetCategoryByCode(clubID int64, code string) (*model.ExpenseCategory, error) {
	row := db.QueryRow(`SELECT id, club_id, name, code, limit_amount, active, created_at, updated_at
		FROM expense_categories WHERE club_id = ? AND code = ?`, clubID, code)
	var c model.ExpenseCategory
	var active int
	if err := row.Scan(&c.ID, &c.ClubID, &c.Name, &c.Code, &c.LimitAmount, &active, &c.CreatedAt, &c.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	c.Active = active == 1
	return &c, nil
}

// ListCategories returns a page of categories for a club.
func (db *DB) ListCategories(clubID int64, page, pageSize int) ([]model.ExpenseCategory, int, error) {
	var total int
	if err := db.QueryRow(`SELECT COUNT(1) FROM expense_categories WHERE club_id = ?`, clubID).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	rows, err := db.Query(`SELECT id, club_id, name, code, limit_amount, active, created_at, updated_at
		FROM expense_categories WHERE club_id = ? ORDER BY id LIMIT ? OFFSET ?`, clubID, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]model.ExpenseCategory, 0)
	for rows.Next() {
		var c model.ExpenseCategory
		var active int
		if err := rows.Scan(&c.ID, &c.ClubID, &c.Name, &c.Code, &c.LimitAmount, &active, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, err
		}
		c.Active = active == 1
		list = append(list, c)
	}
	return list, total, rows.Err()
}

// UpdateCategory updates name, limit and active flag.
func (db *DB) UpdateCategory(id int64, name string, limit int64, active bool) (*model.ExpenseCategory, error) {
	activeInt := 0
	if active {
		activeInt = 1
	}
	res, err := db.Exec(`UPDATE expense_categories SET name = ?, limit_amount = ?, active = ?
		WHERE id = ?`, name, limit, activeInt, id)
	if err != nil {
		return nil, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrCategoryNotFound
	}
	return db.GetCategory(id)
}

var ErrCategoryNotFound = errors.New("category not found")
