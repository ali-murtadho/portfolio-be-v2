-- Reverse of 000001_init_schema.up.sql.
-- Drop tables in reverse dependency order: join/child tables first, then
-- dependent tables, then independent tables, then the extension.

DROP TABLE IF EXISTS post_tags;
DROP TABLE IF EXISTS project_technologies;
DROP TABLE IF EXISTS project_images;

DROP TABLE IF EXISTS blog_posts;
DROP TABLE IF EXISTS skills;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS social_links;
DROP TABLE IF EXISTS profile;

DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS certifications;
DROP TABLE IF EXISTS education;
DROP TABLE IF EXISTS experiences;
DROP TABLE IF EXISTS blog_categories;
DROP TABLE IF EXISTS skill_categories;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS technologies;
DROP TABLE IF EXISTS media_assets;
DROP TABLE IF EXISTS users;

DROP EXTENSION IF EXISTS pgcrypto;
