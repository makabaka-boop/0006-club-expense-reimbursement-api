package repository

import (
	"database/sql"

	"github.com/club-expense/reimbursement/internal/model"
)

// InsertAuditEvent appends an immutable audit event inside a transaction.
func (db *DB) InsertAuditEvent(tx *sql.Tx, e *model.AuditEvent) error {
	_, err := tx.Exec(`INSERT INTO audit_events (reimbursement_id, club_id, actor_id, action, entity_type, entity_id, detail)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ReimbursementID, e.ClubID, e.ActorID, e.Action, e.EntityType, e.EntityID, e.Detail)
	return err
}

// InsertAuditEventStandalone appends an audit event without a surrounding
// transaction (used for operations that don't already run inside one).
func (db *DB) InsertAuditEventStandalone(e *model.AuditEvent) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := db.InsertAuditEvent(tx, e); err != nil {
		return err
	}
	return tx.Commit()
}

// ListAuditEvents returns a page of audit events, optionally filtered by club.
func (db *DB) ListAuditEvents(clubID int64, page, pageSize int) ([]model.AuditEvent, int, error) {
	where := ""
	args := []interface{}{}
	if clubID > 0 {
		where = " WHERE club_id = ?"
		args = append(args, clubID)
	}
	var total int
	if err := db.QueryRow("SELECT COUNT(1) FROM audit_events"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * pageSize
	args = append(args, pageSize, offset)
	rows, err := db.Query(`SELECT id, reimbursement_id, club_id, actor_id, action, entity_type, entity_id, detail, created_at
		FROM audit_events`+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	list := make([]model.AuditEvent, 0)
	for rows.Next() {
		var e model.AuditEvent
		if err := rows.Scan(&e.ID, &e.ReimbursementID, &e.ClubID, &e.ActorID, &e.Action,
			&e.EntityType, &e.EntityID, &e.Detail, &e.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, e)
	}
	return list, total, rows.Err()
}
