package repository

import (
	"database/sql"
	"errors"

	"github.com/club-expense/reimbursement/internal/model"
)

// ErrIdempotencyConflict signals a duplicate idempotency key.
var ErrIdempotencyConflict = errors.New("idempotency key already used")

// GetIdempotencyKey fetches a previously recorded idempotency key, or nil.
func (db *DB) GetIdempotencyKey(key string) (*model.IdempotencyKey, error) {
	row := db.QueryRow(`SELECT id, key_name, resource_type, resource_id, response_code, created_at
		FROM idempotency_keys WHERE key_name = ?`, key)
	var k model.IdempotencyKey
	if err := row.Scan(&k.ID, &k.KeyName, &k.ResourceType, &k.ResourceID, &k.ResponseCode, &k.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &k, nil
}

// InsertIdempotencyKey records a key atomically; returns ErrIdempotencyConflict
// on duplicate.
func (db *DB) InsertIdempotencyKey(tx *sql.Tx, key, resourceType string, resourceID int64) error {
	_, err := tx.Exec(`INSERT INTO idempotency_keys (key_name, resource_type, resource_id, response_code)
		VALUES (?, ?, ?, 0)`, key, resourceType, resourceID)
	return err
}
