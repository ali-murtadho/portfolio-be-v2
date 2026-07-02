package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// DashboardRepository provides aggregate read access for the admin dashboard
// summary, producing content counts and the most recent Messages (Req 15).
type DashboardRepository struct {
	*Base
}

// NewDashboardRepository constructs a DashboardRepository backed by the pool.
func NewDashboardRepository(pool *pgxpool.Pool) *DashboardRepository {
	return &DashboardRepository{Base: NewBase(pool)}
}

// Counts returns the total counts of each managed content aggregate. The
// blog_posts table always exists per the schema migrations, so its count is
// reported regardless of whether the optional blog feature is enabled
// (Req 15.1).
func (r *DashboardRepository) Counts(ctx context.Context) (domain.DashboardCounts, error) {
	const query = `SELECT
		(SELECT COUNT(*) FROM projects)       AS projects,
		(SELECT COUNT(*) FROM skills)         AS skills,
		(SELECT COUNT(*) FROM experiences)    AS experiences,
		(SELECT COUNT(*) FROM education)      AS education,
		(SELECT COUNT(*) FROM certifications) AS certifications,
		(SELECT COUNT(*) FROM blog_posts)     AS blog_posts,
		(SELECT COUNT(*) FROM messages)       AS messages`

	var c domain.DashboardCounts
	row := r.Pool().QueryRow(ctx, query)
	if err := row.Scan(
		&c.Projects,
		&c.Skills,
		&c.Experiences,
		&c.Education,
		&c.Certifications,
		&c.BlogPosts,
		&c.Messages,
	); err != nil {
		return domain.DashboardCounts{}, translateError(err)
	}
	return c, nil
}

// UnreadMessageCount returns the number of Messages whose read state is false
// (Req 15.2).
func (r *DashboardRepository) UnreadMessageCount(ctx context.Context) (int64, error) {
	const query = `SELECT COUNT(*) FROM messages WHERE is_read = false`

	var count int64
	row := r.Pool().QueryRow(ctx, query)
	if err := row.Scan(&count); err != nil {
		return 0, translateError(err)
	}
	return count, nil
}

// RecentMessages returns the 5 most recent Messages ordered by created_at
// descending, or all of them when fewer than 5 exist (Req 15.3).
func (r *DashboardRepository) RecentMessages(ctx context.Context) ([]domain.Message, error) {
	const query = `SELECT id, sender_name, sender_email, body, is_read, notify_failed, created_at
		FROM messages ORDER BY created_at DESC LIMIT 5`
	return QueryAll[domain.Message](ctx, r.Pool(), query)
}
