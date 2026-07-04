# API Usage Guide

Panduan praktis untuk menghit setiap endpoint `portfolio-api` lengkap dengan
contoh request `curl`, body, dan respons. Lihat [README.md](./README.md) untuk
arsitektur dan konfigurasi.

## Konvensi

- **Base URL**: `http://localhost:8080/api/v1` (sesuaikan dengan deployment).
- **Format**: semua request dan respons berbentuk JSON, kecuali upload media
  (`multipart/form-data`) dan retrieval media (binary).
- **Autentikasi admin**: endpoint `/admin/*` dan `/auth/refresh` butuh header
  `Authorization: Bearer <token>`.
- **Tanggal**: field tanggal memakai format `YYYY-MM-DD`.

### Response Envelope (Standar Terbaru)

Semua respons API menggunakan envelope yang konsisten:

**Sukses (2xx):**

```json
{
  "status": "success",
  "code": "OK",
  "data": { /* resource data */ },
  "message": "Request processed successfully",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

Untuk respons `201 Created`, `code` menjadi `"CREATED"` dan `message` menjadi `"Resource created successfully"`.

**Error (4xx, 5xx):**

```json
{
  "status": "error",
  "code": "VALIDATION_ERROR",
  "data": null,
  "message": "field_name is required",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

Error codes:
- `VALIDATION_ERROR` → 400
- `UNAUTHORIZED` → 401
- `NOT_FOUND` → 404
- `CONFLICT` → 409
- `UNSUPPORTED_MEDIA_TYPE` → 415
- `PAYLOAD_TOO_LARGE` → 413
- `RATE_LIMITED` → 429
- `INTERNAL` → 500 (pesan disembunyikan untuk keamanan)

### Debugging Error: Menggunakan CorrelationId

Untuk **INTERNAL (500) errors**, pesan disengaja disembunyikan dari client demi keamanan:

```json
{
  "status": "error",
  "code": "INTERNAL",
  "data": null,
  "message": "an internal error occurred",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

Untuk mengetahui penyebab error sebenarnya, gunakan **`correlationId`** untuk mencari di **server logs**:

```bash
# Cari error di log dengan correlation ID
grep "correlationId=550e8400-e29b-41d4-a716-446655440000" /var/log/app.log

# Output log akan seperti:
# [INTERNAL_ERROR] correlationId=550e8400-e29b-41d4-a716-446655440000 error=database connection failed
```

**Setiap 500 error otomatis dicatat ke stderr** dengan format:
```
[INTERNAL_ERROR] correlationId=<UUID> error=<penyebab sebenarnya>
```

Jadi workflow debugging:
1. ✅ Client menerima response dengan `correlationId`
2. ✅ Cari `correlationId` di server logs
3. ✅ Temukan error sebenarnya dan perbaiki

Untuk kenyamanan, set variabel shell:

```bash
BASE=http://localhost:8080/api/v1
```

> **Dokumentasi interaktif (Swagger):** buka `http://localhost:8080/api/v1/docs`
> di browser untuk menjelajah dan mencoba endpoint langsung. Spesifikasi OpenAPI
> mentah tersedia di `http://localhost:8080/api/v1/docs/openapi.yaml`.

---

## Health

```bash
curl "$BASE/health"
```

```json
{
  "status": "success",
  "code": "OK",
  "data": null,
  "message": "Request processed successfully",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

## Autentikasi

### Login

```bash
curl -X POST "$BASE/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"secret"}'
```

Respons `200`:

```json
{
  "status": "success",
  "code": "OK",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsIn..."
  },
  "message": "Request processed successfully",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

Kredensial salah → `401` dengan error envelope:

```json
{
  "status": "error",
  "code": "UNAUTHORIZED",
  "data": null,
  "message": "invalid credentials",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

Simpan token untuk request berikutnya:

```bash
TOKEN="eyJhbGciOiJIUzI1NiIsIn..."
```

### Refresh token

```bash
curl -X POST "$BASE/auth/refresh" \
  -H "Authorization: Bearer $TOKEN"
```

Respons `200`:

```json
{
  "status": "success",
  "code": "OK",
  "data": {
    "token": "<token baru>"
  },
  "message": "Request processed successfully",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

---

## Profile

### Ambil profil publik

```bash
curl "$BASE/profile"
```

Respons `200`:

```json
{
  "status": "success",
  "code": "OK",
  "data": {
    "id": "00000000-0000-0000-0000-000000000001",
    "fullName": "Jane Doe",
    "headline": "System Analyst",
    "bio": "...",
    "photoAssetId": "a1b2...",
    "cvAssetId": "c3d4...",
    "socialLinks": [
      { "id": "...", "label": "GitHub", "url": "https://github.com/janedoe", "displayOrder": 0 }
    ]
  },
  "message": "Request processed successfully",
  "timestamp": "2024-01-01T12:00:00Z",
  "correlationId": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Update profil (admin)

```bash
curl -X PUT "$BASE/admin/profile" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "fullName": "Jane Doe",
    "headline": "System Analyst",
    "bio": "Membangun sistem yang andal.",
    "photoAssetId": null,
    "cvAssetId": null
  }'
```

## User creation

### Buat akun user (publik)

Endpoint ini menerima `email` dan `password` plaintext, akan menyimpan `password` sebagai
bcrypt hash. Perhatian: pada implementasi saat ini route ini bersifat publik dan tidak
memerlukan header `Authorization`.

```bash
curl -X POST "$BASE/users" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"SandiAnda123!"}'
```

Respons `201`:

```json
{ "id": "00000000-0000-0000-0000-000000000002", "email": "admin@example.com" }
```

Jika alamat email sudah terdaftar akan merespons `409` (Conflict).


`fullName` wajib; bila kosong → `400`.

---

## Social Links (admin)

### Buat

```bash
curl -X POST "$BASE/admin/social-links" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"label":"LinkedIn","url":"https://linkedin.com/in/janedoe","displayOrder":1}'
```

Respons `201`. URL harus berskema `http`/`https`, kalau tidak → `400`.

### Update

```bash
curl -X PUT "$BASE/admin/social-links/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"label":"LinkedIn","url":"https://linkedin.com/in/jane","displayOrder":2}'
```

### Hapus

```bash
curl -X DELETE "$BASE/admin/social-links/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Technologies

### List (publik)

```bash
curl "$BASE/technologies"
```

### Buat (admin)

```bash
curl -X POST "$BASE/admin/technologies" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Go"}'
```

Respons `201`. Nama duplikat → `409`.

### Hapus (admin)

```bash
curl -X DELETE "$BASE/admin/technologies/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

Menghapus teknologi otomatis melepas asosiasinya dari proyek.

---

## Projects

### List (publik)

```bash
curl "$BASE/projects"
```

Filter berdasarkan teknologi:

```bash
curl "$BASE/projects?technology=<technology-id>"
```

### Detail berdasarkan slug (publik)

```bash
curl "$BASE/projects/my-project"
```

Tidak ditemukan → `404`.

### Buat (admin)

```bash
curl -X POST "$BASE/admin/projects" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Portfolio System",
    "description": "API + web portfolio.",
    "demoUrl": "https://demo.example.com",
    "repoUrl": "https://github.com/janedoe/portfolio",
    "technologyIds": ["<tech-id-1>", "<tech-id-2>"],
    "images": [
      { "assetId": "<media-ref>", "displayOrder": 0 }
    ]
  }'
```

Respons `201`. Slug di-generate otomatis dari judul (dengan suffix numerik bila
bentrok). `title` wajib; `demoUrl`/`repoUrl` bila diisi harus http/https.

### Update (admin)

```bash
curl -X PUT "$BASE/admin/projects/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Portfolio System v2",
    "description": "Updated.",
    "demoUrl": null,
    "repoUrl": null,
    "technologyIds": ["<tech-id-1>"],
    "images": []
  }'
```

Set teknologi & gambar yang dikirim akan menggantikan asosiasi lama.

### Hapus (admin)

```bash
curl -X DELETE "$BASE/admin/projects/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Skills & Skill Categories

### List dikelompokkan per kategori (publik)

```bash
curl "$BASE/skills"
```

### Buat kategori (admin)

```bash
curl -X POST "$BASE/admin/skill-categories" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Backend","displayOrder":0}'
```

### Update / Hapus kategori (admin)

```bash
curl -X PUT "$BASE/admin/skill-categories/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Backend","displayOrder":1}'

curl -X DELETE "$BASE/admin/skill-categories/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

### Buat skill (admin)

```bash
curl -X POST "$BASE/admin/skills" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"categoryId":"<category-id>","name":"Go","proficiency":5}'
```

`proficiency` harus bilangan bulat 1–5, di luar itu → `400`.

### Update / Hapus skill (admin)

```bash
curl -X PUT "$BASE/admin/skills/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"categoryId":"<category-id>","name":"Golang","proficiency":4}'

curl -X DELETE "$BASE/admin/skills/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Experience

### List (publik, urut tanggal mulai desc)

```bash
curl "$BASE/experience"
```

Entri tanpa `endDate` ditandai `"current": true`.

### Buat (admin)

```bash
curl -X POST "$BASE/admin/experience" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "role": "System Analyst",
    "organization": "Acme Corp",
    "startDate": "2022-01-01",
    "endDate": ""
  }'
```

`endDate` kosong = posisi saat ini. Jika `endDate` < `startDate` → `400`.

### Update / Hapus (admin)

```bash
curl -X PUT "$BASE/admin/experience/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"role":"Senior Analyst","organization":"Acme Corp","startDate":"2022-01-01","endDate":"2024-06-30"}'

curl -X DELETE "$BASE/admin/experience/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Education

### List (publik, urut tanggal mulai desc)

```bash
curl "$BASE/education"
```

### Buat / Update / Hapus (admin)

```bash
curl -X POST "$BASE/admin/education" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "institution": "State University",
    "qualification": "B.Sc. Computer Science",
    "startDate": "2016-08-01",
    "endDate": "2020-07-01"
  }'

curl -X PUT "$BASE/admin/education/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"institution":"State University","qualification":"B.Sc. CS","startDate":"2016-08-01","endDate":"2020-07-01"}'

curl -X DELETE "$BASE/admin/education/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Certifications

### List (publik, urut tanggal terbit desc)

```bash
curl "$BASE/certifications"
```

### Buat / Update / Hapus (admin)

```bash
curl -X POST "$BASE/admin/certifications" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "AWS Solutions Architect",
    "issuer": "Amazon Web Services",
    "issueDate": "2023-05-10",
    "credentialUrl": "https://verify.example.com/abc"
  }'

curl -X PUT "$BASE/admin/certifications/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"AWS SA Pro","issuer":"AWS","issueDate":"2023-05-10","credentialUrl":""}'

curl -X DELETE "$BASE/admin/certifications/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

`credentialUrl` opsional; bila diisi harus http/https.

---

## Contact

### Submit pesan (publik, rate-limited)

```bash
curl -X POST "$BASE/contact" \
  -H "Content-Type: application/json" \
  -d '{
    "senderName": "John Visitor",
    "senderEmail": "john@example.com",
    "body": "Halo, saya tertarik bekerja sama."
  }'
```

Respons `201`. Email tidak valid atau body kosong → `400`. Lebih dari 5 submit
per IP dalam 60 detik → `429`.

---

## Messages (admin)

### List (urut dibuat desc)

```bash
curl "$BASE/admin/messages" \
  -H "Authorization: Bearer $TOKEN"
```

### Tandai sudah dibaca

```bash
curl -X PATCH "$BASE/admin/messages/<id>/read" \
  -H "Authorization: Bearer $TOKEN"
```

### Hapus

```bash
curl -X DELETE "$BASE/admin/messages/<id>" \
  -H "Authorization: Bearer $TOKEN"
```

---

## Media

### Upload (admin, multipart)

```bash
# field=image menerima JPEG/PNG/WebP; field=cv menerima PDF. Default: image.
curl -X POST "$BASE/admin/media" \
  -H "Authorization: Bearer $TOKEN" \
  -F "field=image" \
  -F "file=@./photo.png"
```

Respons `201`:

```json
{
  "reference": "9f8e7d...",
  "url": "http://localhost:8080/api/v1/media/9f8e7d...",
  "contentType": "image/png",
  "sizeBytes": 20480
}
```

Tipe konten tidak sesuai → `415`; ukuran melebihi 10 MB → `413`.

### Ambil file (publik)

```bash
curl "$BASE/media/<reference>" --output downloaded.png
```

Mengembalikan konten file dengan `Content-Type` aslinya. Reference tidak dikenal
→ `404`.

---

## Blog (opsional, butuh `BLOG_ENABLED=true`)

### Publik

```bash
curl "$BASE/blog"                       # daftar post published
curl "$BASE/blog?category=<category-id>"
curl "$BASE/blog?tag=<tag-id>"
curl "$BASE/blog/my-post-slug"          # detail; draft → 404
```

### Post (admin)

```bash
# Buat — authorId diambil dari token, bukan body.
curl -X POST "$BASE/admin/blog/posts" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Membangun API dengan Go",
    "body": "Isi artikel...",
    "categoryId": "<category-id>",
    "status": "published",
    "tagIds": ["<tag-id-1>"]
  }'

curl "$BASE/admin/blog/posts" -H "Authorization: Bearer $TOKEN"   # list semua (draft + published)

curl -X PUT "$BASE/admin/blog/posts/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Judul Baru","body":"...","categoryId":null,"status":"draft","tagIds":[]}'

curl -X DELETE "$BASE/admin/blog/posts/<id>" -H "Authorization: Bearer $TOKEN"
```

`status` harus `draft` atau `published` (default `draft` bila kosong).

### Kategori (admin)

```bash
curl "$BASE/admin/blog/categories" -H "Authorization: Bearer $TOKEN"

curl -X POST "$BASE/admin/blog/categories" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Engineering"}'

curl -X PUT "$BASE/admin/blog/categories/<id>" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Backend Engineering"}'

curl -X DELETE "$BASE/admin/blog/categories/<id>" -H "Authorization: Bearer $TOKEN"
```

### Tag (admin)

```bash
curl "$BASE/admin/blog/tags" -H "Authorization: Bearer $TOKEN"

curl -X POST "$BASE/admin/blog/tags" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"golang"}'

curl -X DELETE "$BASE/admin/blog/tags/<id>" -H "Authorization: Bearer $TOKEN"
```

---

## Dashboard (admin)

```bash
curl "$BASE/admin/dashboard" \
  -H "Authorization: Bearer $TOKEN"
```

Mengembalikan total hitungan (projects, skills, experiences, education,
certifications, blog posts, messages), jumlah pesan belum dibaca, dan 5 pesan
terbaru.

---

## Error Envelope

Semua kegagalan mengembalikan bentuk seragam:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "full_name is required",
    "correlationId": "b1f2c3d4-..."
  }
}
```

| Code | HTTP |
|------|:----:|
| `VALIDATION_ERROR` | 400 |
| `UNAUTHORIZED` | 401 |
| `NOT_FOUND` | 404 |
| `CONFLICT` | 409 |
| `PAYLOAD_TOO_LARGE` | 413 |
| `UNSUPPORTED_MEDIA_TYPE` | 415 |
| `RATE_LIMITED` | 429 |
| `INTERNAL` | 500 |
