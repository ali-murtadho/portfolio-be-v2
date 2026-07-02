package domain

import "time"

// User represents an authenticated admin of the Portfolio_System. The users
// table stores credentials for login; the password is always held as a bcrypt
// hash (Req 2.3).
type User struct {
	ID           string    `db:"id"`
	Email        string    `db:"email"`
	PasswordHash string    `db:"password_hash"`
	CreatedAt    time.Time `db:"created_at"`
}
