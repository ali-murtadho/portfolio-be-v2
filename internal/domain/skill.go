package domain

// MinProficiency and MaxProficiency are the inclusive bounds for a Skill's
// proficiency level. The Backend_API accepts proficiency only as an integer in
// this range; values outside it are rejected (Req 7.3, 7.4).
const (
	MinProficiency = 1
	MaxProficiency = 5
)

// SkillCategory groups related Skills (for example backend, frontend, database,
// tools). Categories are presented in display_order (Req 7.1, 7.6).
type SkillCategory struct {
	ID           string `db:"id"            json:"id"`
	Name         string `db:"name"          json:"name"`
	DisplayOrder int    `db:"display_order" json:"displayOrder"`
}

// Skill represents a competency item belonging to a SkillCategory and carrying
// a proficiency level between MinProficiency and MaxProficiency inclusive
// (Req 7.2, 7.3).
type Skill struct {
	ID          string `db:"id"          json:"id"`
	CategoryID  string `db:"category_id" json:"categoryId"`
	Name        string `db:"name"        json:"name"`
	Proficiency int    `db:"proficiency" json:"proficiency"`
}

// IsValidProficiency reports whether p is within the accepted proficiency range
// of 1 through 5 inclusive (Req 7.3, 7.4).
func IsValidProficiency(p int) bool {
	return p >= MinProficiency && p <= MaxProficiency
}
