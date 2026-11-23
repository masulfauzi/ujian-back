# User API (kelola akun admin/guru)

Semua endpoint di bawah **hanya untuk admin**. Header `Authorization: Bearer <token admin>` wajib dikirim. Tanpa token hasilnya 401, dengan token selain admin (mis. peserta) hasilnya 403.

## Konsep login

Tabel `users` menentukan **siapa** yang boleh masuk sebagai admin/guru. Cara pengecekan passwordnya:

| Akun | `login_sianida` | Password dicek ke |
|------|-----------------|-------------------|
| Didaftarkan **tanpa** password (disarankan untuk guru) | `true` | sianida (`https://apps.smkn2semarang.sch.id/api/login`) |
| Didaftarkan **dengan** password (akun cadangan) | `false` | password lokal di database ujian |

Guru tetap login lewat `POST /api/auth/login` biasa dengan username & password sianida. Guru atau siswa yang tidak terdaftar di `users` tidak mendapat akses admin. Akun dengan `status: "inactive"` tidak bisa login.

Sisakan minimal satu akun admin dengan password lokal, supaya admin tetap bisa masuk saat sianida tidak bisa diakses.

## Endpoint

### `GET /api/users`
Daftar semua user, diurutkan berdasarkan username.

### `GET /api/users/:id`
Detail satu user.

### `POST /api/users`
Mendaftarkan akun admin/guru.

```json
{
  "username": "budi.santoso",
  "name": "Budi Santoso",
  "email": "",
  "role": "admin",
  "password": ""
}
```

| Field | Wajib | Keterangan |
|-------|-------|------------|
| `username` | ya | Harus sama dengan username sianida jika login via sianida. Unik. |
| `name` | ya | Nama tampilan. |
| `email` | tidak | Kosong → diisi `<username>@sianida.local`. Unik. |
| `role` | tidak | Saat ini hanya `admin` (default). Guru didaftarkan sebagai admin. |
| `password` | tidak | Kosong → login via sianida. Diisi (min 6) → akun lokal. |

Error 400: `username sudah terdaftar`, `Email already exists`, `Validation error`.

### `PUT /api/users/:id`
Field yang tidak dikirim tidak diubah.

```json
{ "name": "Budi S.", "status": "inactive" }
```

| Field | Keterangan |
|-------|------------|
| `name`, `email`, `role` | Sama seperti create. |
| `status` | `active` / `inactive`. Admin tidak bisa menonaktifkan akunnya sendiri. |
| `password` | Tidak dikirim → tetap. `""` → pindah ke login via sianida. Diisi (min 6) → set password lokal. |

### `DELETE /api/users/:id`
Menghapus user. Admin tidak bisa menghapus akunnya sendiri.

## Response user

```json
{
  "id": "uuid",
  "username": "budi.santoso",
  "name": "Budi Santoso",
  "email": "budi.santoso@sianida.local",
  "role": "admin",
  "status": "active",
  "login_sianida": true,
  "created_at": "2026-11-20T13:00:00Z",
  "updated_at": "2026-11-20T13:00:00Z"
}
```

## Perubahan terkait

- `POST /api/auth/register` sekarang hanya untuk admin (sebelumnya publik).
