# Sinkronisasi Siswa dari Sianida

`POST /api/sinkron/siswa`, **hanya admin** (`Authorization: Bearer <token admin>`).

Endpoint ini menarik data siswa aktif semester berjalan dari sianida (`GET /api/ujian/siswa`), lalu **mengganti seluruh**
data jurusan, kelas, dan peserta di aplikasi ujian. Dipakai di awal tahun ajaran atau semester.

## ⚠️ Dampak

Saat dijalankan sungguhan, tabel berikut **dihapus permanen** lalu diisi ulang dari sianida:

| Tabel | Setelah sinkron |
|-------|-----------------|
| `jurusan`, `kelas`, `peserta` | Diganti data sianida |
| `nilai`, `jawaban` | **Kosong**: semua hasil ujian lama hilang |
| `jadwal_kelas` | **Kosong**: setiap jadwal harus ditugaskan ulang ke kelas |

Bank soal, soal, jadwal, section, mapel, dan akun admin **tidak** berubah.

Sebelum menjalankan:
1. Unduh export nilai yang masih dibutuhkan.
2. Backup database (`pg_dump`).
3. Pastikan tidak ada ujian berjalan. Sinkronisasi ditolak (409) jika ada sesi aktif dalam 2 jam terakhir.

## Alur di frontend (disarankan)

1. Tombol **Pratinjau** → kirim `{"dry_run": true}` → tampilkan ringkasan (tidak ada data yang berubah).
2. Admin membaca ringkasan, lalu mengetik teks konfirmasi.
3. Tombol **Jalankan** → kirim `{"dry_run": false, "konfirmasi": "HAPUS SEMUA DATA SISWA"}`.

## Request

```json
{ "dry_run": true }
```

```json
{ "dry_run": false, "konfirmasi": "HAPUS SEMUA DATA SISWA" }
```

`konfirmasi` harus persis `HAPUS SEMUA DATA SISWA`. Jika tidak, hasilnya 400.

## Response 200

```json
{
  "success": true,
  "message": "Pratinjau sinkronisasi siswa (belum ada data yang diubah)",
  "data": {
    "dry_run": true,
    "semester": { "id": "uuid", "semester": "Ganjil 2026/2027", "tgl_mulai": "2026-06-01", "tgl_selesai": "2026-12-31" },
    "dihapus": { "peserta": 857, "kelas": 25, "jurusan": 5, "nilai": 3673, "jawaban": 183460, "jadwal_kelas": 120 },
    "ditambahkan": { "jurusan": 5, "kelas": 36, "peserta": 1283 },
    "belum_punya_akun": [
      { "nisn": "0104361114", "nama": "NAMA SISWA", "nama_kelas": "X AKL 1", "username": "0104361114" }
    ],
    "dilewati": []
  }
}
```

- Pada pratinjau, `dihapus` = jumlah data yang **akan** dihapus.
- `belum_punya_akun` berisi siswa yang belum aktivasi akun sianida. Mereka **tetap disinkronkan** (wajib ikut ujian)
  dengan **username sementara = NISN** (atau NIS jika NISN kosong), dan sudah dihitung di `ditambahkan.peserta`.
  Siswa baru bisa login ujian setelah aktivasi akun sianida. Jika saat aktivasi memakai NISN sebagai username, siswa
  langsung bisa login; jika memakai username lain, jalankan sinkron ulang. Tampilkan sebagai **peringatan**, bukan error.
- `dilewati` hanya berisi siswa yang benar-benar tidak bisa dimasukkan, dan biasanya kosong:
  - username dobel;
  - kelas tidak dikenal;
  - belum punya akun dan NISN/NIS kosong.
- Username peserta = username login sianida. Siswa login ke ujian dengan akun sianida, atau otomatis lewat SSO.
- ID jurusan, kelas, dan peserta memakai UUID dari sianida, jadi tetap sama di setiap sinkronisasi.

## Error

| Status | Penyebab |
|--------|----------|
| 400 | Body tidak valid, konfirmasi salah, atau `SIANIDA_SYNC_SECRET` belum diisi |
| 401 / 403 | Tanpa token / bukan admin |
| 409 | Ada ujian yang aktif dalam 2 jam terakhir |
| 502 | Sianida tidak bisa dihubungi, secret tidak cocok (401 dari sianida), tidak ada semester aktif, atau data siswa kosong |
| 500 | Gagal menyimpan. Transaksi dibatalkan dan data lama tetap utuh |

## Konfigurasi (.env)

```env
SIANIDA_SYNC_URL=https://apps.smkn2semarang.sch.id/api/ujian/siswa
SIANIDA_SYNC_SECRET=   # sama dengan UJIAN_SYNC_SECRET di sianida
```

---

# Sinkronisasi Bank Soal dari Sianida

`POST /api/sinkron/bank-soal`, **hanya admin**.

Menarik **semua bank soal semester aktif** dari sianida (status `draft` maupun `final`) beserta soalnya
(`GET /api/ujian/bank-soal`), lalu **mengganti seluruh** bank soal dan soal di aplikasi ujian.

## ⚠️ Dampak

| Tabel | Setelah sinkron |
|-------|-----------------|
| `bank_soal`, `soal` | Diganti data sianida (ID = UUID sianida) |
| `jadwal`, `section` | **Kosong**: semua jadwal harus dibuat ulang |
| `jadwal_kelas`, `nilai`, `jawaban` | **Kosong** |
| `mapel` | **Tidak dihapus**. Mapel sianida dicocokkan lewat nama; yang belum ada dibuat otomatis |

Peserta, kelas, jurusan, dan akun admin tidak berubah.

Sebelum menjalankan:
1. Unduh export nilai yang masih dibutuhkan.
2. Backup database.
3. Pastikan tidak ada ujian berjalan. Sinkron ditolak (409) jika ada sesi aktif dalam 2 jam terakhir.

Sinkron sungguhan bisa memakan waktu **beberapa menit**, karena semua gambar soal diunduh dari sianida ke MinIO.
Atur timeout request di frontend cukup panjang (mis. 10 menit) dan tampilkan indikator proses.

## Request

```json
{ "dry_run": true }
```

```json
{ "dry_run": false, "konfirmasi": "HAPUS SEMUA BANK SOAL" }
```

## Response 200

```json
{
  "success": true,
  "message": "Pratinjau sinkronisasi bank soal (belum ada data yang diubah)",
  "data": {
    "dry_run": true,
    "semester": { "id": "uuid", "semester": "Ganjil 2026/2027", "tgl_mulai": "2026-06-01", "tgl_selesai": "2026-12-31" },
    "dihapus": { "bank_soal": 42, "soal": 2011, "jadwal": 55, "section": 36, "jadwal_kelas": 0, "nilai": 0, "jawaban": 0 },
    "ditambahkan": { "bank_soal": 40, "soal": 1650, "mapel_baru": 1, "gambar": 120 },
    "peringatan": {
      "mapel_baru": ["Projek IPAS"],
      "nama_bank_diubah": [ { "nama_asli": "PAS Bahasa Indonesia X", "nama_baru": "PAS Bahasa Indonesia X - Budi Santoso, S.Pd." } ],
      "bank_kosong": [ { "nama_bank_soal": "PTS Matematika XI", "status": "draft", "nama_guru": "Ani" } ],
      "soal_dilewati": [ { "nama_bank_soal": "PTS Matematika XI", "no_soal": 12, "alasan": "kunci soal pg harus 1 huruf A-E" } ],
      "gambar_gagal": []
    }
  }
}
```

Isi `peringatan` (semua selalu berupa array):

| Field | Arti |
|-------|------|
| `mapel_baru` | Mapel sianida yang belum ada di ujian, dibuat otomatis. Bank tanpa mapel masuk ke mapel "Tanpa Mapel". |
| `nama_bank_diubah` | Nama bank soal dobel, diberi akhiran nama guru (lalu `(2)`, `(3)`, dst.) karena nama bank harus unik. |
| `bank_kosong` | Bank soal tanpa soal valid. Tetap dimasukkan. |
| `soal_dilewati` | Soal tidak valid (teks & gambar kosong, kunci salah format, opsi kurang). Umumnya dari bank draft. |
| `gambar_gagal` | Gambar yang gagal diunduh. Soal tetap dimasukkan tanpa gambar itu. Hanya terisi saat sinkron sungguhan. |

Pada pratinjau, `ditambahkan.gambar` = jumlah gambar yang **akan** diunduh. Setelah sinkron sungguhan, nilainya
menjadi jumlah gambar yang berhasil diunduh.

Status bank soal di sianida (draft/final), tingkat, jurusan, dan guru dicatat di `deskripsi` bank soal.

## Error

| Status | Penyebab |
|--------|----------|
| 400 | Body tidak valid, konfirmasi salah, atau `SIANIDA_SYNC_SECRET` belum diisi |
| 401 / 403 | Tanpa token / bukan admin |
| 409 | Ada ujian yang aktif dalam 2 jam terakhir |
| 502 | Sianida tidak bisa dihubungi, secret salah, tidak ada semester aktif, endpoint belum tersedia, atau tidak ada bank soal |
| 500 | Gagal menyimpan. Transaksi dibatalkan dan data lama tetap utuh |

## Konfigurasi (.env)

```env
SIANIDA_SYNC_BANK_SOAL_URL=https://apps.smkn2semarang.sch.id/api/ujian/bank-soal
SOAL_IMAGE_SOURCE_URL=https://apps.smkn2semarang.sch.id/ujian/soal/   # asal gambar soal (sudah dipakai import Excel)
```
Secret memakai `SIANIDA_SYNC_SECRET` yang sama dengan sinkron siswa.

---

# Sinkronisasi Satu Bank Soal

Untuk menarik **satu bank soal** yang sudah siap tanpa mengganggu bank soal dan jadwal lain. Cocok selama guru masih
mengerjakan bank soal lain di sianida.

## Alur di frontend (disarankan)

1. **Daftar**: `GET /api/sinkron/bank-soal/sianida`. Tampilkan tabel bank soal sianida (nama, status, mapel, tingkat,
   guru, jumlah soal) beserta kolom keadaan di ujian.
2. Admin memilih satu bank → **Pratinjau**: `POST /api/sinkron/bank-soal/{id}` dengan `{"dry_run": true}`.
3. Tampilkan ringkasan dan minta konfirmasi → **Jalankan**: `{"dry_run": false, "konfirmasi": "SINKRON BANK SOAL"}`.
4. Muat ulang daftar.

Semua endpoint **hanya admin**.

## `GET /api/sinkron/bank-soal/sianida`

```json
{
  "success": true,
  "message": "Daftar bank soal sianida",
  "data": {
    "semester": { "id": "uuid", "semester": "Ganjil 2026/2027", "tgl_mulai": "2026-06-01", "tgl_selesai": "2026-12-31" },
    "bank_soal": [
      {
        "id": "9a3c...uuid",
        "nama_bank_soal": "PAS Bahasa Indonesia Kelas X Semester Ganjil_2026/2027",
        "status": "final",
        "nama_mapel": "Bahasa Indonesia",
        "tingkat": "X",
        "nama_jurusan": "",
        "nama_guru": "ANA MATHOFANI",
        "jumlah_soal": 40,
        "sudah_ada": true,
        "jumlah_soal_ujian": 38,
        "jumlah_jadwal": 1,
        "sudah_dipakai_ujian": false
      }
    ]
  }
}
```

| Field | Arti / saran tampilan |
|-------|------------------------|
| `status` | `draft` / `final` di sianida. Bank draft tetap boleh disinkron. |
| `sudah_ada` | `false` → tombol "Tambahkan"; `true` → tombol "Perbarui". |
| `jumlah_soal` vs `jumlah_soal_ujian` | Jika berbeda, soal di sianida sudah berubah sejak sinkron terakhir. |
| `jumlah_jadwal` | Jadwal di ujian yang memakai bank ini. Jadwal tetap ada setelah diperbarui. |
| `sudah_dipakai_ujian` | `true` → sinkron ulang **akan ditolak** (sudah ada siswa yang mulai ujian). Nonaktifkan tombolnya. |

## `POST /api/sinkron/bank-soal/{id}`

`{id}` = `id` dari daftar di atas (UUID bank soal di sianida).

```json
{ "dry_run": true }
```
```json
{ "dry_run": false, "konfirmasi": "SINKRON BANK SOAL" }
```

Response 200:
```json
{
  "success": true,
  "message": "Pratinjau sinkronisasi bank soal (belum ada data yang diubah)",
  "data": {
    "dry_run": true,
    "aksi": "perbarui",
    "bank_soal": { "nama_bank_soal": "PAS Bahasa Indonesia Kelas X Semester Ganjil_2026/2027", "status": "final", "nama_guru": "ANA MATHOFANI" },
    "nama_di_ujian": "PAS Bahasa Indonesia Kelas X Semester Ganjil_2026/2027",
    "soal": { "sebelum": 38, "sesudah": 40 },
    "gambar": 12,
    "jadwal_terdampak": [ { "id": "uuid", "nama_ujian": "PAS Bahasa Indonesia X" } ],
    "section_dihapus": 3,
    "peringatan": { "mapel_baru": [], "nama_bank_diubah": [], "bank_kosong": [], "soal_dilewati": [], "gambar_gagal": [] }
  }
}
```

| Field | Arti |
|-------|------|
| `aksi` | `tambah` (bank belum ada di ujian) atau `perbarui` (semua soal bank ini diganti versi terbaru). |
| `nama_di_ujian` | Nama bank di ujian. Bisa diberi akhiran (nama guru / `(2)`) jika namanya dobel dengan bank lain. |
| `soal.sebelum` / `soal.sesudah` | Jumlah soal bank ini di ujian sebelum dan sesudah sinkron. |
| `gambar` | Gambar yang diunduh ke MinIO (pratinjau: yang akan diunduh). |
| `jadwal_terdampak` | Jadwal yang memakai bank ini. **Tetap ada**, dan otomatis memakai soal terbaru. |
| `section_dihapus` | Jika jumlah soal berubah, pembagian section jadwal terdampak tidak lagi cocok sehingga dihapus. **Atur ulang section** jadwal tersebut. |
| `peringatan` | Sama seperti sinkron total (mapel baru, nama diubah, soal dilewati, gambar gagal). |

Yang **tidak** berubah: bank soal lain, jadwal lain, peserta, kelas, dan nilai.

## Error

| Status | Penyebab |
|--------|----------|
| 400 | `{id}` bukan UUID, body tidak valid, atau konfirmasi salah |
| 401 / 403 | Tanpa token / bukan admin |
| 404 | Bank soal tidak ditemukan di sianida (atau endpoint detail sianida belum tersedia) |
| 409 | Jadwal yang memakai bank ini sudah ada siswa yang mulai ujian. Pesan menyebutkan nama jadwalnya. Dicek juga saat pratinjau. |
| 502 | Sianida tidak bisa dihubungi atau membalas error |
| 500 | Gagal menyimpan. Transaksi dibatalkan dan data lama tetap utuh |

Butuh endpoint sianida `GET /api/ujian/bank-soal?tanpa_soal=1` dan `GET /api/ujian/bank-soal/{id}`
(lihat `issue-ujian-sync-bank-soal-per-bank.md` di repo sianida). Tidak ada konfigurasi baru: URL diturunkan dari
`SIANIDA_SYNC_BANK_SOAL_URL`.
