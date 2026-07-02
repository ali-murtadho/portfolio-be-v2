package domain

import "time"

// Message represents a contact submission stored from the public contact form.
// NotifyFailed records whether the best-effort admin email notification could
// not be sent so the persisted Message is retained either way (Req 12.1, 12.5).
type Message struct {
	ID           string    `db:"id"            json:"id"`
	SenderName   string    `db:"sender_name"   json:"senderName"`
	SenderEmail  string    `db:"sender_email"  json:"senderEmail"`
	Body         string    `db:"body"          json:"body"`
	IsRead       bool      `db:"is_read"       json:"isRead"`
	NotifyFailed bool      `db:"notify_failed" json:"notifyFailed"`
	CreatedAt    time.Time `db:"created_at"    json:"createdAt"`
}
