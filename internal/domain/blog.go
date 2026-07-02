package domain

import "time"

// Blog publication statuses. Each BlogPost carries exactly one of these values;
// the database mirrors this with a CHECK constraint (Req 11.3).
const (
	BlogStatusDraft     = "draft"
	BlogStatusPublished = "published"
)

// IsValidBlogStatus reports whether s is an accepted blog publication status
// (draft or published). Values outside this set are rejected (Req 11.3).
func IsValidBlogStatus(s string) bool {
	return s == BlogStatusDraft || s == BlogStatusPublished
}

// BlogCategory groups related BlogPosts. Each category carries a unique
// URL-safe slug generated from its name (Req 11.1, 11.6).
type BlogCategory struct {
	ID   string `db:"id"   json:"id"`
	Name string `db:"name" json:"name"`
	Slug string `db:"slug" json:"slug"`
}

// Tag is a label associated with BlogPosts in a many-to-many relationship via
// the post_tags join table (Req 11.1, 11.6).
type Tag struct {
	ID   string `db:"id"   json:"id"`
	Name string `db:"name" json:"name"`
}

// BlogPost represents an article authored by the Admin. Each post carries a
// unique URL-safe slug generated from its title and a publication status of
// either draft or published (Req 11.2, 11.3). The category_id, body, and
// published_at columns are nullable.
type BlogPost struct {
	ID          string     `db:"id"           json:"id"`
	AuthorID    string     `db:"author_id"    json:"authorId"`
	CategoryID  *string    `db:"category_id"  json:"categoryId"`
	Title       string     `db:"title"        json:"title"`
	Slug        string     `db:"slug"         json:"slug"`
	Body        *string    `db:"body"         json:"body"`
	Status      string     `db:"status"       json:"status"`
	PublishedAt *time.Time `db:"published_at" json:"publishedAt"`
}
