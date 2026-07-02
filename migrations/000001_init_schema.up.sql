-- Portfolio_System initial schema.
-- All primary keys are UUIDs (gen_random_uuid()); all timestamps are timestamptz.

-- gen_random_uuid() is built in on PostgreSQL 13+, but pgcrypto guarantees its
-- availability defensively across configurations.
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- ---------------------------------------------------------------------------
-- Independent tables (no outgoing FK dependencies)
-- ---------------------------------------------------------------------------

CREATE TABLE users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE media_assets (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    reference    text NOT NULL UNIQUE,
    content_type text NOT NULL,
    size_bytes   bigint NOT NULL,
    storage_path text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE technologies (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE
);

CREATE TABLE tags (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL UNIQUE
);

CREATE TABLE skill_categories (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text NOT NULL,
    display_order int NOT NULL DEFAULT 0
);

CREATE TABLE blog_categories (
    id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    slug text NOT NULL UNIQUE
);

CREATE TABLE experiences (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    role         text NOT NULL,
    organization text NOT NULL,
    start_date   date NOT NULL,
    end_date     date,
    CONSTRAINT experiences_date_range_chk
        CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE TABLE education (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    institution   text NOT NULL,
    qualification text NOT NULL,
    start_date    date NOT NULL,
    end_date      date,
    CONSTRAINT education_date_range_chk
        CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE TABLE certifications (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name           text NOT NULL,
    issuer         text NOT NULL,
    issue_date     date NOT NULL,
    credential_url text
);

CREATE TABLE messages (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    sender_name   text NOT NULL,
    sender_email  text NOT NULL,
    body          text NOT NULL,
    is_read       boolean NOT NULL DEFAULT false,
    notify_failed boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- Dependent tables (single-level FK dependencies)
-- ---------------------------------------------------------------------------

CREATE TABLE profile (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name      text NOT NULL,
    headline       text,
    bio            text,
    photo_asset_id uuid REFERENCES media_assets(id),
    cv_asset_id    uuid REFERENCES media_assets(id),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE social_links (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    profile_id    uuid NOT NULL REFERENCES profile(id) ON DELETE CASCADE,
    label         text NOT NULL,
    url           text NOT NULL,
    display_order int NOT NULL DEFAULT 0
);

CREATE TABLE projects (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title       text NOT NULL,
    slug        text NOT NULL UNIQUE,
    description text,
    demo_url    text,
    repo_url    text,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE skills (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id uuid NOT NULL REFERENCES skill_categories(id) ON DELETE CASCADE,
    name        text NOT NULL,
    proficiency int NOT NULL,
    CONSTRAINT skills_proficiency_chk CHECK (proficiency BETWEEN 1 AND 5)
);

CREATE TABLE blog_posts (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id    uuid NOT NULL REFERENCES users(id),
    category_id  uuid REFERENCES blog_categories(id),
    title        text NOT NULL,
    slug         text NOT NULL UNIQUE,
    body         text,
    status       text NOT NULL,
    published_at timestamptz,
    CONSTRAINT blog_posts_status_chk CHECK (status IN ('draft', 'published'))
);

-- ---------------------------------------------------------------------------
-- Child / join tables
-- ---------------------------------------------------------------------------

CREATE TABLE project_images (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id    uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    asset_id      uuid NOT NULL REFERENCES media_assets(id),
    display_order int NOT NULL DEFAULT 0
);

CREATE TABLE project_technologies (
    project_id    uuid NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    technology_id uuid NOT NULL REFERENCES technologies(id) ON DELETE CASCADE,
    PRIMARY KEY (project_id, technology_id)
);

CREATE TABLE post_tags (
    post_id uuid NOT NULL REFERENCES blog_posts(id) ON DELETE CASCADE,
    tag_id  uuid NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);
