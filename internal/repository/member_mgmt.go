package repository

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// CreateMember adds a member to a club, returning the created entity.
func (db *DB) CreateMember(clubID int64, name, studentNo, role string) (*model.Member, error) {
	res, err := db.Exec(`INSERT INTO members (club_id, name, student_no, role)
		VALUES (?, ?, ?, ?)`, clubID, name, studentNo, role)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return db.GetMember(id)
}

// GetMember returns a member by id or nil when absent.
func (db *DB) GetMember(id int64) (*model.Member, error) {
	row := db.QueryRow(`SELECT id, club_id, name, student_no, role, created_at
		FROM members WHERE id = ?`, id)
	var m model.Member
	if err := row.Scan(&m.ID, &m.ClubID, &m.Name, &m.StudentNo, &m.Role, &m.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

// ListMembers returns a page of members for a club, optionally filtered by role.
func (db *DB) ListMembers(clubID int64, role string, page, pageSize int) ([]model.Member, int, error) {
	where := " WHERE club_id = ?"
	args := []interface{}{clubID}
	if role != "" {
		where += " AND role = ?"
		args = append(args, role)
	}
	var total int
	if err := db.QueryRow("SELECT COUNT(1) FROM members"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	args = append(args, pageSize, offset)
	rows, err := db.Query(`SELECT id, club_id, name, student_no, role, created_at
		FROM members`+where+` ORDER BY id LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]model.Member, 0)
	for rows.Next() {
		var m model.Member
		if err := rows.Scan(&m.ID, &m.ClubID, &m.Name, &m.StudentNo, &m.Role, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, m)
	}
	return list, total, rows.Err()
}

// RemoveMember removes a member from a club (soft requirement: no reimbursement
// may reference them as applicant for safety). Returns ErrMemberInUse when the
// member is the applicant of any reimbursement.
func (db *DB) RemoveMember(memberID int64) error {
	var n int
	if err := db.QueryRow(`SELECT COUNT(1) FROM reimbursements WHERE applicant_id = ?`, memberID).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrMemberInUse
	}
	res, err := db.Exec(`DELETE FROM members WHERE id = ?`, memberID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrMemberNotFound
	}
	return nil
}

// MemberExistsByStudentNo checks whether a student_no already exists.
func (db *DB) MemberExistsByStudentNo(clubID int64, studentNo string) (bool, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(1) FROM members WHERE club_id = ? AND student_no = ?`, clubID, studentNo).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

var (
	ErrMemberNotFound = errors.New("member not found")
	ErrMemberInUse    = errors.New("member has reimbursements")
)
