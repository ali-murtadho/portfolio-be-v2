package domain

import "time"

// Experience represents a work-history entry with role, organization, and a
// date range. A nil EndDate denotes an open-ended (current) position (Req 8.1,
// 8.3).
type Experience struct {
	ID           string     `db:"id"           json:"id"`
	Role         string     `db:"role"         json:"role"`
	Organization string     `db:"organization" json:"organization"`
	StartDate    time.Time  `db:"start_date"   json:"startDate"`
	EndDate      *time.Time `db:"end_date"     json:"endDate"`
}

// IsCurrent reports whether the experience is open-ended (has no end date) and
// should therefore be represented as current in public responses (Req 8.3).
func (e Experience) IsCurrent() bool {
	return e.EndDate == nil
}

// Education represents an academic-history entry with institution,
// qualification, and a date range. A nil EndDate denotes an in-progress program
// (Req 9.1).
type Education struct {
	ID            string     `db:"id"            json:"id"`
	Institution   string     `db:"institution"   json:"institution"`
	Qualification string     `db:"qualification" json:"qualification"`
	StartDate     time.Time  `db:"start_date"    json:"startDate"`
	EndDate       *time.Time `db:"end_date"      json:"endDate"`
}

// Certification represents a professional certification with an issuing
// organization, issue date, and an optional credential URL (Req 10.1).
type Certification struct {
	ID            string    `db:"id"             json:"id"`
	Name          string    `db:"name"           json:"name"`
	Issuer        string    `db:"issuer"         json:"issuer"`
	IssueDate     time.Time `db:"issue_date"     json:"issueDate"`
	CredentialURL *string   `db:"credential_url" json:"credentialUrl"`
}
