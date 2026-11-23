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
