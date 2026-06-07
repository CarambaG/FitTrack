package model

type AuditRecord struct {
	ID       int64  `json:"id"`
	UserID   int64  `json:"user_id"`
	Action   string `json:"action"`
	Resource string `json:"resource"`
	Metadata string `json:"metadata"`
}
