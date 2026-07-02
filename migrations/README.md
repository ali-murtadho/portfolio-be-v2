# Migrations

golang-migrate SQL migration files for the Portfolio_System database live here.

Files follow the golang-migrate naming convention:

```
{version}_{description}.up.sql
{version}_{description}.down.sql
```

The schema (users, profile, social_links, projects, project_images,
technologies, project_technologies, skill_categories, skills, experiences,
education, certifications, blog_categories, blog_posts, tags, post_tags,
messages, media_assets) is created in Task 3.

## Running migrations

No standalone `migrate` CLI is required — use the bundled Go runner, which reads
`DATABASE_URL` from the environment (or a local `.env`):

```bash
go run ./cmd/migrate up        # apply all migrations
go run ./cmd/migrate down 1    # roll back the last migration
go run ./cmd/migrate version   # print the current schema version
```

If you do have the `golang-migrate` CLI installed, the equivalent command is:

```bash
migrate -path ./migrations -database "$DATABASE_URL" up
```
