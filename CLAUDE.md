# CLAUDE.md

Panduan untuk Claude Code saat bekerja di repository ini.

## Ringkasan

Backend API sistem ujian online (SMKN 2 Semarang). Stack: Go 1.25, Fiber v2, GORM + PostgreSQL, MinIO (gambar soal), JWT, Swagger (swaggo), excelize (import/export Excel), fpdf (kartu ujian PDF). Module path Go: `backend` (import seperti `backend/internal/helpers`).

Fitur utama: bank soal, soal (import Excel + unduh gambar ke MinIO), jadwal & jadwal_kelas, peserta, nilai (mulai/selesai ujian, export nilai Excel per kelas dalam ZIP, analisis jawaban), jawaban, section (waktu minimum per section, di-enforce server), ujian_token (token TOTP berputar, opsional per jadwal), kartu ujian PDF.

## Perintah

```bash
docker compose up -d postgres          # PostgreSQL lokal (fiber_backend, postgres/postgres)
make dev                               # go run cmd/server/main.go (port APP_PORT, default 3000)
make build                             # -> bin/backend
go build ./... && go vet ./...         # cek kompilasi
go fmt ./...
go run cmd/seed/main.go                # migrate + seeders (internal/database/seeders)
go run cmd/seed_jurusan/main.go        # seed jurusan saja
go run cmd/seed_admin/main.go          # buat akun admin default (admin / klalen), aman diulang
~/go/bin/swag init -g cmd/server/main.go -o docs/swagger --parseDependency   # regenerate Swagger (UI: /swagger/index.html); tanpa --parseDependency nama tipe berubah total
```

Belum ada test (`*_test.go`). Verifikasi perubahan minimal dengan `go build ./...` dan `go vet ./...`.

## Arsitektur

Setiap modul ada di `internal/modules/<nama>/` dengan layer:

- `model/` — struct GORM + `TableName()`
- `dto/` — request/response struct
- `repository/` — interface + impl akses DB (`NewXxxRepository(db)`)
- `service/` — interface + impl logika bisnis (`NewXxxService(repo, ...)`)
- `controller/` — handler Fiber + anotasi Swagger
- `routes/` — `SetupXxxRoutes(app, db)`: merakit repo → service → controller (DI manual) dan mendaftarkan route di `/api/<modul>`
- `validator/` — opsional (auth, user)

Route modul didaftarkan di `setupRoutes` pada [cmd/server/main.go](cmd/server/main.go). Repository lintas modul boleh di-inject di file routes (contoh [jawaban_routes.go](internal/modules/jawaban/routes/jawaban_routes.go) memakai repo nilai & section).

Kode bersama: `internal/helpers` (response), `internal/middleware` (CORS, logger, recovery, JWT), `internal/utils` (Excel parser/validator, upload, password, TOTP), `internal/storage` (MinIO), `configs/` (env app/DB/JWT/token ujian), `internal/config` (MinIO, upload).

## Konvensi

- **Response** selalu lewat `helpers.SuccessResponse` / `helpers.ErrorResponse` ([internal/helpers/response.go](internal/helpers/response.go)) → `{success, message, data, errors}`. Pengecualian: endpoint download file (Excel/ZIP/PDF).
- **Model**: ID `uuid` dengan `default:gen_random_uuid()`, nama tabel singular via `TableName()` (`mapel`, `jadwal`, `nilai`). Soft delete manual: `DeletedAt *time.Time` dan query eksplisit `deleted_at IS NULL`; tiap modul CRUD punya `PATCH /:id/restore`.
- **Auth**: endpoint tulis (POST/PUT/DELETE/PATCH) pakai `middleware.JWTAuth()`; GET umumnya publik. `middleware.JWTOptional()` mengisi `ctx.Locals("user_id")` jika token valid.
- **Pagination**: query `page` & `page_size` (default 1 / 10), response list berisi total & total halaman.
- **Swagger**: setiap handler punya komentar godoc (`@Summary`, `@Tags`, `@Security BearerAuth`, `@Param`, `@Success`, `@Router`). Saat menambah/mengubah endpoint, perbarui anotasi lalu jalankan `swag init` — jangan edit `docs/swagger/*` manual.
- **Route order**: route statis/dua segmen (mis. `/nilai/:id_nilai`, `/kartu-ujian/:id_kelas`) didaftarkan sebelum `/:id`.
- Pesan error, komentar, dan nama domain memakai bahasa Indonesia (soal, jadwal, kelas, nilai, jawaban, peserta, mapel, jurusan).

## Database & migrasi

- Migrasi otomatis saat startup lewat [internal/database/migrate.go](internal/database/migrate.go). Model baru **wajib** ditambahkan ke daftar `AutoMigrate`.
- Perubahan tipe kolom, drop index, dan unique index dilakukan dengan `db.Exec` raw SQL di file yang sama. Unique index memakai partial index `WHERE deleted_at IS NULL`.
- Jenis soal (`soal.jenis`): `pg` (kunci 1 huruf), `pgk` (kunci ≥2 huruf, mis. `AC`), `bs` (3 pernyataan di opsi_a–c, kunci 3 karakter B/S, mis. `BSB`). Normalisasi, validasi, skor, dan pemetaan acak opsi ada di [internal/utils/soal_jenis.go](internal/utils/soal_jenis.go). Skor per jawaban disimpan di `jawaban.skor`; `HitungNilai` = total poin ÷ poin maks (pgk dan bs = 2, pg = 1) × 100. Opsi soal `bs` tidak pernah diacak.
- Kolom bernilai boolean disimpan sebagai `smallint` 0/1 (`jawaban.is_benar`, `jadwal.acak_soal`, `jadwal.acak_opsi`, `jadwal.wajib_token`); saat select manual gunakan cast `::int`.

## Hal yang perlu diperhatikan

- Login divalidasi ke API eksternal `https://apps.smkn2semarang.sch.id/api/login` (lihat `auth_service.go`).
- Waktu ujian memakai WIB: `wkt_mulai` ditulis sebagai wall-clock `Asia/Jakarta` (lihat `jakartaLoc` di [nilai_service.go](internal/modules/nilai/service/nilai_service.go)). Hati-hati saat menghitung durasi/sisa waktu.
- MinIO wajib bisa diakses saat startup (server berhenti jika gagal); gambar soal disajikan langsung dari URL MinIO.
- Env: lihat [.env.example](.env.example) (`DB_*`, `JWT_SECRET`, `JWT_EXPIRED`, `MINIO_*`, `UJIAN_TOKEN_SECRET`, `UJIAN_TOKEN_PERIOD`, `SERVER_NO`). Dockerfile ikut menyalin `.env` ke image.
- Soal ditulis guru di aplikasi administrasi sekolah (Laravel) lalu diekspor ke Excel dan diimport lewat `POST /api/soal/import`; format & aturannya di [docs/PANDUAN_INTEGRASI_SOAL_ADMIN.md](docs/PANDUAN_INTEGRASI_SOAL_ADMIN.md). Jika format import/aturan jenis soal berubah, perbarui panduan itu juga.
- Dokumentasi fitur untuk frontend ada di `docs/*_API.md`; file `ISSUE_*.md` di root adalah spesifikasi/rencana historis per fitur.
- `bin/` dan `app.db` (kosong) adalah artefak, abaikan.
