# Database Schema

Dokumentasi skema PostgreSQL untuk `portfolio-api`. Skema dibuat lewat migrasi
`golang-migrate` di `./migrations`. Lihat [README.md](./README.md) untuk cara
menjalankan migrasi.

## Konvensi Umum

- **Engine**: PostgreSQL 15+ (ekstensi `pgcrypto` diaktifkan untuk
  `gen_random_uuid()`).
- **Primary key**: semua tabel memakai `uuid` dengan default `gen_random_uuid()`,
  kecuali tabel join yang memakai composite PK.
- **Timestamp**: kolom waktu memakai `timestamptz` (`created_at`/`updated_at`/
  `published_at`); kolom tanggal-saja memakai `date`.
- **Cascade**: tabel anak dan join memakai `ON DELETE CASCADE` agar penghapusan
  induk otomatis membersihkan baris terkait.

## Entity-Relationship Diagram

```mermaid
erDiagram
    users ||--o{ blog_posts : authors
    media_assets ||--o| profile : "photo / cv"
    profile ||--o{ social_links : has
    projects ||--o{ project_images : has
    media_assets ||--o{ project_images : references
    projects ||--o{ project_technologies : has
    technologies ||--o{ project_technologies : tagged_in
    skill_categories ||--o{ skills : groups
    blog_categories ||--o{ blog_posts : groups
    blog_posts ||--o{ post_tags : has
    tags ||--o{ post_tags : applied_to
```

## Ringkasan Tabel

| Tabel | Tujuan |
|-------|--------|
| `users` | Akun admin (kredensial login) |
| `media_assets` | Berkas terupload (foto, CV, gambar proyek) |
| `profile` | Profil tunggal pemilik portofolio |
| `social_links` | Tautan sosial yang tampil di profil publik |
| `projects` | Item proyek portofolio |
| `project_images` | Asosiasi gambar ke proyek |
| `technologies` | Tag teknologi |
| `project_technologies` | Join proyek ↔ teknologi |
| `skill_categories` | Pengelompokan skill |
| `skills` | Skill dengan level kemahiran 1–5 |
| `experiences` | Riwayat pengalaman kerja |
| `education` | Riwayat pendidikan |
| `certifications` | Sertifikasi profesional |
| `blog_categories` | Kategori artikel blog |
| `blog_posts` | Artikel blog (draft/published) |
| `tags` | Tag artikel blog |
| `post_tags` | Join artikel ↔ tag |
| `messages` | Pesan dari form kontak publik |

---

## Detail Tabel

### users

Akun admin yang dapat login dan mengelola konten.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK, default `gen_random_uuid()` |
| `email` | text | NOT NULL, UNIQUE |
| `password_hash` | text | NOT NULL (bcrypt) |
| `created_at` | timestamptz | NOT NULL, default `now()` |

### media_assets

Metadata berkas terupload; berkas fisik tersimpan di filesystem
(`MEDIA_STORAGE_PATH`), `reference` adalah handle publik di `/media/{ref}`.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `reference` | text | NOT NULL, UNIQUE |
| `content_type` | text | NOT NULL |
| `size_bytes` | bigint | NOT NULL |
| `storage_path` | text | NOT NULL |
| `created_at` | timestamptz | NOT NULL, default `now()` |

### profile

Profil pemilik. Secara konvensi hanya satu baris (di-enforce di aplikasi memakai
ID tetap `00000000-0000-0000-0000-000000000001`).

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `full_name` | text | NOT NULL |
| `headline` | text | nullable |
| `bio` | text | nullable |
| `photo_asset_id` | uuid | FK → `media_assets(id)`, nullable |
| `cv_asset_id` | uuid | FK → `media_assets(id)`, nullable |
| `updated_at` | timestamptz | NOT NULL, default `now()` |

### social_links

Tautan sosial milik profil, ditampilkan berdasarkan `display_order`.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `profile_id` | uuid | FK → `profile(id)` ON DELETE CASCADE, NOT NULL |
| `label` | text | NOT NULL |
| `url` | text | NOT NULL (http/https, divalidasi aplikasi) |
| `display_order` | int | NOT NULL, default 0 |

### projects

Item proyek portofolio. `slug` unik di-generate dari judul.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `title` | text | NOT NULL |
| `slug` | text | NOT NULL, UNIQUE |
| `description` | text | nullable |
| `demo_url` | text | nullable |
| `repo_url` | text | nullable |
| `created_at` | timestamptz | NOT NULL, default `now()` |

### project_images

Menghubungkan proyek dengan gambar (media asset) beserta urutan tampilan.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `project_id` | uuid | FK → `projects(id)` ON DELETE CASCADE, NOT NULL |
| `asset_id` | uuid | FK → `media_assets(id)`, NOT NULL |
| `display_order` | int | NOT NULL, default 0 |

### technologies

Tag teknologi yang dapat dilekatkan ke proyek.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `name` | text | NOT NULL, UNIQUE |

### project_technologies

Tabel join many-to-many proyek ↔ teknologi.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `project_id` | uuid | FK → `projects(id)` ON DELETE CASCADE |
| `technology_id` | uuid | FK → `technologies(id)` ON DELETE CASCADE |
| | | PK `(project_id, technology_id)` |

### skill_categories

Pengelompokan skill (mis. Backend, Frontend).

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `name` | text | NOT NULL |
| `display_order` | int | NOT NULL, default 0 |

### skills

Skill individual dengan level kemahiran terbatas 1–5.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `category_id` | uuid | FK → `skill_categories(id)` ON DELETE CASCADE, NOT NULL |
| `name` | text | NOT NULL |
| `proficiency` | int | NOT NULL, CHECK `BETWEEN 1 AND 5` |

### experiences

Riwayat kerja. `end_date` NULL menandakan posisi saat ini.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `role` | text | NOT NULL |
| `organization` | text | NOT NULL |
| `start_date` | date | NOT NULL |
| `end_date` | date | nullable, CHECK `end_date IS NULL OR end_date >= start_date` |

### education

Riwayat pendidikan. `end_date` NULL menandakan masih berjalan.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `institution` | text | NOT NULL |
| `qualification` | text | NOT NULL |
| `start_date` | date | NOT NULL |
| `end_date` | date | nullable, CHECK `end_date IS NULL OR end_date >= start_date` |

### certifications

Sertifikasi profesional.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `name` | text | NOT NULL |
| `issuer` | text | NOT NULL |
| `issue_date` | date | NOT NULL |
| `credential_url` | text | nullable (http/https, divalidasi aplikasi) |

### blog_categories

Kategori artikel blog dengan slug unik.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `name` | text | NOT NULL |
| `slug` | text | NOT NULL, UNIQUE |

### blog_posts

Artikel blog. `status` dibatasi `draft`/`published`; `published_at` diisi saat
dipublikasikan.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `author_id` | uuid | FK → `users(id)`, NOT NULL |
| `category_id` | uuid | FK → `blog_categories(id)`, nullable |
| `title` | text | NOT NULL |
| `slug` | text | NOT NULL, UNIQUE |
| `body` | text | nullable |
| `status` | text | NOT NULL, CHECK `IN ('draft','published')` |
| `published_at` | timestamptz | nullable |

### tags

Tag artikel blog.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `name` | text | NOT NULL, UNIQUE |

### post_tags

Tabel join many-to-many artikel ↔ tag.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `post_id` | uuid | FK → `blog_posts(id)` ON DELETE CASCADE |
| `tag_id` | uuid | FK → `tags(id)` ON DELETE CASCADE |
| | | PK `(post_id, tag_id)` |

### messages

Pesan dari form kontak publik. `notify_failed` menandai notifikasi email gagal.

| Kolom | Tipe | Constraint |
|-------|------|-----------|
| `id` | uuid | PK |
| `sender_name` | text | NOT NULL |
| `sender_email` | text | NOT NULL |
| `body` | text | NOT NULL |
| `is_read` | boolean | NOT NULL, default `false` |
| `notify_failed` | boolean | NOT NULL, default `false` |
| `created_at` | timestamptz | NOT NULL, default `now()` |

---

## Constraint Penting

- `users.email`, `technologies.name`, `tags.name`, `projects.slug`,
  `blog_posts.slug`, `blog_categories.slug`, `media_assets.reference` — semua
  **UNIQUE**.
- `skills.proficiency` — **CHECK** `BETWEEN 1 AND 5`.
- `experiences`/`education` — **CHECK** `end_date IS NULL OR end_date >= start_date`.
- `blog_posts.status` — **CHECK** `IN ('draft','published')`.
- Tabel join (`project_technologies`, `post_tags`) memakai composite PK +
  `ON DELETE CASCADE` di kedua sisi.

## Menjalankan Migrasi

Tanpa perlu memasang CLI `migrate`, gunakan runner Go bawaan (membaca
`DATABASE_URL` dari environment atau file `.env`):

```bash
# Terapkan semua migrasi
go run ./cmd/migrate up

# Rollback migrasi terakhir
go run ./cmd/migrate down 1
```

Bila database belum ada, buat dulu (tanpa `psql`):

```bash
go run ./cmd/createdb
```

Alternatif memakai CLI `golang-migrate` bila terpasang:

```bash
migrate -path ./migrations -database "$DATABASE_URL" up
migrate -path ./migrations -database "$DATABASE_URL" down 1
```

File migrasi mengikuti konvensi `golang-migrate`:

```
000001_init_schema.up.sql    # membuat seluruh skema
000001_init_schema.down.sql  # menghapus seluruh skema
```
