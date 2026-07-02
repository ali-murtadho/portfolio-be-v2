package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// SkillRepository provides data access for the skill_categories and skills
// tables (Req 7).
type SkillRepository struct {
	*Base
}

// NewSkillRepository constructs a SkillRepository backed by the given pool.
func NewSkillRepository(pool *pgxpool.Pool) *SkillRepository {
	return &SkillRepository{Base: NewBase(pool)}
}

// ---------------------------------------------------------------------------
// Skill categories
// ---------------------------------------------------------------------------

// ListCategories returns all skill categories ordered by display_order ascending
// (Req 7.6).
func (r *SkillRepository) ListCategories(ctx context.Context) ([]domain.SkillCategory, error) {
	const query = `SELECT id, name, display_order FROM skill_categories
		ORDER BY display_order ASC, name ASC`
	return QueryAll[domain.SkillCategory](ctx, r.Pool(), query)
}

// CreateCategory inserts a new skill category and populates its generated ID
// (Req 7.1).
func (r *SkillRepository) CreateCategory(ctx context.Context, c *domain.SkillCategory) error {
	const query = `INSERT INTO skill_categories (id, name, display_order)
		VALUES (gen_random_uuid(), $1, $2)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query, c.Name, c.DisplayOrder)
	return translateError(row.Scan(&c.ID))
}

// UpdateCategory modifies an existing skill category. Returns ErrNotFound when
// no row matches the ID (Req 7.5).
func (r *SkillRepository) UpdateCategory(ctx context.Context, c *domain.SkillCategory) error {
	const query = `UPDATE skill_categories SET name = $1, display_order = $2 WHERE id = $3`
	tag, err := r.Pool().Exec(ctx, query, c.Name, c.DisplayOrder, c.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCategory removes a skill category by ID. The ON DELETE CASCADE on
// skills removes any skills belonging to the category (Req 7.5).
func (r *SkillRepository) DeleteCategory(ctx context.Context, id string) error {
	const query = `DELETE FROM skill_categories WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CategoryExists reports whether a skill category with the given ID exists.
func (r *SkillRepository) CategoryExists(ctx context.Context, id string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM skill_categories WHERE id = $1)`
	var exists bool
	err := r.Pool().QueryRow(ctx, query, id).Scan(&exists)
	return exists, err
}

// ---------------------------------------------------------------------------
// Skills
// ---------------------------------------------------------------------------

// ListSkills returns all skills ordered by name ascending (Req 7.6).
func (r *SkillRepository) ListSkills(ctx context.Context) ([]domain.Skill, error) {
	const query = `SELECT id, category_id, name, proficiency FROM skills
		ORDER BY name ASC`
	return QueryAll[domain.Skill](ctx, r.Pool(), query)
}

// CreateSkill inserts a new skill and populates its generated ID (Req 7.2).
func (r *SkillRepository) CreateSkill(ctx context.Context, s *domain.Skill) error {
	const query = `INSERT INTO skills (id, category_id, name, proficiency)
		VALUES (gen_random_uuid(), $1, $2, $3)
		RETURNING id`
	row := r.Pool().QueryRow(ctx, query, s.CategoryID, s.Name, s.Proficiency)
	return translateError(row.Scan(&s.ID))
}

// UpdateSkill modifies an existing skill. Returns ErrNotFound when no row
// matches the ID (Req 7.5).
func (r *SkillRepository) UpdateSkill(ctx context.Context, s *domain.Skill) error {
	const query = `UPDATE skills SET category_id = $1, name = $2, proficiency = $3 WHERE id = $4`
	tag, err := r.Pool().Exec(ctx, query, s.CategoryID, s.Name, s.Proficiency, s.ID)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteSkill removes a skill by ID (Req 7.5).
func (r *SkillRepository) DeleteSkill(ctx context.Context, id string) error {
	const query = `DELETE FROM skills WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
