package domain

// Technology represents a named tech tag (language, framework, tool) that can
// be associated with Projects in a many-to-many relationship (Req 6).
type Technology struct {
	ID   string `db:"id"   json:"id"`
	Name string `db:"name" json:"name"`
}
