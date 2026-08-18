package repository

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// GetClub returns a club by id, or sql.ErrNoRows when absent.
func (db *DB) GetClub(id int64) (*model.Club, error) {
	row := db.QueryRow(`SELECT id, name, total_budget, remaining_budget, created_at, updated_at
		FROM clubs WHERE id = ?`, id)
	var c model.Club
	if err := row.Scan(&c.ID, &c.Name, &c.TotalBudget, &c.RemainingBudget, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	return &c, nil
}

// RemainingBudget returns the club's remaining budget, or an error if absent.
func (db *DB) RemainingBudget(clubID int64) (int64, error) {
	var b int64
	err := db.QueryRow(`SELECT remaining_budget FROM clubs WHERE id = ?`, clubID).Scan(&b)
	if err != nil {
		return 0, err
	}
	return b, nil
}

// IsMemberOf checks membership of a member within a club.
func (db *DB) IsMemberOf(clubID, memberID int64) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(1) FROM members WHERE id = ? AND club_id = ?`, memberID, clubID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// MemberRole returns the role of a member, or "" when absent.
func (db *DB) MemberRole(memberID int64) (string, error) {
	var role string
	err := db.QueryRow(`SELECT role FROM members WHERE id = ?`, memberID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return role, nil
}
