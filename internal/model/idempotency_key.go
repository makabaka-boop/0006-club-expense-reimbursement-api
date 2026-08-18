package model

// IdempotencyKey remembers a previously completed request so that clients
// can safely retry creating reimbursements without duplicating records.
type IdempotencyKey struct {
	ID           int64  `json:"id"`
	KeyName      string `json:"key_name"`
	ResourceType string `json:"resource_type"`
	ResourceID   int64  `json:"resource_id"`
	ResponseCode int    `json:"response_code"`
	CreatedAt    string `json:"created_at"`
}
